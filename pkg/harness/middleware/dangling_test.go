package middleware

import (
	"testing"

	"github.com/cloudwego/eino/schema"
)

func TestRepairDanglingToolCalls_none(t *testing.T) {
	msgs := []*schema.Message{
		schema.UserMessage("hi"),
	}
	out := RepairDanglingToolCalls(msgs)
	if len(out) != 1 {
		t.Fatalf("len got %d", len(out))
	}
}

func TestRepairDanglingToolCalls_appendsSynthetic(t *testing.T) {
	msgs := []*schema.Message{
		schema.UserMessage("go"),
		schema.AssistantMessage("", []schema.ToolCall{{
			ID:   "call_1",
			Type: "function",
			Function: schema.FunctionCall{
				Name:      "search",
				Arguments: `{}`,
			},
		}}),
	}
	out := RepairDanglingToolCalls(msgs)
	if len(out) != 3 {
		t.Fatalf("expected user+assistant+synthetic tool, got %d", len(out))
	}
	last := out[2]
	if last.Role != schema.Tool {
		t.Fatalf("expected tool role, got %s", last.Role)
	}
	if last.ToolCallID != "call_1" {
		t.Fatalf("tool call id: %s", last.ToolCallID)
	}
}

func TestRepairDanglingToolCalls_alreadySatisfied(t *testing.T) {
	msgs := []*schema.Message{
		schema.UserMessage("go"),
		schema.AssistantMessage("", []schema.ToolCall{{
			ID:   "call_1",
			Type: "function",
			Function: schema.FunctionCall{
				Name:      "search",
				Arguments: `{}`,
			},
		}}),
		schema.ToolMessage(`ok`, "call_1", schema.WithToolName("search")),
	}
	out := RepairDanglingToolCalls(msgs)
	if len(out) != len(msgs) {
		t.Fatalf("expected no append, got len %d", len(out))
	}
}
