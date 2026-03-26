package gateway

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"lginx/pkg/models"
)

// chatClawSource maps DB source to ChatClaw InstalledSkill.source (builtin | market | local).
func chatClawSource(dbSource string) string {
	switch dbSource {
	case models.SkillSourceLocal:
		return "builtin"
	case models.SkillSourceMarket:
		return "market"
	case models.SkillSourceGit:
		return "local"
	default:
		return dbSource
	}
}

func (s *Server) skillLibToAPIJSON(lib *models.SkillLib) map[string]interface{} {
	allowed := []string{}
	if lib.AllowedTools != nil {
		if a, err := models.FromJSONB[[]string](lib.AllowedTools); err == nil && a != nil {
			allowed = a
		}
	}
	tags := []string{}
	if lib.Tags != nil {
		if t, err := models.FromJSONB[[]string](lib.Tags); err == nil && t != nil {
			tags = t
		}
	}
	installed := lib.CreatedAt.Format(time.RFC3339)
	return map[string]interface{}{
		"id":             lib.ID,
		"slug":           lib.Name,
		"name":           lib.Name,
		"description":    lib.Description,
		"version":        lib.Version,
		"source":         lib.Source,
		"claw_source":    chatClawSource(lib.Source),
		"source_url":     lib.SourceURL,
		"source_branch":  lib.SourceBranch,
		"storage_path":   lib.StoragePath,
		"author":         lib.Author,
		"license":        lib.License,
		"allowed_tools":  allowed,
		"category":       lib.Category,
		"tags":           tags,
		"enabled":        lib.Enabled,
		"installedAt":    installed,
		"created_at":     lib.CreatedAt.Format(time.RFC3339Nano),
		"updated_at":     lib.UpdatedAt.Format(time.RFC3339Nano),
	}
}

func (s *Server) handleListSkills(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.hub == nil || models.DB == nil {
		http.Error(w, "skills not configured", http.StatusServiceUnavailable)
		return
	}
	source := r.URL.Query().Get("source")
	filter := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("filter")))
	category := r.URL.Query().Get("category")
	includeDisabled := r.URL.Query().Get("include_disabled") == "1" || r.URL.Query().Get("include_disabled") == "true"

	// ChatClaw-style filter (builtin|market|local); only applied when "source" is not set.
	if source == "" && filter != "" && filter != "all" {
		switch filter {
		case "builtin":
			source = models.SkillSourceLocal
		case "market":
			source = models.SkillSourceMarket
		case "local":
			source = models.SkillSourceGit
		}
	}

	q := models.DB.WithContext(r.Context()).Model(&models.SkillLib{})
	if !includeDisabled {
		q = q.Where("enabled = ?", true)
	}
	if source != "" {
		q = q.Where("source = ?", source)
	}
	if category != "" {
		q = q.Where("category = ?", category)
	}
	var list []*models.SkillLib
	if err := q.Order("name ASC").Find(&list).Error; err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	out := make([]map[string]interface{}, 0, len(list))
	for _, lib := range list {
		out = append(out, s.skillLibToAPIJSON(lib))
	}
	sendJSON(w, out)
}

type patchSkillBody struct {
	Enabled *bool `json:"enabled,omitempty"`
}

func (s *Server) handlePatchSkill(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPatch && r.Method != http.MethodPut {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.hub == nil {
		http.Error(w, "skills not configured", http.StatusServiceUnavailable)
		return
	}
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "skill id required", http.StatusBadRequest)
		return
	}
	var body patchSkillBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if body.Enabled == nil {
		http.Error(w, "enabled is required", http.StatusBadRequest)
		return
	}
	if err := s.hub.SetSkillEnabled(r.Context(), id, *body.Enabled); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	lib, err := s.hub.GetFromLibraryRef(r.Context(), id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	sendJSON(w, s.skillLibToAPIJSON(lib))
}

