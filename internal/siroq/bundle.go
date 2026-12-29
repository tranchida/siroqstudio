package siroq

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/tranchida/siroqstudio/internal/model"
	"go.yaml.in/yaml/v3"
)

// BundleFile represents a single generated file in a Siroq mediation bundle.
type BundleFile struct {
	Path             string `json:"path"`
	Content          string `json:"content"`
	Language         string `json:"language"`
	PreserveIfExists bool   `json:"preserveIfExists,omitempty"`
}

const (
	SiroqAPIVersion = "siroq/v1"
	SiroqKind       = "Mediation"
	LayoutRelPath   = ".siroqstudio/layout.json"
	DefaultRouteRel = "routes/main.yaml"
)

// Manifest represents a Siroq mediation.yaml file (apiVersion: siroq/v1).
type Manifest struct {
	APIVersion string          `yaml:"apiVersion"`
	Kind       string          `yaml:"kind"`
	Metadata   ManifestMeta    `yaml:"metadata"`
	Spec       model.SiroqSpec `yaml:"spec"`
}

// ManifestMeta holds Siroq mediation metadata.
type ManifestMeta struct {
	Name        string `yaml:"name"`
	Version     string `yaml:"version"`
	Description string `yaml:"description,omitempty"`
}

type savedLayout struct {
	Routes map[string]map[string]model.Position `json:"routes"`
}

// IsSiroqDir reports whether dir contains a Siroq mediation.yaml manifest (apiVersion: siroq/v1).
func IsSiroqDir(dir string) bool {
	data, err := os.ReadFile(filepath.Join(dir, "mediation.yaml"))
	if err != nil {
		return false
	}
	var head struct {
		APIVersion string `yaml:"apiVersion"`
		Kind       string `yaml:"kind"`
	}
	if err := yaml.Unmarshal(data, &head); err != nil {
		return false
	}
	return head.APIVersion == SiroqAPIVersion || strings.EqualFold(head.Kind, SiroqKind)
}

// LoadBundle loads a native Siroq mediation directory (mediation.yaml + routes/*.yaml + optional .siroqstudio/layout.json).
func LoadBundle(dir string) (*model.MediationProject, error) {
	manifestBytes, err := os.ReadFile(filepath.Join(dir, "mediation.yaml"))
	if err != nil {
		return nil, fmt.Errorf("failed to read Siroq mediation.yaml: %w", err)
	}
	var manifest Manifest
	if err := yaml.Unmarshal(manifestBytes, &manifest); err != nil {
		return nil, fmt.Errorf("failed to parse Siroq mediation.yaml: %w", err)
	}

	siroqSpec := manifest.Spec
	siroqSpec.Version = manifest.Metadata.Version
	if siroqSpec.Version == "" {
		siroqSpec.Version = "1.0.0"
	}
	if siroqSpec.TargetGroup == "" {
		siroqSpec.TargetGroup = "default"
	}

	proj := &model.MediationProject{
		APIVersion: SiroqAPIVersion,
		Kind:       SiroqKind,
		Metadata: model.ProjectMetadata{
			Name:        manifest.Metadata.Name,
			Description: manifest.Metadata.Description,
		},
		Siroq: siroqSpec,
	}

	layout := loadLayout(dir)

	// Load all routes/*.yaml and routes/*.yml sorted by filename
	routesDir := filepath.Join(dir, "routes")
	entries, err := os.ReadDir(routesDir)
	if err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("failed to read routes/: %w", err)
	}
	var routeFiles []string
	for _, e := range entries {
		if e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		ext := strings.ToLower(filepath.Ext(e.Name()))
		if ext == ".yaml" || ext == ".yml" {
			routeFiles = append(routeFiles, filepath.Join(routesDir, e.Name()))
		}
	}
	sort.Strings(routeFiles)

	for _, rf := range routeFiles {
		data, err := os.ReadFile(rf)
		if err != nil {
			return nil, fmt.Errorf("failed to read %s: %w", rf, err)
		}
		parsedRoutes, err := ParseCamelYAMLRoutes(data)
		if err != nil {
			return nil, fmt.Errorf("failed to parse %s: %w", filepath.Base(rf), err)
		}
		relRoutePath := filepath.ToSlash(filepath.Join("routes", filepath.Base(rf)))
		for i := range parsedRoutes {
			parsedRoutes[i].SourceFile = relRoutePath
			applyLayout(&parsedRoutes[i], layout)
			proj.Routes = append(proj.Routes, parsedRoutes[i])
		}
	}

	proj.ApplyDefaults()
	return proj, nil
}

