package gateway

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"lginx/agents/father"
	"lginx/pkg/models"

	"gopkg.in/yaml.v3"
)

type agentBundleEntryDTO struct {
	Path  string `json:"path"`
	IsDir bool   `json:"is_dir"`
	Size  int64  `json:"size"`
}

type agentBundleMkdirBody struct {
	Path string `json:"path"`
}

type agentBundleWriteJSONBody struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

func (s *Server) handlePatchThread(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPatch {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	threadID := r.PathValue("thread_id")
	if threadID == "" {
		http.Error(w, "thread_id required", http.StatusBadRequest)
		return
	}
	var body struct {
		Metadata map[string]string `json:"metadata"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if len(body.Metadata) == 0 {
		http.Error(w, "metadata required", http.StatusBadRequest)
		return
	}
	if err := s.client.PatchThreadMetadata(r.Context(), threadID, body.Metadata); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	thread, err := s.client.GetThread(r.Context(), threadID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	sendJSON(w, thread)
}

func (s *Server) handleAgentNameCheck(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.father == nil {
		http.Error(w, "agents not configured", http.StatusServiceUnavailable)
		return
	}
	name := strings.TrimSpace(r.URL.Query().Get("name"))
	if name == "" {
		http.Error(w, "name required", http.StatusBadRequest)
		return
	}
	if strings.EqualFold(name, father.DefaultFatherName) || !father.BootstrapNameValid(name) {
		sendJSON(w, map[string]interface{}{"available": false, "name": name})
		return
	}
	ok, err := s.father.IsAgentNameAvailable(r.Context(), name)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	sendJSON(w, map[string]interface{}{"available": ok, "name": name})
}

func (s *Server) handleFatherAgentInfo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	sendJSON(w, map[string]string{
		"id":   father.DefaultFatherAgentID,
		"name": father.DefaultFatherName,
	})
}

func (s *Server) handleListAgentBundleFiles(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.father == nil {
		http.Error(w, "agents not configured", http.StatusServiceUnavailable)
		return
	}
	id := r.PathValue("id")
	agt, err := s.father.GetAgent(r.Context(), id)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	entries, err := s.father.ListDeerBundleEntries(agt)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	outEntries := make([]agentBundleEntryDTO, 0, len(entries))
	legacyFiles := make([]map[string]interface{}, 0, len(entries))
	for _, e := range entries {
		outEntries = append(outEntries, agentBundleEntryDTO{Path: e.Path, IsDir: e.IsDir, Size: e.Size})
		if !e.IsDir {
			legacyFiles = append(legacyFiles, map[string]interface{}{
				"path": e.Path,
				"size": e.Size,
			})
		}
	}
	sendJSON(w, map[string]interface{}{
		"entries": outEntries,
		"files":   legacyFiles,
	})
}

func (s *Server) handleReadAgentBundleFile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.father == nil {
		http.Error(w, "agents not configured", http.StatusServiceUnavailable)
		return
	}
	id := r.PathValue("id")
	path := strings.TrimSpace(r.URL.Query().Get("path"))
	if path == "" {
		http.Error(w, "path required", http.StatusBadRequest)
		return
	}
	agt, err := s.father.GetAgent(r.Context(), id)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	b, err := s.father.ReadDeerArtifact(agt, path)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write(b)
}

func (s *Server) handleWriteAgentBundleFile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.father == nil {
		http.Error(w, "agents not configured", http.StatusServiceUnavailable)
		return
	}
	id := r.PathValue("id")
	path := strings.TrimSpace(r.URL.Query().Get("path"))
	if path == "" {
		http.Error(w, "path required", http.StatusBadRequest)
		return
	}
	agt, err := s.father.GetAgent(r.Context(), id)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 8<<20))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := s.father.WriteDeerArtifact(agt, path, body); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := s.syncAgentArtifactAfterWrite(r.Context(), id, path, body); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) syncAgentArtifactAfterWrite(ctx context.Context, agentID, path string, body []byte) error {
	base := filepathBase(path)
	if strings.EqualFold(base, "SOUL.md") {
		if _, err := s.father.UpdateAgent(ctx, agentID, map[string]interface{}{
			"system_prompt": string(body),
		}); err != nil {
			return err
		}
		return nil
	}
	if strings.EqualFold(base, "config.yaml") {
		if desc := yamlDescriptionFromConfig(body); desc != "" {
			if err := models.DB.WithContext(ctx).Model(&models.Agent{}).Where("id = ?", agentID).Update("description", desc).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *Server) handleCreateAgentBundleDir(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.father == nil {
		http.Error(w, "agents not configured", http.StatusServiceUnavailable)
		return
	}
	id := r.PathValue("id")
	var body agentBundleMkdirBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	p := strings.TrimSpace(body.Path)
	if p == "" {
		http.Error(w, "path required", http.StatusBadRequest)
		return
	}
	agt, err := s.father.GetAgent(r.Context(), id)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	if err := s.father.MkdirDeerArtifact(agt, p); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handlePostAgentBundleFileJSON(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.father == nil {
		http.Error(w, "agents not configured", http.StatusServiceUnavailable)
		return
	}
	id := r.PathValue("id")
	var body agentBundleWriteJSONBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	path := strings.TrimSpace(body.Path)
	if path == "" {
		http.Error(w, "path required", http.StatusBadRequest)
		return
	}
	agt, err := s.father.GetAgent(r.Context(), id)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	raw := []byte(body.Content)
	if err := s.father.WriteDeerArtifact(agt, path, raw); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := s.syncAgentArtifactAfterWrite(r.Context(), id, path, raw); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleDeleteAgentBundleFile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.father == nil {
		http.Error(w, "agents not configured", http.StatusServiceUnavailable)
		return
	}
	id := r.PathValue("id")
	path := strings.TrimSpace(r.URL.Query().Get("path"))
	if path == "" {
		http.Error(w, "path required", http.StatusBadRequest)
		return
	}
	agt, err := s.father.GetAgent(r.Context(), id)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	if err := s.father.DeleteDeerArtifact(agt, path); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func filepathBase(p string) string {
	p = strings.ReplaceAll(p, "\\", "/")
	if i := strings.LastIndex(p, "/"); i >= 0 {
		return p[i+1:]
	}
	return p
}

func yamlDescriptionFromConfig(raw []byte) string {
	var m map[string]interface{}
	if err := yaml.Unmarshal(raw, &m); err != nil {
		return ""
	}
	if d, ok := m["description"].(string); ok {
		return strings.TrimSpace(d)
	}
	return ""
}
