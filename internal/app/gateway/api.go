package gateway

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"sync"
	"time"

	"lginx/agents/father"
	"lginx/pkg/harness/agent"
	"lginx/pkg/harness/client"
	"lginx/pkg/clawhub"
	"lginx/pkg/harness/memory"
	"lginx/pkg/harness/runtime"
	"lginx/pkg/harness/state"
	"lginx/pkg/models"
	"lginx/pkg/skillhub"
)

// ============================================
// Gateway Server
// ============================================

// Server is the Gateway API server
type Server struct {
	client    client.DeerFlowClient
	father    *father.FatherAgent
	hub       *skillhub.SkillHub
	claw      *clawhub.Client
	mux       *http.ServeMux
	dataDir   string
	skillsDir string
	models    *ModelsRegistry
	memory    *memory.Manager
	projects  *ProjectStore
}

// NewServer creates a new Gateway API server. father/hub may be nil (agent/skill routes return 503).
// claw may be nil; marketplace HTTP routes return 503 when unset.
// dataDir/skillsDir back Deer-compatible uploads/artifacts routes; memory may be nil (memory endpoints return empty facts).
func NewServer(c client.DeerFlowClient, father *father.FatherAgent, hub *skillhub.SkillHub, claw *clawhub.Client, dataDir, skillsDir string, mem *memory.Manager) *Server {
	s := &Server{
		client:    c,
		father:    father,
		hub:       hub,
		claw:      claw,
		mux:       http.NewServeMux(),
		dataDir:   dataDir,
		skillsDir: skillsDir,
		models:    NewModelsRegistry(dataDir),
		memory:    mem,
		projects:  NewProjectStore(filepath.Join(dataDir, "projects.json"), models.DB),
	}
	s.registerRoutes()
	s.registerDeerRoutes()
	return s
}