// SaveBundle writes a Siroq MediationProject back to mediation.yaml, routes/*.yaml, and .siroqstudio/layout.json.
func SaveBundle(dir string, p *model.MediationProject) error {
	if err := os.MkdirAll(filepath.Join(dir, "routes"), 0o755); err != nil {
		return fmt.Errorf("failed to create routes/: %w", err)
	}

	manifestYAML, routeFiles, err := RenderSiroqFiles(p)
	if err != nil {
		return err
	}

	if err := os.WriteFile(filepath.Join(dir, "mediation.yaml"), []byte(manifestYAML), 0o644); err != nil {
		return fmt.Errorf("failed to write mediation.yaml: %w", err)
	}
	for _, rf := range routeFiles {
		full := filepath.Join(dir, filepath.FromSlash(rf.Path))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			return fmt.Errorf("failed to create directory for %s: %w", rf.Path, err)
		}
		if err := os.WriteFile(full, []byte(rf.Content), 0o644); err != nil {
			return fmt.Errorf("failed to write %s: %w", rf.Path, err)
		}
	}

	// Save visual positions in hidden .siroqstudio/layout.json (ignored by Siroq ZIP packer)
	if err := saveLayout(dir, p); err != nil {
		return err
	}
	return nil
}

// GenerateBundleFiles produces all preview/export files for a Siroq mediation bundle.
func GenerateBundleFiles(p *model.MediationProject) ([]BundleFile, error) {
	p.ApplyDefaults()
	manifestYAML, routeFiles, err := RenderSiroqFiles(p)
	if err != nil {
		return nil, err
	}

	files := make([]BundleFile, 0, 1+len(routeFiles)+4)
	files = append(files, BundleFile{Path: "mediation.yaml", Content: manifestYAML, Language: "yaml"})
	files = append(files, routeFiles...)

	// Discover referenced JS scripts
	scripts := make(map[string]bool)
	for _, r := range p.Routes {
		for _, n := range r.Nodes {
			if n.Type == "eip.script" {
				if s := strings.TrimSpace(n.ConfigString("script", "")); s != "" {
					scripts[strings.TrimSuffix(s, ".js")] = true
				}
			} else if n.Type == "eip.processRef" {
				ref := strings.TrimSpace(n.ConfigString("ref", ""))
				if strings.HasPrefix(ref, "script:") {
					s := strings.TrimSuffix(strings.TrimPrefix(ref, "script:"), ".js")
					if s != "" {
						scripts[s] = true
					}
				}
			}
		}
	}

	if len(scripts) > 0 {
		files = append(files, BundleFile{
			Path:             "scripts/siroq.d.ts",
			Content:          SiroqDTSContent,
			Language:         "typescript",
			PreserveIfExists: true,
		})
		names := make([]string, 0, len(scripts))
		for k := range scripts {
			names = append(names, k)
		}
		sort.Strings(names)
		for _, name := range names {
			files = append(files, BundleFile{
				Path:             fmt.Sprintf("scripts/%s.js", name),
				Content:          ScriptStub(name),
				Language:         "javascript",
				PreserveIfExists: true,
			})
		}
	}

	files = append(files, BundleFile{
		Path:             "tests/main.test.yaml",
		Content:          TestSuiteStub(p),
		Language:         "yaml",
		PreserveIfExists: true,
	})

	return files, nil
}

// RenderSiroqYAML renders mediation.yaml (siroq/v1) and combined routes/main.yaml (GoCamel YAML DSL).
func RenderSiroqYAML(p *model.MediationProject) (manifestYAML string, routesYAML string, err error) {
	m, routeFiles, err := RenderSiroqFiles(p)
	if err != nil {
		return "", "", err
	}
	if len(routeFiles) == 1 {
		return m, routeFiles[0].Content, nil
	}
	var allEntries []map[string]any
	for _, r := range p.Routes {
		if entry := buildCamelYAMLRoute(r); entry != nil {
			allEntries = append(allEntries, entry)
		}
	}
	rBytes, err := yaml.Marshal(allEntries)
	if err != nil {
		return "", "", fmt.Errorf("failed to marshal Siroq routes YAML: %w", err)
	}
	return m, string(rBytes), nil
}

// RenderSiroqFiles renders mediation.yaml and per-file routes/*.yaml preserving each route's SourceFile.
func RenderSiroqFiles(p *model.MediationProject) (string, []BundleFile, error) {
	p.ApplyDefaults()
	spec := p.Siroq
	version := spec.Version
	if version == "" {
		version = "1.0.0"
	}
	spec.Version = "" // lives under metadata.version in mediation.yaml
	if spec.TargetGroup == "" {
		spec.TargetGroup = "default"
	}

	manifest := Manifest{
		APIVersion: SiroqAPIVersion,
		Kind:       SiroqKind,
		Metadata: ManifestMeta{
			Name:        sanitizeSiroqName(p.Metadata.Name),
			Version:     version,
			Description: p.Metadata.Description,
		},
		Spec: spec,
	}
	mBytes, err := yaml.Marshal(&manifest)
	if err != nil {
		return "", nil, fmt.Errorf("failed to marshal Siroq manifest: %w", err)
	}

	grouped := make(map[string][]map[string]any)
	var fileOrder []string
	for _, r := range p.Routes {
		entry := buildCamelYAMLRoute(r)
		if entry == nil {
			continue
		}
		rel := normalizeRouteFile(r.SourceFile)
		if _, seen := grouped[rel]; !seen {
			fileOrder = append(fileOrder, rel)
		}
		grouped[rel] = append(grouped[rel], entry)
	}
	if len(fileOrder) == 0 {
		fileOrder = []string{DefaultRouteRel}
		grouped[DefaultRouteRel] = []map[string]any{}
	}
	sort.Strings(fileOrder)

	routeFiles := make([]BundleFile, 0, len(fileOrder))
	for _, rel := range fileOrder {
		rBytes, err := yaml.Marshal(grouped[rel])
		if err != nil {
			return "", nil, fmt.Errorf("failed to marshal %s: %w", rel, err)
		}
		routeFiles = append(routeFiles, BundleFile{
			Path:     rel,
			Content:  string(rBytes),
			Language: "yaml",
		})
	}
	return string(mBytes), routeFiles, nil
}

