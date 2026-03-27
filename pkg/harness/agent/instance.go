package agent

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/components/tool"

	"lginx/pkg/harness/state"
)

// AgentInstance represents a running agent instance
type AgentInstance struct {
	Spec    *AgentSpec
	Runtime adk.Agent      // Eino Agent
	Tools   []tool.BaseTool // Loaded tools
	Skills  []*LoadedSkill  // Loaded skills

	// Session-level state
	SessionState map[string]any

	// Thread state (for middleware chain)
	ThreadState *state.State
}

// LoadedSkill represents a loaded skill
type LoadedSkill struct {
	Spec    *AgentSkillSpec
	Content string // Parsed SKILL.md content (without frontmatter)
}

// NewAgentInstance creates a new AgentInstance
func NewAgentInstance(spec *AgentSpec) *AgentInstance {
	return &AgentInstance{
		Spec:         spec,
		SessionState: make(map[string]any),
	}
}

// LoadSkills loads skills from storage
func (a *AgentInstance) LoadSkills(ctx context.Context) error {
	a.Skills = make([]*LoadedSkill, 0, len(a.Spec.Skills))

	for _, skillSpec := range a.Spec.Skills {
		if !skillSpec.Enabled {
			continue
		}

		skillPath := filepath.Join(skillSpec.StoragePath, "SKILL.md")
		content, err := os.ReadFile(skillPath)
		if err != nil {
			continue // Skip if can't read
		}

		// Strip frontmatter
		skillContent := string(content)
		a.Skills = append(a.Skills, &LoadedSkill{
			Spec:    &skillSpec,
			Content: stripFrontmatter(skillContent),
		})
	}

	return nil
}

// BuildSystemPrompt builds the full system prompt including skills
func (a *AgentInstance) BuildSystemPrompt() string {
	var builder strings.Builder

	// Base system prompt
	builder.WriteString(a.Spec.SystemPrompt)
	builder.WriteString("\n\n")

	// Add skills
	if len(a.Skills) > 0 {
		builder.WriteString("## Skills\n\n")
		for _, skill := range a.Skills {
			builder.WriteString(fmt.Sprintf("### %s\n\n", skill.Spec.Name))
			if p := strings.TrimSpace(skill.Spec.StoragePath); p != "" {
				builder.WriteString("Skill root (use for absolute paths to scripts in `command`):\n`")
				builder.WriteString(p)
				builder.WriteString("`\n\n")
			}
			builder.WriteString(skill.Content)
			builder.WriteString("\n\n")
		}
	}

	return builder.String()
}

// stripFrontmatter removes YAML frontmatter from content
func stripFrontmatter(content string) string {
	// Simple implementation - look for ---
	lines := strings.Split(content, "\n")
	if len(lines) == 0 {
		return content
	}

	if strings.TrimSpace(lines[0]) != "---" {
		return content
	}

	// Find closing ---
	for i := 1; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "---" {
			return strings.Join(lines[i+1:], "\n")
		}
	}

	return content
}
