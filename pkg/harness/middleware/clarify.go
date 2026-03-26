package middleware

import "strings"

// Deer/harness clarification tools set ClarificationHalt when invoked so middleware can align
// with Deer "goto END" semantics for human-in-the-loop prompts.
var clarificationToolNames = map[string]struct{}{
	"clarify":                 {},
	"clarification":           {},
	"ask_clarification":       {},
	"ask_for_clarification":   {},
	"request_clarification":   {},
	"human_clarification":     {},
	"need_clarification":      {},
	"clarify_with_user":       {},
}

// IsClarificationTool reports whether the tool name should end the planning loop for this turn.
func IsClarificationTool(name string) bool {
	n := strings.TrimSpace(strings.ToLower(name))
	if n == "" {
		return false
	}
	_, ok := clarificationToolNames[n]
	return ok
}
