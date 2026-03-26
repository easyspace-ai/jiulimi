package agent

import "strings"

// Execution mode for Deer-style dual runtime: single-agent harness vs research compose graph.
const (
	ExecutionHarness  = "harness"
	ExecutionResearch = "research"
)

// ResolveExecutionMode returns harness or research from message metadata, then thread metadata, then agent spec.
func ResolveExecutionMode(spec *AgentSpec, threadMeta, msgMeta map[string]string) string {
	if v := firstMeta(msgMeta, "execution_mode"); v != "" {
		return normalizeExecutionMode(v)
	}
	if v := firstMeta(threadMeta, "execution_mode"); v != "" {
		return normalizeExecutionMode(v)
	}
	if spec != nil {
		if v := strings.TrimSpace(spec.ExecutionMode); v != "" {
			return normalizeExecutionMode(v)
		}
	}
	return ExecutionHarness
}

func firstMeta(m map[string]string, key string) string {
	if m == nil {
		return ""
	}
	return strings.TrimSpace(m[key])
}

func normalizeExecutionMode(v string) string {
	switch strings.ToLower(v) {
	case ExecutionResearch, "deer-research", "graph":
		return ExecutionResearch
	case ExecutionHarness, "default", "chat":
		return ExecutionHarness
	default:
		return ExecutionHarness
	}
}
