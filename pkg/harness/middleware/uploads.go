package middleware

import (
	"context"
	"fmt"
	"os"

	"lginx/pkg/harness/state"
)

// UploadsMiddleware tracks and injects newly uploaded files into conversation
type UploadsMiddleware struct {
}

// NewUploadsMiddleware creates a new UploadsMiddleware
func NewUploadsMiddleware() *UploadsMiddleware {
	return &UploadsMiddleware{}
}

// Name returns the middleware name
func (m *UploadsMiddleware) Name() string {
	return "uploads"
}

// Priority returns the middleware priority
func (m *UploadsMiddleware) Priority() int {
	return 20
}

// Before scans uploads directory and injects file list
func (m *UploadsMiddleware) Before(ctx context.Context, s *state.State) error {
	if s.ThreadData.UploadsPath == "" {
		return fmt.Errorf("uploads path not set (did ThreadDataMiddleware run?)")
	}

	// Scan uploads directory
	entries, err := os.ReadDir(s.ThreadData.UploadsPath)
	if err != nil {
		if !os.IsNotExist(err) {
			return fmt.Errorf("failed to read uploads directory: %w", err)
		}
		// Directory doesn't exist yet, no files
		return nil
	}

	// Collect file names
	var uploadedFiles []string
	for _, entry := range entries {
		if !entry.IsDir() {
			uploadedFiles = append(uploadedFiles, entry.Name())
		}
	}

	// Store in state
	s.UploadedFiles = uploadedFiles

	return nil
}

// After is a no-op for this middleware
func (m *UploadsMiddleware) After(ctx context.Context, s *state.State) error {
	return nil
}
