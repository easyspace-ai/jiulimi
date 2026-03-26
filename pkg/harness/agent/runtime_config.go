package agent

import (
	"strconv"
	"strings"

	"lginx/pkg/harness/state"
)

// RuntimeTurnConfig holds Deer-aligned per-turn flags (LangGraph context.configurable subset).
type RuntimeTurnConfig struct {
	ThinkingEnabled        bool
	IsPlanMode             bool
	SubagentEnabled        bool
	MaxConcurrentSubagents int
	// ReasoningEffort is passed to providers when ThinkingEnabled (provider-specific).
	ReasoningEffort string
}

const extraKeyRuntime = "lginx_runtime_turn_config"

// ExtraKeyMaxIterations overrides ChatModelAgent MaxIterations for this build (e.g. subagent max_turns).
const ExtraKeyMaxIterations = "lginx_max_iterations"

// DefaultMaxConcurrentSubagents aligns with Deer SubagentLimitMiddleware default (clamped 2–4 elsewhere).
const DefaultMaxConcurrentSubagents = 3

// DeerModeFlash etc. are values for metadata key "deer_mode" (alias for the three booleans).
const (
	DeerModeFlash    = "flash"
	DeerModeStandard = "standard"
	DeerModePro      = "pro"
	DeerModeUltra    = "ultra"
)

// ResolveRuntimeTurnConfig merges AgentSpec defaults with state.Extra (thread + message metadata).
func ResolveRuntimeTurnConfig(spec *AgentSpec, st *state.State) RuntimeTurnConfig {
	cfg := RuntimeTurnConfig{
		ThinkingEnabled:        true,
		IsPlanMode:             false,
		SubagentEnabled:        specHasDelegation(spec),
		MaxConcurrentSubagents: DefaultMaxConcurrentSubagents,
	}
	if spec != nil {
		if spec.ThinkingEnabled != nil {
			cfg.ThinkingEnabled = *spec.ThinkingEnabled
		}
		if spec.PlanMode != nil {
			cfg.IsPlanMode = *spec.PlanMode
		}
		if spec.SubagentEnabled != nil {
			cfg.SubagentEnabled = *spec.SubagentEnabled
		}
		if spec.MaxConcurrentSubagents != nil && *spec.MaxConcurrentSubagents > 0 {
			cfg.MaxConcurrentSubagents = clampSubagentLimit(*spec.MaxConcurrentSubagents)
		}
		if spec.ReasoningEffort != nil && strings.TrimSpace(*spec.ReasoningEffort) != "" {
			cfg.ReasoningEffort = strings.TrimSpace(*spec.ReasoningEffort)
		}
		if spec.DeerMode != nil {
			applyDeerModeToConfig(&cfg, *spec.DeerMode)
		}
	}
	extra := extraMap(st)
	// deer_mode sets a bundle; individual keys below override.
	if m := strings.TrimSpace(getStringFromExtra(extra, "deer_mode")); m != "" {
		applyDeerModeToConfig(&cfg, m)
	}
	if v, ok := parseMetaBool(extra, "thinking_enabled"); ok {
		cfg.ThinkingEnabled = v
	}
	if v, ok := parseMetaBool(extra, "is_plan_mode"); ok {
		cfg.IsPlanMode = v
	}
	if v, ok := parseMetaBool(extra, "subagent_enabled"); ok {
		cfg.SubagentEnabled = v
	}
	if n := parseMetaInt(extra, "max_concurrent_subagents", 0); n > 0 {
		cfg.MaxConcurrentSubagents = clampSubagentLimit(n)
	}
	if s := strings.TrimSpace(getStringFromExtra(extra, "reasoning_effort")); s != "" {
		cfg.ReasoningEffort = s
	}
	return cfg
}

func applyDeerModeToConfig(cfg *RuntimeTurnConfig, mode string) {
	m := strings.ToLower(strings.TrimSpace(mode))
	switch m {
	case DeerModeFlash:
		cfg.ThinkingEnabled, cfg.IsPlanMode, cfg.SubagentEnabled = false, false, false
	case DeerModeStandard:
		cfg.ThinkingEnabled, cfg.IsPlanMode, cfg.SubagentEnabled = true, false, false
	case DeerModePro:
		cfg.ThinkingEnabled, cfg.IsPlanMode, cfg.SubagentEnabled = true, true, false
	case DeerModeUltra:
		cfg.ThinkingEnabled, cfg.IsPlanMode, cfg.SubagentEnabled = true, true, true
	}
}

// AttachRuntimeToState stores resolved config on state for middleware and tools.
// Also denormalizes booleans/ints onto Extra so middleware need not import this package (avoids import cycles).
func AttachRuntimeToState(st *state.State, cfg RuntimeTurnConfig) {
	if st.Extra == nil {
		st.Extra = make(map[string]interface{})
	}
	st.Extra[extraKeyRuntime] = cfg
	st.Extra["lginx_is_plan_mode"] = cfg.IsPlanMode
	st.Extra["lginx_thinking_enabled"] = cfg.ThinkingEnabled
	st.Extra["lginx_subagent_enabled"] = cfg.SubagentEnabled
	st.Extra["lginx_max_concurrent_subagents"] = cfg.MaxConcurrentSubagents
}

// RuntimeFromState returns config previously attached, or resolves from spec+state.
func RuntimeFromState(spec *AgentSpec, st *state.State) RuntimeTurnConfig {
	if st != nil && st.Extra != nil {
		if v, ok := st.Extra[extraKeyRuntime].(RuntimeTurnConfig); ok {
			return v
		}
	}
	return ResolveRuntimeTurnConfig(spec, st)
}


func specHasDelegation(spec *AgentSpec) bool {
	if spec == nil {
		return false
	}
	for _, n := range spec.ToolNames {
		if n == "task" || n == "spawn" {
			return true
		}
	}
	return false
}

func clampSubagentLimit(n int) int {
	if n < 2 {
		return 2
	}
	if n > 4 {
		return 4
	}
	return n
}

func extraMap(st *state.State) map[string]interface{} {
	if st == nil || st.Extra == nil {
		return nil
	}
	return st.Extra
}

// metaString coerces metadata values to string (from mergeMetaIntoState types).
func metaString(v interface{}) string {
	if v == nil {
		return ""
	}
	switch x := v.(type) {
	case string:
		return x
	case bool:
		return strconv.FormatBool(x)
	case float64:
		return strconv.FormatInt(int64(x), 10)
	case int:
		return strconv.FormatInt(int64(x), 10)
	default:
		return ""
	}
}

func getStringFromExtra(m map[string]interface{}, key string) string {
	if m == nil {
		return ""
	}
	v, ok := m[key]
	if !ok {
		return ""
	}
	return strings.TrimSpace(metaString(v))
}

func parseMetaBool(m map[string]interface{}, key string) (bool, bool) {
	s := strings.ToLower(getStringFromExtra(m, key))
	if s == "" {
		return false, false
	}
	switch s {
	case "1", "true", "yes", "on":
		return true, true
	case "0", "false", "no", "off":
		return false, true
	default:
		return false, false
	}
}

func parseMetaInt(m map[string]interface{}, key string, def int) int {
	s := getStringFromExtra(m, key)
	if s == "" {
		return def
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return n
}
