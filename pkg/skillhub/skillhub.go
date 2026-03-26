package skillhub

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"lginx/pkg/clawhub"
	"lginx/pkg/models"
)

// SkillHub manages the skill library and agent skills
type SkillHub struct {
	db        *gorm.DB
	storage   *SkillStorage
	gitPuller *GitPuller
}

// NewSkillHub creates a new SkillHub
func NewSkillHub(db *gorm.DB, dataDir string) *SkillHub {
	return &SkillHub{
		db:        db,
		storage:   NewSkillStorage(filepath.Join(dataDir, "skills")),
		gitPuller: NewGitPuller(filepath.Join(dataDir, "skills", "lib", "git")),
	}
}

// ListLibrary lists skills in the library
func (h *SkillHub) ListLibrary(ctx context.Context, source, category string) ([]*models.SkillLib, error) {
	var skills []*models.SkillLib
	query := h.db.WithContext(ctx).Model(&models.SkillLib{}).Where("enabled = ?", true)

	if source != "" {
		query = query.Where("source = ?", source)
	}
	if category != "" {
		query = query.Where("category = ?", category)
	}

	err := query.Find(&skills).Error
	return skills, err
}

// SetSkillEnabled updates the enabled flag for a library skill (management UI).
// idOrRef may be a UUID primary key or a skill name (ChatClaw slug).
func (h *SkillHub) SetSkillEnabled(ctx context.Context, idOrRef string, enabled bool) error {
	lib, err := h.GetFromLibraryRef(ctx, idOrRef)
	if err != nil {
		return err
	}
	return h.db.WithContext(ctx).Model(&models.SkillLib{}).Where("id = ?", lib.ID).Update("enabled", enabled).Error
}

// GetFromLibraryRef loads a library skill by UUID id or by unique name (slug).
func (h *SkillHub) GetFromLibraryRef(ctx context.Context, ref string) (*models.SkillLib, error) {
	if _, err := uuid.Parse(ref); err == nil {
		return h.GetFromLibrary(ctx, ref)
	}
	return h.FindByName(ctx, ref)
}

