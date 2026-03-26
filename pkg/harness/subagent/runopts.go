package subagent

import "context"

type runOptsKey struct{}

// RunOptions carries per-subagent execution hints (Deer-style).
type RunOptions struct {
	SubagentType string // general-purpose | bash
	MaxTurns     int    // 0 = use harness default
}

// WithRunOptions attaches options for HarnessAgentRunner.
func WithRunOptions(ctx context.Context, o *RunOptions) context.Context {
	if o == nil {
		return ctx
	}
	return context.WithValue(ctx, runOptsKey{}, o)
}

// RunOptionsFromContext returns options or nil.
func RunOptionsFromContext(ctx context.Context) *RunOptions {
	if ctx == nil {
		return nil
	}
	v, _ := ctx.Value(runOptsKey{}).(*RunOptions)
	return v
}
