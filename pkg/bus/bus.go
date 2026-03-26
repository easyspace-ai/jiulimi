// Package bus provides an in-process message bus (nanobot-go–style) for future channels/cron feeding the same harness as HTTP.
package bus

import (
	"context"
	"sync"
)

// InboundMessage is a piece of work entering the system from a non-HTTP source.
type InboundMessage struct {
	Channel  string
	ChatID   string
	SenderID string
	Content  string
	// Metadata optional; may include agent_id, deer_mode, thinking_enabled, etc.
	Metadata map[string]string
}

// OutboundMessage is a reply to deliver to a channel sink (implemented by the app).
type OutboundMessage struct {
	Channel  string
	ChatID   string
	Content  string
	Metadata map[string]string
}

// MessageBus is a minimal pub/sub queue (single consumer recommended for ordering per chat).
type MessageBus struct {
	inbound  chan InboundMessage
	mu       sync.RWMutex
	outHooks []func(OutboundMessage)
}

func NewMessageBus(buffer int) *MessageBus {
	if buffer <= 0 {
		buffer = 64
	}
	return &MessageBus{inbound: make(chan InboundMessage, buffer)}
}

// PublishInbound enqueues a message. Blocks if buffer full.
func (b *MessageBus) PublishInbound(msg InboundMessage) {
	b.inbound <- msg
}

// ConsumeInbound returns the inbound channel for a single consumer loop.
func (b *MessageBus) ConsumeInbound() <-chan InboundMessage {
	return b.inbound
}

// OnOutbound registers a sink (e.g. Feishu/WebSocket). Not concurrency-safe with Dispatch.
func (b *MessageBus) OnOutbound(fn func(OutboundMessage)) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.outHooks = append(b.outHooks, fn)
}

// DispatchOutbound fires all registered hooks.
func (b *MessageBus) DispatchOutbound(msg OutboundMessage) {
	b.mu.RLock()
	hooks := b.outHooks
	b.mu.RUnlock()
	for _, h := range hooks {
		if h != nil {
			h(msg)
		}
	}
}

// LoopConfig drives a long-running consumer (optional; same process as gateway).
type LoopConfig struct {
	Bus     *MessageBus
	Handler func(ctx context.Context, msg InboundMessage) error
}

// Loop is a thin consumer loop; use with Gateway-local handler or embed LocalClient.
type Loop struct {
	cfg LoopConfig
}

func NewLoop(cfg LoopConfig) *Loop {
	return &Loop{cfg: cfg}
}

// Run blocks until ctx is cancelled, invoking Handler for each inbound message.
func (l *Loop) Run(ctx context.Context) error {
	if l.cfg.Bus == nil || l.cfg.Handler == nil {
		return nil
	}
	ch := l.cfg.Bus.ConsumeInbound()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case msg := <-ch:
			if err := l.cfg.Handler(ctx, msg); err != nil && l.cfg.Bus != nil {
				l.cfg.Bus.DispatchOutbound(OutboundMessage{
					Channel: msg.Channel,
					ChatID:  msg.ChatID,
					Content: "抱歉，处理消息时出错: " + err.Error(),
				})
			}
		}
	}
}
