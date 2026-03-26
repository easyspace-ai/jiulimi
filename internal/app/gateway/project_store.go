package gateway

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"lginx/pkg/models"

	"gorm.io/gorm"
)

// Project mirrors the frontend ProjectRecord shape (JSON field names).
type Project struct {
	ID               string           `json:"id"`
	Title            string           `json:"title"`
	Description      string           `json:"description"`
	Archived         bool             `json:"archived"`
	UpdatedAt        string           `json:"updatedAt"`
	CreatedAt        string           `json:"createdAt"`
	Accent           string           `json:"accent"`
	DocumentMarkdown string           `json:"documentMarkdown"`
	Sessions         []ProjectSession `json:"sessions"`
	Uploads          []ProjectUpload  `json:"uploads"`
	Works            []ProjectWork    `json:"works"`
}

type ProjectSession struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	UpdatedAt string `json:"updatedAt"`
	ThreadID  string `json:"threadId,omitempty"`
}

type ProjectUpload struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	AddedAt string `json:"addedAt"`
	// Path 为可选存储路径或虚拟路径（如 mnt/user-data/...），供列表与预览解析。
	Path string `json:"path,omitempty"`
}

type ProjectWork struct {
	ID              string `json:"id"`
	Title           string `json:"title"`
	Snippet         string `json:"snippet"`
	CreatedAt       string `json:"createdAt"`
	ThreadID        string `json:"threadId,omitempty"`
	VirtualPath     string `json:"virtualPath,omitempty"`
	Kind            string `json:"kind,omitempty"`
	SourceMessageID string `json:"sourceMessageId,omitempty"`
}

// ProjectsWorkspace is persisted to disk and returned by GET /v1/projects/workspace.
type ProjectsWorkspace struct {
	Projects map[string]Project `json:"projects"`
	Order    []string           `json:"projectOrder"`
}

type projectPatch struct {
	Title            *string           `json:"title"`
	Description      *string           `json:"description"`
	Archived         *bool             `json:"archived"`
	Accent           *string           `json:"accent"`
	DocumentMarkdown *string           `json:"documentMarkdown"`
	Sessions         *[]ProjectSession `json:"sessions"`
	Uploads          *[]ProjectUpload  `json:"uploads"`
	Works            *[]ProjectWork    `json:"works"`
}

var validAccents = map[string]bool{
	"violet": true, "teal": true, "amber": true, "rose": true, "sky": true,
}

// ProjectStore holds projects in memory and persists to the DB (lgx_project_workspace) and optionally mirrors to a JSON file.
type ProjectStore struct {
	mu   sync.RWMutex
	path string
	db   *gorm.DB
	data ProjectsWorkspace
}

// NewProjectStore loads or creates an empty workspace. When db is non-nil (after models.InitDB), the DB is the source of truth; path is an optional mirror file (e.g. dataDir/projects.json).
func NewProjectStore(path string, db *gorm.DB) *ProjectStore {
	ps := &ProjectStore{
		path: path,
		db:   db,
		data: ProjectsWorkspace{
			Projects: make(map[string]Project),
			Order:    nil,
		},
	}
	ps.load()
	return ps
}

func (ps *ProjectStore) load() {
	ps.mu.Lock()
	defer ps.mu.Unlock()
	if ps.db != nil {
		var row models.ProjectWorkspaceRow
		if err := ps.db.First(&row, 1).Error; err == nil && strings.TrimSpace(row.Payload) != "" {
			var w ProjectsWorkspace
			if json.Unmarshal([]byte(row.Payload), &w) == nil && w.Projects != nil {
				ps.data = w
				ps.normalizeOrderLocked()
				_ = syncProjectAssetTables(ps.db, ps.data)
				return
			}
		}
	}
	b, err := os.ReadFile(ps.path)
	if err != nil || len(b) == 0 {
		return
	}
	var w ProjectsWorkspace
	if json.Unmarshal(b, &w) != nil {
		return
	}
	if w.Projects == nil {
		w.Projects = make(map[string]Project)
	}
	ps.data = w
	ps.normalizeOrderLocked()
	if ps.db != nil {
		_ = syncProjectAssetTables(ps.db, ps.data)
	}
}

