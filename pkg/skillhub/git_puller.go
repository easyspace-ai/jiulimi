package skillhub

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"

	"lginx/pkg/models"
)

// GitPuller handles pulling skills from Git repositories
type GitPuller struct {
	baseDir string
}

// NewGitPuller creates a new GitPuller
func NewGitPuller(baseDir string) *GitPuller {
	return &GitPuller{
		baseDir: baseDir,
	}
}

// urlToDirName converts a Git URL to a directory name
func urlToDirName(url string) string {
	// Remove protocol
	url = strings.TrimPrefix(url, "https://")
	url = strings.TrimPrefix(url, "http://")
	url = strings.TrimPrefix(url, "git@")

	// Remove .git suffix
	url = strings.TrimSuffix(url, ".git")

	// Replace / and : with -
	re := regexp.MustCompile(`[/:]`)
	return re.ReplaceAllString(url, "-")
}

// Pull clones or pulls a Git repository
func (p *GitPuller) Pull(ctx context.Context, url, branch string) (string, error) {
	dirName := urlToDirName(url)
	targetPath := filepath.Join(p.baseDir, dirName)

	if _, err := os.Stat(targetPath); os.IsNotExist(err) {
		// Clone new repository
		return p.clone(ctx, url, branch, targetPath)
	} else {
		// Pull updates
		return p.pull(ctx, targetPath)
	}
}

// clone clones a new repository
func (p *GitPuller) clone(ctx context.Context, url, branch, targetPath string) (string, error) {
	cloneOptions := &git.CloneOptions{
		URL:          url,
		SingleBranch: true,
	}

	if branch != "" {
		cloneOptions.ReferenceName = plumbing.NewBranchReferenceName(branch)
	}

	_, err := git.PlainClone(targetPath, false, cloneOptions)
	if err != nil {
		return "", fmt.Errorf("failed to clone %s: %w", url, err)
	}

	return targetPath, nil
}

// pull pulls updates for an existing repository
func (p *GitPuller) pull(ctx context.Context, targetPath string) (string, error) {
	repo, err := git.PlainOpen(targetPath)
	if err != nil {
		return "", fmt.Errorf("failed to open repo: %w", err)
	}

	worktree, err := repo.Worktree()
	if err != nil {
		return "", fmt.Errorf("failed to get worktree: %w", err)
	}

	err = worktree.Pull(&git.PullOptions{})
	if err != nil && err != git.NoErrAlreadyUpToDate {
		return "", fmt.Errorf("failed to pull: %w", err)
	}

	return targetPath, nil
}

// ParseSkillFromRepo parses a SKILL.md from a repository path
func (p *GitPuller) ParseSkillFromRepo(repoPath string) (*models.SkillMetadata, error) {
	skillPath := filepath.Join(repoPath, "SKILL.md")
	content, err := os.ReadFile(skillPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read SKILL.md: %w", err)
	}

	return ParseSkill(content)
}
