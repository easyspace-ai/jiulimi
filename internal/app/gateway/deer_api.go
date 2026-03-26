package gateway

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"lginx/pkg/config"
	"lginx/pkg/harness/sandbox"
)

// NoopMemoryLLM satisfies memory.LLMClient when extraction is unused.
type NoopMemoryLLM struct{}

func (NoopMemoryLLM) Complete(_ context.Context, _ string) (string, error) {
	return "", nil
}

// --- Deer memory JSON shapes (deer-flow memory router) ---

type deerMemoryContextSection struct {
	Summary   string `json:"summary"`
	UpdatedAt string `json:"updatedAt"`
}

type deerUserContext struct {
	WorkContext      deerMemoryContextSection `json:"workContext"`
	PersonalContext  deerMemoryContextSection `json:"personalContext"`
	TopOfMind        deerMemoryContextSection `json:"topOfMind"`
}

type deerHistoryContext struct {
	RecentMonths       deerMemoryContextSection `json:"recentMonths"`
	EarlierContext     deerMemoryContextSection `json:"earlierContext"`
	LongTermBackground deerMemoryContextSection `json:"longTermBackground"`
}

type deerFact struct {
	ID         string  `json:"id"`
	Content    string  `json:"content"`
	Category   string  `json:"category"`
	Confidence float64 `json:"confidence"`
	CreatedAt  string  `json:"createdAt"`
	Source     string  `json:"source"`
}

type deerMemoryResponse struct {
	Version     string             `json:"version"`
	LastUpdated string             `json:"lastUpdated"`
	User        deerUserContext    `json:"user"`
	History     deerHistoryContext `json:"history"`
	Facts       []deerFact         `json:"facts"`
}

type deerMemoryConfigResponse struct {
	Enabled                 bool   `json:"enabled"`
	StoragePath             string `json:"storage_path"`
	DebounceSeconds         int    `json:"debounce_seconds"`
	MaxFacts                int    `json:"max_facts"`
	FactConfidenceThreshold float64 `json:"fact_confidence_threshold"`
	InjectionEnabled        bool   `json:"injection_enabled"`
	MaxInjectionTokens      int    `json:"max_injection_tokens"`
}

type deerMemoryStatusResponse struct {
	Config deerMemoryConfigResponse `json:"config"`
	Data   deerMemoryResponse       `json:"data"`
}

// --- MCP (subset of Deer) ---

type deerMcpOAuth struct {
	Enabled bool `json:"enabled"`
}

type deerMcpServer struct {
	Enabled     bool              `json:"enabled"`
	Type        string            `json:"type"`
	Command     *string           `json:"command"`
	Args        []string          `json:"args"`
	Env         map[string]string `json:"env"`
	URL         *string           `json:"url"`
	Headers     map[string]string `json:"headers"`
	OAuth       *deerMcpOAuth     `json:"oauth"`
	Description string            `json:"description"`
}

type deerMcpConfig struct {
	MCPServers map[string]deerMcpServer `json:"mcp_servers"`
}

type deerSuggestionsResponse struct {
	Suggestions []string `json:"suggestions"`
}

func memoryConfigFromEnv(dataDir string) deerMemoryConfigResponse {
	enabled := strings.TrimSpace(os.Getenv("LGINX_MEMORY_ENABLED")) == "1" ||
		strings.TrimSpace(os.Getenv("LGINX_MEMORY_ENABLED")) == "true"
	path := filepath.Join(dataDir, "memory")
	return deerMemoryConfigResponse{
		Enabled:                 enabled,
		StoragePath:             path,
		DebounceSeconds:         30,
		MaxFacts:                100,
		FactConfidenceThreshold: 0.7,
		InjectionEnabled:        enabled,
		MaxInjectionTokens:      2000,
	}
}

