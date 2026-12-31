package workspace

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/tranchida/siroqstudio/internal/model"
	"github.com/tranchida/siroqstudio/internal/siroq"
)

const ProjectFileName = "mediation.yaml"

// Manager handles reading/writing Siroq ESB mediation bundles on disk.
type Manager struct {
	mu  sync.RWMutex
	Dir string
}

// NewManager creates a workspace Manager rooted at dir.
func NewManager(dir string) *Manager {
	if abs, err := filepath.Abs(dir); err == nil {
		dir = abs
	}
	return &Manager{Dir: dir}
}

// GetDir returns the current workspace directory safely.
func (m *Manager) GetDir() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.Dir
}

// SetDir switches the active workspace directory (creating it if create is true).
func (m *Manager) SetDir(dir string, create bool) error {
	dir = ExpandHome(dir)
	if dir == "" {
		return fmt.Errorf("directory path is required")
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	if create {
		if err := os.MkdirAll(abs, 0o755); err != nil {
			return fmt.Errorf("cannot create directory %q: %w", abs, err)
		}
	}
	info, err := os.Stat(abs)
	if err != nil {
		return fmt.Errorf("cannot access directory %q: %w", abs, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("%q is not a directory", abs)
	}
	m.mu.Lock()
	m.Dir = abs
	m.mu.Unlock()
	return nil
}

// ProjectPath returns the full path to mediation.yaml.
func (m *Manager) ProjectPath() string {
	return filepath.Join(m.GetDir(), ProjectFileName)
}

// Load reads a Siroq mediation bundle from disk, or returns the default sample bundle if none exists yet.
func (m *Manager) Load() (*model.MediationProject, bool, error) {
	dir := m.GetDir()
	if siroq.IsSiroqDir(dir) {
		p, err := siroq.LoadBundle(dir)
		if err != nil {
			return nil, true, err
		}
		return p, true, nil
	}
	return model.DefaultSampleProject(), false, nil
}

// Save writes the Siroq mediation bundle (mediation.yaml, routes/*.yaml, .siroqstudio/layout.json).
func (m *Manager) Save(p *model.MediationProject) error {
	dir := m.GetDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("failed to create project directory: %w", err)
	}
	p.ApplyDefaults()
	return siroq.SaveBundle(dir, p)
}

// ExportResult describes the outcome of writing a Siroq bundle to disk.
type ExportResult struct {
	OutputDir string   `json:"outputDir"`
	Written   []string `json:"written"`
	Preserved []string `json:"preserved"`
}

// ExportSiroqBundle writes all generated Siroq bundle files (mediation.yaml, routes/main.yaml,
// scripts/*.js stubs, scripts/siroq.d.ts, tests/main.test.yaml) without overwriting existing scripts/tests.
func (m *Manager) ExportSiroqBundle(p *model.MediationProject, outputDir string) (ExportResult, error) {
	files, err := siroq.GenerateBundleFiles(p)
	if err != nil {
		return ExportResult{}, err
	}

	dir := m.GetDir()
	if strings.TrimSpace(outputDir) == "" {
		outputDir = dir
	} else if !filepath.IsAbs(outputDir) {
		outputDir = filepath.Join(dir, outputDir)
	}

	res := ExportResult{OutputDir: outputDir}
	for _, f := range files {
		fullPath := filepath.Join(outputDir, filepath.FromSlash(f.Path))
		if f.PreserveIfExists {
			if _, err := os.Stat(fullPath); err == nil {
				res.Preserved = append(res.Preserved, f.Path)
				continue
			}
		}
		if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
			return res, fmt.Errorf("failed to create directory for %s: %w", f.Path, err)
		}
		if err := os.WriteFile(fullPath, []byte(f.Content), 0o644); err != nil {
			return res, fmt.Errorf("failed to write %s: %w", f.Path, err)
		}
		res.Written = append(res.Written, f.Path)
	}
	return res, nil
}
