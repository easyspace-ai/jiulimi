// Package plantodos provides Deer-style plan-mode tools (write_todos).
package plantodos

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"lginx/pkg/harness/middleware"
	"lginx/pkg/harness/state"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
)

// todoWriteItem matches Deer write_todos list entries.
type todoWriteItem struct {
	Content string `json:"content" jsonschema:"description=Task description"`
	Status  string `json:"status" jsonschema:"description=One of: pending, in_progress, completed"`
}

type writeTodosRequest struct {
	Todos []todoWriteItem `json:"todos" jsonschema:"description=Full todo list replacing the current plan"`
}

func writeTodos(ctx context.Context, req *writeTodosRequest) (string, error) {
	if req == nil || len(req.Todos) == 0 {
		return "", fmt.Errorf("todos must be a non-empty list")
	}
	st := middleware.StateFromContext(ctx)
	if st == nil {
		return "", fmt.Errorf("write_todos requires harness state in context")
	}
	items := make([]state.TodoItem, 0, len(req.Todos))
	for i, t := range req.Todos {
		content := strings.TrimSpace(t.Content)
		if content == "" {
			continue
		}
		status := strings.ToLower(strings.TrimSpace(t.Status))
		if status == "" {
			status = "pending"
		}
		done := status == "completed"
		items = append(items, state.TodoItem{
			ID:      fmt.Sprintf("t%d", i+1),
			Content: content,
			Done:    done,
			Status:  status,
		})
	}
	if len(items) == 0 {
		return "", fmt.Errorf("no valid todo items")
	}
	st.Todos = items
	_ = persistTodosToWorkspace(st)
	return fmt.Sprintf("Updated plan with %d task(s).", len(items)), nil
}

func persistTodosToWorkspace(s *state.State) error {
	if s == nil || strings.TrimSpace(s.ThreadData.WorkspacePath) == "" {
		return nil
	}
	p := filepath.Join(s.ThreadData.WorkspacePath, "todos.json")
	type fileItem struct {
		Content string `json:"content"`
		Done    bool   `json:"done"`
		Status  string `json:"status,omitempty"`
	}
	var list []fileItem
	for _, it := range s.Todos {
		list = append(list, fileItem{Content: it.Content, Done: it.Done, Status: it.Status})
	}
	b, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(p, b, 0644)
}

// GetTools returns the write_todos tool (Deer plan mode).
func GetTools() ([]tool.BaseTool, error) {
	t, err := utils.InferTool("write_todos", `Replace the task plan with a structured todo list. Use for multi-step work when plan mode is on. Each item should have content and status (pending, in_progress, or completed).`, writeTodos)
	if err != nil {
		return nil, err
	}
	return []tool.BaseTool{t}, nil
}
