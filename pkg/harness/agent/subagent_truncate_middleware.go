package agent

import (
	"context"
	"log"

	"lginx/pkg/harness/middleware"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/schema"
)

// SubagentTaskTruncateMiddleware drops excess parallel "task" tool calls from one model
// response (Deer SubagentLimitMiddleware / after_model semantics).
type SubagentTaskTruncateMiddleware struct {
	*adk.BaseChatModelAgentMiddleware
}

// NewSubagentTaskTruncateMiddleware returns a ChatModelAgentMiddleware for ADK Handlers.
func NewSubagentTaskTruncateMiddleware() adk.ChatModelAgentMiddleware {
	return &SubagentTaskTruncateMiddleware{
		BaseChatModelAgentMiddleware: &adk.BaseChatModelAgentMiddleware{},
	}
}

func (m *SubagentTaskTruncateMiddleware) AfterModelRewriteState(
	ctx context.Context,
	st *adk.ChatModelAgentState,
	mc *adk.ModelContext,
) (context.Context, *adk.ChatModelAgentState, error) {
	_ = mc
	if st == nil || len(st.Messages) == 0 {
		return ctx, st, nil
	}
	hs := middleware.StateFromContext(ctx)
	if hs == nil || !middleware.IsSubagentEnabled(hs) {
		return ctx, st, nil
	}
	maxN := middleware.MaxSubagentCallsFromState(hs)
	if maxN < 1 {
		maxN = 3
	}

	last := st.Messages[len(st.Messages)-1]
	if last == nil || last.Role != schema.Assistant || len(last.ToolCalls) == 0 {
		return ctx, st, nil
	}

	truncated, dropped := truncateParallelTaskToolCalls(last.ToolCalls, maxN)
	if dropped == 0 {
		return ctx, st, nil
	}
	log.Printf("lginx: truncated %d excess task tool call(s) from model response (limit=%d)", dropped, maxN)

	cp := *last
	cp.ToolCalls = truncated
	st.Messages[len(st.Messages)-1] = &cp
	return ctx, st, nil
}

// truncateParallelTaskToolCalls keeps the first maxConcurrent "task" calls (by position in
// tool_calls) and removes later ones; non-task calls are always kept (Deer parity).
func truncateParallelTaskToolCalls(toolCalls []schema.ToolCall, maxConcurrent int) (out []schema.ToolCall, dropped int) {
	if maxConcurrent < 1 {
		maxConcurrent = 1
	}
	var taskIdx []int
	for i, tc := range toolCalls {
		if tc.Function.Name == "task" {
			taskIdx = append(taskIdx, i)
		}
	}
	if len(taskIdx) <= maxConcurrent {
		return toolCalls, 0
	}
	drop := make(map[int]struct{})
	for _, idx := range taskIdx[maxConcurrent:] {
		drop[idx] = struct{}{}
	}
	out = make([]schema.ToolCall, 0, len(toolCalls)-len(drop))
	for i, tc := range toolCalls {
		if _, yes := drop[i]; yes {
			continue
		}
		out = append(out, tc)
	}
	return out, len(drop)
}
