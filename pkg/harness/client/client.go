package client

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"lginx/pkg/checkpoint"
	"lginx/pkg/harness/agent"
	"lginx/pkg/harness/memory"
	"lginx/pkg/harness/runtime"
	"lginx/pkg/harness/sse"
	"lginx/pkg/harness/state"
	"lginx/pkg/providers"
	"lginx/pkg/researchgraph"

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

	// PatchThreadMetadata merges keys into thread metadata (e.g. bootstrap_agent_name).
	PatchThreadMetadata(ctx context.Context, threadID string, patch map[string]string) error
}

// ============================================
// Request/Response Types
// ============================================

// CreateThreadRequest is the request to create a thread
type CreateThreadRequest struct {
	Metadata map[string]string `json:"metadata,omitempty"`
}

// UnmarshalJSON accepts metadata as either a JSON object (UI / OpenAPI map) or a JSON string
// whose contents are a serialized JSON object (some Deer/CLI clients use this shape).
func (r *CreateThreadRequest) UnmarshalJSON(data []byte) error {
	var raw struct {
		Metadata json.RawMessage `json:"metadata,omitempty"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	if len(raw.Metadata) == 0 || string(raw.Metadata) == "null" {
		r.Metadata = nil
		return nil
	}
	var m map[string]string
	if err := json.Unmarshal(raw.Metadata, &m); err == nil {
		r.Metadata = m
		return nil
	}
	// Values may be non-strings (numbers/bools/nested JSON); coerce to map[string]string.
	var loose map[string]interface{}
	if err := json.Unmarshal(raw.Metadata, &loose); err == nil && len(loose) > 0 {
		m = make(map[string]string, len(loose))
		for k, v := range loose {
			if v == nil {
				continue
			}
			switch x := v.(type) {
			case string:
				m[k] = x
			case float64:
				if x == float64(int64(x)) {
					m[k] = strconv.FormatInt(int64(x), 10)
				} else {
					m[k] = strconv.FormatFloat(x, 'g', -1, 64)
				}
			case bool:
				m[k] = strconv.FormatBool(x)
			default:
				b, err := json.Marshal(x)
				if err != nil {
					m[k] = fmt.Sprint(x)
				} else {
					m[k] = string(b)
				}
			}
		}
		if len(m) > 0 {
			r.Metadata = m
			return nil
		}
	}
	var s string
	if err := json.Unmarshal(raw.Metadata, &s); err != nil {
		return fmt.Errorf("metadata must be object or JSON string: %w", err)
	}
	if s == "" {
		r.Metadata = nil
		return nil
	}
	if err := json.Unmarshal([]byte(s), &m); err != nil || m == nil {
		r.Metadata = map[string]string{"_metadata": s}
		return nil
	}
	r.Metadata = m
	return nil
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
	// ParentThreadID filters threads where metadata["parent_thread_id"] matches (subagent threads).
	ParentThreadID string `json:"parent_thread_id,omitempty"`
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

// ManagedModelConfig is resolved from UI-managed model entries (metadata["model"] = Deer name).
type ManagedModelConfig struct {
	Provider string
	APIKey   string
	BaseURL  string
	Model    string
}

// ManagedModelLookup resolves a Deer /models list name (e.g. lgx-<uuid>) to API credentials.
// Return (nil, nil) when the name is not a managed id and the caller should keep the spec as-is.
// Return an error when the name is managed but missing or invalid.
type ManagedModelLookup func(ctx context.Context, deerModelName string) (*ManagedModelConfig, error)

// LocalClient is a local in-process implementation of DeerFlowClient
type LocalClient struct {
	threadStore        ThreadStore
	messageStore       MessageStore
	agentSpec          *agent.AgentSpec
	agentSpecResolver  AgentSpecResolver
	managedModelLookup ManagedModelLookup
	memory             *memory.Manager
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
	// DeleteByThread removes all messages for a thread (call before deleting the thread).
	DeleteByThread(ctx context.Context, threadID string) error
}

// NewLocalClient creates a new LocalClient with default agent spec (model from env).
func mergeMetaIntoState(st *state.State, thread *Thread, msgMeta map[string]string) {
	if st.Extra == nil {
		st.Extra = make(map[string]interface{})
	}
	if thread != nil && thread.Metadata != nil {
		for k, v := range thread.Metadata {
			st.Extra[k] = v
		}
		if thread.Metadata["thread_type"] == "subagent" {
			st.Extra["is_subagent"] = true
		}
	}
	for k, v := range msgMeta {
		st.Extra[k] = v
	}
}

// mergePresentedArtifactsAfterTurn persists virtual artifact paths from present_files into the assistant message.
func mergePresentedArtifactsAfterTurn(st *state.State, m *Message) {
	if st == nil || m == nil || len(st.Artifacts) == 0 {
		return
	}
	seen := make(map[string]struct{}, len(m.Files)+len(st.Artifacts))
	out := append([]string(nil), m.Files...)
	for _, f := range out {
		f = strings.TrimSpace(f)
		if f == "" {
			continue
		}
		seen[f] = struct{}{}
	}
	for _, a := range st.Artifacts {
		a = strings.TrimSpace(a)
		if a == "" {
			continue
		}
		if _, ok := seen[a]; ok {
			continue
		}
		seen[a] = struct{}{}
		out = append(out, a)
	}
	m.Files = out
}

// PatchThreadMetadata merges patch into thread metadata.
func (c *LocalClient) PatchThreadMetadata(ctx context.Context, threadID string, patch map[string]string) error {
	if c.threadStore == nil {
		return fmt.Errorf("thread store not configured")
	}
	return c.threadStore.PatchMetadata(ctx, threadID, patch)
}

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

// NewLocalClientWithAgentResolverAndMemory is like NewLocalClientWithAgentAndResolver but enables MemoryMiddleware extraction when mem is non-nil.
func NewLocalClientWithAgentResolverAndMemory(threadStore ThreadStore, messageStore MessageStore, spec *agent.AgentSpec, resolver AgentSpecResolver, mem *memory.Manager) *LocalClient {
	return &LocalClient{
		threadStore:       threadStore,
		messageStore:      messageStore,
		agentSpec:         spec,
		agentSpecResolver: resolver,
		memory:            mem,
	}
}

// SetManagedModelLookup registers resolver for metadata["model"] (Deer model name, e.g. lgx-…).
func (c *LocalClient) SetManagedModelLookup(fn ManagedModelLookup) {
	c.managedModelLookup = fn
}

func cloneAgentSpec(s *agent.AgentSpec) *agent.AgentSpec {
	if s == nil {
		return nil
	}
	out := *s
	if len(s.ToolNames) > 0 {
		out.ToolNames = append([]string(nil), s.ToolNames...)
	}
	if len(s.MCPServers) > 0 {
		out.MCPServers = append([]agent.MCPServerConfig(nil), s.MCPServers...)
	}
	if len(s.Tags) > 0 {
		out.Tags = append([]string(nil), s.Tags...)
	}
	if len(s.Skills) > 0 {
		out.Skills = append([]agent.AgentSkillSpec(nil), s.Skills...)
	}
	if s.ThinkingEnabled != nil {
		v := *s.ThinkingEnabled
		out.ThinkingEnabled = &v
	}
	if s.PlanMode != nil {
		v := *s.PlanMode
		out.PlanMode = &v
	}
	if s.SubagentEnabled != nil {
		v := *s.SubagentEnabled
		out.SubagentEnabled = &v
	}
	if s.MaxConcurrentSubagents != nil {
		v := *s.MaxConcurrentSubagents
		out.MaxConcurrentSubagents = &v
	}
	if s.ReasoningEffort != nil {
		v := *s.ReasoningEffort
		out.ReasoningEffort = &v
	}
	if s.DeerMode != nil {
		v := *s.DeerMode
		out.DeerMode = &v
	}
	return &out
}

// modelNameForManagedLookup resolves Deer managed model id (lgx-…) in priority:
// message metadata → thread metadata → agent model_config.model_name.
func (c *LocalClient) modelNameForManagedLookup(thread *Thread, req *SendMessageRequest, spec *agent.AgentSpec) string {
	if req != nil && req.Metadata != nil {
		if v := strings.TrimSpace(req.Metadata["model"]); v != "" {
			return v
		}
	}
	if thread != nil && thread.Metadata != nil {
		if v := strings.TrimSpace(thread.Metadata["model"]); v != "" {
			return v
		}
	}
	if spec != nil {
		if v := strings.TrimSpace(spec.Model.ModelName); v != "" && strings.HasPrefix(v, "lgx-") {
			return v
		}
	}
	return ""
}

func (c *LocalClient) specForTurn(ctx context.Context, thread *Thread, req *SendMessageRequest) (*agent.AgentSpec, error) {
	base := c.resolveAgentSpec(ctx, thread)
	resolved := runtime.ResolveSpec(base)
	spec := cloneAgentSpec(resolved)
	if spec == nil {
		return nil, fmt.Errorf("agent spec clone failed")
	}
	name := c.modelNameForManagedLookup(thread, req, spec)
	if name == "" || c.managedModelLookup == nil {
		return spec, nil
	}
	cfg, err := c.managedModelLookup(ctx, name)
	if err != nil {
		return nil, err
	}
	if cfg == nil {
		return spec, nil
	}
	spec.Model.Provider = cfg.Provider
	spec.Model.APIKey = cfg.APIKey
	spec.Model.BaseURL = cfg.BaseURL
	spec.Model.ModelName = cfg.Model
	return spec, nil
}

var placeholderThreadTitlePatterns = []*regexp.Regexp{
	regexp.MustCompile(`^会话\s*\d+$`),
	regexp.MustCompile(`^Session\s*\d+$`),
	regexp.MustCompile(`^Chat\s*\d+$`),
}

// isPlaceholderThreadTitle is true for UI default titles that should be replaced
// after the first user turn generates a real title.
func isPlaceholderThreadTitle(title string) bool {
	t := strings.TrimSpace(title)
	if t == "" {
		return true
	}
	switch t {
	case "新会话", "通用会话", "新聊天", "项目对话", "Untitled", "New chat":
		return true
	}
	for _, re := range placeholderThreadTitlePatterns {
		if re.MatchString(t) {
			return true
		}
	}
	return false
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
		if existing := strings.TrimSpace(t.Metadata["title"]); existing != "" && !isPlaceholderThreadTitle(existing) {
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

func messagesToSchema(msgs []Message) []*schema.Message {
	out := make([]*schema.Message, 0, len(msgs))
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
	if c.messageStore != nil {
		_ = c.messageStore.DeleteByThread(ctx, threadID)
	}
	if err := c.threadStore.Delete(ctx, threadID); err != nil {
		return err
	}
	_ = checkpoint.ForgetThread(ctx, threadID)
	return nil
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

	if req.ParentThreadID != "" {
		filtered := make([]Thread, 0, len(threads))
		for _, t := range threads {
			if t.Metadata != nil && t.Metadata["parent_thread_id"] == req.ParentThreadID {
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
	if c.memory != nil {
		if st.Extra == nil {
			st.Extra = make(map[string]interface{})
		}
		st.Extra["lginx_memory_manager"] = c.memory
	}
	mergeMetaIntoState(st, thread, req.Metadata)
	spec, err := c.specForTurn(ctx, thread, req)
	if err != nil {
		return nil, err
	}
	mode := agent.ResolveExecutionMode(spec, thread.Metadata, req.Metadata)
	if mode == agent.ExecutionResearch {
		return c.sendResearchMessage(ctx, threadID, thread, threadMsgs, req.Metadata)
	}

	attachTurnUserFilesToState(st, threadMsgs)

	var subNotes strings.Builder
	subCleanup := runSubagentBridge(ctx, threadID, func(typ string, payload json.RawMessage) bool {
		subagentEventPlainAppend(&subNotes, typ, payload)
		return true
	})
	defer subCleanup()

	reply, err := runtime.ExecuteTurn(ctx, st, spec, history, userContent, nil)
	if err != nil {
		return nil, fmt.Errorf("agent run: %w", err)
	}
	if subNotes.Len() > 0 {
		reply = reply + subNotes.String()
	}
	_ = c.persistGeneratedThreadTitle(ctx, threadID, st.Title)

	assistant := &Message{
		ID:        generateID(),
		ThreadID:  threadID,
		Role:      "assistant",
		Content:   reply,
		CreatedAt: nowUnix(),
	}
	mergePresentedArtifactsAfterTurn(st, assistant)
	if err := c.messageStore.Create(ctx, assistant); err != nil {
		return nil, fmt.Errorf("failed to persist assistant message: %w", err)
	}

	return assistant, nil
}

func researchFeedback(meta map[string]string) string {
	if meta == nil {
		return ""
	}
	return strings.TrimSpace(meta["interrupt_feedback"])
}

func autoAcceptPlan(meta map[string]string) bool {
	if meta == nil {
		return false
	}
	v := strings.ToLower(strings.TrimSpace(meta["auto_accept_plan"]))
	return v == "1" || v == "true" || v == "yes"
}

func parseMetaInt(meta map[string]string, key string, def int) int {
	if meta == nil {
		return def
	}
	n, err := strconv.Atoi(strings.TrimSpace(meta[key]))
	if err != nil {
		return def
	}
	return n
}

func (c *LocalClient) sendResearchMessage(ctx context.Context, threadID string, thread *Thread, threadMsgs []Message, meta map[string]string) (*Message, error) {
	_ = thread
	fb := researchFeedback(meta)
	if fb == "" {
		if err := checkpoint.ResetResearchCheckpoint(ctx, threadID); err != nil {
			return nil, err
		}
	}
	cm, err := providers.NewChatModelFromEnv(ctx)
	if err != nil {
		return nil, fmt.Errorf("research model: %w", err)
	}
	var subNotes strings.Builder
	subCleanup := runSubagentBridge(ctx, threadID, func(typ string, payload json.RawMessage) bool {
		subagentEventPlainAppend(&subNotes, typ, payload)
		return true
	})
	defer subCleanup()

	res, err := researchgraph.Run(ctx, cm, researchgraph.Params{
		ThreadID:          threadID,
		Messages:          messagesToSchema(threadMsgs),
		InterruptFeedback: fb,
		AutoAcceptedPlan:  autoAcceptPlan(meta),
		MaxPlanIterations:   parseMetaInt(meta, "max_plan_iterations", 3),
		MaxStepNum:          parseMetaInt(meta, "max_step_num", 8),
	})
	if err != nil {
		return nil, fmt.Errorf("research run: %w", err)
	}

	if res.Interrupted {
		body := "需要确认研究计划。请在前端选择「编辑计划」或「开始执行」。"
		if subNotes.Len() > 0 {
			body = body + subNotes.String()
		}
		assistant := &Message{
			ID:        generateID(),
			ThreadID:  threadID,
			Role:      "assistant",
			Content:   body,
			CreatedAt: nowUnix(),
			Metadata:  map[string]string{"finish_reason": "interrupt"},
		}
		if err := c.messageStore.Create(ctx, assistant); err != nil {
			return nil, fmt.Errorf("failed to persist assistant message: %w", err)
		}
		return assistant, nil
	}
	replyBody := res.Reply
	if subNotes.Len() > 0 {
		replyBody = replyBody + subNotes.String()
	}
	assistant := &Message{
		ID:        generateID(),
		ThreadID:  threadID,
		Role:      "assistant",
		Content:   replyBody,
		CreatedAt: nowUnix(),
	}
	if err := c.messageStore.Create(ctx, assistant); err != nil {
		return nil, fmt.Errorf("failed to persist assistant message: %w", err)
	}
	return assistant, nil
}

func (c *LocalClient) streamResearchTurn(ctx context.Context, threadID string, thread *Thread, threadMsgs []Message, req *SendMessageRequest, send func(StreamEvent) bool) {
	_ = thread
	meta := req.Metadata
	fb := researchFeedback(meta)
	if fb == "" {
		if err := checkpoint.ResetResearchCheckpoint(ctx, threadID); err != nil {
			errData, _ := json.Marshal(map[string]string{"error": err.Error()})
			_ = send(StreamEvent{Type: sse.Error, Data: errData, Error: err.Error()})
			return
		}
	}
	cm, err := providers.NewChatModelFromEnv(ctx)
	if err != nil {
		errData, _ := json.Marshal(map[string]string{"error": err.Error()})
		_ = send(StreamEvent{Type: sse.Error, Data: errData, Error: err.Error()})
		return
	}
	subCleanup := runSubagentBridge(ctx, threadID, func(typ string, payload json.RawMessage) bool {
		return send(StreamEvent{Type: typ, Data: payload})
	})
	defer subCleanup()

	res, err := researchgraph.Run(ctx, cm, researchgraph.Params{
		ThreadID:          threadID,
		Messages:          messagesToSchema(threadMsgs),
		InterruptFeedback: fb,
		AutoAcceptedPlan:  autoAcceptPlan(meta),
		MaxPlanIterations: parseMetaInt(meta, "max_plan_iterations", 3),
		MaxStepNum:        parseMetaInt(meta, "max_step_num", 8),
	})
	if err != nil {
		errData, _ := json.Marshal(map[string]string{"error": err.Error()})
		_ = send(StreamEvent{Type: sse.Error, Data: errData, Error: err.Error()})
		return
	}
	if res.Interrupted {
		payload := map[string]any{
			"thread_id":     threadID,
			"finish_reason": "interrupt",
			"options": []map[string]any{
				{"text": "编辑计划", "value": researchgraph.EditPlan},
				{"text": "开始执行", "value": researchgraph.AcceptPlan},
			},
		}
		b, _ := json.Marshal(payload)
		if !send(StreamEvent{Type: sse.Interrupt, Data: b}) {
			return
		}
		asst := &Message{
			ID:        generateID(),
			ThreadID:  threadID,
			Role:      "assistant",
			Content:   "需要确认研究计划。请在前端选择「编辑计划」或「开始执行」。",
			CreatedAt: nowUnix(),
			Metadata:  map[string]string{"finish_reason": "interrupt"},
		}
		if err := c.messageStore.Create(context.Background(), asst); err != nil {
			errData, _ := json.Marshal(map[string]string{"error": err.Error()})
			_ = send(StreamEvent{Type: sse.Error, Data: errData, Error: err.Error()})
			return
		}
		endData, _ := json.Marshal(map[string]string{"message_id": asst.ID})
		_ = send(StreamEvent{Type: sse.MessageEnd, Data: endData})
		return
	}
	if res.Reply != "" {
		delta, _ := json.Marshal(map[string]string{"delta": res.Reply})
		if !send(StreamEvent{Type: sse.ContentDelta, Data: delta}) {
			return
		}
	}
	asst := &Message{
		ID:        generateID(),
		ThreadID:  threadID,
		Role:      "assistant",
		Content:   res.Reply,
		CreatedAt: nowUnix(),
	}
	if err := c.messageStore.Create(context.Background(), asst); err != nil {
		errData, _ := json.Marshal(map[string]string{"error": err.Error()})
		_ = send(StreamEvent{Type: sse.Error, Data: errData, Error: err.Error()})
		return
	}
	endData, _ := json.Marshal(map[string]string{"message_id": asst.ID})
	_ = send(StreamEvent{Type: sse.MessageEnd, Data: endData})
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
		if c.memory != nil {
			if st.Extra == nil {
				st.Extra = make(map[string]interface{})
			}
			st.Extra["lginx_memory_manager"] = c.memory
		}
		mergeMetaIntoState(st, thread, req.Metadata)
		attachTurnUserFilesToState(st, threadMsgs)
		spec, specErr := c.specForTurn(ctx, thread, req)
		if specErr != nil {
			errData, _ := json.Marshal(map[string]string{"error": specErr.Error()})
			_ = send(StreamEvent{Type: sse.Error, Data: errData, Error: specErr.Error()})
			return
		}
		mode := agent.ResolveExecutionMode(spec, thread.Metadata, req.Metadata)
		if mode == agent.ExecutionResearch {
			c.streamResearchTurn(ctx, threadID, thread, threadMsgs, req, send)
			return
		}

		subCleanup := runSubagentBridge(ctx, threadID, func(typ string, payload json.RawMessage) bool {
			return send(StreamEvent{Type: typ, Data: payload})
		})
		defer subCleanup()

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
		mergePresentedArtifactsAfterTurn(st, asst)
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
	mu      sync.RWMutex
	threads map[string]*Thread
}

// NewInMemoryThreadStore creates a new InMemoryThreadStore
func NewInMemoryThreadStore() *InMemoryThreadStore {
	return &InMemoryThreadStore{
		threads: make(map[string]*Thread),
	}
}

func (s *InMemoryThreadStore) Create(ctx context.Context, thread *Thread) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.threads[thread.ID] = thread
	return nil
}

func (s *InMemoryThreadStore) Get(ctx context.Context, id string) (*Thread, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	thread, ok := s.threads[id]
	if !ok {
		return nil, fmt.Errorf("thread not found: %s", id)
	}
	return thread, nil
}

func (s *InMemoryThreadStore) Delete(ctx context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.threads, id)
	return nil
}

func (s *InMemoryThreadStore) List(ctx context.Context, limit int, after, before string) ([]Thread, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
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
	s.mu.Lock()
	defer s.mu.Unlock()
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
	mu       sync.Mutex
	messages map[string][]*Message
}

// NewInMemoryMessageStore creates a new InMemoryMessageStore
func NewInMemoryMessageStore() *InMemoryMessageStore {
	return &InMemoryMessageStore{
		messages: make(map[string][]*Message),
	}
}

func (s *InMemoryMessageStore) Create(ctx context.Context, msg *Message) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.messages[msg.ThreadID] = append(s.messages[msg.ThreadID], msg)
	return nil
}

func (s *InMemoryMessageStore) DeleteByThread(ctx context.Context, threadID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.messages, threadID)
	return nil
}

func (s *InMemoryMessageStore) List(ctx context.Context, threadID string, limit int, after, before string) ([]Message, bool, error) {
	s.mu.Lock()
	src := s.messages[threadID]
	msgs := make([]*Message, len(src))
	copy(msgs, src)
	s.mu.Unlock()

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