// registerRoutes registers all API routes
func (s *Server) registerRoutes() {
	// Thread endpoints
	s.mux.HandleFunc("POST /v1/threads", s.handleCreateThread)
	s.mux.HandleFunc("PATCH /v1/threads/{thread_id}", s.handlePatchThread)
	s.mux.HandleFunc("GET /v1/threads/{thread_id}", s.handleGetThread)
	s.mux.HandleFunc("DELETE /v1/threads/{thread_id}", s.handleDeleteThread)
	s.mux.HandleFunc("GET /v1/threads", s.handleListThreads)

	// Message endpoints
	s.mux.HandleFunc("POST /v1/threads/{thread_id}/messages", s.handleSendMessage)
	s.mux.HandleFunc("GET /v1/threads/{thread_id}/messages", s.handleListMessages)

	// Streaming endpoint
	s.mux.HandleFunc("POST /v1/threads/{thread_id}/messages/stream", s.handleStreamMessage)

	// Agents (specific paths before /v1/agents/{id})
	s.mux.HandleFunc("GET /v1/workspace/father-agent", s.handleFatherAgentInfo)
	s.mux.HandleFunc("GET /v1/agents/check", s.handleAgentNameCheck)
	s.mux.HandleFunc("GET /v1/agents", s.handleListAgents)
	s.mux.HandleFunc("POST /v1/agents", s.handleCreateAgent)
	s.mux.HandleFunc("GET /v1/agents/{id}/files", s.handleListAgentBundleFiles)
	s.mux.HandleFunc("POST /v1/agents/{id}/files", s.handlePostAgentBundleFileJSON)
	s.mux.HandleFunc("POST /v1/agents/{id}/directories", s.handleCreateAgentBundleDir)
	s.mux.HandleFunc("GET /v1/agents/{id}/file", s.handleReadAgentBundleFile)
	s.mux.HandleFunc("PUT /v1/agents/{id}/file", s.handleWriteAgentBundleFile)
	s.mux.HandleFunc("DELETE /v1/agents/{id}/file", s.handleDeleteAgentBundleFile)
	s.mux.HandleFunc("POST /v1/agents/{id}/skills", s.handleAddAgentSkill)
	s.mux.HandleFunc("DELETE /v1/agents/{id}/skills/{skillId}", s.handleRemoveAgentSkill)
	s.mux.HandleFunc("GET /v1/agents/{id}", s.handleGetAgent)
	s.mux.HandleFunc("PUT /v1/agents/{id}", s.handleUpdateAgent)
	s.mux.HandleFunc("DELETE /v1/agents/{id}", s.handleDeleteAgent)

	// Skills (specific paths before /v1/skills/{id})
	s.mux.HandleFunc("POST /v1/skills/install/git", s.handleInstallSkillGit)
	s.mux.HandleFunc("GET /v1/skills/market/explore", s.handleSkillsMarketExplore)
	s.mux.HandleFunc("GET /v1/skills/market/search", s.handleSkillsMarketSearch)
	s.mux.HandleFunc("POST /v1/skills/market/install", s.handleSkillsMarketInstall)
	s.mux.HandleFunc("GET /v1/skills", s.handleListSkills)
	s.mux.HandleFunc("PATCH /v1/skills/{id}", s.handlePatchSkill)
	s.mux.HandleFunc("PUT /v1/skills/{id}", s.handlePatchSkill)
	s.mux.HandleFunc("DELETE /v1/skills/{id}", s.handleDeleteSkill)
	s.mux.HandleFunc("GET /v1/skills/{id}", s.handleGetSkill)
	s.mux.HandleFunc("POST /v1/skills/{id}/copy/{agentId}", s.handleCopySkillToAgent)

	// Model providers (Memoh-style CRUD; merges into Deer GET /models as lgx-{uuid})
	s.mux.HandleFunc("POST /v1/model-providers/{provider_id}/test", s.handleTestModelProvider)
	s.mux.HandleFunc("POST /v1/model-providers/{provider_id}/import-models", s.handleImportProviderModels)
	s.mux.HandleFunc("POST /v1/model-providers/{provider_id}/models", s.handleCreateProviderModel)
	s.mux.HandleFunc("PATCH /v1/model-providers/{provider_id}/models/{mm_id}", s.handlePatchProviderModel)
	s.mux.HandleFunc("DELETE /v1/model-providers/{provider_id}/models/{mm_id}", s.handleDeleteProviderModel)
	s.mux.HandleFunc("GET /v1/model-providers/{provider_id}", s.handleGetModelProvider)
	s.mux.HandleFunc("PATCH /v1/model-providers/{provider_id}", s.handlePatchModelProvider)
	s.mux.HandleFunc("DELETE /v1/model-providers/{provider_id}", s.handleDeleteModelProvider)
	s.mux.HandleFunc("GET /v1/model-providers", s.handleListModelProviders)
	s.mux.HandleFunc("POST /v1/model-providers", s.handleCreateModelProvider)

	// Projects (workspace UI); register /workspace and /order before /{id}
	s.mux.HandleFunc("GET /v1/projects/workspace", s.handleGetProjectsWorkspace)
	s.mux.HandleFunc("PUT /v1/projects/workspace", s.handlePutProjectsWorkspace)
	s.mux.HandleFunc("PUT /v1/projects/order", s.handlePutProjectsOrder)
	s.mux.HandleFunc("POST /v1/projects", s.handlePostProject)
	s.mux.HandleFunc("GET /v1/projects/{id}/uploads", s.handleGetProjectUploads)
	s.mux.HandleFunc("GET /v1/projects/{id}/works", s.handleGetProjectWorks)
	s.mux.HandleFunc("GET /v1/projects/{id}", s.handleGetProject)
	s.mux.HandleFunc("PATCH /v1/projects/{id}", s.handlePatchProject)
	s.mux.HandleFunc("DELETE /v1/projects/{id}", s.handleDeleteProject)
}

// ServeHTTP implements http.Handler
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

// ============================================
// Thread Handlers
// ============================================

