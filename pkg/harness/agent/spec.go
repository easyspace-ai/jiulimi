package agent

import "time"

// AgentSpec is the in-memory representation of an agent configuration
// (persistence mapping lives in pkg/agentstore).
type AgentSpec struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Version     string            `json:"version"`

	// System prompt
	SystemPrompt string `json:"system_prompt"`

	// Model configuration
	Model ModelConfig `json:"model_config"`

	// Tool list
	ToolNames []string `json:"tool_names"`

	// ExecutionMode: "harness" (default ADK ChatModelAgent) or "research" (compose research graph).
	ExecutionMode string `json:"execution_mode,omitempty"`

	// MCP servers configuration
	MCPServers []MCPServerConfig `json:"mcp_servers"`

	// Tags
	Tags []string `json:"tags"`

	// Public visibility
	IsPublic bool `json:"is_public"`

	// Enabled disables agent when false (management plane)
	Enabled bool `json:"enabled"`

	// Creator agent ID
	CreatedBy string `json:"created_by"`

	// Skills (copies)
	Skills []AgentSkillSpec `json:"skills,omitempty"`

	// Runtime defaults (Deer context.configurable). Nil means inherit from request/thread metadata or built-in defaults.
	ThinkingEnabled        *bool   `json:"thinking_enabled,omitempty"`
	PlanMode               *bool   `json:"is_plan_mode,omitempty"`
	SubagentEnabled        *bool   `json:"subagent_enabled,omitempty"`
	MaxConcurrentSubagents *int    `json:"max_concurrent_subagents,omitempty"`
	ReasoningEffort        *string `json:"reasoning_effort,omitempty"`
	// DeerMode optional preset (flash|standard|pro|ultra) applied after individual pointers, before thread/message metadata.
	DeerMode *string `json:"deer_mode,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ModelConfig is the model configuration
type ModelConfig struct {
	Provider     string  `json:"provider"`
	BaseURL      string  `json:"base_url"`
	APIKey       string  `json:"api_key"` // Should be encrypted in production
	ModelName    string  `json:"model_name"`
	MaxTokens    int     `json:"max_tokens"`
	Temperature  float64 `json:"temperature"`
}

// MCPServerConfig is the MCP server configuration
type MCPServerConfig struct {
	Name          string   `json:"name"`
	Enabled       bool     `json:"enabled"`
	TransportType string   `json:"transport_type"` // "stdio" or "http"
	Command       string   `json:"command,omitempty"`
	Args          []string `json:"args,omitempty"`
	URL           string   `json:"url,omitempty"`
}

// AgentSkillSpec is a skill attached to an agent
type AgentSkillSpec struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Version     string `json:"version"`
	StoragePath string `json:"storage_path"`
	Enabled     bool   `json:"enabled"`
	SortOrder   int    `json:"sort_order"`
	SkillLibID  string `json:"skill_lib_id,omitempty"`
}
