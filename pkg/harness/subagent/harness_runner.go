package subagent

import (
	"context"
	"fmt"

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
	spec := runtime.ResolveSpec(r.BaseSpec)
	if agentName != "" {
		cp := *spec
		cp.Name = agentName
		spec = &cp
	}
	stID := "subagent:" + agentName
	if agentName == "" {
		stID = "subagent:anonymous"
	}
	st := state.NewState(stID)
	return runtime.ExecuteTurn(ctx, st, spec, nil, prompt, nil)
}
