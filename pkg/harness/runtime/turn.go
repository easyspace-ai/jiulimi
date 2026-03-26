// Package runtime executes one assistant turn through harness middleware and Eino agent.
package runtime

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"lginx/pkg/common"
	"lginx/pkg/engine"
	"lginx/pkg/fkevent"
	"lginx/pkg/harness/agent"
	"lginx/pkg/harness/middleware"
	"lginx/pkg/harness/sse"
	"lginx/pkg/harness/state"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/schema"
)

// DefaultAgentSpec when no persisted agent is bound to a thread.
func DefaultAgentSpec() *agent.AgentSpec {
	return &agent.AgentSpec{
		ID:           "default",
		Name:         "Assistant",
		Description:  "Default harness assistant",
		SystemPrompt: "You are a helpful assistant.",
		Version:      "0.1.0",
	}
}

// ResolveSpec returns spec if non-nil, otherwise DefaultAgentSpec().
func ResolveSpec(spec *agent.AgentSpec) *agent.AgentSpec {
	if spec != nil {
		return spec
	}
	return DefaultAgentSpec()
}

// StreamChunk is one SSE-shaped unit forwarded from the model / fkevent layer.
// eventType uses sse.* constants; data is JSON for the event (e.g. {"delta":"..."} for text deltas).
type StreamChunk struct {
	EventType string
	Data      json.RawMessage
}

// ExecuteTurn runs middleware, builds agent from spec, and executes one user turn.
// onStream is optional; when set, EnableStreaming is used and typed chunks are forwarded as they arrive.
// Persisted assistant text still concatenates stream_chunk and reasoning_chunk only (not tool I/O).
func ExecuteTurn(ctx context.Context, st *state.State, spec *agent.AgentSpec, history []adk.Message, userContent string, onStream func(StreamChunk) error) (fullReply string, err error) {
	spec = ResolveSpec(spec)

	st.IsFirstTurn = len(history) == 0
	st.TitleSource = userContent

	var reply strings.Builder
	err = middleware.ExecuteChain(ctx, st, func() error {
		b := agent.NewBuilder()
		inst, berr := b.Build(ctx, spec)
		if berr != nil {
			return berr
		}
		if inst.Runtime == nil {
			return fmt.Errorf("agent runtime is nil")
		}

		runner := adk.NewRunner(ctx, adk.RunnerConfig{
			Agent:           inst.Runtime,
			EnableStreaming: onStream != nil,
			CheckPointStore: common.NewInMemoryStore(),
		})

		emit := func(eventType string, data json.RawMessage) error {
			if onStream == nil {
				return nil
			}
			return onStream(StreamChunk{EventType: eventType, Data: data})
		}

		cb := func(ev fkevent.Event) error {
			switch ev.Type {
			case "stream_chunk":
				reply.WriteString(ev.Content)
				if ev.Content != "" {
					b, _ := json.Marshal(map[string]string{"delta": ev.Content})
					return emit(sse.ContentDelta, b)
				}
			case "reasoning_chunk":
				reply.WriteString(ev.Content)
				if ev.Content != "" {
					b, _ := json.Marshal(map[string]string{"delta": ev.Content})
					return emit(sse.ReasoningDelta, b)
				}
			case "tool_result_chunk":
				if ev.Content != "" {
					b, _ := json.Marshal(map[string]string{"delta": ev.Content})
					return emit(sse.ToolResultDelta, b)
				}
			case "tool_calls_preparing":
				b, err := json.Marshal(map[string]any{
					"agent_name":  ev.AgentName,
					"tool_calls":  ev.ToolCalls,
					"run_path":    ev.RunPath,
				})
				if err != nil {
					return err
				}
				return emit(sse.ToolPreparing, b)
			case "tool_calls":
				if len(ev.ToolCalls) == 0 {
					return nil
				}
				b, err := json.Marshal(map[string]any{
					"agent_name": ev.AgentName,
					"tool_calls": ev.ToolCalls,
				})
				if err != nil {
					return err
				}
				return emit(sse.ToolCalls, b)
			case "action":
				b, err := json.Marshal(map[string]string{
					"action_type": ev.ActionType,
					"content":     ev.Content,
					"agent_name":  ev.AgentName,
				})
				if err != nil {
					return err
				}
				return emit(sse.Action, b)
			}
			return nil
		}
		subCtx := fkevent.WithCallback(ctx, cb)
		eng := engine.New(runner, st.ThreadID)

		msgs := append(append([]adk.Message(nil), history...), schema.UserMessage(userContent))
		_, runErr := eng.Run(subCtx, msgs)
		return runErr
	})
	return reply.String(), err
}
