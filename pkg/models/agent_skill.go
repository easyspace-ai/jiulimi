package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// AgentSkill represents a skill copied to an agent (can be modified independently)
type AgentSkill struct {
	ID         string `gorm:"type:uuid;primaryKey" json:"id"`
	AgentID    string `gorm:"type:uuid;index;not null" json:"agent_id"`
	SkillLibID string `gorm:"type:uuid;index" json:"skill_lib_id"` // Source skill ID (optional)

	// Copy information
	Name        string `gorm:"not null" json:"name"`
	Description string `gorm:"type:text" json:"description"`
	Version     string `json:"version"`

	// Storage path (independent copy)
	StoragePath string `gorm:"not null" json:"storage_path"`

	// Enabled flag
	Enabled bool `gorm:"default:true" json:"enabled"`

	// Sort order
	SortOrder int `gorm:"default:0" json:"sort_order"`

	// Associations
	Agent Agent `gorm:"foreignKey:AgentID" json:"-"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// BeforeCreate generates UUID before creating
func (a *AgentSkill) BeforeCreate(tx *gorm.DB) error {
	if a.ID == "" {
		a.ID = uuid.NewString()
	}
	return nil
}
