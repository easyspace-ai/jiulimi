package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ModelProvider is a user-configured LLM API endpoint (OpenAI-compatible or Ark, etc.).
type ModelProvider struct {
	ID        string    `gorm:"type:text;primaryKey" json:"id"`
	Name      string    `gorm:"not null" json:"name"`
	BaseURL   string    `gorm:"not null" json:"base_url"`
	APIKey    string    `gorm:"type:text;not null" json:"api_key"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Models []ProviderModel `gorm:"foreignKey:ProviderID;constraint:OnDelete:CASCADE" json:"models,omitempty"`
}

// BeforeCreate assigns UUID v4 id.
func (p *ModelProvider) BeforeCreate(tx *gorm.DB) error {
	if p.ID == "" {
		p.ID = uuid.NewString()
	}
	return nil
}

// ProviderModel is one runnable model under a provider (Deer list name = "lgx-" + ID).
type ProviderModel struct {
	ID           string         `gorm:"type:text;primaryKey" json:"id"`
	ProviderID   string         `gorm:"type:text;index;not null" json:"provider_id"`
	ModelID      string         `gorm:"not null" json:"model_id"` // API model id, e.g. doubao-seed-2.0-code
	DisplayName  string         `json:"display_name"`
	Capabilities string         `gorm:"type:text" json:"-"` // JSON array of strings
	Provider     ModelProvider `gorm:"foreignKey:ProviderID" json:"-"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
}

// BeforeCreate assigns UUID.
func (m *ProviderModel) BeforeCreate(tx *gorm.DB) error {
	if m.ID == "" {
		m.ID = uuid.NewString()
	}
	return nil
}

// CapabilitiesSlice returns parsed capability tags.
func (m *ProviderModel) CapabilitiesSlice() []string {
	if m.Capabilities == "" {
		return nil
	}
	var out []string
	if err := json.Unmarshal([]byte(m.Capabilities), &out); err != nil {
		return nil
	}
	return out
}

// SetCapabilitiesSlice stores tags as JSON array.
func (m *ProviderModel) SetCapabilitiesSlice(tags []string) {
	if len(tags) == 0 {
		m.Capabilities = "[]"
		return
	}
	b, _ := json.Marshal(tags)
	m.Capabilities = string(b)
}
