package father

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"lginx/pkg/models"

	"gopkg.in/yaml.v3"
)

// SanitizeAgentDirName restricts filesystem directory segment (Deer-style id).
func SanitizeAgentDirName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return "_unknown"
	}
	var b strings.Builder
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_':
			b.WriteRune(r)
		default:
			b.WriteRune('_')
		}
	}
	return b.String()
}

func (a *FatherAgent) agentArtifactDir(agt *models.Agent) string {
	if a.dataDir == "" || agt == nil {
		return ""
	}
	return filepath.Join(a.dataDir, "agents", SanitizeAgentDirName(agt.Name))
}

// WriteDeerArtifacts writes Deer-aligned SOUL.md and config.yaml next to the DB row.
func (a *FatherAgent) WriteDeerArtifacts(agt *models.Agent) error {
	dir := a.agentArtifactDir(agt)
	if dir == "" {
		return nil
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("mkdir agent artifacts: %w", err)
	}
	soulPath := filepath.Join(dir, "SOUL.md")
	if err := os.WriteFile(soulPath, []byte(agt.SystemPrompt), 0644); err != nil {
		return fmt.Errorf("write SOUL.md: %w", err)
	}
	bundle := struct {
		Name            string                    `yaml:"name"`
		Description     string                    `yaml:"description"`
		HarnessDefaults *models.HarnessDefaults `yaml:"harness_defaults,omitempty"`
	}{
		Name:        agt.Name,
		Description: agt.Description,
	}
	if len(agt.HarnessDefaults) > 0 {
		if hd, err := models.FromJSONB[models.HarnessDefaults](agt.HarnessDefaults); err == nil && harnessDefaultsNonEmpty(&hd) {
			bundle.HarnessDefaults = &hd
		}
	}
	data, err := yaml.Marshal(bundle)
	if err != nil {
		return fmt.Errorf("yaml config: %w", err)
	}
	cfgPath := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(cfgPath, data, 0644); err != nil {
		return fmt.Errorf("write config.yaml: %w", err)
	}
	return nil
}

func harnessDefaultsNonEmpty(h *models.HarnessDefaults) bool {
	if h == nil {
		return false
	}
	return h.ThinkingEnabled != nil || h.IsPlanMode != nil || h.SubagentEnabled != nil ||
		h.MaxConcurrentSubagents != nil || h.ReasoningEffort != nil || h.DeerMode != nil
}

// RemoveDeerArtifacts removes the on-disk bundle for an agent (by logical name).
func (a *FatherAgent) RemoveDeerArtifacts(agentName string) {
	dir := filepath.Join(a.dataDir, "agents", SanitizeAgentDirName(agentName))
	if dir == "" || a.dataDir == "" {
		return
	}
	_ = os.RemoveAll(dir)
}

// ListDeerArtifactRelPaths returns relative paths under the agent bundle (recursive).
func (a *FatherAgent) ListDeerArtifactRelPaths(agt *models.Agent) ([]string, error) {
	dir := a.agentArtifactDir(agt)
	if dir == "" {
		return nil, nil
	}
	st, err := os.Stat(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	if !st.IsDir() {
		return nil, fmt.Errorf("agent bundle is not a directory")
	}
	var out []string
	err = filepath.WalkDir(dir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if rel == "." || strings.Contains(rel, "..") {
			return nil
		}
		out = append(out, rel)
		return nil
	})
	return out, err
}

func artifactJoin(dir, rel string) (string, error) {
	rel = strings.TrimSpace(rel)
	if rel == "" || strings.Contains(rel, "..") {
		return "", fmt.Errorf("invalid path")
	}
	dir = filepath.Clean(dir)
	full := filepath.Clean(filepath.Join(dir, filepath.FromSlash(rel)))
	rp, err := filepath.Rel(dir, full)
	if err != nil || strings.HasPrefix(rp, "..") {
		return "", fmt.Errorf("path escapes bundle")
	}
	return full, nil
}

// ReadDeerArtifact reads a single file under the agent bundle; rel must be clean (no ..).
func (a *FatherAgent) ReadDeerArtifact(agt *models.Agent, rel string) ([]byte, error) {
	dir := a.agentArtifactDir(agt)
	if dir == "" {
		return nil, fmt.Errorf("no artifact directory")
	}
	full, err := artifactJoin(dir, rel)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(full)
}

// WriteDeerArtifact writes a file under the agent bundle.
func (a *FatherAgent) WriteDeerArtifact(agt *models.Agent, rel string, body []byte) error {
	dir := a.agentArtifactDir(agt)
	if dir == "" {
		return fmt.Errorf("no artifact directory")
	}
	full, err := artifactJoin(dir, rel)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
		return err
	}
	return os.WriteFile(full, body, 0644)
}

// DeerBundleEntry is one file or directory under the agent bundle (relative path, forward slashes).
type DeerBundleEntry struct {
	Path  string
	IsDir bool
	Size  int64
}

// ListDeerBundleEntries lists files and directories under the bundle (directories included so empty folders appear).
func (a *FatherAgent) ListDeerBundleEntries(agt *models.Agent) ([]DeerBundleEntry, error) {
	dir := a.agentArtifactDir(agt)
	if dir == "" {
		return nil, nil
	}
	st, err := os.Stat(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	if !st.IsDir() {
		return nil, fmt.Errorf("agent bundle is not a directory")
	}
	var out []DeerBundleEntry
	err = filepath.WalkDir(dir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if rel == "." {
			return nil
		}
		if strings.Contains(rel, "..") {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		ent := DeerBundleEntry{Path: rel, IsDir: d.IsDir(), Size: info.Size()}
		if d.IsDir() {
			ent.Size = 0
		}
		out = append(out, ent)
		return nil
	})
	return out, err
}

// MkdirDeerArtifact creates a directory (and parents) under the agent bundle.
func (a *FatherAgent) MkdirDeerArtifact(agt *models.Agent, rel string) error {
	dir := a.agentArtifactDir(agt)
	if dir == "" {
		return fmt.Errorf("no artifact directory")
	}
	full, err := artifactJoin(dir, rel)
	if err != nil {
		return err
	}
	return os.MkdirAll(full, 0755)
}

// DeleteDeerArtifact removes a file or an empty directory under the bundle.
func (a *FatherAgent) DeleteDeerArtifact(agt *models.Agent, rel string) error {
	dir := a.agentArtifactDir(agt)
	if dir == "" {
		return fmt.Errorf("no artifact directory")
	}
	full, err := artifactJoin(dir, rel)
	if err != nil {
		return err
	}
	st, err := os.Stat(full)
	if err != nil {
		return err
	}
	if st.IsDir() {
		entries, err := os.ReadDir(full)
		if err != nil {
			return err
		}
		if len(entries) > 0 {
			return fmt.Errorf("directory not empty")
		}
		return os.Remove(full)
	}
	return os.Remove(full)
}
