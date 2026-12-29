package model

import (
	"strings"
	"testing"
)

func TestValidateDefaultSampleProject(t *testing.T) {
	p := DefaultSampleProject()
	p.ApplyDefaults()
	res := Validate(p)
	if !res.Valid {
		t.Fatalf("expected default sample project to be valid, got diagnostics: %+v", res.Diagnostics)
	}
}

func TestValidateSiroqConstraints(t *testing.T) {
	p := DefaultSampleProject()
	p.Metadata.Name = "Invalid Name!"
	p.Siroq.TargetGroup = "BAD GROUP"
	p.Siroq.Audit.Level = "INVALID"
	res := Validate(p)
	if res.Valid {
		t.Fatalf("expected validation errors for invalid Siroq manifest fields")
	}

	var msgs []string
	for _, d := range res.Diagnostics {
		msgs = append(msgs, d.Message)
	}
	joined := strings.Join(msgs, "\n")
	for _, want := range []string{"metadata.name", "spec.targetGroup", "spec.audit.level"} {
		if !strings.Contains(joined, want) {
			t.Errorf("expected diagnostic mentioning %q, got:\n%s", want, joined)
		}
	}
}

func TestValidateNatsJSDLQAndPlaceholders(t *testing.T) {
	p := &MediationProject{
		APIVersion: APIVersion,
		Kind:       Kind,
		Metadata:   ProjectMetadata{Name: "orders"},
		Siroq: SiroqSpec{
			Version:     "1.0.0",
			TargetGroup: "default",
			Audit:       &SiroqAuditSpec{Level: "ON_ERROR"},
		},
		Routes: []Route{
			{
				ID: "r1",
				Nodes: []Node{
					{
						ID:   "n1",
						Type: "endpoint.from",
						Config: map[string]any{
							"uri": "nats-js:siroq.msg.orders.in?stream=SIROQ_MSG&dlqSubject=siroq.dlq.orders.*",
						},
					},
					{
						ID:   "n2",
						Type: "eip.setHeader",
						Config: map[string]any{
							"name":       "Authorization",
							"simple":     false,
							"expression": "Bearer {{secret:api.token}}",
						},
					},
					{
						ID:   "n3",
						Type: "endpoint.to",
						Config: map[string]any{
							"uri": "{{prop:api.url}}",
						},
					},
				},
				Edges: []Edge{
					{ID: "e1", Source: "n1", Target: "n2"},
					{ID: "e2", Source: "n2", Target: "n3"},
				},
			},
		},
	}

	res := Validate(p)
	if res.Valid {
		t.Fatalf("expected invalid due to nats-js dlqSubject wildcard & missing maxDeliver")
	}

	var errMsgs, warnMsgs []string
	for _, d := range res.Diagnostics {
		if d.Severity == SeverityError {
			errMsgs = append(errMsgs, d.Message)
		} else {
			warnMsgs = append(warnMsgs, d.Message)
		}
	}
	errs := strings.Join(errMsgs, "\n")
	warns := strings.Join(warnMsgs, "\n")

	if !strings.Contains(errs, "wildcards") || !strings.Contains(errs, "maxDeliver") {
		t.Errorf("expected nats-js DLQ errors, got:\n%s", errs)
	}
	for _, want := range []string{"Authorization", "{{secret:api.token}}", "{{prop:api.url}}"} {
		if !strings.Contains(warns, want) {
			t.Errorf("expected warning mentioning %q, got:\n%s", want, warns)
		}
	}
}

func TestValidatePlaceholderDurations(t *testing.T) {
	p := &MediationProject{
		APIVersion: APIVersion,
		Kind:       Kind,
		Metadata:   ProjectMetadata{Name: "agg-test"},
		Siroq:      SiroqSpec{Version: "1.0.0", TargetGroup: "default"},
		Routes: []Route{
			{
				ID: "r1",
				Nodes: []Node{
					{ID: "n1", Type: "endpoint.from", Config: map[string]any{"uri": "direct:in"}},
					{ID: "n2", Type: "eip.delay", Config: map[string]any{"duration": "{{prop:delay:500ms}}"}},
					{
						ID:   "n3",
						Type: "eip.aggregate",
						Config: map[string]any{
							"correlationExpression": "${header.id}",
							"completionTimeout":     "{{prop:timeout:5m}}",
						},
					},
				},
				Edges: []Edge{
					{ID: "e1", Source: "n1", Target: "n2"},
					{ID: "e2", Source: "n2", Target: "n3"},
				},
			},
		},
	}

	res := Validate(p)
	if !res.Valid {
		t.Fatalf("expected placeholder durations to pass validation, got: %+v", res.Diagnostics)
	}
}
