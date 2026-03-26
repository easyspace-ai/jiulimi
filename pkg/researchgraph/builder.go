package researchgraph

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"lginx/pkg/checkpoint"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

func agentHandOff(ctx context.Context, input string) (next string, err error) {
	_ = compose.ProcessState[*State](ctx, func(_ context.Context, state *State) error {
		next = state.Goto
		return nil
	})
	return next, nil
}

func loadCoordinatorPrompt(ctx context.Context, _ string, opts ...any) (output []*schema.Message, err error) {
	err = compose.ProcessState[*State](ctx, func(_ context.Context, state *State) error {
		sys := `You are a research coordinator. Understand the user request and call hand_to_planner with:
- task_title: short title
- locale: BCP-47 tag (e.g. zh-CN, en-US)`
		promptTemp := prompt.FromMessages(schema.Jinja2,
			schema.SystemMessage(sys),
			schema.MessagesPlaceholder("user_input", true),
		)
		variables := map[string]any{
			"locale":              state.Locale,
			"max_step_num":        state.MaxStepNum,
			"max_plan_iterations": state.MaxPlanIterations,
			"CURRENT_TIME":        time.Now().Format("2006-01-02 15:04:05"),
			"user_input":          state.Messages,
		}
		output, err = promptTemp.Format(ctx, variables)
		return err
	})
	return output, err
}

func routerCoordinator(ctx context.Context, input *schema.Message, opts ...any) (output string, err error) {
	err = compose.ProcessState[*State](ctx, func(_ context.Context, state *State) error {
		defer func() {
			output = state.Goto
		}()
		state.Goto = compose.END
		if len(input.ToolCalls) > 0 && input.ToolCalls[0].Function.Name == "hand_to_planner" {
			argMap := map[string]string{}
			_ = json.Unmarshal([]byte(input.ToolCalls[0].Function.Arguments), &argMap)
			state.Locale, _ = argMap["locale"]
			state.Goto = planner
		}
		return nil
	})
	return output, nil
}

func loadPlannerPrompt(ctx context.Context, _ string, opts ...any) (output []*schema.Message, err error) {
	err = compose.ProcessState[*State](ctx, func(_ context.Context, state *State) error {
		sys := `You are a planning agent. Output ONLY a single JSON object matching this shape (no markdown):
{"locale":"string","has_enough_context":bool,"thought":"string","title":"string","steps":[{"need_web_search":bool,"title":"string","description":"string","step_type":"research"|"processing"}]}
If the user only needs a trivial answer, set has_enough_context true and steps may be empty.`
		promptTemp := prompt.FromMessages(schema.Jinja2,
			schema.SystemMessage(sys),
			schema.MessagesPlaceholder("user_input", true),
		)
		variables := map[string]any{
			"locale":              state.Locale,
			"max_step_num":        state.MaxStepNum,
			"max_plan_iterations": state.MaxPlanIterations,
			"CURRENT_TIME":        time.Now().Format("2006-01-02 15:04:05"),
			"user_input":          state.Messages,
		}
		output, err = promptTemp.Format(ctx, variables)
		return err
	})
	return output, err
}

func routerPlanner(ctx context.Context, input *schema.Message, opts ...any) (output string, err error) {
	err = compose.ProcessState[*State](ctx, func(_ context.Context, state *State) error {
		defer func() {
			output = state.Goto
		}()
		state.Goto = compose.END
		state.CurrentPlan = &Plan{}
		if err := parsePlanFromModelContent(input.Content, state.CurrentPlan); err != nil {
			if state.PlanIterations > 0 {
				state.Goto = reporter
				return nil
			}
			return nil
		}
		state.PlanIterations++
		if state.CurrentPlan.HasEnoughContext {
			state.Goto = reporter
			return nil
		}
		state.Goto = human
		return nil
	})
	return output, nil
}

