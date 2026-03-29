package evaluator

import (
	"testing"

	"simul/model"
)

func TestAggregate(t *testing.T) {
	evidence := []model.Evidence{
		{Source: "lint", Passed: true, Severity: model.SeverityInfo},
		{Source: "policy", Passed: false, Severity: model.SeverityWarning},
		{Source: "security", Passed: false, Severity: model.SeverityCritical},
	}
	s := Aggregate(evidence)
	if s.PassedAll {
		t.Fatal("expected PassedAll=false")
	}
	if s.Warnings != 1 {
		t.Fatalf("expected 1 warning, got %d", s.Warnings)
	}
	if s.CriticalFailures != 1 {
		t.Fatalf("expected 1 critical failure, got %d", s.CriticalFailures)
	}
}
