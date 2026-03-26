package middleware

import (
	"context"
	"fmt"

	"lginx/pkg/harness/sandbox"
	"lginx/pkg/harness/state"
)

// SandboxMiddleware acquires a sandbox environment
type SandboxMiddleware struct {
	provider sandbox.Provider
}

// NewSandboxMiddleware creates a new SandboxMiddleware
func NewSandboxMiddleware(provider sandbox.Provider) *SandboxMiddleware {
	return &SandboxMiddleware{
		provider: provider,
	}
}

// Name returns the middleware name
func (m *SandboxMiddleware) Name() string {
	return "sandbox"
}

// Priority returns the middleware priority
func (m *SandboxMiddleware) Priority() int {
	return 30
}

// Before acquires a sandbox
func (m *SandboxMiddleware) Before(ctx context.Context, s *state.State) error {
	if s.ThreadID == "" {
		return fmt.Errorf("thread ID is required")
	}

	sb, err := m.provider.Acquire(ctx, s.ThreadID)
	if err != nil {
		return fmt.Errorf("failed to acquire sandbox: %w", err)
	}

	// Store sandbox info in state
	s.Sandbox = state.SandboxInfo{
		SandboxID: s.ThreadID,
		Provider:  "local",
	}

	// Store sandbox in context for later use
	// Note: This is a simplified approach; in production you might want a better way
	ctx = context.WithValue(ctx, sandboxKey{}, sb)

	return nil
}

// After releases the sandbox
func (m *SandboxMiddleware) After(ctx context.Context, s *state.State) error {
	sb, ok := ctx.Value(sandboxKey{}).(sandbox.Sandbox)
	if !ok {
		return nil // No sandbox to release
	}

	return m.provider.Release(ctx, sb)
}

// Context key type
type sandboxKey struct{}

// GetSandboxFromContext retrieves sandbox from context
func GetSandboxFromContext(ctx context.Context) (sandbox.Sandbox, bool) {
	sb, ok := ctx.Value(sandboxKey{}).(sandbox.Sandbox)
	return sb, ok
}