func routerHuman(ctx context.Context, input string, opts ...any) (output string, err error) {
	err = compose.ProcessState[*State](ctx, func(_ context.Context, state *State) error {
		defer func() {
			output = state.Goto
			state.InterruptFeedback = ""
		}()
		state.Goto = researchTeam
		if !state.AutoAcceptedPlan {
			switch state.InterruptFeedback {
			case AcceptPlan:
				return nil
			case EditPlan:
				state.Goto = planner
				return nil
			default:
				return compose.InterruptAndRerun
			}
		}
		state.Goto = researchTeam
		return nil
	})
	return output, nil
}

func routerResearchTeam(ctx context.Context, input string, opts ...any) (output string, err error) {
	err = compose.ProcessState[*State](ctx, func(_ context.Context, state *State) error {
		defer func() { output = state.Goto }()
		state.Goto = compose.END
		if state.CurrentPlan == nil {
			return nil
		}
		for i := range state.CurrentPlan.Steps {
			if state.CurrentPlan.Steps[i].ExecutionRes == nil {
				txt := state.CurrentPlan.Steps[i].Description
				state.CurrentPlan.Steps[i].ExecutionRes = &txt
			}
		}
		state.Goto = reporter
		return nil
	})
	return output, nil
}

func loadReporterPrompt(ctx context.Context, _ string, opts ...any) (output []*schema.Message, err error) {
	err = compose.ProcessState[*State](ctx, func(_ context.Context, state *State) error {
		if state.CurrentPlan == nil {
			return fmt.Errorf("reporter: no plan")
		}
		sys := `Write a clear markdown report from the research plan and step notes. Use headings and bullet points.`
		var extra []*schema.Message
		extra = append(extra, schema.UserMessage(fmt.Sprintf("# Task\n\n%s\n\n%s", state.CurrentPlan.Title, state.CurrentPlan.Thought)))
		for _, step := range state.CurrentPlan.Steps {
			note := ""
			if step.ExecutionRes != nil {
				note = *step.ExecutionRes
			}
			extra = append(extra, schema.UserMessage(fmt.Sprintf("## %s\n%s\n\nNotes: %s", step.Title, step.Description, note)))
		}
		promptTemp := prompt.FromMessages(schema.Jinja2,
			schema.SystemMessage(sys),
			schema.MessagesPlaceholder("user_input", true),
		)
		variables := map[string]any{
			"locale":              state.Locale,
			"max_step_num":        state.MaxStepNum,
			"max_plan_iterations": state.MaxPlanIterations,
			"CURRENT_TIME":        time.Now().Format("2006-01-02 15:04:05"),
			"user_input":          extra,
		}
		output, err = promptTemp.Format(ctx, variables)
		return err
	})
	return output, err
}

func routerReporter(ctx context.Context, input *schema.Message, opts ...any) (output string, err error) {
	_ = compose.ProcessState[*State](ctx, func(_ context.Context, state *State) error {
		defer func() {
			output = state.Goto
		}()
		state.Goto = compose.END
		return nil
	})
	return output, nil
}

func newCoordinatorGraph(_ context.Context, cm model.ToolCallingChatModel) *compose.Graph[string, string] {
	g := compose.NewGraph[string, string]()
	_ = g.AddLambdaNode("load", compose.InvokableLambdaWithOption(loadCoordinatorPrompt))
	_ = g.AddChatModelNode("agent", cm)
	_ = g.AddLambdaNode("router", compose.InvokableLambdaWithOption(routerCoordinator))
	_ = g.AddEdge(compose.START, "load")
	_ = g.AddEdge("load", "agent")
	_ = g.AddEdge("agent", "router")
	_ = g.AddEdge("router", compose.END)
	return g
}

func newPlannerGraph(ctx context.Context, cm model.ToolCallingChatModel) *compose.Graph[string, string] {
	g := compose.NewGraph[string, string]()
	_ = g.AddLambdaNode("load", compose.InvokableLambdaWithOption(loadPlannerPrompt))
	_ = g.AddChatModelNode("agent", cm)
	_ = g.AddLambdaNode("router", compose.InvokableLambdaWithOption(routerPlanner))
	_ = g.AddEdge(compose.START, "load")
	_ = g.AddEdge("load", "agent")
	_ = g.AddEdge("agent", "router")
	_ = g.AddEdge("router", compose.END)
	return g
}

