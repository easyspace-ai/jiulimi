package spawn

import (
	"context"
	"fmt"

	"lginx/pkg/harness/middleware"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
)

// RunSpawn is set from cmd/gateway (Memoh-style parallel subagent turns, one thread per task).
var RunSpawn func(ctx context.Context, tasks []string) (any, error)

type Tool struct{}

type invokeRequest struct {
	Tasks []string `json:"tasks" jsonschema:"description=Each string is one subagent task prompt; tasks run in parallel with isolated threads"`
}

func (Tool) Run(ctx context.Context, req *invokeRequest) (any, error) {
	if RunSpawn == nil {
		return nil, fmt.Errorf("spawn delegate not configured")
	}
	if len(req.Tasks) == 0 {
		return nil, fmt.Errorf("at least one task is required")
	}
	if st := middleware.StateFromContext(ctx); st != nil && st.Extra != nil {
		if v, ok := st.Extra["is_subagent"].(bool); ok && v {
			return nil, fmt.Errorf("spawn is not available in subagent context")
		}
	}
	return RunSpawn(ctx, req.Tasks)
}

// GetTools registers the Memoh-compatible spawn tool (parent agents only; subagent specs omit spawn).
func GetTools() ([]tool.BaseTool, error) {
	t, err := utils.InferTool("spawn", "Spawn one or more subagents to work on tasks in parallel. Each task runs in its own thread with the same agent profile but without nested spawn/task tools. Results are returned together.", Tool{}.Run)
	if err != nil {
		return nil, err
	}
	return []tool.BaseTool{t}, nil
}
