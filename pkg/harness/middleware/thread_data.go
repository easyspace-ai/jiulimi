package middleware

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"lginx/pkg/harness/state"
)

// ThreadDataMiddleware creates per-thread isolated directories
type ThreadDataMiddleware struct {
	baseDir string
}

// NewThreadDataMiddleware creates a ThreadDataMiddleware
func NewThreadDataMiddleware(baseDir string) *ThreadDataMiddleware {
	return &ThreadDataMiddleware{
		baseDir: baseDir,
	}
}

// Name returns the middleware name
func (m *ThreadDataMiddleware) Name() string {
	return "thread_data"
}

// Priority returns the middleware priority
func (m *ThreadDataMiddleware) Priority() int {
	return 10
}

// Before creates the thread directories
func (m *ThreadDataMiddleware) Before(ctx context.Context, s *state.State) error {
	if s.ThreadID == "" {
		return fmt.Errorf("thread ID is required")
	}

	threadDir := filepath.Join(m.baseDir, "threads", s.ThreadID, "user-data")

	workspacePath := filepath.Join(threadDir, "workspace")
	uploadsPath := filepath.Join(threadDir, "uploads")
	outputsPath := filepath.Join(threadDir, "outputs")

	// Create directories
	for _, path := range []string{workspacePath, uploadsPath, outputsPath} {
		if err := os.MkdirAll(path, 0755); err != nil {
			return fmt.Errorf("failed to create directory %s: %w", path, err)
		}
	}

	// Store paths in state
	s.ThreadData = state.ThreadData{
		WorkspacePath: workspacePath,
		UploadsPath:   uploadsPath,
		OutputsPath:   outputsPath,
	}

	return nil
}

// After is a no-op for this middleware
func (m *ThreadDataMiddleware) After(ctx context.Context, s *state.State) error {
	return nil
}