func newHumanGraph(_ context.Context) *compose.Graph[string, string] {
	g := compose.NewGraph[string, string]()
	_ = g.AddLambdaNode("router", compose.InvokableLambdaWithOption(routerHuman))
	_ = g.AddEdge(compose.START, "router")
	_ = g.AddEdge("router", compose.END)
	return g
}

func newResearchTeamGraph(_ context.Context) *compose.Graph[string, string] {
	g := compose.NewGraph[string, string]()
	_ = g.AddLambdaNode("router", compose.InvokableLambdaWithOption(routerResearchTeam))
	_ = g.AddEdge(compose.START, "router")
	_ = g.AddEdge("router", compose.END)
	return g
}

func newReporterGraph(ctx context.Context, cm model.ToolCallingChatModel) *compose.Graph[string, string] {
	g := compose.NewGraph[string, string]()
	_ = g.AddLambdaNode("load", compose.InvokableLambdaWithOption(loadReporterPrompt))
	_ = g.AddChatModelNode("agent", cm)
	_ = g.AddLambdaNode("router", compose.InvokableLambdaWithOption(routerReporter))
	_ = g.AddEdge(compose.START, "load")
	_ = g.AddEdge("load", "agent")
	_ = g.AddEdge("agent", "router")
	_ = g.AddEdge("router", compose.END)
	return g
}

// BuildRunnable compiles the research workflow graph.
func BuildRunnable(ctx context.Context, cm model.ToolCallingChatModel, gen compose.GenLocalState[*State]) (compose.Runnable[string, string], error) {
	handToPlanner := &schema.ToolInfo{
		Name: "hand_to_planner",
		Desc: "Hand off to the planner to produce a structured plan.",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"task_title": {Type: schema.String, Desc: "Short task title", Required: true},
			"locale":     {Type: schema.String, Desc: "Locale (e.g. zh-CN, en-US)", Required: true},
		}),
	}
	coorModel, err := cm.WithTools([]*schema.ToolInfo{handToPlanner})
	if err != nil {
		return nil, fmt.Errorf("research coordinator WithTools: %w", err)
	}

	outMap := map[string]bool{
		coordinator:  true,
		planner:      true,
		reporter:     true,
		researchTeam: true,
		human:        true,
		compose.END:  true,
	}
	g := compose.NewGraph[string, string](compose.WithGenLocalState(gen))
	_ = g.AddGraphNode(coordinator, newCoordinatorGraph(ctx, coorModel), compose.WithNodeName(coordinator))
	_ = g.AddGraphNode(planner, newPlannerGraph(ctx, cm), compose.WithNodeName(planner))
	_ = g.AddGraphNode(reporter, newReporterGraph(ctx, cm), compose.WithNodeName(reporter))
	_ = g.AddGraphNode(researchTeam, newResearchTeamGraph(ctx), compose.WithNodeName(researchTeam))
	_ = g.AddGraphNode(human, newHumanGraph(ctx), compose.WithNodeName(human))

	_ = g.AddBranch(coordinator, compose.NewGraphBranch(agentHandOff, outMap))
	_ = g.AddBranch(planner, compose.NewGraphBranch(agentHandOff, outMap))
	_ = g.AddBranch(reporter, compose.NewGraphBranch(agentHandOff, outMap))
	_ = g.AddBranch(researchTeam, compose.NewGraphBranch(agentHandOff, outMap))
	_ = g.AddBranch(human, compose.NewGraphBranch(agentHandOff, outMap))

	_ = g.AddEdge(compose.START, coordinator)

	return g.Compile(ctx,
		compose.WithGraphName("lginxResearch"),
		compose.WithNodeTriggerMode(compose.AnyPredecessor),
		compose.WithCheckPointStore(checkpoint.DefaultStore()),
	)
}
