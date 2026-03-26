package middleware

import (
	"context"

	"lginx/pkg/harness/state"
)

type harnessStateKey struct{}

// WithHarnessState attaches harness state so tools (e.g. task) can update Extra.
func WithHarnessState(ctx context.Context, s *state.State) context.Context {
	return context.WithValue(ctx, harnessStateKey{}, s)
}

// StateFromContext returns state from WithHarnessState, or nil.
func StateFromContext(ctx context.Context) *state.State {
	if ctx == nil {
		return nil
	}
	s, _ := ctx.Value(harnessStateKey{}).(*state.State)
	return s
}
