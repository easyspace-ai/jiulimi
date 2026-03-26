package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Agent defines a persistable Agent configuration
type Agent struct {
	ID          string    `gorm:"type:uuid;primaryKey" json:"id"`
	Name        string    `gorm:"uniqueIndex;not null" json:"name"`
	Description string    `gorm:"type:text" json:"description"`
	Version     string    `gorm:"default:'0.1.0'" json:"version"`

	// System prompt
	SystemPrompt string `gorm:"type:text" json:"system_prompt"`

	// Model configuration (stored as JSON)
	ModelConfig JSONB `gorm:"type:jsonb" json:"model_config"`

	// Tool list (JSON array)
	ToolNames JSONB `gorm:"type:jsonb" json:"tool_names"`

	// HarnessDefaults stores thinking/plan/subagent/reasoning/deer_mode defaults for runs with this agent.
	HarnessDefaults JSONB `gorm:"type:jsonb" json:"harness_defaults,omitempty"`

	// MCP servers configuration (JSON array)
	MCPServers JSONB `gorm:"type:jsonb" json:"mcp_servers"`

	// Tags (JSON array)
	Tags JSONB `gorm:"type:jsonb" json:"tags"`

	// Public visibility
	IsPublic bool `gorm:"default:false" json:"is_public"`

	// Enabled false hides agent from default listings (Father Agent ListAgents)
	Enabled bool `gorm:"default:true;index" json:"enabled"`

	// Creator agent ID (if created by Father Agent)
	CreatedBy string `gorm:"index" json:"created_by"`

	// Associated skills (copies)
	Skills []AgentSkill `gorm:"foreignKey:AgentID" json:"skills,omitempty"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// BeforeCreate generates UUID before creating
func (a *Agent) BeforeCreate(tx *gorm.DB) error {
	if a.ID == "" {
		a.ID = uuid.NewString()
	}
	return nil
}

// ModelConfig is the model configuration (stored as JSON)
type ModelConfig struct {
	Provider     string  `json:"provider"`
	BaseURL      string  `json:"base_url"`
	APIKey       string  `json:"api_key"` // Should be encrypted
	ModelName    string  `json:"model_name"`
	MaxTokens    int     `json:"max_tokens"`
	Temperature  float64 `json:"temperature"`
}

// MCPServerConfig is the MCP server configuration (stored as JSON)
type MCPServerConfig struct {
	Name          string   `json:"name"`
	Enabled       bool     `json:"enabled"`
	TransportType string   `json:"transport_type"` // "stdio" or "http"
	Command       string   `json:"command,omitempty"`
	Args          []string `json:"args,omitempty"`
	URL           string   `json:"url,omitempty"`
}
