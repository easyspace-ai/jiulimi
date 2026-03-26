package gateway

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"lginx/pkg/models"

	"gorm.io/gorm"
)

type providerSummaryJSON struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	BaseURL      string `json:"base_url"`
	APIKeySet    bool   `json:"api_key_set"`
	APIMasked    string `json:"api_key_masked,omitempty"`
	ModelCount   int    `json:"model_count,omitempty"`
	CreatedAt    string `json:"created_at,omitempty"`
	UpdatedAt    string `json:"updated_at,omitempty"`
}

type providerModelJSON struct {
	ID            string   `json:"id"`
	ProviderID    string   `json:"provider_id"`
	ModelID       string   `json:"model_id"`
	DisplayName   string   `json:"display_name"`
	Capabilities  []string `json:"capabilities"`
	DeerModelName string   `json:"deer_model_name"`
	CreatedAt     string   `json:"created_at,omitempty"`
	UpdatedAt     string   `json:"updated_at,omitempty"`
}

type testConnectionResult struct {
	OK     bool   `json:"ok"`
	URL    string `json:"url,omitempty"`
	Status int    `json:"status,omitempty"`
	Error  string `json:"error,omitempty"`
}

type importModelsResult struct {
	Imported int      `json:"imported"`
	Skipped  int      `json:"skipped"`
	IDs      []string `json:"ids,omitempty"`
}

func maskAPIKey(k string) string {
	k = strings.TrimSpace(k)
	if k == "" {
		return ""
	}
	if len(k) <= 8 {
		return "****"
	}
	return k[:4] + strings.Repeat("*", 12) + k[len(k)-4:]
}

func openaiModelsPayloadIDs(body []byte) ([]string, error) {
	var wrap struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &wrap); err != nil {
		return nil, err
	}
	var ids []string
	for _, row := range wrap.Data {
		id := strings.TrimSpace(row.ID)
		if id != "" {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return nil, errors.New("no models in response")
	}
	return ids, nil
}

func modelListCandidateURLs(base string) []string {
	b := strings.TrimRight(strings.TrimSpace(base), "/")
	if b == "" {
		return nil
	}
	return []string{
		b + "/v1/models",
		b + "/openai/v1/models",
	}
}

func httpGetBearer(ctx context.Context, url, apiKey string) ([]byte, int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(apiKey))
	cli := &http.Client{Timeout: 25 * time.Second}
	resp, err := cli.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	return raw, resp.StatusCode, err
}

func probeOpenAIModelsEndpoint(ctx context.Context, baseURL, apiKey string) (body []byte, finalURL string, status int, err error) {
	for _, u := range modelListCandidateURLs(baseURL) {
		b, st, e := httpGetBearer(ctx, u, apiKey)
		if e != nil {
			err = e
			continue
		}
		if st == http.StatusOK {
			return b, u, st, nil
		}
		err = errors.New(http.StatusText(st))
		status = st
	}
	return nil, "", status, err
}

func (s *Server) requireDB(w http.ResponseWriter) bool {
	if models.DB == nil {
		http.Error(w, "database not configured", http.StatusServiceUnavailable)
		return false
	}
	return true
}

func (s *Server) handleListModelProviders(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.requireDB(w) {
		return
	}
	var list []models.ModelProvider
	if err := models.DB.Preload("Models").Order("updated_at desc").Find(&list).Error; err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	out := make([]providerSummaryJSON, 0, len(list))
	for _, p := range list {
		out = append(out, providerSummaryJSON{
			ID:         p.ID,
			Name:       p.Name,
			BaseURL:    p.BaseURL,
			APIKeySet:  strings.TrimSpace(p.APIKey) != "",
			APIMasked:  maskAPIKey(p.APIKey),
			ModelCount: len(p.Models),
			CreatedAt:  p.CreatedAt.Format(time.RFC3339Nano),
			UpdatedAt:  p.UpdatedAt.Format(time.RFC3339Nano),
		})
	}
	sendJSON(w, map[string]any{"providers": out})
}

