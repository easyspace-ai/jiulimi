package gateway

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"lginx/agents/father"
	"lginx/pkg/agentstore"
	"lginx/pkg/harness/agent"
	"lginx/pkg/models"
)

// HTTP DTOs aligned with lginx/web `types`.
type createAgentHTTPRequest struct {
	Name              string                  `json:"name"`
	Description       string                  `json:"description"`
	SystemPrompt      string                  `json:"system_prompt,omitempty"`
	Model             agentModelHTTP          `json:"model,omitempty"`
	SkillIDs          []string                `json:"skill_ids,omitempty"`
	ToolNames         []string                `json:"tool_names,omitempty"`
	Metadata          map[string]string       `json:"metadata,omitempty"`
	HarnessDefaults   *models.HarnessDefaults `json:"harness_defaults,omitempty"`
}

type agentModelHTTP struct {
	Provider    string  `json:"provider,omitempty"`
	APIKey      string  `json:"api_key,omitempty"`
	BaseURL     string  `json:"base_url,omitempty"`
	ModelName   string  `json:"model_name,omitempty"`
	MaxTokens   int     `json:"max_tokens,omitempty"`
	Temperature float64 `json:"temperature,omitempty"`
}

type updateAgentHTTPRequest struct {
	Name              *string                  `json:"name,omitempty"`
	Description       *string                  `json:"description,omitempty"`
	SystemPrompt      *string                  `json:"system_prompt,omitempty"`
	ModelConfig       *agent.ModelConfig       `json:"model_config,omitempty"`
	ToolNames         []string                 `json:"tool_names,omitempty"`
	MCPServers        *[]agent.MCPServerConfig `json:"mcp_servers,omitempty"`
	Tags              *[]string                `json:"tags,omitempty"`
	HarnessDefaults *models.HarnessDefaults `json:"harness_defaults,omitempty"`
}

func (s *Server) agentToAPIJSON(ctx context.Context, agt *models.Agent, redactSecrets bool) (map[string]interface{}, error) {
	var modelCfg agent.ModelConfig
	if agt.ModelConfig != nil {
		if mc, err := models.FromJSONB[agent.ModelConfig](agt.ModelConfig); err == nil {
			modelCfg = mc
		}
	}
	if redactSecrets && modelCfg.APIKey != "" {
		modelCfg.APIKey = ""
	}

	toolNames := []string{}
	if agt.ToolNames != nil {
		if t, err := models.FromJSONB[[]string](agt.ToolNames); err == nil && t != nil {
			toolNames = t
		}
	}
	mcp := []agent.MCPServerConfig{}
	if agt.MCPServers != nil {
		if m, err := models.FromJSONB[[]agent.MCPServerConfig](agt.MCPServers); err == nil && m != nil {
			mcp = m
		}
	}
	tags := []string{}
	if agt.Tags != nil {
		if t, err := models.FromJSONB[[]string](agt.Tags); err == nil && t != nil {
			tags = t
		}
	}

	skillRows := []map[string]interface{}{}
	if s.father != nil {
		list, err := s.father.ListAgentSkills(ctx, agt.ID)
		if err != nil {
			return nil, err
		}
		for _, sk := range list {
			skillRows = append(skillRows, map[string]interface{}{
				"id":           sk.ID,
				"name":         sk.Name,
				"description":  sk.Description,
				"version":      sk.Version,
				"storage_path": sk.StoragePath,
				"enabled":      sk.Enabled,
				"sort_order":   sk.SortOrder,
				"skill_lib_id": sk.SkillLibID,
			})
		}
	}

	row := map[string]interface{}{
		"id":            agt.ID,
		"name":          agt.Name,
		"description":   agt.Description,
		"version":       agt.Version,
		"system_prompt": agt.SystemPrompt,
		"model_config":  modelCfg,
		"tool_names":    toolNames,
		"mcp_servers":   mcp,
		"tags":          tags,
		"is_public":     agt.IsPublic,
		"created_by":    agt.CreatedBy,
		"skills":        skillRows,
		"created_at":    agt.CreatedAt.Format(time.RFC3339Nano),
		"updated_at":    agt.UpdatedAt.Format(time.RFC3339Nano),
	}
	if hd := agentstore.HarnessDefaultsJSON(agt); hd != nil {
		row["harness_defaults"] = hd
	}
	return row, nil
}

func (s *Server) handleListAgents(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.father == nil {
		http.Error(w, "agents not configured", http.StatusServiceUnavailable)
		return
	}
	includeDisabled := r.URL.Query().Get("include_disabled") == "1" || r.URL.Query().Get("include_disabled") == "true"
	includeSystem := r.URL.Query().Get("include_system") == "1" || r.URL.Query().Get("include_system") == "true"
	list, err := s.father.ListAgents(r.Context(), includeDisabled)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	out := make([]map[string]interface{}, 0, len(list))
	for _, a := range list {
		if !includeSystem && a.ID == father.DefaultFatherAgentID {
			continue
		}
		row, err := s.agentToAPIJSON(r.Context(), a, true)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		out = append(out, row)
	}
	sendJSON(w, out)
}

