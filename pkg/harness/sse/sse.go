// Package sse holds canonical Server-Sent Event payload type names for the harness.
// Aligns with common AI-chat streaming conventions (message lifecycle + typed deltas + tool metadata).
package sse

const (
	MessageStart     = "message_start"
	ContentDelta     = "content_delta"
	ReasoningDelta   = "reasoning_delta"
	ToolPreparing    = "tool_preparing"
	ToolCalls        = "tool_calls"
	ToolResultDelta  = "tool_result_delta"
	Action           = "action"
	MessageEnd       = "message_end"
	Error            = "error"
)
