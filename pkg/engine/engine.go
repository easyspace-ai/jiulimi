// Package engine wraps Eino Runner event loop and optional HITL interrupt handling.
package engine

import (
	"context"
	"fmt"

	"lginx/pkg/fkevent"
	"lginx/pkg/tools/approval"

	"github.com/cloudwego/eino/adk"
)

// InterruptHandler receives interrupt contexts and returns resume targets.
type InterruptHandler func(ctx context.Context, interrupts []*adk.InterruptCtx) (targets map[string]any, err error)

// Engine executes a Runner with event draining via fkevent.
type Engine struct {
	runner       *adk.Runner
	checkpointID string
}

// New creates an Engine.
func New(runner *adk.Runner, checkpointID string) *Engine {
	return &Engine{runner: runner, checkpointID: checkpointID}
}

// RunOption configures Run.
type RunOption func(*runConfig)

type runConfig struct {
	onInterrupt InterruptHandler
}

// WithInterruptHandler sets callback for HITL interrupts.
func WithInterruptHandler(h InterruptHandler) RunOption {
	return func(c *runConfig) { c.onInterrupt = h }
}

// Run executes messages; ctx should use fkevent.WithCallback when streaming to collectors.
func (e *Engine) Run(ctx context.Context, messages []adk.Message, opts ...RunOption) (*adk.AgentEvent, error) {
	cfg := &runConfig{}
	for _, opt := range opts {
		opt(cfg)
	}

	iter := e.runner.Run(ctx, messages, adk.WithCheckPointID(e.checkpointID))
	for {
		lastEvent, err := drainEvents(ctx, iter)
		if err != nil {
			return lastEvent, err
		}

		if lastEvent != nil && lastEvent.Action != nil && lastEvent.Action.Interrupted != nil {
			interrupts := lastEvent.Action.Interrupted.InterruptContexts
			if len(interrupts) > 0 && cfg.onInterrupt != nil {
				targets, handlerErr := cfg.onInterrupt(ctx, interrupts)
				if handlerErr != nil {
					return lastEvent, handlerErr
				}
				resumeIter, resumeErr := e.runner.ResumeWithParams(ctx, e.checkpointID, &adk.ResumeParams{
					Targets: targets,
				})
				if resumeErr != nil {
					return lastEvent, fmt.Errorf("resume failed: %w", resumeErr)
				}
				iter = resumeIter
				continue
			}
		}
		return lastEvent, nil
	}
}

func drainEvents(ctx context.Context, iter *adk.AsyncIterator[*adk.AgentEvent]) (*adk.AgentEvent, error) {
	var lastEvent *adk.AgentEvent
	for {
		select {
		case <-ctx.Done():
			return lastEvent, ctx.Err()
		default:
		}

		event, ok := iter.Next()
		if !ok {
			return lastEvent, nil
		}
		lastEvent = event
		if err := fkevent.ProcessAgentEvent(ctx, event); err != nil {
			return lastEvent, err
		}
	}
}

// AutoRejectHandler rejects root-cause interrupts (dangerous commands).
func AutoRejectHandler() InterruptHandler {
	return func(_ context.Context, interrupts []*adk.InterruptCtx) (map[string]any, error) {
		targets := make(map[string]any, len(interrupts))
		for _, ic := range interrupts {
			if ic.IsRootCause {
				targets[ic.ID] = approval.Reject
			}
		}
		return targets, nil
	}
}

// ChannelHandler waits on a channel for approval decisions.
func ChannelHandler(ch <-chan int) InterruptHandler {
	return func(ctx context.Context, interrupts []*adk.InterruptCtx) (map[string]any, error) {
		var decision int
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case decision = <-ch:
		}

		targets := make(map[string]any, len(interrupts))
		for _, ic := range interrupts {
			if ic.IsRootCause {
				targets[ic.ID] = decision
			}
		}
		return targets, nil
	}
}

// CallbackHandler uses promptFunc for interactive approval.
func CallbackHandler(promptFunc func() int) InterruptHandler {
	return func(_ context.Context, interrupts []*adk.InterruptCtx) (map[string]any, error) {
		decision := promptFunc()
		targets := make(map[string]any, len(interrupts))
		for _, ic := range interrupts {
			if ic.IsRootCause {
				targets[ic.ID] = decision
			}
		}
		return targets, nil
	}
}