func normalizeRouteFile(sourceFile string) string {
	clean := filepath.ToSlash(filepath.Clean(strings.TrimPrefix(strings.TrimSpace(sourceFile), "/")))
	if clean == "" || clean == "." || strings.Contains(clean, "..") || !strings.HasPrefix(clean, "routes/") {
		return DefaultRouteRel
	}
	ext := strings.ToLower(filepath.Ext(clean))
	if ext != ".yaml" && ext != ".yml" {
		return DefaultRouteRel
	}
	return clean
}

// --- Graph -> GoCamel YAML DSL serializer ---

func buildCamelYAMLRoute(r model.Route) map[string]any {
	nodeMap := make(map[string]model.Node, len(r.Nodes))
	var fromNode *model.Node
	for i := range r.Nodes {
		n := r.Nodes[i]
		nodeMap[n.ID] = n
		if n.Type == "endpoint.from" {
			fromNode = &r.Nodes[i]
		}
	}
	if fromNode == nil {
		return nil
	}

	adj := make(map[string][]model.Edge)
	for _, e := range r.Edges {
		adj[e.Source] = append(adj[e.Source], e)
	}

	visited := map[string]bool{fromNode.ID: true}
	nextID := firstEdge(adj[fromNode.ID], "")
	steps := serializeChainSteps(nextID, nodeMap, adj, visited)

	fromObj := map[string]any{
		"uri":   fromNode.ConfigString("uri", ""),
		"steps": steps,
	}

	routeBody := map[string]any{
		"id":   r.ID,
		"from": fromObj,
	}
	if r.Description != "" {
		routeBody["description"] = r.Description
	}
	if r.ErrorHandler != nil && r.ErrorHandler.Type == "deadLetterChannel" {
		dlc := map[string]any{
			"deadLetterUri": r.ErrorHandler.DeadLetterURI,
		}
		rp := map[string]any{}
		if r.ErrorHandler.MaxRedeliveries >= 0 {
			rp["maximumRedeliveries"] = r.ErrorHandler.MaxRedeliveries
		}
		if r.ErrorHandler.RedeliveryDelay != "" {
			if ms := parseDelayMillis(r.ErrorHandler.RedeliveryDelay); ms > 0 {
				rp["redeliveryDelay"] = ms
			}
		}
		if r.ErrorHandler.BackOffMultiplier > 0 {
			rp["backOffMultiplier"] = r.ErrorHandler.BackOffMultiplier
		}
		if len(rp) > 0 {
			dlc["redeliveryPolicy"] = rp
		}
		if r.ErrorHandler.Handled != nil {
			dlc["handled"] = *r.ErrorHandler.Handled
		}
		routeBody["errorHandler"] = map[string]any{
			"deadLetterChannel": dlc,
		}
	}

	return map[string]any{"route": routeBody}
}

func serializeChainSteps(nodeID string, nodeMap map[string]model.Node, adj map[string][]model.Edge, visited map[string]bool) []map[string]any {
	var steps []map[string]any
	curr := nodeID
	for curr != "" {
		if visited[curr] {
			break
		}
		visited[curr] = true
		n, ok := nodeMap[curr]
		if !ok {
			break
		}

		if n.Type == "eip.choice" {
			choiceStep, contID := serializeChoiceStep(n, nodeMap, adj, visited)
			steps = append(steps, choiceStep)
			curr = contID
			continue
		}

		if n.Type == "eip.aggregate" {
			aggStep := serializeAggregateStep(n, nodeMap, adj, visited)
			steps = append(steps, aggStep)
			break
		}

		if n.Type == "eip.split" {
			splitStep := serializeSplitStep(n, nodeMap, adj, visited)
			steps = append(steps, splitStep)
			break
		}

		if st := serializeSingleStep(n); st != nil {
			steps = append(steps, st)
		}
		curr = firstEdge(adj[n.ID], "")
	}
	return steps
}

func serializeChoiceStep(n model.Node, nodeMap map[string]model.Node, adj map[string][]model.Edge, visited map[string]bool) (map[string]any, string) {
	branches := n.ChoiceBranches()
	var whens []map[string]any
	var otherwiseSteps []map[string]any

	for _, b := range branches {
		target := firstEdge(adj[n.ID], b.ID)
		bSteps := serializeChainSteps(target, nodeMap, adj, visited)
		if b.Otherwise {
			otherwiseSteps = bSteps
			continue
		}
		whens = append(whens, map[string]any{
			"simple": b.Expression,
			"steps":  bSteps,
		})
	}

	choiceBody := map[string]any{
		"when": whens,
	}
	if len(otherwiseSteps) > 0 {
		choiceBody["otherwise"] = map[string]any{
			"steps": otherwiseSteps,
		}
	}

	// Optional continuation edge on handle "out"
	contID := firstEdge(adj[n.ID], "out")
	return map[string]any{"choice": choiceBody}, contID
}

