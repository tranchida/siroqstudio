package siroq

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tranchida/siroqstudio/internal/model"
)

func TestRoundTripSiroqYAML(t *testing.T) {
	p := model.DefaultSampleProject()
	p.ApplyDefaults()

	files, err := GenerateBundleFiles(p)
	if err != nil {
		t.Fatalf("GenerateBundleFiles failed: %v", err)
	}
	byPath := make(map[string]string, len(files))
	for _, f := range files {
		byPath[f.Path] = f.Content
	}

	if !strings.Contains(byPath["mediation.yaml"], "apiVersion: siroq/v1") {
		t.Errorf("expected siroq/v1 manifest, got:\n%s", byPath["mediation.yaml"])
	}
	if !strings.Contains(byPath["routes/main.yaml"], "id: process-order") {
		t.Errorf("expected process-order route in routes/main.yaml, got:\n%s", byPath["routes/main.yaml"])
	}
	if _, ok := byPath["scripts/classify.js"]; !ok {
		t.Errorf("expected scripts/classify.js stub to be generated")
	}
	if _, ok := byPath["tests/main.test.yaml"]; !ok {
		t.Errorf("expected tests/main.test.yaml stub to be generated")
	}

	parsed, err := ParseCamelYAMLRoutes([]byte(byPath["routes/main.yaml"]))
	if err != nil {
		t.Fatalf("ParseCamelYAMLRoutes failed: %v", err)
	}
	if len(parsed) != 1 {
		t.Fatalf("expected 1 parsed route, got %d", len(parsed))
	}
}

func TestRoundTripAllStepTypesAndRawFallback(t *testing.T) {
	rawRoutesYAML := `- route:
    id: full-eip-route
    from:
      uri: "direct:start"
      steps:
        - setProperty:
            name: traceId
            simple: "${header.X-Trace}"
        - removeHeader:
            name: X-Internal
        - removeProperty:
            name: oldProp
        - pollEnrich:
            uri: "direct:lookup"
        - throttle:
            constant: 25
            timePeriodMillis: 2000
        - claimCheck:
            operation: Push
        - split:
            tokenize: ","
            steps:
              - log: "part: ${body}"
              - stop: {}
`
	routes, err := ParseCamelYAMLRoutes([]byte(rawRoutesYAML))
	if err != nil {
		t.Fatalf("ParseCamelYAMLRoutes failed: %v", err)
	}
	if len(routes) != 1 {
		t.Fatalf("expected 1 route, got %d", len(routes))
	}

	nodeTypes := make(map[string]bool)
	for _, n := range routes[0].Nodes {
		nodeTypes[n.Type] = true
	}
	for _, want := range []string{
		"endpoint.from",
		"eip.setProperty",
		"eip.removeHeader",
		"eip.removeProperty",
		"eip.pollEnrich",
		"eip.throttle",
		"eip.rawStep",
		"eip.split",
		"eip.log",
		"eip.stop",
	} {
		if !nodeTypes[want] {
			t.Errorf("expected node type %q after parse; got types: %+v", want, nodeTypes)
		}
	}

	proj := &model.MediationProject{
		APIVersion: SiroqAPIVersion,
		Kind:       SiroqKind,
		Metadata:   model.ProjectMetadata{Name: "full-test"},
		Siroq:      model.SiroqSpec{Version: "1.0.0", TargetGroup: "default"},
		Routes:     routes,
	}
	_, outYAML, err := RenderSiroqYAML(proj)
	if err != nil {
		t.Fatalf("RenderSiroqYAML failed: %v", err)
	}
	for _, want := range []string{"setProperty:", "removeHeader:", "removeProperty:", "pollEnrich:", "throttle:", "timePeriodMillis: 2000", "claimCheck:", "split:", "tokenize:", "stop:"} {
		if !strings.Contains(outYAML, want) {
			t.Errorf("expected %q in round-tripped YAML, got:\n%s", want, outYAML)
		}
	}
}

