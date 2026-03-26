package skillhub

import (
	"os"
	"path/filepath"
)

// SkillStorage handles skill file storage
type SkillStorage struct {
	dataDir string
}

// NewSkillStorage creates a new SkillStorage
func NewSkillStorage(dataDir string) *SkillStorage {
	return &SkillStorage{
		dataDir: dataDir,
	}
}

// EnsureDirs ensures the storage directories exist
func (s *SkillStorage) EnsureDirs() error {
	for _, dir := range []string{
		filepath.Join(s.dataDir, "lib", "local"),
		filepath.Join(s.dataDir, "lib", "market"),
		filepath.Join(s.dataDir, "lib", "git"),
		filepath.Join(s.dataDir, "agents"),
	} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}
	return nil
}

// GetLocalSkillPath gets the path for a local skill
func (s *SkillStorage) GetLocalSkillPath(name string) string {
	return filepath.Join(s.dataDir, "lib", "local", name)
}

// GetMarketSkillPath gets the path for a marketplace-installed skill (by ClawHub slug).
func (s *SkillStorage) GetMarketSkillPath(slug string) string {
	return filepath.Join(s.dataDir, "lib", "market", slug)
}

// LibRoot returns the shared library root ({dataDir}/lib) for path safety checks.
func (s *SkillStorage) LibRoot() string {
	return filepath.Join(s.dataDir, "lib")
}

// GetAgentSkillPath gets the path for an agent's skill
func (s *SkillStorage) GetAgentSkillPath(agentID, skillName string) string {
	return filepath.Join(s.dataDir, "agents", agentID, skillName)
}