func serializeAggregateStep(n model.Node, nodeMap map[string]model.Node, adj map[string][]model.Edge, visited map[string]bool) map[string]any {
	agg := map[string]any{
		"correlationExpression": map[string]any{
			"simple": n.ConfigString("correlationExpression", "${header.correlationId}"),
		},
	}
	if sz := n.ConfigInt("completionSize", 0); sz > 0 {
		agg["completionSize"] = sz
	}
	if to := strings.TrimSpace(n.ConfigString("completionTimeout", "")); to != "" {
		agg["completionTimeout"] = to
	}
	if strat := strings.TrimSpace(n.ConfigString("aggregationStrategy", "")); strat != "" {
		agg["aggregationStrategy"] = strat
	}
	if repo := strings.TrimSpace(n.ConfigString("aggregationRepository", "")); repo != "" {
		agg["aggregationRepository"] = repo
	}
	if nextID := firstEdge(adj[n.ID], ""); nextID != "" {
		if subSteps := serializeChainSteps(nextID, nodeMap, adj, visited); len(subSteps) > 0 {
			agg["steps"] = subSteps
		}
	}
	return map[string]any{"aggregate": agg}
}

func serializeSplitStep(n model.Node, nodeMap map[string]model.Node, adj map[string][]model.Edge, visited map[string]bool) map[string]any {
	mode := strings.TrimSpace(n.ConfigString("mode", "tokenize"))
	expr := n.ConfigString("expression", "\n")
	sp := map[string]any{}
	switch mode {
	case "simple":
		sp["simple"] = expr
	case "xpath":
		sp["xpath"] = expr
	default:
		sp["tokenize"] = expr
	}
	if nextID := firstEdge(adj[n.ID], ""); nextID != "" {
		if subSteps := serializeChainSteps(nextID, nodeMap, adj, visited); len(subSteps) > 0 {
			sp["steps"] = subSteps
		}
	}
	return map[string]any{"split": sp}
}

func serializeSingleStep(n model.Node) map[string]any {
	switch n.Type {
	case "endpoint.to":
		return map[string]any{"to": n.ConfigString("uri", "")}
	case "eip.toD":
		return map[string]any{"toD": n.ConfigString("uri", "")}
	case "eip.wireTap":
		return map[string]any{"wireTap": n.ConfigString("uri", "")}
	case "eip.enrich":
		return map[string]any{"enrich": map[string]any{"uri": n.ConfigString("uri", "")}}
	case "eip.pollEnrich":
		return map[string]any{"pollEnrich": map[string]any{"uri": n.ConfigString("uri", "")}}
	case "eip.setBody":
		expr := n.ConfigString("expression", "")
		if n.ConfigBool("simple", false) {
			return map[string]any{"setBody": map[string]any{"simple": expr}}
		}
		return map[string]any{"setBody": map[string]any{"constant": expr}}
	case "eip.setHeader":
		name := n.ConfigString("name", "")
		expr := n.ConfigString("expression", "")
		if n.ConfigBool("simple", false) {
			return map[string]any{"setHeader": map[string]any{"name": name, "simple": expr}}
		}
		return map[string]any{"setHeader": map[string]any{"name": name, "constant": expr}}
	case "eip.removeHeader":
		return map[string]any{"removeHeader": map[string]any{"name": n.ConfigString("name", "")}}
	case "eip.setProperty":
		name := n.ConfigString("name", "")
		expr := n.ConfigString("expression", "")
		if n.ConfigBool("simple", false) {
			return map[string]any{"setProperty": map[string]any{"name": name, "simple": expr}}
		}
		return map[string]any{"setProperty": map[string]any{"name": name, "constant": expr}}
	case "eip.removeProperty":
		return map[string]any{"removeProperty": map[string]any{"name": n.ConfigString("name", "")}}
	case "eip.transform":
		return map[string]any{"transform": map[string]any{"simple": n.ConfigString("expression", "")}}
	case "eip.filter":
		return map[string]any{"filter": map[string]any{"simple": n.ConfigString("expression", "")}}
	case "eip.validate":
		return map[string]any{"validate": map[string]any{"simple": n.ConfigString("expression", "")}}
	case "eip.validateXSD":
		return map[string]any{"to": "validator:" + n.ConfigString("schemaPath", "schema.xsd")}
	case "eip.delay":
		return map[string]any{"delay": map[string]any{"constant": n.ConfigString("duration", "500ms")}}
	case "eip.throttle":
		return map[string]any{"throttle": map[string]any{
			"constant":         n.ConfigInt("maxRequests", 10),
			"timePeriodMillis": parseDelayMillis(n.ConfigString("period", "1s")),
		}}
	case "eip.stop":
		return map[string]any{"stop": map[string]any{}}
	case "eip.marshal":
		return map[string]any{"marshal": map[string]any{camelDataFormatKey(n.ConfigString("format", "json")): map[string]any{}}}
	case "eip.unmarshal":
		return map[string]any{"unmarshal": map[string]any{camelDataFormatKey(n.ConfigString("format", "json")): map[string]any{}}}
	case "eip.log":
		return map[string]any{"log": n.ConfigString("message", "")}
	case "eip.script":
		s := strings.TrimSuffix(strings.TrimSpace(n.ConfigString("script", "transform")), ".js")
		return map[string]any{"process": map[string]any{"ref": "script:" + s}}
	case "eip.processRef":
		return map[string]any{"process": map[string]any{"ref": n.ConfigString("ref", "")}}
	case "eip.rawStep":
		rawYAML := strings.TrimSpace(n.ConfigString("yaml", ""))
		if rawYAML == "" {
			return nil
		}
		var parsed map[string]any
		if err := yaml.Unmarshal([]byte(rawYAML), &parsed); err != nil || len(parsed) == 0 {
			return nil
		}
		return parsed
	default:
		return nil
	}
}

