package siroq

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/tranchida/siroqstudio/internal/model"
)

// BundleAsset represents an editable script or test file inside a Siroq mediation directory.
type BundleAsset struct {
	Path    string `json:"path"` // relative path: "scripts/classify.js" or "tests/main.test.yaml"
	Kind    string `json:"kind"` // "script" | "unit" | "test" | "types"
	Size    int64  `json:"size"`
	Content string `json:"content,omitempty"`
}

func classifyAssetKind(relPath string) string {
	lower := strings.ToLower(relPath)
	if strings.HasPrefix(lower, "tests/") {
		return "test"
	}
	if strings.HasSuffix(lower, ".d.ts") {
		return "types"
	}
	for _, suf := range []string{".test.js", ".spec.js", ".test.mjs", ".spec.mjs"} {
		if strings.HasSuffix(lower, suf) {
			return "unit"
		}
	}
	return "script"
}

// ListAssets recursively returns all non-hidden files under scripts/ and tests/ inside dir.
func ListAssets(dir string) ([]BundleAsset, error) {
	var assets []BundleAsset
	for _, sub := range []string{"scripts", "tests"} {
		root := filepath.Join(dir, sub)
		if _, err := os.Stat(root); os.IsNotExist(err) {
			continue
		}
		err := filepath.WalkDir(root, func(p string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			name := d.Name()
			if p != root && (strings.HasPrefix(name, ".") || name == "node_modules") {
				if d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			if d.IsDir() || d.Type()&os.ModeSymlink != 0 {
				return nil
			}
			info, err := d.Info()
			if err != nil {
				return nil
			}
			rel, err := filepath.Rel(dir, p)
			if err != nil {
				return nil
			}
			slashRel := filepath.ToSlash(rel)
			assets = append(assets, BundleAsset{
				Path: slashRel,
				Kind: classifyAssetKind(slashRel),
				Size: info.Size(),
			})
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	sort.Slice(assets, func(i, j int) bool { return assets[i].Path < assets[j].Path })
	return assets, nil
}

// ReadAsset reads a single script or test file safely confined to scripts/ or tests/.
func ReadAsset(dir, relPath string) (BundleAsset, error) {
	full, cleanRel, err := resolveAssetPath(dir, relPath)
	if err != nil {
		return BundleAsset{}, err
	}
	data, err := os.ReadFile(full)
	if err != nil {
		return BundleAsset{}, err
	}
	return BundleAsset{
		Path:    cleanRel,
		Kind:    classifyAssetKind(cleanRel),
		Size:    int64(len(data)),
		Content: string(data),
	}, nil
}

// WriteAsset writes content to a script or test file safely confined to scripts/ or tests/.
func WriteAsset(dir, relPath, content string) error {
	full, _, err := resolveAssetPath(dir, relPath)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return err
	}
	return os.WriteFile(full, []byte(content), 0o644)
}

// DeleteAsset removes a script or test file safely confined to scripts/ or tests/.
func DeleteAsset(dir, relPath string) error {
	full, _, err := resolveAssetPath(dir, relPath)
	if err != nil {
		return err
	}
	return os.Remove(full)
}

func resolveAssetPath(dir, relPath string) (string, string, error) {
	clean := filepath.ToSlash(filepath.Clean(strings.TrimPrefix(relPath, "/")))
	if strings.Contains(clean, "..") || strings.ContainsRune(clean, '\x00') {
		return "", "", fmt.Errorf("invalid asset path %q", relPath)
	}
	if !strings.HasPrefix(clean, "scripts/") && !strings.HasPrefix(clean, "tests/") {
		return "", "", fmt.Errorf("asset path must be inside scripts/ or tests/: %q", relPath)
	}
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return "", "", err
	}
	full := filepath.Join(absDir, filepath.FromSlash(clean))
	if !strings.HasPrefix(full, absDir+string(filepath.Separator)) {
		return "", "", fmt.Errorf("path escapes workspace directory")
	}
	return full, clean, nil
}

// ScriptStub returns a starter sandboxed ES module JS processor for Siroq.
func ScriptStub(name string) string {
	return fmt.Sprintf(`/// <reference path="./siroq.d.ts" />

/**
 * Siroq sandboxed JavaScript processor: script:%s
 * @param {SiroqExchange} exchange
 */
export function process(exchange) {
  const body = exchange.body();
  exchange.setHeader("X-Script", "%s");
  exchange.setBody(body);
}
`, name, name)
}

// TestSuiteStub returns a starter offline Siroq integration test YAML.
func TestSuiteStub(p *model.MediationProject) string {
	routeID := "main"
	if len(p.Routes) > 0 && p.Routes[0].ID != "" {
		routeID = p.Routes[0].ID
	}
	return fmt.Sprintf(`# Offline integration tests executed with: siroq test .
props: {}
secrets: {}
mocks: {}

cases:
  - name: "Happy path for %s"
    route: %s
    input:
      headers: {}
      body: '{"sample":true}'
    expect:
      status: OK
`, p.Metadata.Name, routeID)
}

// SiroqDTSContent provides TypeScript/JSDoc typings for SiroqExchange.
const SiroqDTSContent = `interface SiroqExchange {
  readonly correlationId: string;
  body(): string;
  json(): any;
  setBody(value: any): void;
  setJson(value: any): void;
  header(name: string): any;
  headers(): Record<string, any>;
  setHeader(name: string, value: any): void;
  removeHeader(name: string): void;
  property(name: string): any;
  setProperty(name: string, value: any): void;
  prop(key: string): string | null;
  secret(key: string): string | null;
  stop(): void;
  log(...args: any[]): void;
}
`
