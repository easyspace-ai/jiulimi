package agent

import (
	"testing"

	"github.com/cloudwego/eino/schema"
)

func TestTruncateParallelTaskToolCalls(t *testing.T) {
	tc := func(name string) schema.ToolCall {
		return schema.ToolCall{Function: schema.FunctionCall{Name: name}}
	}
	t.Run("no_task", func(t *testing.T) {
		in := []schema.ToolCall{tc("file")}
		out, d := truncateParallelTaskToolCalls(in, 2)
		if d != 0 || len(out) != 1 {
			t.Fatalf("got %v dropped=%d", out, d)
		}
	})
	t.Run("within_limit", func(t *testing.T) {
		in := []schema.ToolCall{tc("task"), tc("task")}
		out, d := truncateParallelTaskToolCalls(in, 3)
		if d != 0 || len(out) != 2 {
			t.Fatalf("got %v dropped=%d", out, d)
		}
	})
	t.Run("drops_excess_tasks_keeps_order", func(t *testing.T) {
		// Deer: keep first N *task* entries by index; non-task slots unchanged. One excess task at end.
		in := []schema.ToolCall{tc("task"), tc("file"), tc("task"), tc("task")}
		out, d := truncateParallelTaskToolCalls(in, 2)
		if d != 1 || len(out) != 3 {
			t.Fatalf("got len=%d dropped=%d want len=3 dropped=1", len(out), d)
		}
		if out[0].Function.Name != "task" || out[1].Function.Name != "file" || out[2].Function.Name != "task" {
			t.Fatalf("order/names: %+v", out)
		}
	})
}
