package workspace

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/tranchida/siroqstudio/internal/siroq"
)

// BrowseEntry represents a subdirectory returned by BrowseDir.
type BrowseEntry struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	IsSiroq bool   `json:"isSiroq"`
}

// BrowseResult describes the contents of a directory for the folder picker.
type BrowseResult struct {
	Dir     string        `json:"dir"`
	Parent  string        `json:"parent,omitempty"`
	Home    string        `json:"home,omitempty"`
	IsSiroq bool          `json:"isSiroq"`
	Entries []BrowseEntry `json:"entries"`
}

// ExpandHome expands a leading "~" or "~/" to the current user's home directory.
func ExpandHome(dir string) string {
	dir = strings.TrimSpace(dir)
	if dir == "~" {
		if h, err := os.UserHomeDir(); err == nil {
			return h
		}
	} else if strings.HasPrefix(dir, "~/") {
		if h, err := os.UserHomeDir(); err == nil {
			return filepath.Join(h, dir[2:])
		}
	}
	return dir
}

// BrowseDir lists subdirectories of dir and marks those containing a Siroq mediation.yaml.
func BrowseDir(dir string, showHidden bool) (BrowseResult, error) {
	home, _ := os.UserHomeDir()
	target := ExpandHome(dir)
	if target == "" {
		if home != "" {
			target = home
		} else {
			target = "."
		}
	}
	abs, err := filepath.Abs(target)
	if err != nil {
		return BrowseResult{}, err
	}
	info, err := os.Stat(abs)
	if err != nil {
		return BrowseResult{}, fmt.Errorf("cannot access %q: %w", abs, err)
	}
	if !info.IsDir() {
		abs = filepath.Dir(abs)
	}

	dirEntries, err := os.ReadDir(abs)
	if err != nil {
		return BrowseResult{}, fmt.Errorf("cannot read %q: %w", abs, err)
	}

	entries := make([]BrowseEntry, 0, len(dirEntries))
	for _, de := range dirEntries {
		name := de.Name()
		if !showHidden && strings.HasPrefix(name, ".") {
			continue
		}
		if name == "node_modules" {
			continue
		}
		full := filepath.Join(abs, name)
		isDir := de.IsDir()
		if !isDir && de.Type()&os.ModeSymlink != 0 {
			if st, err := os.Stat(full); err == nil && st.IsDir() {
				isDir = true
			}
		}
		if !isDir {
			continue
		}
		entries = append(entries, BrowseEntry{
			Name:    name,
			Path:    full,
			IsSiroq: siroq.IsSiroqDir(full),
		})
	}

	// Sort Siroq mediation bundles first, then alphabetically (case-insensitive)
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].IsSiroq != entries[j].IsSiroq {
			return entries[i].IsSiroq
		}
		return strings.ToLower(entries[i].Name) < strings.ToLower(entries[j].Name)
	})

	parent := filepath.Dir(abs)
	if parent == abs {
		parent = ""
	}

	return BrowseResult{
		Dir:     abs,
		Parent:  parent,
		Home:    home,
		IsSiroq: siroq.IsSiroqDir(abs),
		Entries: entries,
	}, nil
}
