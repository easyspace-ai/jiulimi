package client

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"lginx/pkg/harness/agent"
	"lginx/pkg/harness/runtime"
	"lginx/pkg/harness/sse"
	"lginx/pkg/harness/state"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/schema"
)

func generateID() string {
	return "msg_" + strconv.FormatInt(time.Now().UnixNano(), 36)
}

func nowUnix() int64 {
	return time.Now().Unix()
}

// ============================================
// Client Interface
// ============================================

// DeerFlowClient defines the interface for DeerFlow-compatible client
type DeerFlowClient interface {
	// CreateThread creates a new conversation thread
	CreateThread(ctx context.Context, req *CreateThreadRequest) (*Thread, error)

	// GetThread gets a thread by ID
	GetThread(ctx context.Context, threadID string) (*Thread, error)

	// DeleteThread deletes a thread
	DeleteThread(ctx context.Context, threadID string) error

	// ListThreads lists all threads
	ListThreads(ctx context.Context, req *ListThreadsRequest) (*ListThreadsResponse, error)

	// SendMessage sends a message to a thread
	SendMessage(ctx context.Context, threadID string, req *SendMessageRequest) (*Message, error)

	// ListMessages lists messages in a thread
	ListMessages(ctx context.Context, threadID string, req *ListMessagesRequest) (*ListMessagesResponse, error)

	// StreamMessage streams a message with SSE
	StreamMessage(ctx context.Context, threadID string, req *SendMessageRequest) (<-chan StreamEvent, error)
}

// ============================================
// Request/Response Types
// ============================================

// CreateThreadRequest is the request to create a thread
type CreateThreadRequest struct {
	Metadata map[string]string `json:"metadata,omitempty"`
}

// Thread represents a conversation thread
type Thread struct {
	ID        string            `json:"id"`
	CreatedAt int64             `json:"created_at"`
	Metadata  map[string]string `json:"metadata,omitempty"`
}

// ListThreadsRequest is the request to list threads
type ListThreadsRequest struct {
	Limit  int    `json:"limit,omitempty"`
	After  string `json:"after,omitempty"`
	Before string `json:"before,omitempty"`
	// AgentID filters threads where metadata["agent_id"] matches (optional).
	AgentID string `json:"agent_id,omitempty"`
}

// ListThreadsResponse is the response for listing threads
type ListThreadsResponse struct {
	Data    []Thread `json:"data"`
	HasMore bool     `json:"has_more"`
	FirstID string   `json:"first_id,omitempty"`
	LastID  string   `json:"last_id,omitempty"`
}

// SendMessageRequest is the request to send a message
type SendMessageRequest struct {
	Content string            `json:"content"`
	Files   []string          `json:"files,omitempty"`
	Metadata map[string]string `json:"metadata,omitempty"`
}

// Message represents a message in a thread
type Message struct {
	ID        string            `json:"id"`
	ThreadID  string            `json:"thread_id"`
	Role      string            `json:"role"` // "user" or "assistant"
	Content   string            `json:"content"`
	Files     []string          `json:"files,omitempty"`
	CreatedAt int64             `json:"created_at"`
	Metadata  map[string]string `json:"metadata,omitempty"`
}

// ListMessagesRequest is the request to list messages
type ListMessagesRequest struct {
	Limit  int    `json:"limit,omitempty"`
	After  string `json:"after,omitempty"`
	Before string `json:"before,omitempty"`
}

// ListMessagesResponse is the response for listing messages
type ListMessagesResponse struct {
	Data    []Message `json:"data"`
	HasMore bool      `json:"has_more"`
	FirstID string    `json:"first_id,omitempty"`
	LastID  string    `json:"last_id,omitempty"`
}

// StreamEvent represents a streaming event.
// type uses sse.* names: message_start/end, content_delta, reasoning_delta, tool_preparing, tool_calls, tool_result_delta, action, error.
type StreamEvent struct {
	Type    string          `json:"type"`
	Data    json.RawMessage `json:"data,omitempty"`
	Error   string          `json:"error,omitempty"`
}

// ============================================
// Local Client Implementation
// ============================================

// AgentSpecResolver loads an AgentSpec for a thread (e.g. from metadata["agent_id"]).
// If it returns an error, LocalClient falls back to the static agentSpec / default spec.
type AgentSpecResolver func(ctx context.Context, thread *Thread) (*agent.AgentSpec, error)

// LocalClient is a local in-process implementation of DeerFlowClient
type LocalClient struct {
	threadStore       ThreadStore
	messageStore      MessageStore
	agentSpec         *agent.AgentSpec
	agentSpecResolver AgentSpecResolver
}

