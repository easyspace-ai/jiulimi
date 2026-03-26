package middleware

import (
	"context"
	"sort"

	"lginx/pkg/harness/state"
)

// Middleware defines the interface for agent middlewares
type Middleware interface {
	// Name returns the middleware name
	Name() string

	// Priority determines execution order (lower number executes first)
	Priority() int

	// Before runs before the main agent execution
	Before(ctx context.Context, s *state.State) error

	// After runs after the main agent execution
	After(ctx context.Context, s *state.State) error
}

// Registry holds all registered middlewares
var registry []Middleware

// Register adds a middleware to the registry
func Register(m Middleware) {
	registry = append(registry, m)
}

// GetAll returns all registered middlewares sorted by priority
func GetAll() []Middleware {
	result := make([]Middleware, len(registry))
	copy(result, registry)

	// Sort by priority (lower number first)
	sort.Slice(result, func(i, j int) bool {
		return result[i].Priority() < result[j].Priority()
	})

	return result
}

// ExecuteChain executes the middleware chain
func ExecuteChain(ctx context.Context, s *state.State, next func() error) error {
	middlewares := GetAll()

	// Execute Before chain (in priority order)
	for _, m := range middlewares {
		if err := m.Before(ctx, s); err != nil {
			return err
		}
	}

	// Execute main function
	if err := next(); err != nil {
		return err
	}

	// Execute After chain (reverse priority order)
	for i := len(middlewares) - 1; i >= 0; i-- {
		if err := middlewares[i].After(ctx, s); err != nil {
			return err
		}
	}

	return nil
}
