package gateway

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"lginx/agents/father"
	"lginx/pkg/models"
	"lginx/pkg/skillhub"

	"gorm.io/gorm"
)

const pptAgentName = "ppt_agent"
const pptBundledSkillDir = "ppt-generation"

var pptAgentToolNames = []string{
	"file", "command", "search", "fetch", "todo", "presentfile",
}

// SeedPPTGenerationBundle installs the bundled ppt-generation skill into the library,
// binds it to agent `ppt_agent` if present, and merges default tool names.
func SeedPPTGenerationBundle(ctx context.Context, hub *skillhub.SkillHub, f *father.FatherAgent, repoRoot string) error {
	if hub == nil || f == nil {
		return nil
	}
	repoRoot = filepath.Clean(repoRoot)
	src := filepath.Join(repoRoot, "skills", "bundled", pptBundledSkillDir)
	if st, err := os.Stat(src); err != nil || !st.IsDir() {
		return fmt.Errorf("bundled ppt skill missing at %s (cwd/repo root wrong?)", src)
	}
	lib, err := hub.SyncLocalSkillFromPath(ctx, src, pptBundledSkillDir)
	if err != nil {
		return fmt.Errorf("sync ppt skill: %w", err)
	}

	if models.DB == nil {
		return fmt.Errorf("database not initialized")
	}
	var ag models.Agent
	if err := models.DB.WithContext(ctx).Where("LOWER(name) = ?", strings.ToLower(pptAgentName)).First(&ag).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			log.Printf("seed ppt: no agent named %q — skip bind (create agent or rename)", pptAgentName)
			return nil
		}
		return err
	}

	if err := hub.BindOrRefreshSkillForAgent(ctx, lib.ID, ag.ID); err != nil {
		return fmt.Errorf("bind ppt skill: %w", err)
	}

	merged := mergeToolNames(ag, pptAgentToolNames)
	if merged == nil {
		return nil
	}
	_, err = f.UpdateAgent(ctx, ag.ID, map[string]interface{}{
		"tool_names": models.ToJSONB(merged),
	})
	if err != nil {
		return fmt.Errorf("update ppt_agent tools: %w", err)
	}
	log.Printf("seed ppt: skill %q bound to agent %q (%s), tools merged", lib.Name, pptAgentName, ag.ID)
	return nil
}

func mergeToolNames(ag models.Agent, add []string) []string {
	var cur []string
	if ag.ToolNames != nil {
		if t, err := models.FromJSONB[[]string](ag.ToolNames); err == nil && t != nil {
			cur = append([]string(nil), t...)
		}
	}
	seen := make(map[string]struct{}, len(cur)+len(add))
	for _, x := range cur {
		x = strings.TrimSpace(x)
		if x == "" {
			continue
		}
		seen[x] = struct{}{}
	}
	out := append([]string(nil), cur...)
	changed := false
	for _, x := range add {
		if _, ok := seen[x]; ok {
			continue
		}
		seen[x] = struct{}{}
		out = append(out, x)
		changed = true
	}
	if !changed {
		return nil
	}
	return out
}