// --- GoCamel YAML DSL -> Studio Graph parser ---

// ParseCamelYAMLRoutes parses a GoCamel YAML DSL routes file into Studio Route models.
func ParseCamelYAMLRoutes(data []byte) ([]model.Route, error) {
	var entries []map[string]any
	if err := yaml.Unmarshal(data, &entries); err != nil {
		return nil, err
	}

	var routes []model.Route
	for idx, entry := range entries {
		var routeObj map[string]any
		if r, ok := entry["route"].(map[string]any); ok {
			routeObj = r
		} else if _, ok := entry["from"]; ok {
			routeObj = entry
		} else {
			continue
		}

		routeID := asString(routeObj["id"])
		if routeID == "" {
			routeID = fmt.Sprintf("route-%d", idx+1)
		}

		gb := &graphBuilder{
			route: model.Route{
				ID:          routeID,
				Description: asString(routeObj["description"]),
			},
		}

		if eh, ok := routeObj["errorHandler"].(map[string]any); ok {
			if dlc, ok := eh["deadLetterChannel"].(map[string]any); ok {
				spec := &model.ErrorHandlerSpec{
					Type:          "deadLetterChannel",
					DeadLetterURI: asString(dlc["deadLetterUri"]),
				}
				if rp, ok := dlc["redeliveryPolicy"].(map[string]any); ok {
					spec.MaxRedeliveries = asInt(rp["maximumRedeliveries"], 0)
					if ms := asInt(rp["redeliveryDelay"], 0); ms > 0 {
						spec.RedeliveryDelay = fmt.Sprintf("%dms", ms)
					}
					if mult, ok := rp["backOffMultiplier"].(float64); ok {
						spec.BackOffMultiplier = mult
					} else if multInt := asInt(rp["backOffMultiplier"], 0); multInt > 0 {
						spec.BackOffMultiplier = float64(multInt)
					}
				}
				if h, ok := dlc["handled"].(bool); ok {
					spec.Handled = &h
				}
				gb.route.ErrorHandler = spec
			}
		}

		fromMap, _ := routeObj["from"].(map[string]any)
		if fromMap == nil {
			continue
		}
		uri := mergeURIParams(asString(fromMap["uri"]), fromMap["parameters"])
		fromID := gb.addNode(model.Node{
			Type:      "endpoint.from",
			Component: extractScheme(uri),
			Label:     "From " + shortURI(uri),
			Config:    map[string]any{"uri": uri},
		}, 0, 0)

		rawSteps, _ := fromMap["steps"].([]any)
		gb.appendSteps(fromID, "out", rawSteps, 1, 0)

		routes = append(routes, gb.route)
	}
	return routes, nil
}

type graphBuilder struct {
	route model.Route
	seq   int
}

func (g *graphBuilder) nextID(prefix string) string {
	g.seq++
	return fmt.Sprintf("%s-%d", prefix, g.seq)
}

func (g *graphBuilder) addNode(n model.Node, col, row int) string {
	if n.ID == "" {
		n.ID = g.nextID("n")
	}
	n.Position = model.Position{
		X: float64(60 + col*270),
		Y: float64(140 + row*130),
	}
	g.route.Nodes = append(g.route.Nodes, n)
	return n.ID
}

func (g *graphBuilder) addEdge(src, srcHandle, dst string) {
	if src == "" || dst == "" {
		return
	}
	if srcHandle == "" {
		srcHandle = "out"
	}
	g.route.Edges = append(g.route.Edges, model.Edge{
		ID:           g.nextID("e"),
		Source:       src,
		SourceHandle: srcHandle,
		Target:       dst,
		TargetHandle: "in",
	})
}