// GetFromLibrary gets a skill from the library by ID
func (h *SkillHub) GetFromLibrary(ctx context.Context, id string) (*models.SkillLib, error) {
	var skill models.SkillLib
	err := h.db.WithContext(ctx).First(&skill, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &skill, nil
}

// FindByName finds a skill in the library by name
func (h *SkillHub) FindByName(ctx context.Context, name string) (*models.SkillLib, error) {
	var skill models.SkillLib
	err := h.db.WithContext(ctx).First(&skill, "name = ?", name).Error
	if err != nil {
		return nil, err
	}
	return &skill, nil
}

// InstallFromGit installs a skill from Git
func (h *SkillHub) InstallFromGit(ctx context.Context, url, branch string) (*models.SkillLib, error) {
	// Pull the repository
	repoPath, err := h.gitPuller.Pull(ctx, url, branch)
	if err != nil {
		return nil, err
	}

	// Parse SKILL.md
	meta, err := h.gitPuller.ParseSkillFromRepo(repoPath)
	if err != nil {
		return nil, err
	}

	// Check if already exists
	var existing models.SkillLib
	err = h.db.WithContext(ctx).Where("source_url = ? AND source = ?", url, models.SkillSourceGit).First(&existing).Error
	if err == nil {
		// Update existing
		existing.Name = meta.Name
		existing.Description = meta.Description
		existing.Version = meta.Version
		existing.Author = meta.Author
		existing.License = meta.License
		existing.AllowedTools = models.ToJSONB(meta.AllowedTools)
		existing.Category = meta.Category
		existing.Tags = models.ToJSONB(meta.Tags)
		existing.StoragePath = repoPath

		if err := h.db.WithContext(ctx).Save(&existing).Error; err != nil {
			return nil, err
		}
		return &existing, nil
	}

	// Create new
	skill := &models.SkillLib{
		Name:         meta.Name,
		Description:  meta.Description,
		Version:      meta.Version,
		Source:       models.SkillSourceGit,
		SourceURL:    url,
		SourceBranch: branch,
		StoragePath:  repoPath,
		Author:       meta.Author,
		License:      meta.License,
		AllowedTools: models.ToJSONB(meta.AllowedTools),
		Category:     meta.Category,
		Tags:         models.ToJSONB(meta.Tags),
		Enabled:      true,
	}

	if err := h.db.WithContext(ctx).Create(skill).Error; err != nil {
		return nil, err
	}

	return skill, nil
}

func (h *SkillHub) storagePathUnderLib(p string) bool {
	libRoot, err := filepath.Abs(h.storage.LibRoot())
	if err != nil {
		return false
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		return false
	}
	rel, err := filepath.Rel(libRoot, abs)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func skillFilePathUnderStaging(stagingDir, rel string) (string, error) {
	rel = strings.TrimSpace(filepath.ToSlash(rel))
	if rel == "" || strings.Contains(rel, "..") {
		return "", fmt.Errorf("invalid skill path %q", rel)
	}
	p := filepath.Join(stagingDir, filepath.FromSlash(rel))
	baseAbs, err := filepath.Abs(stagingDir)
	if err != nil {
		return "", err
	}
	fileAbs, err := filepath.Abs(p)
	if err != nil {
		return "", err
	}
	out, err := filepath.Rel(baseAbs, fileAbs)
	if err != nil || out == ".." || strings.HasPrefix(out, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("path escapes staging directory")
	}
	return p, nil
}

// RemoveFromLibrary deletes a non-builtin skill from the DB and removes its library files.
// ref may be a UUID or skill name. Builtin (source=local) skills cannot be removed.
func (h *SkillHub) RemoveFromLibrary(ctx context.Context, ref string) error {
	lib, err := h.GetFromLibraryRef(ctx, ref)
	if err != nil {
		return err
	}
	if lib.Source == models.SkillSourceLocal {
		return fmt.Errorf("builtin skills cannot be uninstalled")
	}
	if !h.storagePathUnderLib(lib.StoragePath) {
		return fmt.Errorf("refusing to remove storage path outside library root")
	}
	_ = h.db.WithContext(ctx).Model(&models.AgentSkill{}).Where("skill_lib_id = ?", lib.ID).Update("skill_lib_id", "").Error
	if err := h.db.WithContext(ctx).Unscoped().Delete(&models.SkillLib{}, "id = ?", lib.ID).Error; err != nil {
		return err
	}
	if err := os.RemoveAll(lib.StoragePath); err != nil {
		return fmt.Errorf("remove skill files: %w", err)
	}
	return nil
}

// InstallFromClawHub downloads a marketplace skill and registers it in the library (source=market).
func (h *SkillHub) InstallFromClawHub(ctx context.Context, client *clawhub.Client, slug, version string) (*models.SkillLib, error) {
	if client == nil {
		return nil, fmt.Errorf("clawhub client is nil")
	}
	if err := h.storage.EnsureDirs(); err != nil {
		return nil, err
	}
	if version == "" || version == "latest" {
		detail, err := client.GetSkillDetail(slug)
		if err != nil {
			return nil, err
		}
		version = detail.Version
		if version == "" {
			return nil, fmt.Errorf("empty version for skill %q", slug)
		}
	}
	files, err := client.GetVersionFiles(slug, version)
	if err != nil {
		return nil, err
	}
	marketBase := filepath.Join(h.storage.dataDir, "lib", "market")
	destDir := h.storage.GetMarketSkillPath(slug)
	stagingDir, err := os.MkdirTemp(marketBase, ".install-"+slug+"-")
	if err != nil {
		return nil, err
	}
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.RemoveAll(stagingDir)
		}
	}()

	for _, f := range files {
		filePath, pathErr := skillFilePathUnderStaging(stagingDir, f.Path)
		if pathErr != nil {
			return nil, pathErr
		}
		content, err := client.GetFileContent(slug, version, f.Path)
		if err != nil {
			return nil, fmt.Errorf("download %s: %w", f.Path, err)
		}
		if dir := filepath.Dir(filePath); dir != stagingDir {
			if err := os.MkdirAll(dir, 0755); err != nil {
				return nil, err
			}
		}
		if err := os.WriteFile(filePath, content, 0644); err != nil {
			return nil, err
		}
	}

	meta, err := h.gitPuller.ParseSkillFromRepo(stagingDir)
	if err != nil {
		return nil, err
	}

	sourceURL := "clawhub:" + slug
	desc := meta.Description
	skillVer := version
	if meta.Version != "" {
		skillVer = meta.Version
	}

	var existing models.SkillLib
	err = h.db.WithContext(ctx).Where("source = ? AND name = ?", models.SkillSourceMarket, slug).First(&existing).Error
	isUpdate := err == nil
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	var backupDir string
	if _, statErr := os.Stat(destDir); statErr == nil {
		backupDir = filepath.Join(marketBase, fmt.Sprintf(".backup-%s-%d", slug, time.Now().UnixNano()))
		if err := os.Rename(destDir, backupDir); err != nil {
			return nil, fmt.Errorf("backup existing skill: %w", err)
		}
	} else if !os.IsNotExist(statErr) {
		return nil, statErr
	}

	if err := os.Rename(stagingDir, destDir); err != nil {
		if backupDir != "" {
			_ = os.Rename(backupDir, destDir)
		}
		return nil, fmt.Errorf("activate skill dir: %w", err)
	}
	cleanup = false
	if backupDir != "" {
		_ = os.RemoveAll(backupDir)
	}

	skill := &models.SkillLib{
		Name:         slug,
		Description:  desc,
		Version:      skillVer,
		Source:       models.SkillSourceMarket,
		SourceURL:    sourceURL,
		StoragePath:  destDir,
		Author:       "",
		License:      "",
		AllowedTools: models.ToJSONB(meta.AllowedTools),
		Category:     meta.Category,
		Tags:         models.ToJSONB(meta.Tags),
		Enabled:      true,
	}
	if meta.Author != "" {
		skill.Author = meta.Author
	}
	if meta.License != "" {
		skill.License = meta.License
	}

	if isUpdate {
		existing.Description = skill.Description
		existing.Version = skill.Version
		existing.SourceURL = skill.SourceURL
		existing.StoragePath = skill.StoragePath
		existing.Author = skill.Author
		existing.License = skill.License
		existing.AllowedTools = skill.AllowedTools
		existing.Category = skill.Category
		existing.Tags = skill.Tags
		existing.Enabled = true
		if err := h.db.WithContext(ctx).Save(&existing).Error; err != nil {
			return nil, err
		}
		return &existing, nil
	}

	if err := h.db.WithContext(ctx).Create(skill).Error; err != nil {
		return nil, err
	}
	return skill, nil
}

