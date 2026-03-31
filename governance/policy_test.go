package governance

import (
	"testing"

	"simul/model"
)

func TestPolicyEvaluateReturnsEscalationCase(t *testing.T) {
	project := Project{
		Name:              "simul",
		PublicAPIPackages: []string{"model", "workflow"},
		ArchitectureRules: []ArchitectureRule{{ID: "clean-boundary", Description: "adapters must not leak into model", Severity: model.SeverityCritical, RestrictedDeps: []DependencyRule{{From: "adapter", To: "model"}}}},
	}
	proposal := ChangeProposal{ID: "cp-1", Title: "break workflow api", ImpactedPackages: []string{"workflow", "adapter"}, RiskLevel: RiskHigh, Reversible: false, BreaksPublicAPI: true, Rationale: "danger"}
	case_, ok := NewPolicy(BreaksPublicAPIRule{}, HighRiskRule{}, ReversibilityRule{}, ArchitectureTouchRule{}).Evaluate(project, proposal)
	if !ok || case_.ProposalID != proposal.ID || len(case_.Reasons) != 4 {
		t.Fatalf("unexpected case: %+v %v", case_, ok)
	}
}

func TestEscalationCaseToConflictAndProposal(t *testing.T) {
	case_ := EscalationCase{ProposalID: "cp-2", Reasons: []EscalationReason{ReasonBreaksPublicAPI, ReasonHighRiskChange}, Summary: "requires review"}
	conflict := case_.ToConflict("simul_self_change")
	if !conflict.NeedsHuman || conflict.DecisionScope != "simul-self-governance" || len(conflict.Options) != 2 {
		t.Fatalf("unexpected conflict: %+v", conflict)
	}
	proposal := ChangeProposal{ID: "cp-3", Title: "Refactor Gate", Rationale: "clean up", ImpactedPackages: []string{"gate"}}
	got := proposal.ToProposal("simul-self-change")
	if got.ID != proposal.ID || got.Topic != "simul-self-change" || len(got.Claims) != 1 {
		t.Fatalf("unexpected proposal: %+v", got)
	}
}

func TestDefaultFoundationPolicyAddsDocumentedRules(t *testing.T) {
	policy := DefaultFoundationPolicy()
	if policy.IsZero() {
		t.Fatal("expected non-zero default policy")
	}
	esc, ok := policy.Evaluate(Project{Name: "simul"}, ChangeProposal{ID: "cp-4", Title: "weak change", Reversible: true})
	if !ok {
		t.Fatal("expected escalation from missing rationale/impacts")
	}
	got := map[EscalationReason]struct{}{}
	for _, r := range esc.Reasons {
		got[r] = struct{}{}
	}
	if _, ok := got[ReasonMissingRationale]; !ok {
		t.Fatalf("missing rationale reason absent: %+v", esc)
	}
	if _, ok := got[ReasonMissingImpacts]; !ok {
		t.Fatalf("missing impacts reason absent: %+v", esc)
	}
}

func TestPolicyEvaluateWithHistoryEscalatesOnRepeatedDropPattern(t *testing.T) {
	policy := DefaultFoundationPolicy().WithHistoryRules(RepeatedDropPatternRule{Threshold: 2, Source: "reconciliation_drop_reasons", Patterns: []string{"non_viable"}})
	history := []model.Evidence{
		{Source: "reconciliation_drop_reasons", Pattern: "non_viable", Passed: false, Severity: model.SeverityCritical, Summary: "a"},
		{Source: "reconciliation_drop_reasons", Pattern: "non_viable", Passed: false, Severity: model.SeverityCritical, Summary: "b"},
		{Source: "reconciliation_drop_reasons", Pattern: "superseded", Passed: true, Severity: model.SeverityInfo, Summary: "c"},
	}
	esc, ok := policy.EvaluateWithHistory(Project{Name: "simul"}, ChangeProposal{ID: "cp-5", Title: "refactor", Rationale: "clean up", ImpactedPackages: []string{"workflow"}, Reversible: true}, history)
	if !ok {
		t.Fatal("expected escalation from repeated drop pattern")
	}
	got := map[EscalationReason]struct{}{}
	for _, r := range esc.Reasons {
		got[r] = struct{}{}
	}
	if _, ok := got[ReasonRepeatedDropPattern]; !ok {
		t.Fatalf("expected repeated drop pattern reason, got %+v", esc)
	}
}

func TestPolicyEvaluateWithHistoryIgnoresBelowThreshold(t *testing.T) {
	policy := DefaultFoundationPolicy().WithHistoryRules(RepeatedDropPatternRule{Threshold: 3, Source: "reconciliation_drop_reasons", Patterns: []string{"non_viable"}})
	history := []model.Evidence{
		{Source: "reconciliation_drop_reasons", Pattern: "non_viable", Passed: false, Severity: model.SeverityCritical, Summary: "a"},
		{Source: "reconciliation_drop_reasons", Pattern: "non_viable", Passed: false, Severity: model.SeverityCritical, Summary: "b"},
	}
	_, ok := policy.EvaluateWithHistory(Project{Name: "simul"}, ChangeProposal{ID: "cp-6", Title: "refactor", Rationale: "clean up", ImpactedPackages: []string{"workflow"}, Reversible: true}, history)
	if ok {
		t.Fatal("did not expect escalation below threshold")
	}
}

func TestPolicyStaticRulesDoNotDependOnHistory(t *testing.T) {
	policy := NewPolicy(MissingRationaleRule{}, MissingImpactsRule{})
	proposal := ChangeProposal{ID: "cp-static", Title: "change", Reversible: true}

	escNoHistory, okNoHistory := policy.Evaluate(Project{Name: "simul"}, proposal)
	escWithHistory, okWithHistory := policy.EvaluateWithHistory(Project{Name: "simul"}, proposal, []model.Evidence{
		{Source: "reconciliation_drop_reasons", Pattern: "non_viable", Passed: false, Severity: model.SeverityCritical},
	})

	if !okNoHistory || !okWithHistory {
		t.Fatalf("expected escalation in both cases: noHistory=%v withHistory=%v", okNoHistory, okWithHistory)
	}
	if len(escNoHistory.Reasons) != len(escWithHistory.Reasons) {
		t.Fatalf("expected static reason count to be stable: %+v vs %+v", escNoHistory, escWithHistory)
	}
}

func TestPolicyHistoryRulesCanEscalateWithoutStaticRules(t *testing.T) {
	policy := NewPolicy().WithHistoryRules(RepeatedDropPatternRule{Threshold: 2, Source: "reconciliation_drop_reasons", Patterns: []string{"non_viable"}})
	history := []model.Evidence{
		{Source: "reconciliation_drop_reasons", Pattern: "non_viable", Passed: false, Severity: model.SeverityCritical},
		{Source: "reconciliation_drop_reasons", Pattern: "non_viable", Passed: false, Severity: model.SeverityCritical},
	}

	_, ok := policy.EvaluateWithHistory(Project{Name: "simul"}, ChangeProposal{ID: "cp-history", Title: "refactor", Rationale: "ok", ImpactedPackages: []string{"workflow"}, Reversible: true}, history)
	if !ok {
		t.Fatal("expected escalation from history rule without static rules")
	}
}