func (g *graphBuilder) appendSteps(parentID, parentHandle string, steps []any, startCol, baseRow int) (string, int) {
	prevID := parentID
	prevHandle := parentHandle
	col := startCol

	for _, raw := range steps {
		stepMap, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		if choiceObj, ok := stepMap["choice"].(map[string]any); ok {
			whens, _ := choiceObj["when"].([]any)
			var branches []any
			var branchTargets []struct {
				handle string
				steps  []any
			}
			for i, wRaw := range whens {
				wMap, ok := wRaw.(map[string]any)
				if !ok {
					continue
				}
				h := fmt.Sprintf("when-%d", i)
				expr := extractExpr(wMap)
				branches = append(branches, map[string]any{
					"id":         h,
					"label":      fmt.Sprintf("When %d", i+1),
					"expression": expr,
				})
				wSteps, _ := wMap["steps"].([]any)
				branchTargets = append(branchTargets, struct {
					handle string
					steps  []any
				}{handle: h, steps: wSteps})
			}
			if owMap, ok := choiceObj["otherwise"].(map[string]any); ok {
				branches = append(branches, map[string]any{
					"id":        "otherwise",
					"label":     "Otherwise",
					"otherwise": true,
				})
				owSteps, _ := owMap["steps"].([]any)
				branchTargets = append(branchTargets, struct {
					handle string
					steps  []any
				}{handle: "otherwise", steps: owSteps})
			}

			choiceID := g.addNode(model.Node{
				Type:   "eip.choice",
				Label:  "Choice",
				Config: map[string]any{"branches": branches},
			}, col, baseRow)
			g.addEdge(prevID, prevHandle, choiceID)

			maxCol := col + 1
			for bi, bt := range branchTargets {
				_, endCol := g.appendSteps(choiceID, bt.handle, bt.steps, col+1, baseRow+bi)
				if endCol > maxCol {
					maxCol = endCol
				}
			}
			prevID = choiceID
			prevHandle = "out"
			col = maxCol
			continue
		}

		if aggObj, ok := stepMap["aggregate"].(map[string]any); ok {
			corrExpr := ""
			if cm, ok := aggObj["correlationExpression"].(map[string]any); ok {
				corrExpr = extractExpr(cm)
			}
			aggID := g.addNode(model.Node{
				Type:  "eip.aggregate",
				Label: "Aggregate",
				Config: map[string]any{
					"correlationExpression": corrExpr,
					"completionSize":        asInt(aggObj["completionSize"], 2),
					"completionTimeout":     asString(aggObj["completionTimeout"]),
					"aggregationStrategy":   fallbackStr(asString(aggObj["aggregationStrategy"]), "groupedBody"),
					"aggregationRepository": fallbackStr(asString(aggObj["aggregationRepository"]), "memory"),
				},
			}, col, baseRow)
			g.addEdge(prevID, prevHandle, aggID)
			col++
			if subSteps, ok := aggObj["steps"].([]any); ok && len(subSteps) > 0 {
				prevID, col = g.appendSteps(aggID, "out", subSteps, col, baseRow)
				prevHandle = "out"
			} else {
				prevID = aggID
				prevHandle = "out"
			}
			continue
		}

		if splitObj, ok := stepMap["split"].(map[string]any); ok {
			mode := "tokenize"
			expr := ""
			if v, ok := splitObj["simple"]; ok {
				mode = "simple"
				expr = asString(v)
			} else if v, ok := splitObj["xpath"]; ok {
				mode = "xpath"
				expr = asString(v)
			} else if v, ok := splitObj["tokenize"]; ok {
				mode = "tokenize"
				expr = asString(v)
			}
			splitID := g.addNode(model.Node{
				Type:  "eip.split",
				Label: "Split",
				Config: map[string]any{
					"mode":       mode,
					"expression": expr,
				},
			}, col, baseRow)
			g.addEdge(prevID, prevHandle, splitID)
			col++
			if subSteps, ok := splitObj["steps"].([]any); ok && len(subSteps) > 0 {
				prevID, col = g.appendSteps(splitID, "out", subSteps, col, baseRow)
				prevHandle = "out"
			} else {
				prevID = splitID
				prevHandle = "out"
			}
			continue
		}

		node, ok := parseSingleStep(stepMap)
		if !ok {
			continue
		}
		id := g.addNode(node, col, baseRow)
		g.addEdge(prevID, prevHandle, id)
		prevID = id
		prevHandle = "out"
		col++
	}
	return prevID, col
}