func (s *Server) emptyDeerMemory() deerMemoryResponse {
	return deerMemoryResponse{
		Version:     "1.0",
		LastUpdated: "",
		User: deerUserContext{
			WorkContext:      deerMemoryContextSection{},
			PersonalContext:  deerMemoryContextSection{},
			TopOfMind:        deerMemoryContextSection{},
		},
		History: deerHistoryContext{
			RecentMonths:       deerMemoryContextSection{},
			EarlierContext:     deerMemoryContextSection{},
			LongTermBackground: deerMemoryContextSection{},
		},
		Facts: []deerFact{},
	}
}

func (s *Server) deerMemoryData() deerMemoryResponse {
	out := s.emptyDeerMemory()
	if s.memory == nil {
		return out
	}
	entries := s.memory.List()
	facts := make([]deerFact, 0, len(entries))
	for _, e := range entries {
		content := strings.TrimSpace(e.Summary)
		if e.Detail != "" {
			if content != "" {
				content += "\n"
			}
			content += strings.TrimSpace(e.Detail)
		}
		facts = append(facts, deerFact{
			ID:         e.ID,
			Content:    content,
			Category:   string(e.Type),
			Confidence: 0.8,
			CreatedAt:  e.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
			Source:     e.SessionID,
		})
	}
	out.Facts = facts
	if len(facts) > 0 {
		out.LastUpdated = facts[len(facts)-1].CreatedAt
	}
	return out
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{
		"status":  "healthy",
		"service": "lginx-gateway",
	})
}

func (s *Server) handleListModels(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	sendJSON(w, ModelsListResponse{Models: s.models.List()})
}

func (s *Server) handleGetModel(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	name := r.PathValue("model_name")
	m, ok := s.models.GetByName(name)
	if !ok {
		http.Error(w, "model not found", http.StatusNotFound)
		return
	}
	sendJSON(w, m)
}

func (s *Server) threadUploadsDir(threadID string) string {
	return filepath.Join(s.dataDir, "threads", threadID, "user-data", "uploads")
}

func safeUploadBasename(name string) (string, bool) {
	base := filepath.Base(strings.ReplaceAll(name, "\\", "/"))
	if base == "" || base == "." || base == ".." || strings.Contains(base, "/") {
		return "", false
	}
	return base, true
}

func (s *Server) handleUploadFiles(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	threadID := r.PathValue("thread_id")
	if threadID == "" {
		http.Error(w, "thread_id required", http.StatusBadRequest)
		return
	}
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	dir := s.threadUploadsDir(threadID)
	if err := os.MkdirAll(dir, 0755); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	headers := r.MultipartForm.File["files"]
	if len(headers) == 0 {
		http.Error(w, "no files provided", http.StatusBadRequest)
		return
	}
	var uploaded []map[string]string
	for _, fh := range headers {
		base, ok := safeUploadBasename(fh.Filename)
		if !ok {
			continue
		}
		f, err := fh.Open()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		dest := filepath.Join(dir, base)
		out, err := os.Create(dest)
		if err != nil {
			f.Close()
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		n, err := io.Copy(out, f)
		f.Close()
		out.Close()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		vpath := sandbox.VirtualMountUserdata + "/uploads/" + base
		uploaded = append(uploaded, map[string]string{
			"filename":      base,
			"size":          strconv.FormatInt(n, 10),
			"path":          dest,
			"virtual_path":  vpath,
			"artifact_url":  fmt.Sprintf("/api/threads/%s/artifacts/mnt/user-data/uploads/%s", threadID, base),
		})
	}
	if len(uploaded) == 0 {
		http.Error(w, "no valid files", http.StatusBadRequest)
		return
	}
	sendJSON(w, map[string]any{
		"success": true,
		"files":   uploaded,
		"message": fmt.Sprintf("Successfully uploaded %d file(s)", len(uploaded)),
	})
}

func (s *Server) handleListUploads(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	threadID := r.PathValue("thread_id")
	dir := s.threadUploadsDir(threadID)
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			sendJSON(w, map[string]any{"files": []any{}, "count": 0})
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	var files []map[string]any
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		p := filepath.Join(dir, name)
		st, err := os.Stat(p)
		if err != nil {
			continue
		}
		files = append(files, map[string]any{
			"filename":     name,
			"size":         st.Size(),
			"path":         p,
			"virtual_path": sandbox.VirtualMountUserdata + "/uploads/" + name,
			"artifact_url": fmt.Sprintf("/api/threads/%s/artifacts/mnt/user-data/uploads/%s", threadID, name),
			"extension":    filepath.Ext(name),
			"modified":     st.ModTime().Unix(),
		})
	}
	sendJSON(w, map[string]any{"files": files, "count": len(files)})
}