// ThreadStore defines the interface for thread storage
type ThreadStore interface {
 Create(ctx context.Context, thread *Thread) error
 Get(ctx context.Context, id string) (*Thread, error)
 Delete(ctx context.Context, id string) error
 List(ctx context.Context, limit int, after, before string) ([]Thread, bool, error)
 // PatchMetadata merges patch into thread.Metadata (creates Metadata if nil).
 PatchMetadata(ctx context.Context, id string, patch map[string]string) error
}

// MessageStore defines the interface for message storage
type MessageStore interface {
	Create(ctx context.Context, msg *Message) error
	List(ctx context.Context, threadID string, limit int, after, before string) ([]Message, bool, error)
}

// NewLocalClient creates a new LocalClient with default agent spec (model from env).
func NewLocalClient(threadStore ThreadStore, messageStore MessageStore) *LocalClient {
	return NewLocalClientWithAgent(threadStore, messageStore, nil)
}

// NewLocalClientWithAgent binds an AgentSpec for harness runs (nil uses runtime.DefaultAgentSpec).
func NewLocalClientWithAgent(threadStore ThreadStore, messageStore MessageStore, spec *agent.AgentSpec) *LocalClient {
	return &LocalClient{
		threadStore:  threadStore,
		messageStore: messageStore,
		agentSpec:    spec,
	}
}

// NewLocalClientWithAgentAndResolver binds a default AgentSpec and an optional resolver from thread metadata.
func NewLocalClientWithAgentAndResolver(threadStore ThreadStore, messageStore MessageStore, spec *agent.AgentSpec, resolver AgentSpecResolver) *LocalClient {
	return &LocalClient{
		threadStore:       threadStore,
		messageStore:      messageStore,
		agentSpec:         spec,
		agentSpecResolver: resolver,
	}
}

func (c *LocalClient) persistGeneratedThreadTitle(ctx context.Context, threadID, title string) error {
	if title == "" || c.threadStore == nil {
		return nil
	}
	t, err := c.threadStore.Get(ctx, threadID)
	if err != nil || t == nil {
		return err
	}
	if t.Metadata != nil {
		if existing := strings.TrimSpace(t.Metadata["title"]); existing != "" {
			return nil
		}
	}
	return c.threadStore.PatchMetadata(ctx, threadID, map[string]string{"title": title})
}

func (c *LocalClient) resolveAgentSpec(ctx context.Context, thread *Thread) *agent.AgentSpec {
	if c.agentSpecResolver != nil && thread != nil {
		if spec, err := c.agentSpecResolver(ctx, thread); err == nil && spec != nil {
			return spec
		}
	}
	return c.agentSpec
}

func messagesToADK(msgs []Message) []adk.Message {
	out := make([]adk.Message, 0, len(msgs))
	for _, m := range msgs {
		switch m.Role {
		case "user":
			out = append(out, schema.UserMessage(m.Content))
		case "assistant":
			out = append(out, schema.AssistantMessage(m.Content, nil))
		}
	}
	return out
}

// CreateThread creates a new conversation thread
func (c *LocalClient) CreateThread(ctx context.Context, req *CreateThreadRequest) (*Thread, error) {
	thread := &Thread{
		ID:        generateID(),
		CreatedAt: nowUnix(),
		Metadata:  req.Metadata,
	}

	if err := c.threadStore.Create(ctx, thread); err != nil {
		return nil, fmt.Errorf("failed to create thread: %w", err)
	}

	return thread, nil
}

// GetThread gets a thread by ID
func (c *LocalClient) GetThread(ctx context.Context, threadID string) (*Thread, error) {
	return c.threadStore.Get(ctx, threadID)
}

// DeleteThread deletes a thread
func (c *LocalClient) DeleteThread(ctx context.Context, threadID string) error {
	return c.threadStore.Delete(ctx, threadID)
}

// ListThreads lists all threads
func (c *LocalClient) ListThreads(ctx context.Context, req *ListThreadsRequest) (*ListThreadsResponse, error) {
	limit := req.Limit
	if limit <= 0 {
		limit = 20
	}

	threads, hasMore, err := c.threadStore.List(ctx, limit, req.After, req.Before)
	if err != nil {
		return nil, err
	}

	if req.AgentID != "" {
		filtered := make([]Thread, 0, len(threads))
		for _, t := range threads {
			if t.Metadata != nil && t.Metadata["agent_id"] == req.AgentID {
				filtered = append(filtered, t)
			}
		}
		threads = filtered
		hasMore = false
	}

	resp := &ListThreadsResponse{
		Data:    threads,
		HasMore: hasMore,
	}

	if len(threads) > 0 {
		resp.FirstID = threads[0].ID
		resp.LastID = threads[len(threads)-1].ID
	}

	return resp, nil
}