func parseSingleStep(stepMap map[string]any) (model.Node, bool) {
	if v, ok := stepMap["to"]; ok {
		uri := extractURI(v)
		return model.Node{
			Type:      "endpoint.to",
			Component: extractScheme(uri),
			Label:     "To " + shortURI(uri),
			Config:    map[string]any{"uri": uri},
		}, true
	}
	if v, ok := stepMap["toD"]; ok {
		return model.Node{Type: "eip.toD", Label: "ToD", Config: map[string]any{"uri": extractURI(v)}}, true
	}
	if v, ok := stepMap["wireTap"]; ok {
		return model.Node{Type: "eip.wireTap", Label: "Wire Tap", Config: map[string]any{"uri": extractURI(v)}}, true
	}
	if v, ok := stepMap["enrich"]; ok {
		return model.Node{Type: "eip.enrich", Label: "Enrich", Config: map[string]any{"uri": extractURI(v)}}, true
	}
	if v, ok := stepMap["pollEnrich"]; ok {
		return model.Node{Type: "eip.pollEnrich", Label: "Poll Enrich", Config: map[string]any{"uri": extractURI(v)}}, true
	}
	if v, ok := stepMap["process"].(map[string]any); ok {
		ref := asString(v["ref"])
		if strings.HasPrefix(ref, "script:") {
			scriptName := strings.TrimSuffix(strings.TrimPrefix(ref, "script:"), ".js")
			return model.Node{
				Type:   "eip.script",
				Label:  "Script: " + scriptName,
				Config: map[string]any{"script": scriptName},
			}, true
		}
		return model.Node{
			Type:   "eip.processRef",
			Label:  "Process: " + ref,
			Config: map[string]any{"ref": ref},
		}, true
	}
	if v, ok := stepMap["setBody"].(map[string]any); ok {
		expr, isSimple := extractExprKind(v)
		return model.Node{
			Type:   "eip.setBody",
			Label:  "Set Body",
			Config: map[string]any{"expression": expr, "simple": isSimple},
		}, true
	}
	if v, ok := stepMap["setHeader"].(map[string]any); ok {
		name := asString(v["name"])
		expr, isSimple := extractExprKind(v)
		return model.Node{
			Type:   "eip.setHeader",
			Label:  "Set Header: " + name,
			Config: map[string]any{"name": name, "expression": expr, "simple": isSimple},
		}, true
	}
	if v, ok := stepMap["removeHeader"]; ok {
		name := ""
		switch t := v.(type) {
		case string:
			name = t
		case map[string]any:
			name = asString(t["name"])
		}
		return model.Node{
			Type:   "eip.removeHeader",
			Label:  "Remove Header: " + name,
			Config: map[string]any{"name": name},
		}, true
	}
	if v, ok := stepMap["setProperty"].(map[string]any); ok {
		name := asString(v["name"])
		expr, isSimple := extractExprKind(v)
		return model.Node{
			Type:   "eip.setProperty",
			Label:  "Set Property: " + name,
			Config: map[string]any{"name": name, "expression": expr, "simple": isSimple},
		}, true
	}
	if v, ok := stepMap["removeProperty"]; ok {
		name := ""
		switch t := v.(type) {
		case string:
			name = t
		case map[string]any:
			name = asString(t["name"])
		}
		return model.Node{
			Type:   "eip.removeProperty",
			Label:  "Remove Property: " + name,
			Config: map[string]any{"name": name},
		}, true
	}
	if v, ok := stepMap["transform"].(map[string]any); ok {
		return model.Node{
			Type:   "eip.transform",
			Label:  "Transform",
			Config: map[string]any{"expression": extractExpr(v)},
		}, true
	}
	if v, ok := stepMap["filter"].(map[string]any); ok {
		return model.Node{
			Type:   "eip.filter",
			Label:  "Filter",
			Config: map[string]any{"expression": extractExpr(v)},
		}, true
	}
	if v, ok := stepMap["validate"].(map[string]any); ok {
		return model.Node{
			Type:   "eip.validate",
			Label:  "Validate",
			Config: map[string]any{"expression": extractExpr(v)},
		}, true
	}
	if v, ok := stepMap["marshal"].(map[string]any); ok {
		fmtName := detectDataFormatKey(v)
		return model.Node{
			Type:   "eip.marshal",
			Label:  "Marshal " + strings.ToUpper(fmtName),
			Config: map[string]any{"format": fmtName},
		}, true
	}
	if v, ok := stepMap["unmarshal"].(map[string]any); ok {
		fmtName := detectDataFormatKey(v)
		return model.Node{
			Type:   "eip.unmarshal",
			Label:  "Unmarshal " + strings.ToUpper(fmtName),
			Config: map[string]any{"format": fmtName},
		}, true
	}
	if v, ok := stepMap["log"]; ok {
		msg := ""
		switch t := v.(type) {
		case string:
			msg = t
		case map[string]any:
			msg = asString(t["message"])
		}
		return model.Node{
			Type:   "eip.log",
			Label:  "Log",
			Config: map[string]any{"message": msg, "simple": strings.Contains(msg, "${")},
		}, true
	}
	if v, ok := stepMap["delay"].(map[string]any); ok {
		return model.Node{
			Type:   "eip.delay",
			Label:  "Delay",
			Config: map[string]any{"duration": fallbackStr(extractExpr(v), "500ms")},
		}, true
	}
	if v, ok := stepMap["throttle"].(map[string]any); ok {
		maxReq := asInt(v["constant"], 10)
		if maxReq <= 0 {
			maxReq = asInt(extractExpr(v), 10)
		}
		ms := asInt(v["timePeriodMillis"], 1000)
		period := fmt.Sprintf("%dms", ms)
		if ms%1000 == 0 && ms > 0 {
			period = fmt.Sprintf("%ds", ms/1000)
		}
		return model.Node{
			Type:  "eip.throttle",
			Label: "Throttle",
			Config: map[string]any{
				"maxRequests": maxReq,
				"period":      period,
			},
		}, true
	}
	if _, ok := stepMap["stop"]; ok {
		return model.Node{
			Type:   "eip.stop",
			Label:  "Stop",
			Config: map[string]any{},
		}, true
	}

	// Preserve any other GoCamel YAML DSL step verbatim so round-trips never lose data
	if len(stepMap) > 0 {
		rawBytes, err := yaml.Marshal(stepMap)
		if err == nil {
			stepKey := firstMapKey(stepMap)
			return model.Node{
				Type:   "eip.rawStep",
				Label:  "YAML: " + stepKey,
				Config: map[string]any{"yaml": strings.TrimSpace(string(rawBytes))},
			}, true
		}
	}
	return model.Node{}, false
}