func (s *Server) handleCreateModelProvider(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.requireDB(w) {
		return
	}
	var body struct {
		Name    string `json:"name"`
		BaseURL string `json:"base_url"`
		APIKey  string `json:"api_key"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	body.Name = strings.TrimSpace(body.Name)
	body.BaseURL = strings.TrimSpace(body.BaseURL)
	body.APIKey = strings.TrimSpace(body.APIKey)
	if body.Name == "" || body.BaseURL == "" || body.APIKey == "" {
		http.Error(w, "name, base_url, api_key required", http.StatusBadRequest)
		return
	}
	p := models.ModelProvider{Name: body.Name, BaseURL: body.BaseURL, APIKey: body.APIKey}
	if err := models.DB.Create(&p).Error; err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	sendJSON(w, providerSummaryJSON{
		ID:        p.ID,
		Name:      p.Name,
		BaseURL:   p.BaseURL,
		APIKeySet: true,
		APIMasked: maskAPIKey(p.APIKey),
		CreatedAt: p.CreatedAt.Format(time.RFC3339Nano),
		UpdatedAt: p.UpdatedAt.Format(time.RFC3339Nano),
	})
}

func (s *Server) handleGetModelProvider(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.requireDB(w) {
		return
	}
	id := r.PathValue("provider_id")
	var p models.ModelProvider
	if err := models.DB.Preload("Models").Where("id = ?", id).First(&p).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	modelsOut := make([]providerModelJSON, 0, len(p.Models))
	for _, m := range p.Models {
		modelsOut = append(modelsOut, providerModelJSON{
			ID:            m.ID,
			ProviderID:    m.ProviderID,
			ModelID:       m.ModelID,
			DisplayName:   m.DisplayName,
			Capabilities:  m.CapabilitiesSlice(),
			DeerModelName: ManagedDeerModelName(m.ID),
			CreatedAt:     m.CreatedAt.Format(time.RFC3339Nano),
			UpdatedAt:     m.UpdatedAt.Format(time.RFC3339Nano),
		})
	}
	sendJSON(w, map[string]any{
		"id":                 p.ID,
		"name":               p.Name,
		"base_url":           p.BaseURL,
		"api_key_set":        strings.TrimSpace(p.APIKey) != "",
		"api_key_masked":     maskAPIKey(p.APIKey),
		"created_at":         p.CreatedAt.Format(time.RFC3339Nano),
		"updated_at":         p.UpdatedAt.Format(time.RFC3339Nano),
		"models":             modelsOut,
	})
}

func (s *Server) handlePatchModelProvider(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPatch {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.requireDB(w) {
		return
	}
	id := r.PathValue("provider_id")
	var p models.ModelProvider
	if err := models.DB.Where("id = ?", id).First(&p).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	var body struct {
		Name    *string `json:"name"`
		BaseURL *string `json:"base_url"`
		APIKey  *string `json:"api_key"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if body.Name != nil {
		v := strings.TrimSpace(*body.Name)
		if v != "" {
			p.Name = v
		}
	}
	if body.BaseURL != nil {
		v := strings.TrimSpace(*body.BaseURL)
		if v != "" {
			p.BaseURL = v
		}
	}
	if body.APIKey != nil {
		v := strings.TrimSpace(*body.APIKey)
		if v != "" {
			p.APIKey = v
		}
	}
	if err := models.DB.Save(&p).Error; err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	s.models.Reload()
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleDeleteModelProvider(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.requireDB(w) {
		return
	}
	id := r.PathValue("provider_id")
	res := models.DB.Where("id = ?", id).Delete(&models.ModelProvider{})
	if res.Error != nil {
		http.Error(w, res.Error.Error(), http.StatusInternalServerError)
		return
	}
	if res.RowsAffected == 0 {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	s.models.Reload()
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleTestModelProvider(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.requireDB(w) {
		return
	}
	id := r.PathValue("provider_id")
	var p models.ModelProvider
	if err := models.DB.Where("id = ?", id).First(&p).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	ctx := r.Context()
	body, u, st, err := probeOpenAIModelsEndpoint(ctx, p.BaseURL, p.APIKey)
	res := testConnectionResult{OK: err == nil, URL: u, Status: st}
	if err != nil {
		res.Error = err.Error()
		sendJSON(w, res)
		return
	}
	if _, e := openaiModelsPayloadIDs(body); e != nil {
		res.OK = false
		res.Error = "connected but response is not OpenAI-style model list: " + e.Error()
	}
	sendJSON(w, res)
}

func (s *Server) handleImportProviderModels(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.requireDB(w) {
		return
	}
	id := r.PathValue("provider_id")
	var p models.ModelProvider
	if err := models.DB.Where("id = ?", id).First(&p).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	ctx := r.Context()
	raw, _, _, err := probeOpenAIModelsEndpoint(ctx, p.BaseURL, p.APIKey)
	if err != nil {
		http.Error(w, "list models failed: "+err.Error(), http.StatusBadGateway)
		return
	}
	ids, err := openaiModelsPayloadIDs(raw)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	imported := 0
	skipped := 0
	var newIDs []string
	for _, mid := range ids {
		var n int64
		models.DB.Model(&models.ProviderModel{}).Where("provider_id = ? AND model_id = ?", p.ID, mid).Count(&n)
		if n > 0 {
			skipped++
			continue
		}
		pm := models.ProviderModel{
			ProviderID: p.ID,
			ModelID:    mid,
			DisplayName: mid,
		}
		pm.SetCapabilitiesSlice([]string{"chat", "openai-completions"})
		if err := models.DB.Create(&pm).Error; err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		imported++
		newIDs = append(newIDs, pm.ID)
	}
	s.models.Reload()
	sendJSON(w, importModelsResult{Imported: imported, Skipped: skipped, IDs: newIDs})
}

func (s *Server) handleCreateProviderModel(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.requireDB(w) {
		return
	}
	pid := r.PathValue("provider_id")
	var p models.ModelProvider
	if err := models.DB.Where("id = ?", pid).First(&p).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			http.Error(w, "provider not found", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	var body struct {
		ModelID      string   `json:"model_id"`
		DisplayName  string   `json:"display_name"`
		Capabilities []string `json:"capabilities"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	body.ModelID = strings.TrimSpace(body.ModelID)
	if body.ModelID == "" {
		http.Error(w, "model_id required", http.StatusBadRequest)
		return
	}
	body.DisplayName = strings.TrimSpace(body.DisplayName)
	if body.DisplayName == "" {
		body.DisplayName = body.ModelID
	}
	if len(body.Capabilities) == 0 {
		body.Capabilities = []string{"chat", "openai-completions"}
	}
	pm := models.ProviderModel{ProviderID: p.ID, ModelID: body.ModelID, DisplayName: body.DisplayName}
	pm.SetCapabilitiesSlice(body.Capabilities)
	if err := models.DB.Create(&pm).Error; err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	s.models.Reload()
	sendJSON(w, providerModelJSON{
		ID:            pm.ID,
		ProviderID:    pm.ProviderID,
		ModelID:       pm.ModelID,
		DisplayName:   pm.DisplayName,
		Capabilities:  pm.CapabilitiesSlice(),
		DeerModelName: ManagedDeerModelName(pm.ID),
		CreatedAt:     pm.CreatedAt.Format(time.RFC3339Nano),
		UpdatedAt:     pm.UpdatedAt.Format(time.RFC3339Nano),
	})
}

func (s *Server) handlePatchProviderModel(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPatch {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.requireDB(w) {
		return
	}
	pid := r.PathValue("provider_id")
	mid := r.PathValue("mm_id")
	var pm models.ProviderModel
	if err := models.DB.Where("id = ? AND provider_id = ?", mid, pid).First(&pm).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	var body struct {
		ModelID      *string  `json:"model_id"`
		DisplayName  *string  `json:"display_name"`
		Capabilities []string `json:"capabilities"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if body.ModelID != nil {
		v := strings.TrimSpace(*body.ModelID)
		if v != "" {
			pm.ModelID = v
		}
	}
	if body.DisplayName != nil {
		pm.DisplayName = strings.TrimSpace(*body.DisplayName)
	}
	if body.Capabilities != nil {
		if len(body.Capabilities) == 0 {
			pm.SetCapabilitiesSlice([]string{"chat"})
		} else {
			pm.SetCapabilitiesSlice(body.Capabilities)
		}
	}
	if err := models.DB.Save(&pm).Error; err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	s.models.Reload()
	sendJSON(w, providerModelJSON{
		ID:            pm.ID,
		ProviderID:    pm.ProviderID,
		ModelID:       pm.ModelID,
		DisplayName:   pm.DisplayName,
		Capabilities:  pm.CapabilitiesSlice(),
		DeerModelName: ManagedDeerModelName(pm.ID),
		UpdatedAt:     pm.UpdatedAt.Format(time.RFC3339Nano),
	})
}

func (s *Server) handleDeleteProviderModel(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.requireDB(w) {
		return
	}
	pid := r.PathValue("provider_id")
	mid := r.PathValue("mm_id")
	res := models.DB.Delete(&models.ProviderModel{}, "id = ? AND provider_id = ?", mid, pid)
	if res.Error != nil {
		http.Error(w, res.Error.Error(), http.StatusInternalServerError)
		return
	}
	if res.RowsAffected == 0 {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	s.models.Reload()
	w.WriteHeader(http.StatusNoContent)
}