func (s *Server) handleDeleteUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	threadID := r.PathValue("thread_id")
	filename := r.PathValue("filename")
	base, ok := safeUploadBasename(filename)
	if !ok {
		http.Error(w, "invalid filename", http.StatusBadRequest)
		return
	}
	dir := filepath.Clean(s.threadUploadsDir(threadID))
	target := filepath.Join(dir, base)
	if !strings.HasPrefix(filepath.Clean(target), dir) {
		http.Error(w, "access denied", http.StatusForbidden)
		return
	}
	if _, err := os.Stat(target); err != nil {
		if os.IsNotExist(err) {
			http.Error(w, "file not found", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := os.Remove(target); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	sendJSON(w, map[string]any{"success": true, "message": "Deleted " + base})
}

func (s *Server) resolveArtifactPhysical(threadID, rawPath string) (string, error) {
	p := strings.TrimSpace(rawPath)
	p = strings.TrimPrefix(strings.ReplaceAll(p, "\\", "/"), "/")
	if p == "" {
		return "", fmt.Errorf("empty path")
	}
	var vpath string
	switch {
	case strings.HasPrefix(p, "mnt/user-data"):
		vpath = "/" + p
	case strings.HasPrefix(p, "mnt/skills"):
		vpath = "/" + p
	default:
		return "", fmt.Errorf("invalid artifact path")
	}
	trans := sandbox.NewPathTranslator(threadID, s.dataDir, s.skillsDir)
	phys, err := trans.ToPhysical(vpath)
	if err != nil {
		return "", err
	}
	cleanPhys := filepath.Clean(phys)
	userDataRoot := filepath.Clean(filepath.Join(s.dataDir, "threads", threadID, "user-data"))
	skillsRoot := filepath.Clean(s.skillsDir)
	sep := string(os.PathSeparator)
	ok := strings.HasPrefix(cleanPhys+sep, userDataRoot+sep) || cleanPhys == userDataRoot
	if !ok {
		ok = strings.HasPrefix(cleanPhys+sep, skillsRoot+sep) || cleanPhys == skillsRoot
	}
	if !ok {
		return "", fmt.Errorf("path outside allowed roots")
	}
	return cleanPhys, nil
}

func (s *Server) handleGetArtifact(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	threadID := r.PathValue("thread_id")
	pathRest := r.PathValue("path")
	if strings.Contains(pathRest, ".skill/") {
		http.Error(w, "skill archive artifacts not implemented", http.StatusNotImplemented)
		return
	}
	phys, err := s.resolveArtifactPhysical(threadID, pathRest)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	st, err := os.Stat(phys)
	if err != nil {
		if os.IsNotExist(err) {
			http.Error(w, "artifact not found", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if st.IsDir() {
		http.Error(w, "not a file", http.StatusBadRequest)
		return
	}
	data, err := os.ReadFile(phys)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	dl := r.URL.Query().Get("download") == "true"
	ext := filepath.Ext(phys)
	ctype := mime.TypeByExtension(ext)
	if ctype == "" {
		ctype = http.DetectContentType(data)
	}
	w.Header().Set("Content-Type", ctype)
	if dl {
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filepath.Base(phys)))
	} else {
		if strings.HasPrefix(ctype, "text/") || ctype == "application/json" {
			w.Header().Set("Content-Type", ctype+"; charset=utf-8")
		}
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func (s *Server) handleGetMemory(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	sendJSON(w, s.deerMemoryData())
}

func (s *Server) handlePostMemoryReload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.memory != nil {
		s.memory.ReloadFromDisk()
	}
	sendJSON(w, s.deerMemoryData())
}

func (s *Server) handleGetMemoryConfig(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	sendJSON(w, memoryConfigFromEnv(s.dataDir))
}

func (s *Server) handleGetMemoryStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	sendJSON(w, deerMemoryStatusResponse{
		Config: memoryConfigFromEnv(s.dataDir),
		Data:   s.deerMemoryData(),
	})
}

func (s *Server) handleGetMCPConfig(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	root, err := config.Get()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	servers := make(map[string]deerMcpServer)
	for _, e := range root.Custom.MCPServers {
		name := strings.TrimSpace(e.Name)
		if name == "" {
			continue
		}
		t := strings.TrimSpace(e.TransportType)
		if t == "" {
			t = "stdio"
		}
		cmd := strings.TrimSpace(e.Command)
		var cmdPtr *string
		if cmd != "" {
			cmdPtr = &cmd
		}
		urlStr := strings.TrimSpace(e.URL)
		var urlPtr *string
		if urlStr != "" {
			urlPtr = &urlStr
		}
		envMap := map[string]string{}
		for _, kv := range e.EnvVars {
			if i := strings.IndexByte(kv, '='); i > 0 {
				envMap[kv[:i]] = kv[i+1:]
			}
		}
		servers[name] = deerMcpServer{
			Enabled:     e.Enabled,
			Type:        t,
			Command:     cmdPtr,
			Args:        append([]string(nil), e.Args...),
			Env:         envMap,
			URL:         urlPtr,
			Headers:     map[string]string{},
			OAuth:       nil,
			Description: e.Desc,
		}
	}
	sendJSON(w, deerMcpConfig{MCPServers: servers})
}

func (s *Server) handlePutMCPConfig(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotImplemented)
	_ = json.NewEncoder(w).Encode(map[string]string{
		"detail": "MCP config update is not supported; edit LGINX_CONFIG TOML or config/config.toml",
	})
}

func (s *Server) handleSuggestions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	_, _ = io.Copy(io.Discard, r.Body)
	sendJSON(w, deerSuggestionsResponse{Suggestions: []string{}})
}

func (s *Server) registerDeerRoutes() {
	s.mux.HandleFunc("GET /health", s.handleHealth)
	s.mux.HandleFunc("GET /models", s.handleListModels)
	s.mux.HandleFunc("GET /models/{model_name}", s.handleGetModel)

	s.mux.HandleFunc("POST /threads/{thread_id}/uploads", s.handleUploadFiles)
	s.mux.HandleFunc("GET /threads/{thread_id}/uploads/list", s.handleListUploads)
	s.mux.HandleFunc("DELETE /threads/{thread_id}/uploads/{filename}", s.handleDeleteUpload)
	s.mux.HandleFunc("GET /threads/{thread_id}/artifacts/{path...}", s.handleGetArtifact)

	s.mux.HandleFunc("GET /memory", s.handleGetMemory)
	s.mux.HandleFunc("POST /memory/reload", s.handlePostMemoryReload)
	s.mux.HandleFunc("GET /memory/config", s.handleGetMemoryConfig)
	s.mux.HandleFunc("GET /memory/status", s.handleGetMemoryStatus)

	s.mux.HandleFunc("GET /mcp/config", s.handleGetMCPConfig)
	s.mux.HandleFunc("PUT /mcp/config", s.handlePutMCPConfig)

	s.mux.HandleFunc("POST /threads/{thread_id}/suggestions", s.handleSuggestions)
}
