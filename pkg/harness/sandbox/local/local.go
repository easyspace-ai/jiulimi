package local

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"lginx/pkg/harness/sandbox"
)

// LocalSandbox is a local filesystem-based sandbox implementation
type LocalSandbox struct {
	translator *sandbox.PathTranslator
}

// NewLocalSandbox creates a new LocalSandbox
func NewLocalSandbox(translator *sandbox.PathTranslator) *LocalSandbox {
	return &LocalSandbox{
		translator: translator,
	}
}

// ExecuteCommand executes a command in the sandbox
func (s *LocalSandbox) ExecuteCommand(ctx context.Context, command string) (string, error) {
	// Translate virtual paths in command
	command = s.translator.TranslateCommand(command)

	// Get the physical user-data directory as working dir
	workDir, _ := s.translator.ToPhysical(sandbox.VirtualMountUserdata)

	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, "sh", "-c", command)
	cmd.Dir = workDir
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		return "", fmt.Errorf("command failed: %w, stderr: %s", err, stderr.String())
	}

	return stdout.String(), nil
}

// ReadFile reads a file from the sandbox
func (s *LocalSandbox) ReadFile(ctx context.Context, path string) ([]byte, error) {
	physicalPath, err := s.translator.ToPhysical(path)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(physicalPath)
}

// WriteFile writes a file to the sandbox
func (s *LocalSandbox) WriteFile(ctx context.Context, path string, data []byte) error {
	physicalPath, err := s.translator.ToPhysical(path)
	if err != nil {
		return err
	}

	// Ensure directory exists
	dir := filepath.Dir(physicalPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	return os.WriteFile(physicalPath, data, 0644)
}

// ListDir lists files in a directory
func (s *LocalSandbox) ListDir(ctx context.Context, path string) ([]sandbox.FileInfo, error) {
	physicalPath, err := s.translator.ToPhysical(path)
	if err != nil {
		return nil, err
	}

	entries, err := os.ReadDir(physicalPath)
	if err != nil {
		return nil, err
	}

	var result []sandbox.FileInfo
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			continue
		}
		result = append(result, sandbox.FileInfo{
			Name:  entry.Name(),
			Size:  info.Size(),
			IsDir: entry.IsDir(),
		})
	}

	return result, nil
}

// LocalProvider is a provider for LocalSandbox
type LocalProvider struct {
	baseDir   string
	skillsDir string
}

// NewLocalProvider creates a new LocalProvider
func NewLocalProvider(baseDir, skillsDir string) *LocalProvider {
	return &LocalProvider{
		baseDir:   baseDir,
		skillsDir: skillsDir,
	}
}

// Acquire acquires a sandbox
func (p *LocalProvider) Acquire(ctx context.Context, threadID string) (sandbox.Sandbox, error) {
	translator := sandbox.NewPathTranslator(threadID, p.baseDir, p.skillsDir)
	return NewLocalSandbox(translator), nil
}

// Release releases a sandbox
func (p *LocalProvider) Release(ctx context.Context, sandbox sandbox.Sandbox) error {
	// No-op for local sandbox
	return nil
}

// Ensure interfaces are implemented
var (
	_ sandbox.Sandbox  = (*LocalSandbox)(nil)
	_ sandbox.Provider = (*LocalProvider)(nil)
)