func (s *Server) handleCreateAgent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.father == nil {
		http.Error(w, "agents not configured", http.StatusServiceUnavailable)
		return
	}
	var body createAgentHTTPRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if strings.EqualFold(strings.TrimSpace(body.Name), father.DefaultFatherName) {
		http.Error(w, "reserved agent name", http.StatusBadRequest)
		return
	}
	freq := father.CreateAgentRequest{
		Name:             body.Name,
		Description:      body.Description,
		SystemPrompt:     body.SystemPrompt,
		SkillIDs:         body.SkillIDs,
		ToolNames:        body.ToolNames,
		Metadata:         body.Metadata,
		HarnessDefaults:  body.HarnessDefaults,
		Model: father.ModelConfig{
			Provider:  body.Model.Provider,
			APIKey:    body.Model.APIKey,
			BaseURL:   body.Model.BaseURL,
			ModelName: body.Model.ModelName,
		},
	}
	agt, err := s.father.CreateAgent(r.Context(), &freq)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	row, err := s.agentToAPIJSON(r.Context(), agt, false)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	sendJSON(w, row)
}

func (s *Server) handleGetAgent(w http.ResponseWriter, r *http.Request) {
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
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	row, err := s.agentToAPIJSON(r.Context(), agt, false)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	sendJSON(w, row)
}

func (s *Server) handleUpdateAgent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.father == nil {
		http.Error(w, "agents not configured", http.StatusServiceUnavailable)
		return
	}
	id := r.PathValue("id")
	var body updateAgentHTTPRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	updates := map[string]interface{}{}
	if body.Name != nil {
		updates["name"] = *body.Name
	}
	if body.Description != nil {
		updates["description"] = *body.Description
	}
	if body.SystemPrompt != nil {
		updates["system_prompt"] = *body.SystemPrompt
	}
	if body.ModelConfig != nil {
		mc := *body.ModelConfig
		managed := strings.HasPrefix(strings.TrimSpace(mc.ModelName), "lgx-")
		if managed {
			// Keys and endpoint come from model management (ProviderModel); do not keep per-agent secrets.
			mc.Provider = ""
			mc.BaseURL = ""
			mc.APIKey = ""
		} else if mc.APIKey == "" {
			if agt0, err := s.father.GetAgent(r.Context(), id); err == nil {
				if agt0.ModelConfig != nil {
					if old, err := models.FromJSONB[agent.ModelConfig](agt0.ModelConfig); err == nil && old.APIKey != "" {
						mc.APIKey = old.APIKey
					}
				}
			}
		}
		updates["model_config"] = models.ToJSONB(&mc)
	}
	if body.ToolNames != nil {
		updates["tool_names"] = models.ToJSONB(body.ToolNames)
	}
	if body.MCPServers != nil {
		updates["mcp_servers"] = models.ToJSONB(*body.MCPServers)
	}
	if body.Tags != nil {
		updates["tags"] = models.ToJSONB(*body.Tags)
	}
	if body.HarnessDefaults != nil {
		updates["harness_defaults"] = models.ToJSONB(body.HarnessDefaults)
	}
	if len(updates) == 0 {
		http.Error(w, "no fields to update", http.StatusBadRequest)
		return
	}
	agt, err := s.father.UpdateAgent(r.Context(), id, updates)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	row, err := s.agentToAPIJSON(r.Context(), agt, false)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	sendJSON(w, row)
}

func (s *Server) handleDeleteAgent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.father == nil {
		http.Error(w, "agents not configured", http.StatusServiceUnavailable)
		return
	}
	id := r.PathValue("id")
	if err := s.father.DeleteAgent(r.Context(), id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type addAgentSkillBody struct {
	SkillLibID string `json:"skill_lib_id"`
}

func (s *Server) handleAddAgentSkill(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.father == nil {
		http.Error(w, "agents not configured", http.StatusServiceUnavailable)
		return
	}
	agentID := r.PathValue("id")
	var body addAgentSkillBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	libID := strings.TrimSpace(body.SkillLibID)
	if libID == "" {
		http.Error(w, "skill_lib_id required", http.StatusBadRequest)
		return
	}
	sk, err := s.father.AddSkillToAgent(r.Context(), agentID, libID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	sendJSON(w, map[string]interface{}{
		"id":           sk.ID,
		"name":         sk.Name,
		"description":  sk.Description,
		"version":      sk.Version,
		"storage_path": sk.StoragePath,
		"enabled":      sk.Enabled,
		"sort_order":   sk.SortOrder,
		"skill_lib_id": sk.SkillLibID,
	})
}

func (s *Server) handleRemoveAgentSkill(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.father == nil {
		http.Error(w, "agents not configured", http.StatusServiceUnavailable)
		return
	}
	agentID := r.PathValue("id")
	skillID := r.PathValue("skillId")
	if skillID == "" {
		http.Error(w, "skillId required", http.StatusBadRequest)
		return
	}
	if err := s.father.RemoveSkillFromAgent(r.Context(), agentID, skillID); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
