package task

import "context"

// SubtaskCall is passed to RunSubtask (Deer task tool semantics).
type SubtaskCall struct {
	Description   string // short label for tracing / SSE
	Prompt        string
	SubagentType  string // general-purpose | bash
	MaxTurns      int
}

// RunSubtask is wired at process startup (e.g. gateway main).
var RunSubtask func(ctx context.Context, c SubtaskCall) (string, error)