func (s *Server) handleCreateThread(w http.ResponseWriter, r *http.Request) {
	var req client.CreateThreadRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	thread, err := s.client.CreateThread(r.Context(), &req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	sendJSON(w, thread)
}

func (s *Server) handleGetThread(w http.ResponseWriter, r *http.Request) {
	threadID := r.PathValue("thread_id")

	thread, err := s.client.GetThread(r.Context(), threadID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	sendJSON(w, thread)
}

func (s *Server) handleDeleteThread(w http.ResponseWriter, r *http.Request) {
	threadID := r.PathValue("thread_id")

	if err := s.client.DeleteThread(r.Context(), threadID); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleListThreads(w http.ResponseWriter, r *http.Request) {
	req := &client.ListThreadsRequest{
		Limit:            parseIntQuery(r, "limit", 20),
		After:            r.URL.Query().Get("after"),
		Before:           r.URL.Query().Get("before"),
		AgentID:          r.URL.Query().Get("agent_id"),
		ParentThreadID:   r.URL.Query().Get("parent_thread_id"),
	}

	resp, err := s.client.ListThreads(r.Context(), req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	sendJSON(w, resp)
}

// ============================================
// Message Handlers
// ============================================

func (s *Server) handleSendMessage(w http.ResponseWriter, r *http.Request) {
	threadID := r.PathValue("thread_id")

	var req client.SendMessageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	msg, err := s.client.SendMessage(r.Context(), threadID, &req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	sendJSON(w, msg)
}

func (s *Server) handleListMessages(w http.ResponseWriter, r *http.Request) {
	threadID := r.PathValue("thread_id")

	req := &client.ListMessagesRequest{
		Limit:  parseIntQuery(r, "limit", 20),
		After:  r.URL.Query().Get("after"),
		Before: r.URL.Query().Get("before"),
	}

	resp, err := s.client.ListMessages(r.Context(), threadID, req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	sendJSON(w, resp)
}

func (s *Server) handleStreamMessage(w http.ResponseWriter, r *http.Request) {
	threadID := r.PathValue("thread_id")

	var req client.SendMessageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Set SSE headers
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	events, err := s.client.StreamMessage(r.Context(), threadID, &req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Stream events
	for event := range events {
		data, _ := json.Marshal(event)
		writeSSE(w, "event", string(data))
		if flusher, ok := w.(http.Flusher); ok {
			flusher.Flush()
		}
	}
}

// ============================================
// Helpers
// ============================================

func sendJSON(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func writeSSE(w http.ResponseWriter, event string, data string) {
	if event != "" {
		w.Write([]byte("event: " + event + "\n"))
	}
	w.Write([]byte("data: " + data + "\n\n"))
}

func parseIntQuery(r *http.Request, key string, defaultValue int) int {
	if v := r.URL.Query().Get(key); v != "" {
		if i, err := parseInt(v); err == nil {
			return i
		}
	}
	return defaultValue
}

func parseInt(s string) (int, error) {
	var result int
	_, err := fmt.Sscanf(s, "%d", &result)
	return result, err
}

// ============================================
// Agent Execution Integration
// ============================================

// AgentExecutor executes one turn through the same runtime path as LocalClient.
type AgentExecutor struct {
	AgentSpec *agent.AgentSpec
}

// NewAgentExecutor creates a new AgentExecutor (uses default spec when AgentSpec is nil).
func NewAgentExecutor() *AgentExecutor {
	return &AgentExecutor{}
}

// Execute runs middleware + agent for a single user message without prior history.
func (e *AgentExecutor) Execute(ctx context.Context, threadID string, input string) (string, error) {
	s := state.NewState(threadID)
	return runtime.ExecuteTurn(ctx, s, e.AgentSpec, nil, input, nil)
}

// ============================================
// SSE Broadcaster
// ============================================

// SSEBroadcaster broadcasts SSE events to multiple clients
type SSEBroadcaster struct {
	clients map[chan<- client.StreamEvent]bool
	mu      sync.RWMutex
}

// NewSSEBroadcaster creates a new SSEBroadcaster
func NewSSEBroadcaster() *SSEBroadcaster {
	return &SSEBroadcaster{
		clients: make(map[chan<- client.StreamEvent]bool),
	}
}

// Register registers a new client
func (b *SSEBroadcaster) Register(ch chan<- client.StreamEvent) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.clients[ch] = true
}

// Unregister unregisters a client
func (b *SSEBroadcaster) Unregister(ch chan<- client.StreamEvent) {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.clients, ch)
	close(ch)
}

// Broadcast broadcasts an event to all clients
func (b *SSEBroadcaster) Broadcast(event client.StreamEvent) {
	b.mu.RLock()
	defer b.mu.RUnlock()

	for ch := range b.clients {
		select {
		case ch <- event:
		default:
			// Don't block if client is not ready
		}
	}
}

// ============================================
// HTTP Server Helper
// ============================================

// Start starts the HTTP server
func Start(addr string, handler http.Handler) (*http.Server, error) {
	srv := &http.Server{
		Addr:         addr,
		Handler:      handler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			panic(err)
		}
	}()

	return srv, nil
}

// Shutdown shuts down the HTTP server
func Shutdown(ctx context.Context, srv *http.Server) error {
	return srv.Shutdown(ctx)
}