// SendMessage sends a message to a thread
func (c *LocalClient) SendMessage(ctx context.Context, threadID string, req *SendMessageRequest) (*Message, error) {
	thread, err := c.threadStore.Get(ctx, threadID)
	if err != nil {
		return nil, fmt.Errorf("thread not found: %w", err)
	}

	msg := &Message{
		ID:        generateID(),
		ThreadID:  threadID,
		Role:      "user",
		Content:   req.Content,
		Files:     req.Files,
		CreatedAt: nowUnix(),
		Metadata:  req.Metadata,
	}

	if err := c.messageStore.Create(ctx, msg); err != nil {
		return nil, fmt.Errorf("failed to create message: %w", err)
	}

	threadMsgs, _, err := c.messageStore.List(ctx, threadID, 10000, "", "")
	if err != nil {
		return nil, err
	}
	if len(threadMsgs) == 0 {
		return nil, fmt.Errorf("no messages in thread")
	}
	history := messagesToADK(threadMsgs[:len(threadMsgs)-1])
	userContent := threadMsgs[len(threadMsgs)-1].Content

	st := state.NewState(threadID)
	spec := c.resolveAgentSpec(ctx, thread)
	reply, err := runtime.ExecuteTurn(ctx, st, spec, history, userContent, nil)
	if err != nil {
		return nil, fmt.Errorf("agent run: %w", err)
	}
	_ = c.persistGeneratedThreadTitle(ctx, threadID, st.Title)

	assistant := &Message{
		ID:        generateID(),
		ThreadID:  threadID,
		Role:      "assistant",
		Content:   reply,
		CreatedAt: nowUnix(),
	}
	if err := c.messageStore.Create(ctx, assistant); err != nil {
		return nil, fmt.Errorf("failed to persist assistant message: %w", err)
	}

	return assistant, nil
}

// ListMessages lists messages in a thread
func (c *LocalClient) ListMessages(ctx context.Context, threadID string, req *ListMessagesRequest) (*ListMessagesResponse, error) {
	limit := req.Limit
	if limit <= 0 {
		limit = 20
	}

	messages, hasMore, err := c.messageStore.List(ctx, threadID, limit, req.After, req.Before)
	if err != nil {
		return nil, err
	}

	resp := &ListMessagesResponse{
		Data:    messages,
		HasMore: hasMore,
	}

	if len(messages) > 0 {
		resp.FirstID = messages[0].ID
		resp.LastID = messages[len(messages)-1].ID
	}

	return resp, nil
}

// StreamMessage streams assistant output as SSE-compatible events (message_start, content_delta, message_end).
func (c *LocalClient) StreamMessage(ctx context.Context, threadID string, req *SendMessageRequest) (<-chan StreamEvent, error) {
	thread, err := c.threadStore.Get(ctx, threadID)
	if err != nil {
		return nil, fmt.Errorf("thread not found: %w", err)
	}

	msg := &Message{
		ID:        generateID(),
		ThreadID:  threadID,
		Role:      "user",
		Content:   req.Content,
		Files:     req.Files,
		CreatedAt: nowUnix(),
		Metadata:  req.Metadata,
	}
	if err := c.messageStore.Create(ctx, msg); err != nil {
		return nil, fmt.Errorf("failed to create message: %w", err)
	}

	threadMsgs, _, err := c.messageStore.List(ctx, threadID, 10000, "", "")
	if err != nil {
		return nil, err
	}
	history := messagesToADK(threadMsgs[:len(threadMsgs)-1])
	userContent := threadMsgs[len(threadMsgs)-1].Content

	ch := make(chan StreamEvent, 64)
	go func() {
		defer close(ch)
		send := func(ev StreamEvent) bool {
			select {
			case <-ctx.Done():
				return false
			case ch <- ev:
				return true
			}
		}
		startData, _ := json.Marshal(map[string]string{"thread_id": threadID})
		if !send(StreamEvent{Type: sse.MessageStart, Data: startData}) {
			return
		}

		st := state.NewState(threadID)
		spec := c.resolveAgentSpec(ctx, thread)
		reply, runErr := runtime.ExecuteTurn(ctx, st, spec, history, userContent, func(chunk runtime.StreamChunk) error {
			if !send(StreamEvent{Type: chunk.EventType, Data: chunk.Data}) {
				return ctx.Err()
			}
			return nil
		})

		if runErr != nil {
			errData, _ := json.Marshal(map[string]string{"error": runErr.Error()})
			_ = send(StreamEvent{Type: sse.Error, Data: errData, Error: runErr.Error()})
			return
		}
		_ = c.persistGeneratedThreadTitle(context.Background(), threadID, st.Title)
		asst := &Message{
			ID:        generateID(),
			ThreadID:  threadID,
			Role:      "assistant",
			Content:   reply,
			CreatedAt: nowUnix(),
		}
		if err := c.messageStore.Create(context.Background(), asst); err != nil {
			errData, _ := json.Marshal(map[string]string{"error": err.Error()})
			_ = send(StreamEvent{Type: sse.Error, Data: errData, Error: err.Error()})
			return
		}

		endData, _ := json.Marshal(map[string]string{"message_id": asst.ID})
		_ = send(StreamEvent{Type: sse.MessageEnd, Data: endData})
	}()

	return ch, nil
}

