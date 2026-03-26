package gateway

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// ModelResponse matches DeerFlow GET /api/models item shape (deer-flow models router).
type ModelResponse struct {
	Name                    string `json:"name"`
	Model                   string `json:"model"`
	DisplayName             string `json:"display_name,omitempty"`
	Description             string `json:"description,omitempty"`
	SupportsThinking        bool   `json:"supports_thinking"`
	SupportsReasoningEffort bool   `json:"supports_reasoning_effort"`
}

// ModelsListResponse is Deer GET /api/models wrapper.
type ModelsListResponse struct {
	Models []ModelResponse `json:"models"`
}

// ModelsRegistry loads model list from LGINX_MODELS_FILE, then data/models.json, else env default.
type ModelsRegistry struct {
	mu      sync.RWMutex
	dataDir string
	models  []ModelResponse
}

// NewModelsRegistry builds the registry (never nil; may be empty if no env and no file).
func NewModelsRegistry(dataDir string) *ModelsRegistry {
	r := &ModelsRegistry{dataDir: dataDir}
	r.Reload()
	return r
}

// Reload refreshes the in-memory list from file or env defaults.
func (r *ModelsRegistry) Reload() {
	path := strings.TrimSpace(os.Getenv("LGINX_MODELS_FILE"))
	if path == "" {
		path = filepath.Join(r.dataDir, "models.json")
	}
	var list []ModelResponse
	if data, err := os.ReadFile(path); err == nil && len(data) > 0 {
		_ = json.Unmarshal(data, &list)
	}
	if len(list) == 0 {
		list = defaultModelsFromEnv()
	}
	r.mu.Lock()
	r.models = list
	r.mu.Unlock()
}

// List returns a copy of configured models.
func (r *ModelsRegistry) List() []ModelResponse {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]ModelResponse, len(r.models))
	copy(out, r.models)
	return out
}

// GetByName returns a model where name matches (Deer uses name as id for GET /models/{name}).
func (r *ModelsRegistry) GetByName(name string) (ModelResponse, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, m := range r.models {
		if m.Name == name {
			return m, true
		}
	}
	return ModelResponse{}, false
}

func defaultModelsFromEnv() []ModelResponse {
	if key := strings.TrimSpace(os.Getenv("LGINX_VOLC_ARK_API_KEY")); key != "" {
		base := strings.TrimSpace(os.Getenv("LGINX_VOLC_ARK_BASE_URL"))
		if base == "" {
			base = "https://ark.cn-beijing.volces.com/api/coding/v3"
		}
		m := strings.TrimSpace(os.Getenv("LGINX_VOLC_ARK_MODEL"))
		if m == "" {
			m = "doubao-seed-2.0-code"
		}
		return []ModelResponse{{
			Name:        "default",
			Model:       m,
			DisplayName: "VolcEngine Ark (env)",
			Description: "From LGINX_VOLC_ARK_* (" + base + ")",
		}}
	}
	provider := strings.TrimSpace(os.Getenv("FEIKONG_PROVIDER"))
	if provider == "" {
		provider = "openai"
	}
	m := strings.TrimSpace(os.Getenv("FEIKONG_OPENAI_MODEL"))
	if m == "" {
		m = "gpt-4o-mini"
	}
	base := strings.TrimSpace(os.Getenv("FEIKONG_OPENAI_BASE_URL"))
	desc := "From FEIKONG_* env"
	if base != "" {
		desc += " (" + base + ")"
	}
	return []ModelResponse{{
		Name:        "default",
		Model:       m,
		DisplayName: "Default (" + provider + ")",
		Description: desc,
	}}
}
