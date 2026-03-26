package agentbootstrap

import (
	"context"
	"fmt"
	"strings"

	"lginx/pkg/harness/middleware"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
)

// RunBootstrap is wired from gateway main (FatherAgent.SetupAgentBootstrap).
var RunBootstrap func(ctx context.Context, agentName, soul, description string) (string, error)

type setupArgs struct {
	Soul        string `json:"soul" jsonschema:"description=Full SOUL.md body: personality, behavior, and constraints for the new agent."`
	Description string `json:"description" jsonschema:"description=One-line description of what the agent does."`
	AgentName   string `json:"agent_name,omitempty" jsonschema:"description=Unique id (letters, digits, hyphens, underscores). If empty, uses thread metadata bootstrap_agent_name."`
}

func resolveBootstrapName(ctx context.Context, argName string) string {
	name := strings.TrimSpace(argName)
	if name != "" {
		return name
	}
	st := middleware.StateFromContext(ctx)
	if st == nil || st.Extra == nil {
		return ""
	}
	for _, key := range []string{"bootstrap_agent_name", "agent_name"} {
		if v, ok := st.Extra[key]; ok {
			if s, ok := v.(string); ok {
				if t := strings.TrimSpace(s); t != "" {
					return t
				}
			}
		}
	}
	return ""
}

func runSetupAgent(ctx context.Context, req *setupArgs) (string, error) {
	if RunBootstrap == nil {
		return "", fmt.Errorf("setup_agent: bootstrap not configured (gateway wiring)")
	}
	name := resolveBootstrapName(ctx, req.AgentName)
	return RunBootstrap(ctx, name, req.Soul, req.Description)
}

// GetTools returns Deer-style bootstrap tools for the Father agent.
func GetTools() ([]tool.BaseTool, error) {
	t, err := utils.InferTool("setup_agent",
		`Finalize creation of a new child agent: writes SOUL.md and config.yaml on disk and persists the agent. `+
			`Call this only after you have agreed with the user on the agent's name (must match bootstrap_agent_name or pass agent_name).`,
		runSetupAgent)
	if err != nil {
		return nil, err
	}
	return []tool.BaseTool{t}, nil
}