func firstMapKey(m map[string]any) string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	if len(keys) == 0 {
		return "step"
	}
	return keys[0]
}

// --- Layout persistence in .siroqstudio/layout.json ---

func loadLayout(dir string) savedLayout {
	var l savedLayout
	data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(LayoutRelPath)))
	if err == nil {
		_ = json.Unmarshal(data, &l)
	}
	return l
}

func applyLayout(r *model.Route, l savedLayout) {
	if l.Routes == nil {
		return
	}
	rMap, ok := l.Routes[r.ID]
	if !ok {
		return
	}
	for i := range r.Nodes {
		if pos, ok := rMap[r.Nodes[i].ID]; ok {
			r.Nodes[i].Position = pos
		}
	}
}

func saveLayout(dir string, p *model.MediationProject) error {
	l := savedLayout{Routes: make(map[string]map[string]model.Position, len(p.Routes))}
	for _, r := range p.Routes {
		rm := make(map[string]model.Position, len(r.Nodes))
		for _, n := range r.Nodes {
			rm[n.ID] = n.Position
		}
		l.Routes[r.ID] = rm
	}
	outPath := filepath.Join(dir, filepath.FromSlash(LayoutRelPath))
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(l, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(outPath, b, 0o644)
}

// --- Helpers ---

func firstEdge(edges []model.Edge, handle string) string {
	for _, e := range edges {
		if handle == "" || e.SourceHandle == handle {
			return e.Target
		}
	}
	return ""
}

func mergeURIParams(uri string, rawParams any) string {
	params, ok := rawParams.(map[string]any)
	if !ok || len(params) == 0 {
		return uri
	}
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	q := url.Values{}
	for _, k := range keys {
		q.Set(k, asString(params[k]))
	}
	sep := "?"
	if strings.Contains(uri, "?") {
		sep = "&"
	}
	return uri + sep + q.Encode()
}

func extractURI(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case map[string]any:
		return mergeURIParams(asString(t["uri"]), t["parameters"])
	default:
		return ""
	}
}

func extractExpr(m map[string]any) string {
	e, _ := extractExprKind(m)
	return e
}

func extractExprKind(m map[string]any) (string, bool) {
	if s, ok := m["simple"]; ok {
		return asString(s), true
	}
	if c, ok := m["constant"]; ok {
		return asString(c), false
	}
	if expr, ok := m["expression"].(map[string]any); ok {
		return extractExprKind(expr)
	}
	return "", false
}

func detectDataFormatKey(m map[string]any) string {
	for k := range m {
		switch strings.ToLower(k) {
		case "json":
			return "json"
		case "xml":
			return "xml"
		case "csv":
			return "csv"
		case "rss":
			return "rss"
		case "zip":
			return "zip"
		case "targz":
			return "targz"
		}
	}
	return "json"
}

func camelDataFormatKey(format string) string {
	if strings.EqualFold(format, "targz") {
		return "tarGz"
	}
	return strings.ToLower(format)
}

func extractScheme(uri string) string {
	idx := strings.Index(uri, ":")
	if idx <= 0 {
		return "generic"
	}
	s := strings.ToLower(strings.TrimSpace(uri[:idx]))
	switch s {
	case "https":
		return "http"
	case "ftp", "ftps":
		return "sftp"
	case "smtp", "smtps", "imap", "imaps", "pop3", "pop3s":
		return "mail"
	}
	return s
}

func shortURI(uri string) string {
	if idx := strings.Index(uri, "?"); idx > 0 {
		return uri[:idx]
	}
	return uri
}

func parseDelayMillis(s string) int {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	if d, err := time.ParseDuration(s); err == nil {
		return int(d.Milliseconds())
	}
	if v, err := strconv.Atoi(s); err == nil {
		return v
	}
	return 0
}

func sanitizeSiroqName(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
		} else {
			b.WriteRune('-')
		}
	}
	res := strings.Trim(b.String(), "-_")
	if res == "" {
		return "my-mediation"
	}
	if len(res) > 63 {
		res = res[:63]
	}
	return res
}

func asString(v any) string {
	if v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return fmt.Sprintf("%v", v)
}

func asInt(v any, fallback int) int {
	switch t := v.(type) {
	case int:
		return t
	case int64:
		return int(t)
	case float64:
		return int(t)
	case string:
		if i, err := strconv.Atoi(t); err == nil {
			return i
		}
	}
	return fallback
}

func fallbackStr(s, def string) string {
	if strings.TrimSpace(s) == "" {
		return def
	}
	return s
}
