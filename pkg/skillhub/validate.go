package skillhub

import (
	"fmt"
	"os"
	"path/filepath"

	"lginx/pkg/harness/agent"
)

// ValidateAgentSkillFiles returns an error if any enabled skill lacks SKILL.md under StoragePath.
func ValidateAgentSkillFiles(spec *agent.AgentSpec) error {
	for _, sk := range spec.Skills {
		if !sk.Enabled || sk.StoragePath == "" {
			continue
		}
		p := filepath.Join(sk.StoragePath, "SKILL.md")
		if _, err := os.Stat(p); err != nil {
			return fmt.Errorf("skill %q: expected %s: %w", sk.Name, p, err)
		}
	}
	return nil
}
