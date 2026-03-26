package subagent

import (
	"context"
	"fmt"
	"strings"

	"lginx/pkg/harness/agent"
	"lginx/pkg/harness/runtime"
	"lginx/pkg/harness/state"
)

// HarnessAgentRunner implements AgentRunner using pkg/harness/runtime (same path as Gateway).
type HarnessAgentRunner struct {
	BaseSpec *agent.AgentSpec
}

// RunAgent executes a single subagent turn with an isolated thread state id.
func (r *HarnessAgentRunner) RunAgent(ctx context.Context, agentName string, prompt string) (string, error) {
	if prompt == "" {
		return "", fmt.Errorf("empty prompt")
	}
	opts := RunOptionsFromContext(ctx)
	subType := ""
	maxTurns := 0
	if opts != nil {
		subType = strings.TrimSpace(opts.SubagentType)
		maxTurns = opts.MaxTurns
	}
	spec := applySubagentToolProfile(runtime.ResolveSpec(r.BaseSpec), subType)
	if agentName != "" {
		cp := *spec
		cp.Name = agentName
		spec = &cp
	}
	stID := "subagent:" + agentName
	if agentName == "" {
		stID = "subagent:anonymous"
	}
	st := state.NewState(stateIDWithType(stID, subType))
	st.Extra["is_subagent"] = true
	if maxTurns > 0 {
		n := maxTurns
		if n > 200 {
			n = 200
		}
		st.Extra[agent.ExtraKeyMaxIterations] = n
	}
	return runtime.ExecuteTurn(ctx, st, spec, nil, prompt, nil)
}

func stateIDWithType(base, subType string) string {
	if subType == "" {
		return base
	}
	return base + ":" + subType
}

func applySubagentToolProfile(spec *agent.AgentSpec, subagentType string) *agent.AgentSpec {
	spec = stripTaskTool(spec)
	if spec == nil {
		return nil
	}
	cp := *spec
	switch strings.ToLower(strings.TrimSpace(subagentType)) {
	case "bash":
		var narrowed []string
		for _, n := range cp.ToolNames {
			switch n {
			case "command", "file", "fetch", "search", "doc", "git", "presentfile":
				narrowed = append(narrowed, n)
			}
		}
		if len(narrowed) > 0 {
			cp.ToolNames = narrowed
		}
	}
	return &cp
}

func stripTaskTool(spec *agent.AgentSpec) *agent.AgentSpec {
	if spec == nil {
		return nil
	}
	cp := *spec
	var names []string
	for _, n := range cp.ToolNames {
		if n != "task" && n != "spawn" {
			names = append(names, n)
		}
	}
	cp.ToolNames = names
	return &cp
}
