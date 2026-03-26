package task

import (
	"context"
	"fmt"
	"strings"

	"lginx/pkg/harness/middleware"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
)

type Tool struct{}

type invokeRequest struct {
	Description   string `json:"description" jsonschema:"description=Short 3-5 word task label for logs"`
	Prompt        string `json:"prompt" jsonschema:"description=Instructions for the sub-agent"`
	Task          string `json:"task" jsonschema:"description=Legacy prompt field; use prompt if set"`
	SubagentType  string `json:"subagent_type" jsonschema:"description=general-purpose or bash"`
	AgentName     string `json:"agent_name" jsonschema:"description=Deprecated: use description"`
	MaxTurns      *int   `json:"max_turns" jsonschema:"description=Optional max agent turns"`
}

func effectivePrompt(req *invokeRequest) string {
	if strings.TrimSpace(req.Prompt) != "" {
		return req.Prompt
	}
	return strings.TrimSpace(req.Task)
}

func effectiveDescription(req *invokeRequest) string {
	if s := strings.TrimSpace(req.Description); s != "" {
		return s
	}
	if s := strings.TrimSpace(req.AgentName); s != "" {
		return s
	}
	return "subtask"
}

func subagentTypeOrDefault(s string) string {
	s = strings.TrimSpace(strings.ToLower(s))
	switch s {
	case "bash", "general-purpose":
		return s
	case "":
		return "general-purpose"
	default:
		return "general-purpose"
	}
}

func (Tool) Run(ctx context.Context, req *invokeRequest) (string, error) {
	if req == nil {
		return "", fmt.Errorf("invalid request")
	}
	prompt := effectivePrompt(req)
	if prompt == "" {
		return "", fmt.Errorf("prompt is required")
	}
	if st := middleware.StateFromContext(ctx); st != nil && st.Extra != nil {
		if v, ok := st.Extra["is_subagent"].(bool); ok && v {
			return "", fmt.Errorf("task tool is not available in subagent context")
		}
	}
	if RunSubtask == nil {
		return "", fmt.Errorf("task delegate not configured (set task.RunSubtask)")
	}
	// Parallel task calls per model response are capped in agent.SubagentTaskTruncateMiddleware (Deer parity).
	desc := effectiveDescription(req)
	subType := subagentTypeOrDefault(req.SubagentType)
	maxTurns := 0
	if req.MaxTurns != nil && *req.MaxTurns > 0 {
		maxTurns = *req.MaxTurns
	}
	return RunSubtask(ctx, SubtaskCall{
		Description:  desc,
		Prompt:       prompt,
		SubagentType: subType,
		MaxTurns:     maxTurns,
	})
}

// GetTools returns Deer-style task delegation tools.
func GetTools() ([]tool.BaseTool, error) {
	t, err := utils.InferTool("task", `Delegate work to a specialized sub-agent (general-purpose or bash). Provide description, prompt, and subagent_type.`, Tool{}.Run)
	if err != nil {
		return nil, err
	}
	return []tool.BaseTool{t}, nil
}
