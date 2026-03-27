package skillhub

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"lginx/pkg/models"

	"gorm.io/gorm"
)

// SyncLocalSkillFromPath copies a directory of skill files into lib/local/{skillDirName},
// parses SKILL.md, and upserts a SkillLib row (source=local). skillDirName is the folder name
// under lib/local (e.g. "ppt-generation").
func (h *SkillHub) SyncLocalSkillFromPath(ctx context.Context, srcDir, skillDirName string) (*models.SkillLib, error) {
	if err := h.storage.EnsureDirs(); err != nil {
		return nil, err
	}
	srcDir = filepath.Clean(srcDir)
	st, err := os.Stat(srcDir)
	if err != nil {
		return nil, fmt.Errorf("skill source %s: %w", srcDir, err)
	}
	if !st.IsDir() {
		return nil, fmt.Errorf("skill source is not a directory: %s", srcDir)
	}
	skillDirName = filepath.Clean(skillDirName)
	if skillDirName == "" || skillDirName == "." {
		return nil, fmt.Errorf("invalid skillDirName")
	}
	dst := filepath.Join(h.storage.LibRoot(), "local", skillDirName)
	if err := os.RemoveAll(dst); err != nil {
		return nil, fmt.Errorf("clear %s: %w", dst, err)
	}
	if err := copyDir(srcDir, dst); err != nil {
		return nil, fmt.Errorf("copy skill: %w", err)
	}
	raw, err := os.ReadFile(filepath.Join(dst, "SKILL.md"))
	if err != nil {
		return nil, fmt.Errorf("read SKILL.md: %w", err)
	}
	meta, err := ParseSkill(raw)
	if err != nil {
		return nil, err
	}
	name := meta.Name
	if name == "" {
		name = skillDirName
	}

	lib := models.SkillLib{
		Name:         name,
		Description:  meta.Description,
		Version:      meta.Version,
		Source:       models.SkillSourceLocal,
		StoragePath:  dst,
		Author:       meta.Author,
		License:      meta.License,
		AllowedTools: models.ToJSONB(meta.AllowedTools),
		Category:     meta.Category,
		Tags:         models.ToJSONB(meta.Tags),
		Enabled:      true,
	}
	if lib.Version == "" {
		lib.Version = "0.1.0"
	}

	var existing models.SkillLib
	q := h.db.WithContext(ctx).Where("name = ?", name)
	err = q.First(&existing).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		if err := h.db.WithContext(ctx).Create(&lib).Error; err != nil {
			return nil, err
		}
		return &lib, nil
	}
	if err != nil {
		return nil, err
	}
	existing.Description = lib.Description
	existing.Version = lib.Version
	existing.StoragePath = lib.StoragePath
	existing.Author = lib.Author
	existing.License = lib.License
	existing.AllowedTools = lib.AllowedTools
	existing.Category = lib.Category
	existing.Tags = lib.Tags
	existing.Enabled = true
	if err := h.db.WithContext(ctx).Save(&existing).Error; err != nil {
		return nil, err
	}
	return &existing, nil
}

// RefreshAgentSkillCopy recopies library files into an existing AgentSkill directory.
func (h *SkillHub) RefreshAgentSkillCopy(ctx context.Context, agentSkillID string) error {
	var row models.AgentSkill
	if err := h.db.WithContext(ctx).First(&row, "id = ?", agentSkillID).Error; err != nil {
		return err
	}
	lib, err := h.GetFromLibrary(ctx, row.SkillLibID)
	if err != nil {
		return err
	}
	return copyDir(lib.StoragePath, row.StoragePath)
}

// BindOrRefreshSkillForAgent ensures the agent has a copy of the library skill; files are refreshed from lib.
func (h *SkillHub) BindOrRefreshSkillForAgent(ctx context.Context, skillLibID, agentID string) error {
	lib, err := h.GetFromLibrary(ctx, skillLibID)
	if err != nil {
		return err
	}
	var row models.AgentSkill
	err = h.db.WithContext(ctx).Where("agent_id = ? AND skill_lib_id = ?", agentID, skillLibID).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		_, err = h.CopyToAgent(ctx, skillLibID, agentID)
		return err
	}
	if err != nil {
		return err
	}
	return copyDir(lib.StoragePath, row.StoragePath)
}
