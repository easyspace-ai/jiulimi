package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// ============================================
// Constants
// ============================================

const (
	ConfigVersion = 1
	ConfigFile    = "config.json"
)

// ============================================
// Config Types
// ============================================

// Config represents the application configuration
type Config struct {
	Version int `json:"version"`

	// Model settings
	Models ModelConfig `json:"models"`

	// Memory settings
	Memory MemoryConfig `json:"memory"`

	// Sandbox settings
	Sandbox SandboxConfig `json:"sandbox"`

	// Agent settings
	Agents AgentConfig `json:"agents"`

	// Feature flags
	Features FeatureConfig `json:"features"`
}

// ModelConfig contains model provider settings
type ModelConfig struct {
	DefaultProvider string `json:"default_provider"`
	DefaultModel    string `json:"default_model"`

	// Provider-specific configs
	Providers map[string]ProviderConfig `json:"providers,omitempty"`
}

// ProviderConfig contains settings for a specific model provider
type ProviderConfig struct {
	APIKey  string `json:"api_key,omitempty"`
	BaseURL string `json:"base_url,omitempty"`
	Model   string `json:"model,omitempty"`
}

// MemoryConfig contains memory system settings
type MemoryConfig struct {
	Enabled      bool `json:"enabled"`
	MaxEntries   int  `json:"max_entries"`
	ExtractDelay int  `json:"extract_delay_seconds"` // Debounce delay in seconds
}

// SandboxConfig contains sandbox settings
type SandboxConfig struct {
	Enabled bool   `json:"enabled"`
	BaseDir string `json:"base_dir,omitempty"`
}

// AgentConfig contains agent system settings
type AgentConfig struct {
	MaxConcurrentSubagents int `json:"max_concurrent_subagents"`
	SubagentTimeoutMinutes int `json:"subagent_timeout_minutes"`
}

// FeatureConfig contains feature flags
type FeatureConfig struct {
	SkillHub    bool `json:"skill_hub"`
	TitleGen    bool `json:"title_gen"`
	Summarize   bool `json:"summarize"`
	TodoList    bool `json:"todo_list"`
	Clarify     bool `json:"clarify"`
	ViewImage   bool `json:"view_image"`
	Subagent    bool `json:"subagent"`
}

// ============================================
// Manager
// ============================================

// Manager manages configuration with versioning and migration
type Manager struct {
	configDir string
	mu        sync.RWMutex
	config    *Config
}

// NewManager creates a new configuration manager
func NewManager(configDir string) *Manager {
	return &Manager{
		configDir: configDir,
	}
}

// Load loads the configuration from disk
func (m *Manager) Load() (*Config, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	configPath := filepath.Join(m.configDir, ConfigFile)

	// Check if config file exists
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		// Create default config
		cfg := DefaultConfig()
		m.config = cfg
		if err := m.saveLocked(cfg); err != nil {
			return nil, fmt.Errorf("failed to create default config: %w", err)
		}
		return cfg, nil
	}

	// Read existing config
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config: %w", err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	// Check if migration is needed
	if cfg.Version < ConfigVersion {
		migrated, err := Migrate(cfg)
		if err != nil {
			return nil, fmt.Errorf("failed to migrate config: %w", err)
		}
		cfg = migrated
		// Save migrated config
		if err := m.saveLocked(&cfg); err != nil {
			return nil, fmt.Errorf("failed to save migrated config: %w", err)
		}
	}

	m.config = &cfg
	return &cfg, nil
}

// Save saves the configuration to disk
func (m *Manager) Save(cfg *Config) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Ensure version is set
	cfg.Version = ConfigVersion
	m.config = cfg

	return m.saveLocked(cfg)
}

// saveLocked saves without locking (caller must hold lock)
func (m *Manager) saveLocked(cfg *Config) error {
	if err := os.MkdirAll(m.configDir, 0755); err != nil {
		return err
	}

	configPath := filepath.Join(m.configDir, ConfigFile)
	tmpPath := configPath + ".tmp"

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}

	// Atomic write: tmp + rename
	if err := os.WriteFile(tmpPath, data, 0644); err != nil {
		return err
	}

	return os.Rename(tmpPath, configPath)
}

// Get returns the current config (thread-safe)
func (m *Manager) Get() *Config {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.config == nil {
		return DefaultConfig()
	}
	// Return a copy to prevent modification
	copy := *m.config
	return &copy
}

// ============================================
// Default Config
// ============================================

// DefaultConfig returns the default configuration
func DefaultConfig() *Config {
	return &Config{
		Version: ConfigVersion,
		Models: ModelConfig{
			DefaultProvider: "openai",
			DefaultModel:    "gpt-4",
			Providers:       make(map[string]ProviderConfig),
		},
		Memory: MemoryConfig{
			Enabled:      true,
			MaxEntries:   500,
			ExtractDelay: 30,
		},
		Sandbox: SandboxConfig{
			Enabled: true,
		},
		Agents: AgentConfig{
			MaxConcurrentSubagents: 3,
			SubagentTimeoutMinutes: 15,
		},
		Features: FeatureConfig{
			SkillHub:  true,
			TitleGen:  true,
			Summarize: false,
			TodoList:  false,
			Clarify:   true,
			ViewImage: true,
			Subagent:  true,
		},
	}
}

// ============================================
// Migration
// ============================================

// Migrate migrates the config to the latest version
func Migrate(cfg Config) (Config, error) {
	// Start from the current version
	current := cfg

	// Apply migrations sequentially
	for current.Version < ConfigVersion {
		var err error
		switch current.Version {
		case 0:
			current, err = migrateV0ToV1(current)
		default:
			return current, fmt.Errorf("unknown config version: %d", current.Version)
		}
		if err != nil {
			return current, err
		}
	}

	return current, nil
}

// migrateV0ToV1 migrates from version 0 to 1
func migrateV0ToV1(cfg Config) (Config, error) {
	// Version 0 is the implicit version before versioning was added
	// Just set the version to 1 and apply defaults for missing fields
	defaultCfg := DefaultConfig()

	// Preserve existing values where present
	result := cfg
	result.Version = 1

	// Fill in missing fields with defaults
	if result.Memory.MaxEntries == 0 {
		result.Memory.MaxEntries = defaultCfg.Memory.MaxEntries
	}
	if result.Memory.ExtractDelay == 0 {
		result.Memory.ExtractDelay = defaultCfg.Memory.ExtractDelay
	}
	if result.Agents.MaxConcurrentSubagents == 0 {
		result.Agents.MaxConcurrentSubagents = defaultCfg.Agents.MaxConcurrentSubagents
	}
	if result.Agents.SubagentTimeoutMinutes == 0 {
		result.Agents.SubagentTimeoutMinutes = defaultCfg.Agents.SubagentTimeoutMinutes
	}

	return result, nil
}
