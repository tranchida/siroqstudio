package server

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/tranchida/siroqstudio/internal/catalog"
	"github.com/tranchida/siroqstudio/internal/model"
	"github.com/tranchida/siroqstudio/internal/siroq"
	"github.com/tranchida/siroqstudio/internal/workspace"
)

// Server exposes the Siroq Mediation Studio REST API and embedded Web UI.
type Server struct {
	ws  *workspace.Manager
	mux *http.ServeMux
}

// New creates a configured Studio HTTP Server.
func New(ws *workspace.Manager) *Server {
	s := &Server{
		ws:  ws,
		mux: http.NewServeMux(),
	}
	s.registerRoutes()
	return s
}

// Handler returns the root HTTP handler with CORS headers for local Vite dev mode.
func (s *Server) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		s.mux.ServeHTTP(w, r)
	})
}

// Close releases any server resources.
func (s *Server) Close() error {
	return nil
}

func (s *Server) registerRoutes() {
	s.mux.HandleFunc("GET /api/health", s.handleHealth)
	s.mux.HandleFunc("GET /api/catalog", s.handleCatalog)

	s.mux.HandleFunc("GET /api/project", s.handleGetProject)
	s.mux.HandleFunc("PUT /api/project", s.handleSaveProject)
	s.mux.HandleFunc("POST /api/project/validate", s.handleValidateProject)
	s.mux.HandleFunc("GET /api/workspace/browse", s.handleBrowseWorkspace)
	s.mux.HandleFunc("POST /api/workspace/open", s.handleOpenWorkspace)

	s.mux.HandleFunc("POST /api/siroq/preview", s.handleSiroqPreview)
	s.mux.HandleFunc("POST /api/siroq/export", s.handleSiroqExport)
	s.mux.HandleFunc("GET /api/siroq/assets", s.handleListSiroqAssets)
	s.mux.HandleFunc("GET /api/siroq/asset", s.handleReadSiroqAsset)
	s.mux.HandleFunc("PUT /api/siroq/asset", s.handleWriteSiroqAsset)
	s.mux.HandleFunc("DELETE /api/siroq/asset", s.handleDeleteSiroqAsset)
	s.mux.HandleFunc("POST /api/siroq/test", s.handleRunSiroqTests)

	// Embedded SPA static files
	s.mux.Handle("/", s.spaHandler())
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status": "ok",
		"time":   time.Now().UTC(),
	})
}

func (s *Server) handleCatalog(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, catalog.DefaultCatalog())
}

func (s *Server) handleGetProject(w http.ResponseWriter, _ *http.Request) {
	p, exists, err := s.ws.Load()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	files, _ := siroq.GenerateBundleFiles(p)
	writeJSON(w, http.StatusOK, map[string]any{
		"project":           p,
		"files":             files,
		"path":              s.ws.ProjectPath(),
		"workspaceDir":      s.ws.GetDir(),
		"exists":            exists,
		"siroqBinAvailable": siroq.FindBinary() != "",
		"validation":        model.Validate(p),
	})
}

func (s *Server) handleBrowseWorkspace(w http.ResponseWriter, r *http.Request) {
	dir := r.URL.Query().Get("dir")
	if strings.TrimSpace(dir) == "" {
		dir = s.ws.GetDir()
	}
	showHidden := r.URL.Query().Get("showHidden") == "true"
	res, err := workspace.BrowseDir(dir, showHidden)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleOpenWorkspace(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Dir    string `json:"dir"`
		Create bool   `json:"create,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("invalid request: %v", err))
		return
	}
	if err := s.ws.SetDir(req.Dir, req.Create); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	s.handleGetProject(w, r)
}

func (s *Server) handleSaveProject(w http.ResponseWriter, r *http.Request) {
	var p model.MediationProject
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("invalid project JSON: %v", err))
		return
	}
	p.ApplyDefaults()
	if err := s.ws.Save(&p); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	files, _ := siroq.GenerateBundleFiles(&p)
	writeJSON(w, http.StatusOK, map[string]any{
		"saved":      true,
		"path":       s.ws.ProjectPath(),
		"files":      files,
		"validation": model.Validate(&p),
	})
}

func (s *Server) handleValidateProject(w http.ResponseWriter, r *http.Request) {
	var p model.MediationProject
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("invalid project JSON: %v", err))
		return
	}
	p.ApplyDefaults()
	writeJSON(w, http.StatusOK, model.Validate(&p))
}

func (s *Server) handleSiroqPreview(w http.ResponseWriter, r *http.Request) {
	var p model.MediationProject
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("invalid project JSON: %v", err))
		return
	}
	files, err := siroq.GenerateBundleFiles(&p)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"files":      files,
		"validation": model.Validate(&p),
	})
}

func (s *Server) handleSiroqExport(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Project   model.MediationProject `json:"project"`
		OutputDir string                 `json:"outputDir,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("invalid export request: %v", err))
		return
	}
	res, err := s.ws.ExportSiroqBundle(&req.Project, req.OutputDir)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleListSiroqAssets(w http.ResponseWriter, _ *http.Request) {
	assets, err := siroq.ListAssets(s.ws.GetDir())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"assets": assets})
}

func (s *Server) handleReadSiroqAsset(w http.ResponseWriter, r *http.Request) {
	relPath := r.URL.Query().Get("path")
	asset, err := siroq.ReadAsset(s.ws.GetDir(), relPath)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, asset)
}

func (s *Server) handleWriteSiroqAsset(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Path    string `json:"path"`
		Content string `json:"content"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("invalid request: %v", err))
		return
	}
	if err := siroq.WriteAsset(s.ws.GetDir(), req.Path, req.Content); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"saved": true, "path": req.Path})
}

func (s *Server) handleDeleteSiroqAsset(w http.ResponseWriter, r *http.Request) {
	relPath := r.URL.Query().Get("path")
	if err := siroq.DeleteAsset(s.ws.GetDir(), relPath); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"deleted": true, "path": relPath})
}

func (s *Server) handleRunSiroqTests(w http.ResponseWriter, r *http.Request) {
	res := siroq.RunTests(r.Context(), s.ws.GetDir())
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) spaHandler() http.Handler {
	sub, err := fs.Sub(embeddedUI, "dist")
	if err != nil {
		return http.NotFoundHandler()
	}
	fileServer := http.FileServer(http.FS(sub))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cleanPath := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if cleanPath == "" {
			cleanPath = "index.html"
		}
		if f, err := sub.Open(cleanPath); err == nil {
			_ = f.Close()
			fileServer.ServeHTTP(w, r)
			return
		}
		if indexBytes, err := fs.ReadFile(sub, "index.html"); err == nil {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(indexBytes)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("Siroq Studio backend is running. Run `make build` to embed the frontend.\n"))
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]any{"error": msg})
}