// CopyToAgent copies a skill from library to an agent
func (h *SkillHub) CopyToAgent(ctx context.Context, skillLibID string, agentID string) (*models.AgentSkill, error) {
	// Get source skill (UUID or name / ChatClaw slug)
	skillLib, err := h.GetFromLibraryRef(ctx, skillLibID)
	if err != nil {
		return nil, err
	}

	// Create agent-specific storage path
	agentSkillDir := filepath.Join(h.storage.dataDir, "agents", agentID, skillLib.Name)
	if err := os.MkdirAll(agentSkillDir, 0755); err != nil {
		return nil, err
	}

	// Copy files
	if err := copyDir(skillLib.StoragePath, agentSkillDir); err != nil {
		return nil, err
	}

	// Create AgentSkill record
	agentSkill := &models.AgentSkill{
		AgentID:     agentID,
		SkillLibID:  skillLib.ID,
		Name:        skillLib.Name,
		Description: skillLib.Description,
		Version:     skillLib.Version,
		StoragePath: agentSkillDir,
		Enabled:     true,
	}

	if err := h.db.WithContext(ctx).Create(agentSkill).Error; err != nil {
		return nil, err
	}

	return agentSkill, nil
}

// UpdateAgentSkill updates an agent's skill copy
func (h *SkillHub) UpdateAgentSkill(ctx context.Context, agentSkillID string, content string) error {
	var agentSkill models.AgentSkill
	if err := h.db.WithContext(ctx).First(&agentSkill, "id = ?", agentSkillID).Error; err != nil {
		return err
	}

	// Write updated content to SKILL.md
	skillPath := filepath.Join(agentSkill.StoragePath, "SKILL.md")
	return os.WriteFile(skillPath, []byte(content), 0644)
}

// ListAgentSkills lists an agent's skills
func (h *SkillHub) ListAgentSkills(ctx context.Context, agentID string) ([]*models.AgentSkill, error) {
	var skills []*models.AgentSkill
	err := h.db.WithContext(ctx).Where("agent_id = ?", agentID).Order("sort_order ASC").Find(&skills).Error
	return skills, err
}

// copyDir copies a directory recursively
func copyDir(src, dst string) error {
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(dst, 0755); err != nil {
		return err
	}

	for _, entry := range entries {
		srcPath := filepath.Join(src, entry.Name())
		dstPath := filepath.Join(dst, entry.Name())

		if entry.IsDir() {
			if err := copyDir(srcPath, dstPath); err != nil {
				return err
			}
		} else {
			data, err := os.ReadFile(srcPath)
			if err != nil {
				return err
			}
			if err := os.WriteFile(dstPath, data, 0644); err != nil {
				return err
			}
		}
	}

	return nil
}
