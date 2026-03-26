package models

// HarnessDefaults stores Deer-aligned runtime defaults for an agent.
// Persisted on Agent; merged in harness before thread/message metadata overrides.
type HarnessDefaults struct {
	ThinkingEnabled        *bool   `json:"thinking_enabled,omitempty" yaml:"thinking_enabled,omitempty"`
	IsPlanMode             *bool   `json:"is_plan_mode,omitempty" yaml:"is_plan_mode,omitempty"`
	SubagentEnabled        *bool   `json:"subagent_enabled,omitempty" yaml:"subagent_enabled,omitempty"`
	MaxConcurrentSubagents *int    `json:"max_concurrent_subagents,omitempty" yaml:"max_concurrent_subagents,omitempty"`
	ReasoningEffort        *string `json:"reasoning_effort,omitempty" yaml:"reasoning_effort,omitempty"`
	DeerMode               *string `json:"deer_mode,omitempty" yaml:"deer_mode,omitempty"`
}
