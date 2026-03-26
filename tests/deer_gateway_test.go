package tests

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	apigateway "lginx/internal/app/gateway"
	"lginx/pkg/harness/client"
	"lginx/pkg/harness/memory"
	"lginx/pkg/models"
)

func newDeerTestServer(t *testing.T, dataDir string) http.Handler {
	t.Helper()
	dbPath := filepath.Join(dataDir, "deer_gateway_test.db")
	if err := models.InitDB(dbPath, "sqlite"); err != nil {
		t.Fatal(err)
	}
	ts := client.NewInMemoryThreadStore()
	ms := client.NewInMemoryMessageStore()
	c := client.NewLocalClient(ts, ms)
	skillsDir := filepath.Join(dataDir, "skills")
	_ = os.MkdirAll(skillsDir, 0755)
	mem := memory.NewManager(dataDir, apigateway.NoopMemoryLLM{})
	return apigateway.NewServer(c, nil, nil, nil, dataDir, skillsDir, mem)
}

func TestDeerGatewayOpenAPI(t *testing.T) {
	dir := t.TempDir()
	srv := newDeerTestServer(t, dir)
	req := httptest.NewRequest(http.MethodGet, "/openapi.json", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("openapi %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "openapi") {
		t.Fatal("expected openapi field in body")
	}
}

func TestDeerGatewayHealth(t *testing.T) {
	dir := t.TempDir()
	srv := newDeerTestServer(t, dir)
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["status"] != "healthy" {
		t.Fatalf("expected healthy, got %v", body)
	}
}

func TestDeerGatewayModels(t *testing.T) {
	dir := t.TempDir()
	srv := newDeerTestServer(t, dir)
	req := httptest.NewRequest(http.MethodGet, "/models", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	var resp apigateway.ModelsListResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.Models) < 1 {
		t.Fatal("expected at least default model")
	}
	first := resp.Models[0].Name
	req2 := httptest.NewRequest(http.MethodGet, "/models/"+first, nil)
	rec2 := httptest.NewRecorder()
	srv.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("get model %d", rec2.Code)
	}
	req3 := httptest.NewRequest(http.MethodGet, "/models/nonexistent-model-xyz", nil)
	rec3 := httptest.NewRecorder()
	srv.ServeHTTP(rec3, req3)
	if rec3.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec3.Code)
	}
}

func TestDeerGatewayUploadsAndArtifact(t *testing.T) {
	dir := t.TempDir()
	srv := newDeerTestServer(t, dir)

	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	part, err := w.CreateFormFile("files", "hello.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write([]byte("hi")); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodPost, "/threads/t1/uploads", &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("upload %d %s", rec.Code, rec.Body.String())
	}

	reqL := httptest.NewRequest(http.MethodGet, "/threads/t1/uploads/list", nil)
	recL := httptest.NewRecorder()
	srv.ServeHTTP(recL, reqL)
	if recL.Code != http.StatusOK {
		t.Fatalf("list %d", recL.Code)
	}
	var listResp struct {
		Files []map[string]any `json:"files"`
		Count int              `json:"count"`
	}
	if err := json.Unmarshal(recL.Body.Bytes(), &listResp); err != nil {
		t.Fatal(err)
	}
	if listResp.Count != 1 {
		t.Fatalf("count=%d", listResp.Count)
	}

	reqA := httptest.NewRequest(http.MethodGet, "/threads/t1/artifacts/mnt/user-data/uploads/hello.txt", nil)
	recA := httptest.NewRecorder()
	srv.ServeHTTP(recA, reqA)
	if recA.Code != http.StatusOK {
		t.Fatalf("artifact %d %s", recA.Code, recA.Body.String())
	}
	if !strings.Contains(recA.Body.String(), "hi") {
		t.Fatal("expected file body")
	}

	reqBad := httptest.NewRequest(http.MethodGet, "/threads/t1/artifacts/etc/passwd", nil)
	recBad := httptest.NewRecorder()
	srv.ServeHTTP(recBad, reqBad)
	if recBad.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid virtual path, got %d", recBad.Code)
	}
}

func TestDeerGatewayMemoryAndMCPStub(t *testing.T) {
	dir := t.TempDir()
	srv := newDeerTestServer(t, dir)

	req := httptest.NewRequest(http.MethodGet, "/memory", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("memory %d", rec.Code)
	}

	req2 := httptest.NewRequest(http.MethodPost, "/memory/reload", nil)
	rec2 := httptest.NewRecorder()
	srv.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("reload %d", rec2.Code)
	}

	req3 := httptest.NewRequest(http.MethodGet, "/mcp/config", nil)
	rec3 := httptest.NewRecorder()
	srv.ServeHTTP(rec3, req3)
	if rec3.Code != http.StatusOK {
		t.Fatalf("mcp %d", rec3.Code)
	}

	req4 := httptest.NewRequest(http.MethodPut, "/mcp/config", strings.NewReader(`{"mcp_servers":{}}`))
	rec4 := httptest.NewRecorder()
	srv.ServeHTTP(rec4, req4)
	if rec4.Code != http.StatusOK {
		t.Fatalf("mcp put %d %s", rec4.Code, rec4.Body.String())
	}
}

func TestDeerGatewaySkillZipArtifact(t *testing.T) {
	dir := t.TempDir()
	skillsDir := filepath.Join(dir, "skills")
	_ = os.MkdirAll(skillsDir, 0755)
	zf := filepath.Join(skillsDir, "demo.skill")
	f, err := os.Create(zf)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	w, err := zw.Create("notes/hello.md")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(w, "# hi"); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	srv := newDeerTestServer(t, dir)
	req := httptest.NewRequest(http.MethodGet, "/threads/t1/artifacts/mnt/skills/demo.skill/notes/hello.md", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("artifact %d %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "hi") {
		t.Fatal("expected markdown body from zip")
	}
}

func TestDeerGatewaySuggestions(t *testing.T) {
	dir := t.TempDir()
	srv := newDeerTestServer(t, dir)
	req := httptest.NewRequest(http.MethodPost, "/threads/t1/suggestions", strings.NewReader(`{"messages":[],"n":3}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	var out struct {
		Suggestions []string `json:"suggestions"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if out.Suggestions == nil {
		t.Fatal("expected non-nil slice")
	}
}
