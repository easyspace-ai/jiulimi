package tools

import "context"

type threadFileWorkspaceKey struct{}

// WithThreadFileWorkspace sets the directory used by file-related tools for this request
// (typically .../threads/{id}/user-data so outputs/ and workspace/ are both reachable). Empty absDir is ignored.
func WithThreadFileWorkspace(ctx context.Context, absDir string) context.Context {
	if absDir == "" {
		return ctx
	}
	return context.WithValue(ctx, threadFileWorkspaceKey{}, absDir)
}

// ThreadFileWorkspaceFromContext returns the per-thread file workspace dir, or "".
func ThreadFileWorkspaceFromContext(ctx context.Context) string {
	v, _ := ctx.Value(threadFileWorkspaceKey{}).(string)
	return v
}
