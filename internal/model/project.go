package model

import "fmt"

const (
	APIVersion = "siroq/v1"
	Kind       = "Mediation"
)

// MediationProject is the in-memory representation of a Siroq ESB mediation bundle
// (mediation.yaml + routes/*.yaml + visual layout in .siroqstudio/layout.json).
type MediationProject struct {
	APIVersion string          `yaml:"apiVersion" json:"apiVersion"`
	Kind       string          `yaml:"kind" json:"kind"`
	Metadata   ProjectMetadata `yaml:"metadata" json:"metadata"`
	Siroq      SiroqSpec       `yaml:"siroq" json:"siroq"`
	Routes     []Route         `yaml:"routes" json:"routes"`
}

// ProjectMetadata holds mediation identity fields (mediation.yaml metadata).
type ProjectMetadata struct {
	Name        string `yaml:"name" json:"name"`
	Description string `yaml:"description,omitempty" json:"description,omitempty"`
}

// SiroqSpec holds Siroq ESB mediation manifest settings (apiVersion: siroq/v1).
type SiroqSpec struct {
	Version            string          `yaml:"version,omitempty" json:"version,omitempty"`
	TargetGroup        string          `yaml:"targetGroup,omitempty" json:"targetGroup,omitempty"`
	Singleton          bool            `yaml:"singleton,omitempty" json:"singleton,omitempty"`
	RequiredProperties []string        `yaml:"requiredProperties,omitempty" json:"requiredProperties,omitempty"`
	RequiredSecrets    []string        `yaml:"requiredSecrets,omitempty" json:"requiredSecrets,omitempty"`
	Audit              *SiroqAuditSpec `yaml:"audit,omitempty" json:"audit,omitempty"`
}

// SiroqAuditSpec configures Siroq audit logging and PII masking.
type SiroqAuditSpec struct {
	Level           string   `yaml:"level,omitempty" json:"level,omitempty"` // OFF | METADATA | ON_ERROR | FULL
	MaxPayloadBytes int      `yaml:"maxPayloadBytes,omitempty" json:"maxPayloadBytes,omitempty"`
	RetentionDays   int      `yaml:"retentionDays,omitempty" json:"retentionDays,omitempty"`
	MaskHeaders     []string `yaml:"maskHeaders,omitempty" json:"maskHeaders,omitempty"`
	MaskJsonPaths   []string `yaml:"maskJsonPaths,omitempty" json:"maskJsonPaths,omitempty"`
}

// Route represents a single GoCamel YAML DSL route with its visual graph.
type Route struct {
	ID           string            `yaml:"id" json:"id"`
	Description  string            `yaml:"description,omitempty" json:"description,omitempty"`
	SourceFile   string            `yaml:"sourceFile,omitempty" json:"sourceFile,omitempty"`
	ErrorHandler *ErrorHandlerSpec `yaml:"errorHandler,omitempty" json:"errorHandler,omitempty"`
	Nodes        []Node            `yaml:"nodes" json:"nodes"`
	Edges        []Edge            `yaml:"edges" json:"edges"`
}

// ErrorHandlerSpec configures route-level DeadLetterChannel error handling.
type ErrorHandlerSpec struct {
	Type              string  `yaml:"type" json:"type"` // none | deadLetterChannel
	DeadLetterURI     string  `yaml:"deadLetterUri,omitempty" json:"deadLetterUri,omitempty"`
	MaxRedeliveries   int     `yaml:"maxRedeliveries,omitempty" json:"maxRedeliveries,omitempty"`
	RedeliveryDelay   string  `yaml:"redeliveryDelay,omitempty" json:"redeliveryDelay,omitempty"`
	BackOffMultiplier float64 `yaml:"backOffMultiplier,omitempty" json:"backOffMultiplier,omitempty"`
	Handled           *bool   `yaml:"handled,omitempty" json:"handled,omitempty"`
}

// Position holds 2D canvas coordinates for a node.
type Position struct {
	X float64 `yaml:"x" json:"x"`
	Y float64 `yaml:"y" json:"y"`
}

