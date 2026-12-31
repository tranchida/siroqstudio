package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/tranchida/siroqstudio/internal/model"
	"github.com/tranchida/siroqstudio/internal/workspace"
)

func TestServerEndpoints(t *testing.T) {
	dir := t.TempDir()
	ws := workspace.NewManager(dir)
	srv := New(ws)
	handler := srv.Handler()

	// GET /api/health
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/health = %d", rec.Code)
	}

	// GET /api/catalog
	req = httptest.NewRequest(http.MethodGet, "/api/catalog", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/catalog = %d", rec.Code)
	}

	// GET /api/project (returns sample project when empty)
	req = httptest.NewRequest(http.MethodGet, "/api/project", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/project = %d", rec.Code)
	}

	// PUT /api/project
	proj := model.DefaultSampleProject()
	body, _ := json.Marshal(proj)
	req = httptest.NewRequest(http.MethodPut, "/api/project", bytes.NewReader(body))
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT /api/project = %d: %s", rec.Code, rec.Body.String())
	}

	// PUT & GET & DELETE /api/siroq/asset
	assetBody, _ := json.Marshal(map[string]string{
		"path":    "scripts/hello.js",
		"content": "export function process(exchange) {}",
	})
	req = httptest.NewRequest(http.MethodPut, "/api/siroq/asset", bytes.NewReader(assetBody))
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT /api/siroq/asset = %d: %s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/api/siroq/asset?path=scripts/hello.js", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/siroq/asset = %d: %s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodDelete, "/api/siroq/asset?path=scripts/hello.js", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("DELETE /api/siroq/asset = %d: %s", rec.Code, rec.Body.String())
	}

	// POST /api/workspace/open with create=true
	newDir := filepath.Join(t.TempDir(), "fresh-mediation")
	openBody, _ := json.Marshal(map[string]any{"dir": newDir, "create": true})
	req = httptest.NewRequest(http.MethodPost, "/api/workspace/open", bytes.NewReader(openBody))
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/workspace/open (create=true) = %d: %s", rec.Code, rec.Body.String())
	}

	// GET /api/workspace/browse on parent of dir (which contains a saved mediation.yaml)
	req = httptest.NewRequest(http.MethodGet, "/api/workspace/browse?dir="+filepath.Dir(dir), nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/workspace/browse = %d: %s", rec.Code, rec.Body.String())
	}
	var browse workspace.BrowseResult
	if err := json.Unmarshal(rec.Body.Bytes(), &browse); err != nil {
		t.Fatalf("unmarshal browse response: %v", err)
	}
	foundSiroq := false
	for _, e := range browse.Entries {
		if e.Path == dir && e.IsSiroq {
			foundSiroq = true
		}
	}
	if !foundSiroq {
		t.Fatalf("expected browse to detect Siroq bundle at %s, got entries: %+v", dir, browse.Entries)
	}
}
