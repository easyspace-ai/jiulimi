package sandbox

import "context"

// Sandbox defines the interface for sandbox execution
type Sandbox interface {
	// ExecuteCommand executes a command in the sandbox
	ExecuteCommand(ctx context.Context, command string) (string, error)

	// ReadFile reads a file from the sandbox
	ReadFile(ctx context.Context, path string) ([]byte, error)

	// WriteFile writes a file to the sandbox
	WriteFile(ctx context.Context, path string, data []byte) error

	// ListDir lists files in a directory
	ListDir(ctx context.Context, path string) ([]FileInfo, error)
}

// FileInfo represents file information
type FileInfo struct {
	Name  string
	Size  int64
	IsDir bool
}

// Provider defines the interface for sandbox providers
type Provider interface {
	// Acquire acquires a sandbox
	Acquire(ctx context.Context, threadID string) (Sandbox, error)

	// Release releases a sandbox
	Release(ctx context.Context, sandbox Sandbox) error
}