// Node represents a single endpoint or EIP step in the visual graph.
type Node struct {
	ID        string         `yaml:"id" json:"id"`
	Type      string         `yaml:"type" json:"type"`
	Component string         `yaml:"component,omitempty" json:"component,omitempty"`
	Label     string         `yaml:"label" json:"label"`
	Position  Position       `yaml:"position" json:"position"`
	Config    map[string]any `yaml:"config,omitempty" json:"config,omitempty"`
}

// Edge connects a source node handle to a target node handle.
type Edge struct {
	ID           string `yaml:"id" json:"id"`
	Source       string `yaml:"source" json:"source"`
	SourceHandle string `yaml:"sourceHandle,omitempty" json:"sourceHandle,omitempty"`
	Target       string `yaml:"target" json:"target"`
	TargetHandle string `yaml:"targetHandle,omitempty" json:"targetHandle,omitempty"`
}

// ChoiceBranch describes a single branch of a Choice EIP node.
type ChoiceBranch struct {
	ID         string `yaml:"id" json:"id"`
	Label      string `yaml:"label,omitempty" json:"label,omitempty"`
	Expression string `yaml:"expression,omitempty" json:"expression,omitempty"`
	Otherwise  bool   `yaml:"otherwise,omitempty" json:"otherwise,omitempty"`
}

// ApplyDefaults fills missing Siroq manifest defaults.
func (p *MediationProject) ApplyDefaults() {
	if p.APIVersion == "" {
		p.APIVersion = APIVersion
	}
	if p.Kind == "" {
		p.Kind = Kind
	}
	if p.Metadata.Name == "" {
		p.Metadata.Name = "my-mediation"
	}
	if p.Siroq.Version == "" {
		p.Siroq.Version = "1.0.0"
	}
	if p.Siroq.TargetGroup == "" {
		p.Siroq.TargetGroup = "default"
	}
	if p.Siroq.Audit == nil {
		p.Siroq.Audit = &SiroqAuditSpec{
			Level:           "ON_ERROR",
			MaxPayloadBytes: 65536,
			RetentionDays:   30,
		}
	}
}

// ConfigString returns a string value from node.Config or fallback.
func (n Node) ConfigString(key, fallback string) string {
	if n.Config == nil {
		return fallback
	}
	v, ok := n.Config[key]
	if !ok || v == nil {
		return fallback
	}
	if s, ok := v.(string); ok {
		return s
	}
	return fmt.Sprintf("%v", v)
}

// ConfigBool returns a bool value from node.Config or fallback.
func (n Node) ConfigBool(key string, fallback bool) bool {
	if n.Config == nil {
		return fallback
	}
	v, ok := n.Config[key]
	if !ok || v == nil {
		return fallback
	}
	if b, ok := v.(bool); ok {
		return b
	}
	return fallback
}

// ConfigInt returns an int value from node.Config or fallback.
func (n Node) ConfigInt(key string, fallback int) int {
	if n.Config == nil {
		return fallback
	}
	v, ok := n.Config[key]
	if !ok || v == nil {
		return fallback
	}
	switch t := v.(type) {
	case int:
		return t
	case int64:
		return int(t)
	case float64:
		return int(t)
	default:
		return fallback
	}
}

// ChoiceBranches extracts typed ChoiceBranch entries from a choice node's Config.
func (n Node) ChoiceBranches() []ChoiceBranch {
	if n.Config == nil {
		return nil
	}
	raw, ok := n.Config["branches"]
	if !ok || raw == nil {
		return nil
	}
	items, ok := raw.([]any)
	if !ok {
		return nil
	}
	branches := make([]ChoiceBranch, 0, len(items))
	for i, item := range items {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		b := ChoiceBranch{
			ID: fmt.Sprintf("when-%d", i),
		}
		if id, ok := m["id"].(string); ok && id != "" {
			b.ID = id
		}
		if lbl, ok := m["label"].(string); ok {
			b.Label = lbl
		}
		if expr, ok := m["expression"].(string); ok {
			b.Expression = expr
		}
		if ow, ok := m["otherwise"].(bool); ok {
			b.Otherwise = ow
		}
		branches = append(branches, b)
	}
	return branches
}

