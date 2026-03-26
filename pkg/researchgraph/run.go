package researchgraph

import (
	"context"

	"lginx/pkg/checkpoint"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

// Params drives one graph invocation (new message or resume with interrupt_feedback).
type Params struct {
	ThreadID string

	Messages          []*schema.Message
	InterruptFeedback string
	AutoAcceptedPlan  bool
	MaxPlanIterations int
	MaxStepNum        int
}

// RunResult is the outcome of a research graph turn.
type RunResult struct {
	// Reply is the final assistant text when the graph reaches END.
	Reply string
	// Interrupted is true when the graph stopped at human_feedback waiting for user choice.
	Interrupted bool
}

// Run executes the research workflow. On interrupt, returns Interrupted=true and empty Reply;
// the client should send the next request with InterruptFeedback set (edit_plan | accepted).
func Run(ctx context.Context, cm model.ToolCallingChatModel, p Params) (*RunResult, error) {
	if p.MaxPlanIterations <= 0 {
		p.MaxPlanIterations = 3
	}
	if p.MaxStepNum <= 0 {
		p.MaxStepNum = 8
	}

	gen := func(context.Context) *State {
		return &State{
			Messages:                      append([]*schema.Message(nil), p.Messages...),
			Goto:                          coordinator,
			MaxPlanIterations:             p.MaxPlanIterations,
			MaxStepNum:                    p.MaxStepNum,
			AutoAcceptedPlan:              p.AutoAcceptedPlan,
			InterruptFeedback:             p.InterruptFeedback,
			EnableBackgroundInvestigation: false,
		}
	}

	r, err := BuildRunnable(ctx, cm, gen)
	if err != nil {
		return nil, err
	}

	modifier := func(_ context.Context, _ compose.NodePath, state any) error {
		s := state.(*State)
		s.InterruptFeedback = p.InterruptFeedback
		if p.InterruptFeedback == EditPlan {
			s.Messages = append(s.Messages, p.Messages...)
		}
		return nil
	}

	out, err := r.Invoke(ctx, coordinator,
		compose.WithCheckPointID(checkpoint.ResearchKey(p.ThreadID)),
		compose.WithStateModifier(modifier),
	)
	if err != nil {
		if _, ok := compose.ExtractInterruptInfo(err); ok {
			return &RunResult{Interrupted: true}, nil
		}
		return nil, err
	}
	return &RunResult{Reply: out}, nil
}

// MessagesFromStrings builds schema messages from plain user/assistant turns (for simple threads).
func MessagesFromStrings(turns []struct{ Role, Content string }) []*schema.Message {
	out := make([]*schema.Message, 0, len(turns))
	for _, t := range turns {
		switch t.Role {
		case "user":
			out = append(out, schema.UserMessage(t.Content))
		case "assistant":
			out = append(out, schema.AssistantMessage(t.Content, nil))
		}
	}
	return out
}
