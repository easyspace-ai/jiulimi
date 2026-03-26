package middleware

import (
	"fmt"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/schema"
)

const danglingToolResultPayload = `{"error":"interrupted","message":"Tool call was not completed before the turn ended; synthetic result to repair conversation state."}`

// RepairDanglingToolCalls appends synthetic tool role messages for assistant tool_calls
// that have no matching tool results in the tail of the history (e.g. user cancelled mid-tool).
func RepairDanglingToolCalls(msgs []adk.Message) []adk.Message {
	if len(msgs) == 0 {
		return msgs
	}
	ai := -1
	for i := len(msgs) - 1; i >= 0; i-- {
		m := msgs[i]
		if m == nil {
			continue
		}
		if m.Role == schema.Assistant && len(m.ToolCalls) > 0 {
			ai = i
			break
		}
	}
	if ai < 0 {
		return msgs
	}
	asst := msgs[ai]

	// Unmatched tool calls start as full list; consume matches from trailing Tool messages.
	unmatched := append([]schema.ToolCall(nil), asst.ToolCalls...)
	for j := ai + 1; j < len(msgs); j++ {
		m := msgs[j]
		if m == nil || m.Role != schema.Tool {
			break
		}
		if m.ToolCallID != "" {
			unmatched = consumeToolCallByID(unmatched, m.ToolCallID)
			continue
		}
		// Tool message with no ID: pair with first unmatched call (OpenAPI-style ordering).
		if len(unmatched) > 0 {
			unmatched = unmatched[1:]
		}
	}
	if len(unmatched) == 0 {
		return msgs
	}

	out := make([]adk.Message, 0, len(msgs)+len(unmatched))
	out = append(out, msgs...)
	for i, tc := range unmatched {
		callID := tc.ID
		if callID == "" {
			callID = fmt.Sprintf("dangling_repair_%d_%d", ai, i)
		}
		name := tc.Function.Name
		out = append(out, schema.ToolMessage(danglingToolResultPayload, callID, schema.WithToolName(name)))
	}
	return out
}

func consumeToolCallByID(calls []schema.ToolCall, id string) []schema.ToolCall {
	if id == "" || len(calls) == 0 {
		return calls
	}
	for i, tc := range calls {
		if tc.ID == id {
			return append(calls[:i], calls[i+1:]...)
		}
	}
	// ID not found: leave list unchanged (orphan tool result)
	return calls
}