// ============================================
// In-Memory Stores (for testing)
// ============================================

// InMemoryThreadStore is an in-memory thread store
type InMemoryThreadStore struct {
	threads map[string]*Thread
}

// NewInMemoryThreadStore creates a new InMemoryThreadStore
func NewInMemoryThreadStore() *InMemoryThreadStore {
	return &InMemoryThreadStore{
		threads: make(map[string]*Thread),
	}
}

func (s *InMemoryThreadStore) Create(ctx context.Context, thread *Thread) error {
	s.threads[thread.ID] = thread
	return nil
}

func (s *InMemoryThreadStore) Get(ctx context.Context, id string) (*Thread, error) {
	thread, ok := s.threads[id]
	if !ok {
		return nil, fmt.Errorf("thread not found: %s", id)
	}
	return thread, nil
}

func (s *InMemoryThreadStore) Delete(ctx context.Context, id string) error {
	delete(s.threads, id)
	return nil
}

func (s *InMemoryThreadStore) List(ctx context.Context, limit int, after, before string) ([]Thread, bool, error) {
	// Simple implementation - return all sorted by created_at
	var threads []Thread
	for _, t := range s.threads {
		threads = append(threads, *t)
	}

	// Sort by created_at descending
	for i := range threads {
		for j := i + 1; j < len(threads); j++ {
			if threads[i].CreatedAt < threads[j].CreatedAt {
				threads[i], threads[j] = threads[j], threads[i]
			}
		}
	}

	hasMore := false
	if limit > 0 && len(threads) > limit {
		threads = threads[:limit]
		hasMore = true
	}

	return threads, hasMore, nil
}

// PatchMetadata merges keys into the thread's metadata map.
func (s *InMemoryThreadStore) PatchMetadata(ctx context.Context, id string, patch map[string]string) error {
	t, ok := s.threads[id]
	if !ok {
		return fmt.Errorf("thread not found: %s", id)
	}
	if t.Metadata == nil {
		t.Metadata = map[string]string{}
	}
	for k, v := range patch {
		t.Metadata[k] = v
	}
	s.threads[id] = t
	return nil
}

// InMemoryMessageStore is an in-memory message store
type InMemoryMessageStore struct {
	messages map[string][]*Message
}

// NewInMemoryMessageStore creates a new InMemoryMessageStore
func NewInMemoryMessageStore() *InMemoryMessageStore {
	return &InMemoryMessageStore{
		messages: make(map[string][]*Message),
	}
}

func (s *InMemoryMessageStore) Create(ctx context.Context, msg *Message) error {
	s.messages[msg.ThreadID] = append(s.messages[msg.ThreadID], msg)
	return nil
}

func (s *InMemoryMessageStore) List(ctx context.Context, threadID string, limit int, after, before string) ([]Message, bool, error) {
	msgs := s.messages[threadID]

	// Sort by created_at ascending
	for i := range msgs {
		for j := i + 1; j < len(msgs); j++ {
			if msgs[i].CreatedAt > msgs[j].CreatedAt {
				msgs[i], msgs[j] = msgs[j], msgs[i]
			}
		}
	}

	hasMore := false
	result := make([]Message, len(msgs))
	for i, m := range msgs {
		result[i] = *m
	}

	if limit > 0 && len(result) > limit {
		result = result[len(result)-limit:]
		hasMore = len(msgs) > limit
	}

	return result, hasMore, nil
}
