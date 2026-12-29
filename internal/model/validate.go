package model

import (
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/tranchida/gocamel"
	"go.yaml.in/yaml/v3"
)

// Severity indicates the level of a validation diagnostic.
type Severity string

const (
	SeverityError   Severity = "error"
	SeverityWarning Severity = "warning"
)

// Diagnostic describes a validation finding on a project, route, or node.
type Diagnostic struct {
	Severity Severity `json:"severity"`
	RouteID  string   `json:"routeId,omitempty"`
	NodeID   string   `json:"nodeId,omitempty"`
	Message  string   `json:"message"`
}

// ValidationResult summarizes validation diagnostics.
type ValidationResult struct {
	Valid       bool         `json:"valid"`
	Diagnostics []Diagnostic `json:"diagnostics"`
}

var (
	siroqNameRe    = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,62}$`)
	propPlaceRe    = regexp.MustCompile(`\{\{prop:([^}:]+)(:[^}]*)?\}\}`)
	secretPlaceRe  = regexp.MustCompile(`\{\{secret:([^}]+)\}\}`)
	placeholderAny = regexp.MustCompile(`\{\{(prop|secret|bundle\.dir)[^}]*\}\}`)
)

// Validate checks Siroq manifest constraints, route topologies, node configs, and Simple expressions.
func Validate(p *MediationProject) ValidationResult {
	var diags []Diagnostic

	if p == nil {
		return ValidationResult{
			Valid: false,
			Diagnostics: []Diagnostic{
				{Severity: SeverityError, Message: "project is nil"},
			},
		}
	}

	name := strings.TrimSpace(p.Metadata.Name)
	if name == "" {
		diags = append(diags, Diagnostic{
			Severity: SeverityError,
			Message:  "mediation metadata.name is required",
		})
	} else if !siroqNameRe.MatchString(name) {
		diags = append(diags, Diagnostic{
			Severity: SeverityError,
			Message:  fmt.Sprintf("metadata.name %q must match ^[a-z0-9][a-z0-9_-]{0,62}$", name),
		})
	}

	if tg := strings.TrimSpace(p.Siroq.TargetGroup); tg != "" && !siroqNameRe.MatchString(tg) {
		diags = append(diags, Diagnostic{
			Severity: SeverityError,
			Message:  fmt.Sprintf("spec.targetGroup %q must match ^[a-z0-9][a-z0-9_-]{0,62}$", tg),
		})
	}

	if p.Siroq.Audit != nil {
		switch p.Siroq.Audit.Level {
		case "", "OFF", "METADATA", "ON_ERROR", "FULL":
		default:
			diags = append(diags, Diagnostic{
				Severity: SeverityError,
				Message:  fmt.Sprintf("invalid spec.audit.level %q (expected OFF, METADATA, ON_ERROR, or FULL)", p.Siroq.Audit.Level),
			})
		}
	}

	declaredProps := make(map[string]bool, len(p.Siroq.RequiredProperties))
	for _, k := range p.Siroq.RequiredProperties {
		declaredProps[strings.TrimSpace(k)] = true
	}
	declaredSecrets := make(map[string]bool, len(p.Siroq.RequiredSecrets))
	for _, k := range p.Siroq.RequiredSecrets {
		declaredSecrets[strings.TrimSpace(k)] = true
	}
	maskedHeaders := make(map[string]bool)
	if p.Siroq.Audit != nil {
		for _, h := range p.Siroq.Audit.MaskHeaders {
			maskedHeaders[strings.ToLower(strings.TrimSpace(h))] = true
		}
	}

	seenRouteIDs := make(map[string]bool)
	for _, route := range p.Routes {
		if strings.TrimSpace(route.ID) == "" {
			diags = append(diags, Diagnostic{
				Severity: SeverityError,
				Message:  "route id must not be empty",
			})
		} else if seenRouteIDs[route.ID] {
			diags = append(diags, Diagnostic{
				Severity: SeverityError,
				RouteID:  route.ID,
				Message:  fmt.Sprintf("duplicate route id %q", route.ID),
			})
		}
		seenRouteIDs[route.ID] = true

		diags = append(diags, validateRoute(route, declaredProps, declaredSecrets, maskedHeaders)...)
	}

	valid := true
	for _, d := range diags {
		if d.Severity == SeverityError {
			valid = false
			break
		}
	}
	return ValidationResult{
		Valid:       valid,
		Diagnostics: diags,
	}
}

func validateRoute(r Route, declaredProps, declaredSecrets, maskedHeaders map[string]bool) []Diagnostic {
	var diags []Diagnostic

	nodeMap := make(map[string]Node, len(r.Nodes))
	var fromNodes []Node
	for _, n := range r.Nodes {
		if n.ID == "" {
			diags = append(diags, Diagnostic{
				Severity: SeverityError,
				RouteID:  r.ID,
				Message:  "node id must not be empty",
			})
			continue
		}
		if _, dup := nodeMap[n.ID]; dup {
			diags = append(diags, Diagnostic{
				Severity: SeverityError,
				RouteID:  r.ID,
				NodeID:   n.ID,
				Message:  fmt.Sprintf("duplicate node id %q", n.ID),
			})
		}
		nodeMap[n.ID] = n
		if n.Type == "endpoint.from" {
			fromNodes = append(fromNodes, n)
		}

		diags = append(diags, validateNodeConfig(r.ID, n, declaredProps, declaredSecrets, maskedHeaders)...)
	}

	if len(fromNodes) == 0 {
		diags = append(diags, Diagnostic{
			Severity: SeverityError,
			RouteID:  r.ID,
			Message:  "route must contain a source (From) node",
		})
	} else if len(fromNodes) > 1 {
		diags = append(diags, Diagnostic{
			Severity: SeverityError,
			RouteID:  r.ID,
			NodeID:   fromNodes[1].ID,
			Message:  "route can only have one source (From) node",
		})
	}

	// Build adjacency and detect cycles / invalid edges
	adj := make(map[string][]Edge)
	for _, e := range r.Edges {
		if _, ok := nodeMap[e.Source]; !ok {
			diags = append(diags, Diagnostic{
				Severity: SeverityError,
				RouteID:  r.ID,
				Message:  fmt.Sprintf("edge %q references missing source node %q", e.ID, e.Source),
			})
			continue
		}
		if _, ok := nodeMap[e.Target]; !ok {
			diags = append(diags, Diagnostic{
				Severity: SeverityError,
				RouteID:  r.ID,
				Message:  fmt.Sprintf("edge %q references missing target node %q", e.ID, e.Target),
			})
			continue
		}
		if e.Source == e.Target {
			diags = append(diags, Diagnostic{
				Severity: SeverityError,
				RouteID:  r.ID,
				NodeID:   e.Source,
				Message:  "self-loop edge is not allowed",
			})
			continue
		}
		adj[e.Source] = append(adj[e.Source], e)
	}

	// Warn when a Choice branch has no outgoing edge
	for _, n := range r.Nodes {
		if n.Type != "eip.choice" {
			continue
		}
		edges := adj[n.ID]
		for _, b := range n.ChoiceBranches() {
			hasOut := false
			for _, e := range edges {
				if e.SourceHandle == b.ID {
					hasOut = true
					break
				}
			}
			if !hasOut && !b.Otherwise {
				diags = append(diags, Diagnostic{
					Severity: SeverityWarning,
					RouteID:  r.ID,
					NodeID:   n.ID,
					Message:  fmt.Sprintf("choice branch %q has no connected step", b.ID),
				})
			}
		}
	}

	// Cycle check via DFS from From node
	if len(fromNodes) == 1 {
		const (
			unvisited = 0
			visiting  = 1
			visited   = 2
		)
		state := make(map[string]int)
		var dfs func(id string)
		dfs = func(id string) {
			state[id] = visiting
			for _, e := range adj[id] {
				switch state[e.Target] {
				case visiting:
					diags = append(diags, Diagnostic{
						Severity: SeverityError,
						RouteID:  r.ID,
						NodeID:   e.Target,
						Message:  fmt.Sprintf("cycle detected involving node %q", e.Target),
					})
				case unvisited:
					dfs(e.Target)
				}
			}
			state[id] = visited
		}
		dfs(fromNodes[0].ID)

		// Warn on disconnected nodes
		for _, n := range r.Nodes {
			if state[n.ID] == unvisited {
				diags = append(diags, Diagnostic{
					Severity: SeverityWarning,
					RouteID:  r.ID,
					NodeID:   n.ID,
					Message:  fmt.Sprintf("node %q is not connected to the route source", n.Label),
				})
			}
		}
	}

	// Validate ErrorHandler if present
	if r.ErrorHandler != nil && r.ErrorHandler.Type == "deadLetterChannel" {
		if strings.TrimSpace(r.ErrorHandler.DeadLetterURI) == "" {
			diags = append(diags, Diagnostic{
				Severity: SeverityError,
				RouteID:  r.ID,
				Message:  "DeadLetterChannel requires a non-empty deadLetterUri",
			})
		} else {
			diags = append(diags, checkPlaceholders(r.ID, "", r.ErrorHandler.DeadLetterURI, declaredProps, declaredSecrets)...)
		}
		if r.ErrorHandler.RedeliveryDelay != "" && !hasPlaceholder(r.ErrorHandler.RedeliveryDelay) {
			if _, err := time.ParseDuration(r.ErrorHandler.RedeliveryDelay); err != nil {
				diags = append(diags, Diagnostic{
					Severity: SeverityError,
					RouteID:  r.ID,
					Message:  fmt.Sprintf("invalid redeliveryDelay %q: %v", r.ErrorHandler.RedeliveryDelay, err),
				})
			}
		}
	}

	return diags
}

func validateNodeConfig(routeID string, n Node, declaredProps, declaredSecrets, maskedHeaders map[string]bool) []Diagnostic {
	var diags []Diagnostic
	addErr := func(msg string) {
		diags = append(diags, Diagnostic{
			Severity: SeverityError,
			RouteID:  routeID,
			NodeID:   n.ID,
			Message:  msg,
		})
	}
	addWarn := func(msg string) {
		diags = append(diags, Diagnostic{
			Severity: SeverityWarning,
			RouteID:  routeID,
			NodeID:   n.ID,
			Message:  msg,
		})
	}

	// Check {{prop:...}} and {{secret:...}} placeholders across all string config values
	for _, rawVal := range n.Config {
		if s, ok := rawVal.(string); ok {
			diags = append(diags, checkPlaceholders(routeID, n.ID, s, declaredProps, declaredSecrets)...)
		}
	}

	switch n.Type {
	case "endpoint.from", "endpoint.to", "eip.wireTap", "eip.enrich", "eip.pollEnrich":
		uri := strings.TrimSpace(n.ConfigString("uri", ""))
		if uri == "" {
			addErr("URI is required")
		} else if n.Type == "endpoint.from" && strings.HasPrefix(strings.ToLower(uri), "nats-js:") {
			diags = append(diags, validateNatsJSURI(routeID, n.ID, uri)...)
		}
	case "eip.toD":
		uri := strings.TrimSpace(n.ConfigString("uri", ""))
		if uri == "" {
			addErr("dynamic URI template is required")
		} else if _, err := gocamel.ParseSimpleTemplate(stripPlaceholders(uri)); err != nil {
			addErr(fmt.Sprintf("invalid Simple expression in ToD URI: %v", err))
		}
	case "eip.setBody":
		expr := n.ConfigString("expression", "")
		if n.ConfigBool("simple", false) && expr != "" {
			if _, err := gocamel.ParseSimpleTemplate(stripPlaceholders(expr)); err != nil {
				addErr(fmt.Sprintf("invalid Simple expression: %v", err))
			}
		}
	case "eip.setHeader":
		hdrName := strings.TrimSpace(n.ConfigString("name", ""))
		if hdrName == "" {
			addErr("header name is required")
		} else if strings.EqualFold(hdrName, "Authorization") && !maskedHeaders["authorization"] {
			addWarn("setting Authorization header without 'Authorization' in spec.audit.maskHeaders")
		}
		expr := n.ConfigString("expression", "")
		if n.ConfigBool("simple", false) && expr != "" {
			if _, err := gocamel.ParseSimpleTemplate(stripPlaceholders(expr)); err != nil {
				addErr(fmt.Sprintf("invalid Simple expression: %v", err))
			}
		}
	case "eip.setProperty":
		if strings.TrimSpace(n.ConfigString("name", "")) == "" {
			addErr("property name is required")
		}
		expr := n.ConfigString("expression", "")
		if n.ConfigBool("simple", false) && expr != "" {
			if _, err := gocamel.ParseSimpleTemplate(stripPlaceholders(expr)); err != nil {
				addErr(fmt.Sprintf("invalid Simple expression: %v", err))
			}
		}
	case "eip.removeHeader":
		if strings.TrimSpace(n.ConfigString("name", "")) == "" {
			addErr("header name is required")
		}
	case "eip.removeProperty":
		if strings.TrimSpace(n.ConfigString("name", "")) == "" {
			addErr("property name is required")
		}
	case "eip.transform":
		expr := strings.TrimSpace(n.ConfigString("expression", ""))
		if expr == "" {
			addErr("transform Simple expression is required")
		} else if _, err := gocamel.ParseSimpleTemplate(stripPlaceholders(expr)); err != nil {
			addErr(fmt.Sprintf("invalid Simple expression: %v", err))
		}
	case "eip.filter", "eip.validate":
		expr := strings.TrimSpace(n.ConfigString("expression", ""))
		if expr == "" {
			addErr("predicate expression is required")
		} else if tpl, err := gocamel.ParseSimpleTemplate(stripPlaceholders(expr)); err != nil {
			addErr(fmt.Sprintf("invalid Simple predicate: %v", err))
		} else if err := tpl.PredicateError(); err != nil {
			addErr(fmt.Sprintf("invalid Simple predicate: %v", err))
		}
	case "eip.validateXSD":
		if strings.TrimSpace(n.ConfigString("schemaPath", "")) == "" {
			addErr("XSD schemaPath is required")
		}
	case "eip.choice":
		branches := n.ChoiceBranches()
		if len(branches) == 0 {
			addErr("choice node must define at least one branch")
		}
		for _, b := range branches {
			if !b.Otherwise {
				diags = append(diags, checkPlaceholders(routeID, n.ID, b.Expression, declaredProps, declaredSecrets)...)
				if strings.TrimSpace(b.Expression) == "" {
					addErr(fmt.Sprintf("choice branch %q requires a Simple expression", b.ID))
				} else if tpl, err := gocamel.ParseSimpleTemplate(stripPlaceholders(b.Expression)); err != nil {
					addErr(fmt.Sprintf("invalid Simple predicate in branch %q: %v", b.ID, err))
				} else if err := tpl.PredicateError(); err != nil {
					addErr(fmt.Sprintf("invalid Simple predicate in branch %q: %v", b.ID, err))
				}
			}
		}
	case "eip.split":
		mode := strings.TrimSpace(n.ConfigString("mode", "tokenize"))
		expr := strings.TrimSpace(n.ConfigString("expression", ""))
		if expr == "" {
			addErr("split expression / delimiter is required")
		} else if mode == "simple" {
			if _, err := gocamel.ParseSimpleTemplate(stripPlaceholders(expr)); err != nil {
				addErr(fmt.Sprintf("invalid Simple expression in split: %v", err))
			}
		}
	case "eip.log":
		msg := n.ConfigString("message", "")
		if n.ConfigBool("simple", false) && msg != "" {
			if _, err := gocamel.ParseSimpleTemplate(stripPlaceholders(msg)); err != nil {
				addErr(fmt.Sprintf("invalid Simple expression in log message: %v", err))
			}
		}
	case "eip.delay":
		dur := strings.TrimSpace(n.ConfigString("duration", ""))
		if dur == "" {
			addErr("delay duration is required (e.g. 500ms, 2s)")
		} else if !hasPlaceholder(dur) {
			if d, err := time.ParseDuration(dur); err != nil || d < 0 {
				addErr(fmt.Sprintf("invalid delay duration %q", dur))
			}
		}
	case "eip.throttle":
		if n.ConfigInt("maxRequests", 0) <= 0 {
			addErr("maxRequests must be > 0")
		}
		period := strings.TrimSpace(n.ConfigString("period", "1s"))
		if !hasPlaceholder(period) {
			if d, err := time.ParseDuration(period); err != nil || d <= 0 {
				addErr(fmt.Sprintf("invalid throttle period %q", period))
			}
		}
	case "eip.marshal", "eip.unmarshal":
		df := strings.TrimSpace(n.ConfigString("format", ""))
		if df == "" {
			addErr("data format is required (json, xml, csv, rss, zip, targz)")
		}
	case "eip.processRef":
		ref := strings.TrimSpace(n.ConfigString("ref", ""))
		if ref == "" {
			addErr("processor reference name (ref) is required")
		}
	case "eip.script":
		script := strings.TrimSpace(n.ConfigString("script", ""))
		if script == "" {
			addErr("script name is required (e.g. classify -> scripts/classify.js)")
		}
	case "eip.aggregate":
		expr := strings.TrimSpace(n.ConfigString("correlationExpression", ""))
		if expr == "" {
			addErr("aggregate correlationExpression is required")
		} else if _, err := gocamel.ParseSimpleTemplate(stripPlaceholders(expr)); err != nil {
			addErr(fmt.Sprintf("invalid Simple expression in correlationExpression: %v", err))
		}
		if to := strings.TrimSpace(n.ConfigString("completionTimeout", "")); to != "" && !hasPlaceholder(to) {
			if d, err := time.ParseDuration(to); err != nil || d <= 0 {
				addErr(fmt.Sprintf("invalid aggregate completionTimeout %q (use Go duration like 30s, 5m, or {{prop:...}})", to))
			}
		}
	case "eip.rawStep":
		rawYAML := strings.TrimSpace(n.ConfigString("yaml", ""))
		if rawYAML == "" {
			addErr("raw YAML step content is required")
		} else {
			var parsed map[string]any
			if err := yaml.Unmarshal([]byte(rawYAML), &parsed); err != nil || len(parsed) == 0 {
				addErr("raw YAML step must be a valid YAML mapping (e.g. doTry: ...)")
			}
		}
	}
	return diags
}

func validateNatsJSURI(routeID, nodeID, uri string) []Diagnostic {
	var diags []Diagnostic
	qIdx := strings.Index(uri, "?")
	if qIdx < 0 {
		return nil
	}
	q, err := url.ParseQuery(uri[qIdx+1:])
	if err != nil {
		return nil
	}
	dlqSubj := strings.TrimSpace(q.Get("dlqSubject"))
	if dlqSubj != "" {
		if strings.ContainsAny(dlqSubj, "*>") {
			diags = append(diags, Diagnostic{
				Severity: SeverityError,
				RouteID:  routeID,
				NodeID:   nodeID,
				Message:  fmt.Sprintf("nats-js dlqSubject %q cannot contain wildcards (* or >)", dlqSubj),
			})
		}
		maxDeliverStr := strings.TrimSpace(q.Get("maxDeliver"))
		if maxDeliverStr == "" {
			diags = append(diags, Diagnostic{
				Severity: SeverityError,
				RouteID:  routeID,
				NodeID:   nodeID,
				Message:  "nats-js dlqSubject requires maxDeliver > 0",
			})
		} else if !hasPlaceholder(maxDeliverStr) {
			if md, err := strconv.Atoi(maxDeliverStr); err != nil || md <= 0 {
				diags = append(diags, Diagnostic{
					Severity: SeverityError,
					RouteID:  routeID,
					NodeID:   nodeID,
					Message:  fmt.Sprintf("nats-js dlqSubject requires maxDeliver > 0 (got %q)", maxDeliverStr),
				})
			}
		}
	}
	return diags
}

func checkPlaceholders(routeID, nodeID, s string, declaredProps, declaredSecrets map[string]bool) []Diagnostic {
	if !strings.Contains(s, "{{") {
		return nil
	}
	var diags []Diagnostic
	for _, m := range propPlaceRe.FindAllStringSubmatch(s, -1) {
		key := strings.TrimSpace(m[1])
		hasDefault := m[2] != ""
		if key != "" && !hasDefault && !declaredProps[key] {
			diags = append(diags, Diagnostic{
				Severity: SeverityWarning,
				RouteID:  routeID,
				NodeID:   nodeID,
				Message:  fmt.Sprintf("property {{prop:%s}} is not declared in spec.requiredProperties", key),
			})
		}
	}
	for _, m := range secretPlaceRe.FindAllStringSubmatch(s, -1) {
		key := strings.TrimSpace(m[1])
		if key != "" && !declaredSecrets[key] {
			diags = append(diags, Diagnostic{
				Severity: SeverityWarning,
				RouteID:  routeID,
				NodeID:   nodeID,
				Message:  fmt.Sprintf("secret {{secret:%s}} is not declared in spec.requiredSecrets", key),
			})
		}
	}
	return diags
}

func hasPlaceholder(s string) bool {
	return placeholderAny.MatchString(s)
}

func stripPlaceholders(s string) string {
	return placeholderAny.ReplaceAllString(s, "placeholder")
}
