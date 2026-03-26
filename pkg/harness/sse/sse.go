// Package sse holds canonical Server-Sent Event payload type names for the harness.
// Aligns with common AI-chat streaming conventions (message lifecycle + typed deltas + tool metadata).
package sse

const (
	MessageStart     = "message_start"
	Interrupt        = "interrupt"
	ContentDelta     = "content_delta"
	ReasoningDelta   = "reasoning_delta"
	ToolPreparing    = "tool_preparing"
	ToolCalls        = "tool_calls"
	ToolResultDelta  = "tool_result_delta"
	Action           = "action"
	MessageEnd       = "message_end"
	Error            = "error"

	// Sub-agent streaming (Deer-aligned names for clients).
	TaskStarted   = "task_started"
	TaskRunning   = "task_running"
	TaskCompleted = "task_completed"
	TaskFailed    = "task_failed"
	TaskTimedOut  = "task_timed_out"
)
