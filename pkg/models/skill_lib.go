package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Skill source types
const (
	SkillSourceLocal  = "local"
	SkillSourceMarket = "market"
	SkillSourceGit    = "git"
)

// SkillLib represents a skill in the central library (can be copied to agents)
type SkillLib struct {
	ID          string    `gorm:"type:uuid;primaryKey" json:"id"`
	Name        string    `gorm:"uniqueIndex;not null" json:"name"`
	Description string    `gorm:"type:text" json:"description"`
	Version     string    `gorm:"default:'0.1.0'" json:"version"`

	// Source information
	Source       string `gorm:"index;not null" json:"source"` // local/market/git
	SourceURL    string `gorm:"type:text" json:"source_url"`   // Git URL or market address
	SourceBranch string `json:"source_branch"`                   // Git branch (optional)

	// Storage path in local filesystem
	StoragePath string `gorm:"not null" json:"storage_path"`

	// Skill metadata (parsed from SKILL.md frontmatter)
	Author       string `json:"author"`
	License      string `json:"license"`
	AllowedTools JSONB  `gorm:"type:jsonb" json:"allowed_tools"` // []string

	// Category and tags
	Category string `gorm:"index" json:"category"`
	Tags     JSONB  `gorm:"type:jsonb" json:"tags"` // []string

	// Enabled flag
	Enabled bool `gorm:"default:true" json:"enabled"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// BeforeCreate generates UUID before creating
func (s *SkillLib) BeforeCreate(tx *gorm.DB) error {
	if s.ID == "" {
		s.ID = uuid.NewString()
	}
	return nil
}

// SkillMetadata is parsed from SKILL.md frontmatter
type SkillMetadata struct {
	Name         string   `yaml:"name"`
	Description  string   `yaml:"description"`
	Version      string   `yaml:"version"`
	Author       string   `yaml:"author"`
	License      string   `yaml:"license"`
	AllowedTools []string `yaml:"allowed-tools"`
	Category     string   `yaml:"category"`
	Tags         []string `yaml:"tags"`
	Content      string   `yaml:"-"` // Markdown content without frontmatter
}
