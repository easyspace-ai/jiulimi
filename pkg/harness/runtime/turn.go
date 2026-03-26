// Package runtime executes one assistant turn through harness middleware and Eino agent.
package runtime

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"lginx/pkg/checkpoint"
	"lginx/pkg/engine"
	"lginx/pkg/fkevent"
	"lginx/pkg/harness/agent"
	"lginx/pkg/harness/middleware"
	"lginx/pkg/harness/sse"
	"lginx/pkg/harness/state"
	"lginx/pkg/tools"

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
		ToolNames:    []string{"file", "task", "spawn", "plantodos", "presentfile"},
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
// Persisted assistant text = stream_chunk + reasoning_chunk + final tool_result bodies
// (tool_result_chunk is omitted to avoid duplication). This keeps file paths in the DB for project works ingest.
func ExecuteTurn(ctx context.Context, st *state.State, spec *agent.AgentSpec, history []adk.Message, userContent string, onStream func(StreamChunk) error) (fullReply string, err error) {
	spec = ResolveSpec(spec)

	rc := agent.ResolveRuntimeTurnConfig(spec, st)
	agent.AttachRuntimeToState(st, rc)

	st.IsFirstTurn = len(history) == 0
	st.TitleSource = userContent
	st.ClarificationHalt = false
	st.LastAssistantReply = ""
	st.TurnHistory = append([]adk.Message(nil), history...)
	if st.Extra == nil {
		st.Extra = make(map[string]interface{})
	}
	delete(st.Extra, middleware.ExtraKeyUserImageParts)

	// Fresh ADK run per user turn: full history is replayed from the message store, so drop any
	// stale checkpoint from a previous turn; within-turn interrupt/resume still persists.
	if rerr := checkpoint.ResetHarnessCheckpoint(ctx, st.ThreadID); rerr != nil {
		return "", rerr
	}

	var reply strings.Builder
	err = middleware.ExecuteChain(ctx, st, func() error {
		runCtx, cancelRun := context.WithCancel(ctx)
		defer cancelRun()

		buildCtx := ctx
		if st.ThreadData.WorkspacePath != "" {
			// Deer-style sandbox root: .../user-data (so file_* can use workspace/…, outputs/, uploads/).
			userDataRoot := filepath.Clean(filepath.Join(st.ThreadData.WorkspacePath, ".."))
			buildCtx = tools.WithThreadFileWorkspace(ctx, userDataRoot)
		}
		b := agent.NewBuilder()
		inst, berr := b.Build(buildCtx, spec, st)
		if berr != nil {
			return berr
		}
		if inst.Runtime == nil {
			return fmt.Errorf("agent runtime is nil")
		}

		runner := adk.NewRunner(runCtx, adk.RunnerConfig{
			Agent:           inst.Runtime,
			EnableStreaming: onStream != nil,
			CheckPointStore: checkpoint.DefaultStore(),
		})

		emit := func(eventType string, data json.RawMessage) error {
			if onStream == nil {
				return nil
			}
			return onStream(StreamChunk{EventType: eventType, Data: data})
		}

		cb := func(ev fkevent.Event) error {
			if (ev.Type == "tool_result" || ev.Type == "tool_result_chunk") && middleware.IsClarificationTool(ev.ToolName) {
				st.ClarificationHalt = true
				cancelRun()
			}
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
			case "tool_result":
				if ev.Content != "" {
					const maxToolPersist = 32_000
					persist := ev.Content
					if len(persist) > maxToolPersist {
						persist = persist[:maxToolPersist] + "\n…[lginx:truncated]"
					}
					reply.WriteString("\n\n")
					if ev.ToolName != "" {
						reply.WriteString("[tool:" + ev.ToolName + "]\n")
					}
					reply.WriteString(persist)
					b, _ := json.Marshal(map[string]string{
						"delta":     ev.Content,
						"tool_name": ev.ToolName,
					})
					return emit(sse.ToolResultDelta, b)
				}
			case "tool_result_chunk":
				if ev.Content != "" {
					b, _ := json.Marshal(map[string]string{
						"delta":     ev.Content,
						"tool_name": ev.ToolName,
					})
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
		subCtx := fkevent.WithCallback(middleware.WithHarnessState(runCtx, st), cb)
		eng := engine.New(runner, checkpoint.HarnessKey(st.ThreadID))

		msgs := append([]adk.Message(nil), st.TurnHistory...)
		if raw, ok := st.Extra[middleware.ExtraKeyUserImageParts].([]schema.MessageInputPart); ok && len(raw) > 0 {
			parts := make([]schema.MessageInputPart, 0, 1+len(raw))
			parts = append(parts, schema.MessageInputPart{Type: schema.ChatMessagePartTypeText, Text: userContent})
			parts = append(parts, raw...)
			msgs = append(msgs, &schema.Message{Role: schema.User, UserInputMultiContent: parts})
		} else {
			msgs = append(msgs, schema.UserMessage(userContent))
		}
		_, runErr := eng.Run(subCtx, msgs)
		if runErr != nil && st.ClarificationHalt && errors.Is(runErr, context.Canceled) {
			return nil
		}
		return runErr
	})
	out := reply.String()
	if err == nil {
		st.LastAssistantReply = out
	}
	return out, err
}