func (ps *ProjectStore) saveLocked() error {
	ps.normalizeOrderLocked()
	bCompact, err := json.Marshal(ps.data)
	if err != nil {
		return err
	}
	if ps.db != nil {
		row := models.ProjectWorkspaceRow{ID: 1, Payload: string(bCompact)}
		if err := ps.db.Save(&row).Error; err != nil {
			return err
		}
		if err := syncProjectAssetTables(ps.db, ps.data); err != nil {
			return err
		}
	}
	if ps.path == "" {
		return nil
	}
	b, err := json.MarshalIndent(ps.data, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(ps.path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".projects-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	_, err = tmp.Write(b)
	if err != nil {
		tmp.Close()
		os.Remove(tmpPath)
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		os.Remove(tmpPath)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpPath)
		return err
	}
	if err := os.Rename(tmpPath, ps.path); err != nil {
		os.Remove(tmpPath)
		return err
	}
	return nil
}

// normalizeOrderLocked drops unknown ids and appends missing project ids (stable sort by UpdatedAt).
func (ps *ProjectStore) normalizeOrderLocked() {
	if ps.data.Projects == nil {
		ps.data.Projects = make(map[string]Project)
	}
	seen := make(map[string]bool)
	newOrder := make([]string, 0, len(ps.data.Order)+len(ps.data.Projects))
	for _, id := range ps.data.Order {
		if id == "" || seen[id] {
			continue
		}
		if _, ok := ps.data.Projects[id]; !ok {
			continue
		}
		seen[id] = true
		newOrder = append(newOrder, id)
	}
	type pair struct {
		id string
		t  string
	}
	var rest []pair
	for id := range ps.data.Projects {
		if seen[id] {
			continue
		}
		rest = append(rest, pair{id: id, t: ps.data.Projects[id].UpdatedAt})
	}
	sort.Slice(rest, func(i, j int) bool {
		return rest[i].t > rest[j].t
	})
	for _, p := range rest {
		newOrder = append(newOrder, p.id)
	}
	ps.data.Order = newOrder
}

// Snapshot returns a copy of the workspace.
func (ps *ProjectStore) Snapshot() ProjectsWorkspace {
	ps.mu.RLock()
	defer ps.mu.RUnlock()
	out := ProjectsWorkspace{
		Projects: make(map[string]Project, len(ps.data.Projects)),
		Order:    append([]string(nil), ps.data.Order...),
	}
	for k, v := range ps.data.Projects {
		out.Projects[k] = v
	}
	return out
}

// ReplaceAll replaces the entire workspace (used by PUT /v1/projects/workspace).
func (ps *ProjectStore) ReplaceAll(w ProjectsWorkspace) error {
	ps.mu.Lock()
	defer ps.mu.Unlock()
	if w.Projects == nil {
		w.Projects = make(map[string]Project)
	}
	ps.data.Projects = make(map[string]Project, len(w.Projects))
	for id, p := range w.Projects {
		if id == "" {
			continue
		}
		p.ID = id
		ps.normalizeProject(&p)
		ps.data.Projects[id] = p
	}
	ps.data.Order = append([]string(nil), w.Order...)
	ps.normalizeOrderLocked()
	return ps.saveLocked()
}

// CreateProject adds a project with optional title; returns the new project.
func (ps *ProjectStore) CreateProject(title string) (Project, error) {
	if strings.TrimSpace(title) == "" {
		title = "新建项目"
	}
	ps.mu.Lock()
	defer ps.mu.Unlock()
	id := newProjectID()
	t := nowISO()
	accent := pickAccent(len(ps.data.Order))
	p := Project{
		ID:               id,
		Title:            title,
		Description:      "",
		Archived:         false,
		UpdatedAt:        t,
		CreatedAt:        t,
		Accent:           accent,
		DocumentMarkdown: "# " + title + "\n\n",
		Sessions: []ProjectSession{
			{ID: "sess-" + randomHex(8), Title: "新会话", UpdatedAt: t},
		},
		Uploads: nil,
		Works:   nil,
	}
	ps.normalizeProject(&p)
	ps.data.Projects[id] = p
	ps.data.Order = append([]string{id}, ps.data.Order...)
	if err := ps.saveLocked(); err != nil {
		return Project{}, err
	}
	return p, nil
}

// Get returns one project by id.
func (ps *ProjectStore) Get(id string) (Project, bool) {
	ps.mu.RLock()
	defer ps.mu.RUnlock()
	p, ok := ps.data.Projects[id]
	return p, ok
}

// Patch merges fields into an existing project.
func (ps *ProjectStore) Patch(id string, patch projectPatch) (Project, error) {
	ps.mu.Lock()
	defer ps.mu.Unlock()
	p, ok := ps.data.Projects[id]
	if !ok {
		return Project{}, os.ErrNotExist
	}
	if patch.Title != nil {
		p.Title = *patch.Title
	}
	if patch.Description != nil {
		p.Description = *patch.Description
	}
	if patch.Archived != nil {
		p.Archived = *patch.Archived
	}
	if patch.Accent != nil {
		a := strings.TrimSpace(*patch.Accent)
		if validAccents[a] {
			p.Accent = a
		}
	}
	if patch.DocumentMarkdown != nil {
		p.DocumentMarkdown = *patch.DocumentMarkdown
	}
	if patch.Sessions != nil {
		p.Sessions = *patch.Sessions
	}
	if patch.Uploads != nil {
		p.Uploads = *patch.Uploads
	}
	if patch.Works != nil {
		p.Works = *patch.Works
	}
	p.UpdatedAt = nowISO()
	ps.normalizeProject(&p)
	ps.data.Projects[id] = p
	if err := ps.saveLocked(); err != nil {
		return Project{}, err
	}
	return p, nil
}

// Delete removes a project and its id from order.
func (ps *ProjectStore) Delete(id string) error {
	ps.mu.Lock()
	defer ps.mu.Unlock()
	if _, ok := ps.data.Projects[id]; !ok {
		return os.ErrNotExist
	}
	delete(ps.data.Projects, id)
	next := make([]string, 0, len(ps.data.Order))
	for _, x := range ps.data.Order {
		if x != id {
			next = append(next, x)
		}
	}
	ps.data.Order = next
	return ps.saveLocked()
}

// SetOrder sets display order; unknown ids are skipped; normalize appends any missing projects.
func (ps *ProjectStore) SetOrder(order []string) error {
	ps.mu.Lock()
	defer ps.mu.Unlock()
	next := make([]string, 0, len(order))
	seen := make(map[string]bool)
	for _, id := range order {
		if id == "" || seen[id] {
			continue
		}
		if _, ok := ps.data.Projects[id]; !ok {
			continue
		}
		seen[id] = true
		next = append(next, id)
	}
	ps.data.Order = next
	ps.normalizeOrderLocked()
	return ps.saveLocked()
}

func (ps *ProjectStore) normalizeProject(p *Project) {
	if p.Accent == "" || !validAccents[p.Accent] {
		p.Accent = "violet"
	}
	if p.Sessions == nil {
		p.Sessions = []ProjectSession{}
	}
	if p.Uploads == nil {
		p.Uploads = []ProjectUpload{}
	}
	if p.Works == nil {
		p.Works = []ProjectWork{}
	}
}

func nowISO() string {
	return time.Now().UTC().Format(time.RFC3339Nano)
}

func newProjectID() string {
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	return fmt.Sprintf("p-%d-%s", time.Now().UnixNano(), hex.EncodeToString(b))
}

func randomHex(nBytes int) string {
	b := make([]byte, nBytes)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func pickAccent(i int) string {
	order := []string{"violet", "teal", "amber", "rose", "sky"}
	return order[i%len(order)]
}

// ListIndexedUploads returns denormalized upload rows (lgx_project_uploads) for list UIs / SQL.
func (ps *ProjectStore) ListIndexedUploads(projectID string) ([]models.ProjectUploadIndex, error) {
	if ps.db == nil {
		return []models.ProjectUploadIndex{}, nil
	}
	var rows []models.ProjectUploadIndex
	err := ps.db.Where("project_id = ?", projectID).Order("id asc").Find(&rows).Error
	return rows, err
}

// ListIndexedWorks returns denormalized work rows (lgx_project_works).
func (ps *ProjectStore) ListIndexedWorks(projectID string) ([]models.ProjectWorkIndex, error) {
	if ps.db == nil {
		return []models.ProjectWorkIndex{}, nil
	}
	var rows []models.ProjectWorkIndex
	err := ps.db.Where("project_id = ?", projectID).Order("id asc").Find(&rows).Error
	return rows, err
}
