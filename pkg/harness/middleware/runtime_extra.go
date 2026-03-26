package middleware

import "lginx/pkg/harness/state"

// IsSubagentEnabled reports Deer subagent_enabled for this turn.
func IsSubagentEnabled(s *state.State) bool {
	if s == nil || s.Extra == nil {
		return false
	}
	v, ok := s.Extra["lginx_subagent_enabled"].(bool)
	return ok && v
}

// IsPlanMode reports Deer is_plan_mode for this turn (set by agent.AttachRuntimeToState).
func IsPlanMode(s *state.State) bool {
	if s == nil || s.Extra == nil {
		return false
	}
	v, ok := s.Extra["lginx_is_plan_mode"].(bool)
	return ok && v
}

// MaxSubagentCallsFromState returns max parallel task delegations (2–4).
func MaxSubagentCallsFromState(s *state.State) int {
	const defaultN = 3
	if s != nil && s.Extra != nil {
		if v, ok := s.Extra["lginx_max_concurrent_subagents"].(int); ok && v > 0 {
			return clampSubagentN(v)
		}
	}
	return defaultN
}

func clampSubagentN(n int) int {
	if n < 2 {
		return 2
	}
	if n > 4 {
		return 4
	}
	return n
}