func (s *Server) handleGetSkill(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.hub == nil {
		http.Error(w, "skills not configured", http.StatusServiceUnavailable)
		return
	}
	id := r.PathValue("id")
	lib, err := s.hub.GetFromLibraryRef(r.Context(), id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	sendJSON(w, s.skillLibToAPIJSON(lib))
}

func (s *Server) handleDeleteSkill(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.hub == nil {
		http.Error(w, "skills not configured", http.StatusServiceUnavailable)
		return
	}
	ref := r.PathValue("id")
	if ref == "" {
		http.Error(w, "skill id or slug required", http.StatusBadRequest)
		return
	}
	if err := s.hub.RemoveFromLibrary(r.Context(), ref); err != nil {
		if strings.Contains(err.Error(), "builtin skills cannot") {
			http.Error(w, err.Error(), http.StatusForbidden)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) installedSkillNames(ctx context.Context) map[string]bool {
	if models.DB == nil {
		return map[string]bool{}
	}
	var names []string
	_ = models.DB.WithContext(ctx).Model(&models.SkillLib{}).Pluck("name", &names).Error
	m := make(map[string]bool, len(names))
	for _, n := range names {
		m[n] = true
	}
	return m
}

// ClawHub's /skills (explore) often returns items: [] as of 2025; /search still returns results.
// We fill the first page from search when explore is empty so the market tab is usable.
const clawhubExploreFallbackQuery = "skill"

func (s *Server) handleSkillsMarketExplore(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.claw == nil {
		http.Error(w, "marketplace not configured", http.StatusServiceUnavailable)
		return
	}
	limit := parseIntQuery(r, "limit", 25)
	sort := r.URL.Query().Get("sort")
	cursor := r.URL.Query().Get("cursor")
	res, err := s.claw.Explore(limit, sort, cursor)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	installed := s.installedSkillNames(r.Context())
	if len(res.Items) == 0 && cursor == "" {
		searchLimit := limit
		if searchLimit < 20 {
			searchLimit = 20
		}
		if fallback, ferr := s.claw.Search(clawhubExploreFallbackQuery, searchLimit); ferr == nil && len(fallback) > 0 {
			res.Items = fallback
			res.NextCursor = ""
		}
	}
	for i := range res.Items {
		res.Items[i].Installed = installed[res.Items[i].Slug]
	}
	sendJSON(w, res)
}

func (s *Server) handleSkillsMarketSearch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.claw == nil {
		http.Error(w, "marketplace not configured", http.StatusServiceUnavailable)
		return
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	limit := parseIntQuery(r, "limit", 20)
	items, err := s.claw.Search(q, limit)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	installed := s.installedSkillNames(r.Context())
	for i := range items {
		items[i].Installed = installed[items[i].Slug]
	}
	sendJSON(w, map[string]interface{}{"results": items})
}

type marketInstallBody struct {
	Slug    string `json:"slug"`
	Version string `json:"version"`
}

func (s *Server) handleSkillsMarketInstall(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.hub == nil || s.claw == nil {
		http.Error(w, "skills or marketplace not configured", http.StatusServiceUnavailable)
		return
	}
	var body marketInstallBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(body.Slug) == "" {
		http.Error(w, "slug is required", http.StatusBadRequest)
		return
	}
	lib, err := s.hub.InstallFromClawHub(r.Context(), s.claw, body.Slug, body.Version)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	sendJSON(w, s.skillLibToAPIJSON(lib))
}

type installGitHTTPRequest struct {
	URL    string `json:"url"`
	Branch string `json:"branch,omitempty"`
}

func (s *Server) handleInstallSkillGit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.hub == nil {
		http.Error(w, "skills not configured", http.StatusServiceUnavailable)
		return
	}
	var body installGitHTTPRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if body.URL == "" {
		http.Error(w, "url is required", http.StatusBadRequest)
		return
	}
	lib, err := s.hub.InstallFromGit(r.Context(), body.URL, body.Branch)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	sendJSON(w, s.skillLibToAPIJSON(lib))
}

func (s *Server) handleCopySkillToAgent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.hub == nil {
		http.Error(w, "skills not configured", http.StatusServiceUnavailable)
		return
	}
	skillID := r.PathValue("id")
	agentID := r.PathValue("agentId")
	if skillID == "" || agentID == "" {
		http.Error(w, "skill id and agent id required", http.StatusBadRequest)
		return
	}
	_, err := s.hub.CopyToAgent(r.Context(), skillID, agentID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
