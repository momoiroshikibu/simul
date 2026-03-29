package agent

import (
	"context"
	"testing"

	"simul/model"
)

func TestStructuredCriticReportsRequiredStructure(t *testing.T) {
	critic := NewStructuredCritic("critic", RequiredStructureRule{})
	critique, err := critic.Critique(context.Background(), model.DesignModel{}, model.Proposal{ID: "p1"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if critique.Severity != model.SeverityCritical {
		t.Fatalf("expected critical severity, got %s", critique.Severity)
	}
	if len(critique.Findings) < 3 {
		t.Fatalf("expected multiple findings, got %d", len(critique.Findings))
	}
}

func TestStructuredCriticEscalatesRiskyDimensions(t *testing.T) {
	critic := NewStructuredCritic(
		"critic",
		RiskyDimensionRule{Dimensions: map[model.Dimension]struct{}{
			model.DimensionSecurity: {},
		}},
	)

	critique, err := critic.Critique(context.Background(), model.DesignModel{}, model.Proposal{
		ID:    "p1",
		Topic: "csv export",
		Claims: []model.Claim{{
			Dimension: model.DimensionSecurity,
			Position:  "signed_url",
			Stance:    model.StanceSupport,
			Reason:    "limit direct access",
		}},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !critique.NeedsHuman {
		t.Fatal("expected critique to require human review")
	}
	if len(critique.Findings) != 1 {
		t.Fatalf("expected 1 finding, got %d", len(critique.Findings))
	}
}
