package skillhub

import (
	"bytes"
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"

	"lginx/pkg/models"
)

// ParseSkill parses a SKILL.md file with YAML frontmatter
func ParseSkill(content []byte) (*models.SkillMetadata, error) {
	// Split frontmatter from content
	frontmatter, body, err := splitFrontmatter(content)
	if err != nil {
		return nil, err
	}

	var meta models.SkillMetadata
	if frontmatter != nil {
		if err := yaml.Unmarshal(frontmatter, &meta); err != nil {
			return nil, fmt.Errorf("failed to parse frontmatter: %w", err)
		}
	}

	meta.Content = strings.TrimSpace(body)
	return &meta, nil
}

// splitFrontmatter splits YAML frontmatter from markdown content
func splitFrontmatter(content []byte) (frontmatter []byte, body string, err error) {
	content = bytes.TrimSpace(content)

	// Look for --- at start
	if !bytes.HasPrefix(content, []byte("---")) {
		return nil, string(content), nil
	}

	// Find closing ---
	content = content[3:]
	idx := bytes.Index(content, []byte("---"))
	if idx == -1 {
		return nil, string(content), nil
	}

	frontmatter = bytes.TrimSpace(content[:idx])
	body = string(bytes.TrimSpace(content[idx+3:]))

	return frontmatter, body, nil
}

// stripFrontmatter returns content without frontmatter
func stripFrontmatter(content string) string {
	_, body, _ := splitFrontmatter([]byte(content))
	return body
}