// DefaultSampleProject returns a starter Siroq ESB mediation demonstrating NATS JetStream, JS scripts, and Choice routing.
func DefaultSampleProject() *MediationProject {
	handled := true
	return &MediationProject{
		APIVersion: APIVersion,
		Kind:       Kind,
		Metadata: ProjectMetadata{
			Name:        "order-router",
			Description: "Starter Siroq ESB mediation with NATS JetStream, JS enrichment, and content-based routing",
		},
		Siroq: SiroqSpec{
			Version:            "1.0.0",
			TargetGroup:        "default",
			Singleton:          false,
			RequiredProperties: []string{"order.tier.threshold"},
			RequiredSecrets:    []string{},
			Audit: &SiroqAuditSpec{
				Level:           "ON_ERROR",
				MaxPayloadBytes: 65536,
				RetentionDays:   30,
				MaskHeaders:     []string{"Authorization", "X-Api-Key"},
			},
		},
		Routes: []Route{
			{
				ID:          "process-order",
				Description: "Consumes orders from NATS JetStream, enriches via JS script, and routes VIP vs standard",
				ErrorHandler: &ErrorHandlerSpec{
					Type:              "deadLetterChannel",
					DeadLetterURI:     "nats-js:siroq.dlq.order-router.process-order?stream=SIROQ_DLQ",
					MaxRedeliveries:   3,
					RedeliveryDelay:   "500ms",
					BackOffMultiplier: 2,
					Handled:           &handled,
				},
				Nodes: []Node{
					{
						ID:        "n1",
						Type:      "endpoint.from",
						Component: "nats-js",
						Label:     "From NATS JetStream",
						Position:  Position{X: 60, Y: 180},
						Config: map[string]any{
							"uri": "nats-js:siroq.msg.order-router.in?stream=SIROQ_MSG&durable=order-router-worker&maxDeliver=3&dlqSubject=siroq.dlq.order-router.process-order&dlqStream=SIROQ_DLQ",
						},
					},
					{
						ID:       "n2",
						Type:     "eip.script",
						Label:    "Script: classify",
						Position: Position{X: 330, Y: 180},
						Config: map[string]any{
							"script": "classify",
						},
					},
					{
						ID:       "n3",
						Type:     "eip.choice",
						Label:    "Route by Tier",
						Position: Position{X: 600, Y: 180},
						Config: map[string]any{
							"branches": []any{
								map[string]any{
									"id":         "when-0",
									"label":      "VIP",
									"expression": "${header.X-Order-Tier} == 'VIP'",
								},
								map[string]any{
									"id":        "otherwise",
									"label":     "Standard",
									"otherwise": true,
								},
							},
						},
					},
					{
						ID:        "n4",
						Type:      "endpoint.to",
						Component: "nats-js",
						Label:     "To VIP Queue",
						Position:  Position{X: 900, Y: 90},
						Config: map[string]any{
							"uri": "nats-js:siroq.msg.order-router.vip?stream=SIROQ_MSG",
						},
					},
					{
						ID:        "n5",
						Type:      "endpoint.to",
						Component: "nats-js",
						Label:     "To Standard Queue",
						Position:  Position{X: 900, Y: 270},
						Config: map[string]any{
							"uri": "nats-js:siroq.msg.order-router.standard?stream=SIROQ_MSG",
						},
					},
				},
				Edges: []Edge{
					{ID: "e1", Source: "n1", SourceHandle: "out", Target: "n2", TargetHandle: "in"},
					{ID: "e2", Source: "n2", SourceHandle: "out", Target: "n3", TargetHandle: "in"},
					{ID: "e3", Source: "n3", SourceHandle: "when-0", Target: "n4", TargetHandle: "in"},
					{ID: "e4", Source: "n3", SourceHandle: "otherwise", Target: "n5", TargetHandle: "in"},
				},
			},
		},
	}
}