func TestMultiRouteFilesPreservedOnSave(t *testing.T) {
	dir := t.TempDir()
	p := &model.MediationProject{
		APIVersion: SiroqAPIVersion,
		Kind:       SiroqKind,
		Metadata:   model.ProjectMetadata{Name: "multi"},
		Siroq:      model.SiroqSpec{Version: "1.0.0", TargetGroup: "default"},
		Routes: []model.Route{
			{
				ID:         "ingest",
				SourceFile: "routes/ingest.yaml",
				Nodes: []model.Node{
					{ID: "n1", Type: "endpoint.from", Config: map[string]any{"uri": "direct:ingest"}},
				},
			},
			{
				ID:         "notify",
				SourceFile: "routes/notify.yaml",
				Nodes: []model.Node{
					{ID: "n1", Type: "endpoint.from", Config: map[string]any{"uri": "direct:notify"}},
				},
			},
		},
	}

	if err := SaveBundle(dir, p); err != nil {
		t.Fatalf("SaveBundle failed: %v", err)
	}
	for _, f := range []string{"routes/ingest.yaml", "routes/notify.yaml", ".siroqstudio/layout.json"} {
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(f))); err != nil {
			t.Errorf("expected %s to exist: %v", f, err)
		}
	}
	loaded, err := LoadBundle(dir)
	if err != nil {
		t.Fatalf("LoadBundle failed: %v", err)
	}
	if len(loaded.Routes) != 2 {
		t.Fatalf("expected 2 routes, got %d", len(loaded.Routes))
	}
	if loaded.Routes[0].SourceFile != "routes/ingest.yaml" || loaded.Routes[1].SourceFile != "routes/notify.yaml" {
		t.Errorf("unexpected source files: %q, %q", loaded.Routes[0].SourceFile, loaded.Routes[1].SourceFile)
	}
}

func TestRecursiveAssetsAndPathSafety(t *testing.T) {
	dir := t.TempDir()
	if err := WriteAsset(dir, "scripts/orders/enrich.js", "export function process() {}"); err != nil {
		t.Fatalf("WriteAsset nested script failed: %v", err)
	}
	if err := WriteAsset(dir, "scripts/orders/enrich.test.mjs", "// unit test"); err != nil {
		t.Fatalf("WriteAsset unit test failed: %v", err)
	}
	if err := WriteAsset(dir, "tests/main.test.yaml", "cases: []\n"); err != nil {
		t.Fatalf("WriteAsset test yaml failed: %v", err)
	}
	if err := WriteAsset(dir, "../escape.js", "nope"); err == nil {
		t.Fatalf("expected error on path traversal")
	}

	assets, err := ListAssets(dir)
	if err != nil {
		t.Fatalf("ListAssets failed: %v", err)
	}
	if len(assets) != 3 {
		t.Fatalf("expected 3 assets, got %d: %+v", len(assets), assets)
	}
	kinds := map[string]string{}
	for _, a := range assets {
		kinds[a.Path] = a.Kind
	}
	if kinds["scripts/orders/enrich.js"] != "script" ||
		kinds["scripts/orders/enrich.test.mjs"] != "unit" ||
		kinds["tests/main.test.yaml"] != "test" {
		t.Errorf("unexpected asset kinds: %+v", kinds)
	}
}

func TestLoadSaveRoundTripRealScannageBundle(t *testing.T) {
	sampleDir := os.Getenv("SIROQ_SAMPLE_DIR")
	if sampleDir == "" {
		sampleDir = filepath.Join("..", "..", "..", "siroq-samples", "scannage")
	}
	if !IsSiroqDir(sampleDir) {
		t.Skip("local siroq-samples/scannage not present")
	}

	p, err := LoadBundle(sampleDir)
	if err != nil {
		t.Fatalf("LoadBundle failed: %v", err)
	}
	if p.Metadata.Name != "scannage" {
		t.Errorf("expected name=scannage, got %q", p.Metadata.Name)
	}
	if len(p.Routes) != 2 {
		t.Fatalf("expected 2 routes in scannage, got %d", len(p.Routes))
	}

	val := model.Validate(p)
	if !val.Valid {
		t.Errorf("expected scannage bundle to validate cleanly, got diagnostics: %+v", val.Diagnostics)
	}

	// Copy scannage to temp dir, save via Studio SaveBundle, and run `siroq test` on the saved bundle!
	tmpDir := t.TempDir()
	if err := copyDir(sampleDir, tmpDir); err != nil {
		t.Fatalf("copyDir failed: %v", err)
	}
	if err := SaveBundle(tmpDir, p); err != nil {
		t.Fatalf("SaveBundle on copied scannage failed: %v", err)
	}

	if FindBinary() != "" && os.Getenv("SKIP_SIROQ_CLI_TEST") == "" {
		res := RunTests(context.Background(), tmpDir)
		if !res.Passed {
			t.Errorf("siroq test on round-tripped scannage failed (exit=%d): %s\n%s", res.ExitCode, res.Error, res.Output)
		}
	}
}

func copyDir(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		if strings.HasPrefix(d.Name(), ".") {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
}
