// Package ingress wires optional in-process sources (cron, future channels) into the same LocalClient as HTTP.
package ingress

import (
	"context"
	"fmt"
	"os"
	"strings"

	"lginx/pkg/bus"
	"lginx/pkg/harness/client"
)

// CronToBusExecutor implements scheduler.TaskExecutor by publishing to the message bus.
// The consumer loop should call LocalClient.SendMessage with ChatID = target thread id.
type CronToBusExecutor struct {
	Bus             *bus.MessageBus
	DefaultThreadID string
}

// NewCronToBusExecutor builds an executor; DefaultThreadID defaults from LGINX_CRON_BUS_THREAD_ID.
func NewCronToBusExecutor(b *bus.MessageBus) *CronToBusExecutor {
	return &CronToBusExecutor{
		Bus:             b,
		DefaultThreadID: strings.TrimSpace(os.Getenv("LGINX_CRON_BUS_THREAD_ID")),
	}
}

// Execute enqueues the scheduled task text for the harness loop.
func (e *CronToBusExecutor) Execute(task string) (string, error) {
	if e == nil || e.Bus == nil {
		return "", fmt.Errorf("bus not configured")
	}
	tid := strings.TrimSpace(e.DefaultThreadID)
	if tid == "" {
		return "", fmt.Errorf("set LGINX_CRON_BUS_THREAD_ID to a real thread id for cron delivery")
	}
	e.Bus.PublishInbound(bus.InboundMessage{
		Channel:  "cron",
		ChatID:   tid,
		Content:  task,
		Metadata: map[string]string{"source": "scheduler"},
	})
	return "enqueued_to_bus", nil
}

// HandleInboundWithClient delivers inbound messages through the same path as HTTP POST /messages.
func HandleInboundWithClient(c *client.LocalClient) func(ctx context.Context, msg bus.InboundMessage) error {
	return func(ctx context.Context, msg bus.InboundMessage) error {
		if c == nil {
			return fmt.Errorf("client is nil")
		}
		tid := strings.TrimSpace(msg.ChatID)
		if tid == "" {
			return fmt.Errorf("inbound ChatID (thread id) is required")
		}
		meta := msg.Metadata
		if meta == nil {
			meta = map[string]string{}
		}
		_, err := c.SendMessage(ctx, tid, &client.SendMessageRequest{
			Content:  msg.Content,
			Metadata: meta,
		})
		return err
	}
}
