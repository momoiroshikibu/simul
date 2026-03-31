package reconciliation

import (
	"testing"

	"simul/governance"
	"simul/model"
)

func candidate(id, position string, dim model.Dimension) Candidate {
	return Candidate{
		Proposal: model.Proposal{
			ID:         id,
			Discipline: id,
			Topic:      "csv export",
			Summary:    id,
			Changes:    []string{id},
			Claims: []model.Claim{{
				Dimension: dim,
				Position:  position,
				Stance:    model.StanceSupport,
			}},
		},
	}
}

func criticalCritique(proposalID string) model.Critique {
	return model.Critique{
		ID:             "crit:" + proposalID,
		SourceProposal: proposalID,
		Topic:          "csv export",
		Severity:       model.SeverityCritical,
		Findings: []model.Finding{{
			Code:     "broken",
			Severity: model.SeverityCritical,
			Message:  "critical issue",
		}},
	}
}

func warningEvidence() model.Evidence {
	return model.Evidence{Source: "acceptance", Passed: false, Severity: model.SeverityWarning, Summary: "warning"}
}
func criticalEvidence() model.Evidence {
	return model.Evidence{Source: "acceptance", Passed: false, Severity: model.SeverityCritical, Summary: "critical"}
}

func TestReconcilerMergedWhenCandidatesAreCompatible(t *testing.T) {
	r := Reconciler{}
	result := r.Reconcile(Input{Candidates: []Candidate{
		candidate("openai", "add_openai", model.DimensionWorkflow),
		candidate("anthropic", "add_anthropic", model.DimensionWorkflow),
	}})
	if result.Status != StatusMerged {
		t.Fatalf("expected merged, got %+v", result)
	}
	if result.Basis.WinningRule != "mergeability" {
		t.Fatalf("unexpected basis: %+v", result.Basis)
	}
	if len(result.SelectedProposalIDs) != 2 || len(result.DroppedProposalIDs) != 0 {
		t.Fatalf("unexpected selection set: %+v", result)
	}
	if len(result.Dropped) != 0 {
		t.Fatalf("expected no structured drops, got %+v", result.Dropped)
	}
	assertHasFact(t, result.Basis.Facts, DecisionFact{Code: FactDecisionKind, Value: "merged"})
	assertHasFact(t, result.Basis.Facts, DecisionFact{Code: FactWinningRule, Value: "mergeability"})
	assertHasFact(t, result.Basis.Facts, DecisionFact{Code: FactDecisionMode, Value: "rule_driven"})
}

func TestReconcilerSelectsCandidateWithClearRuleAdvantage(t *testing.T) {
	safe := candidate("safe", "async_job", model.DimensionAPI)
	safe.Evidence = []model.Evidence{{Source: "acceptance", Passed: true, Severity: model.SeverityInfo, Code: "ready"}}
	risky := candidate("risky", "sync_download", model.DimensionAPI)
	risky.GovernanceCases = []governance.EscalationCase{{ProposalID: "risky", Reasons: []governance.EscalationReason{governance.ReasonBreaksPublicAPI}, Summary: "breaks api"}}
	risky.Evidence = []model.Evidence{{Source: "acceptance", Passed: false, Severity: model.SeverityWarning, Code: "warn"}}

	conflicts := []model.Conflict{{
		ID:         "c1",
		Topic:      "csv export",
		Dimension:  model.DimensionAPI,
		NeedsHuman: true,
		Unresolved: true,
		Options:    []model.ConflictOption{{Position: "async_job"}, {Position: "sync_download"}},
	}}

	result := Reconciler{}.Reconcile(Input{Candidates: []Candidate{safe, risky}, Conflicts: conflicts})
	if result.Status != StatusSelected {
		t.Fatalf("expected selected, got %+v", result)
	}
	if result.Basis.WinningRule != "preference" {
		t.Fatalf("unexpected basis: %+v", result.Basis)
	}
	if len(result.SelectedProposalIDs) != 1 || result.SelectedProposalIDs[0] != "safe" {
		t.Fatalf("unexpected selected proposals: %+v", result)
	}
	if len(result.DroppedProposalIDs) != 1 || result.DroppedProposalIDs[0] != "risky" {
		t.Fatalf("unexpected dropped proposals: %+v", result)
	}
	if len(result.Dropped) != 1 {
		t.Fatalf("expected one structured drop, got %+v", result.Dropped)
	}
	if result.Dropped[0].ProposalID != "risky" || result.Dropped[0].Code != DropReasonSuperseded {
		t.Fatalf("unexpected drop reason: %+v", result.Dropped[0])
	}
	assertHasFact(t, result.Basis.Facts, DecisionFact{Code: FactSelectedProposal, ProposalID: "safe"})
	assertHasFact(t, result.Basis.Facts, DecisionFact{Code: FactCandidateScore, ProposalID: "risky", Value: "gov=1,fail=1,warn=1,pass=0"})
	assertHasFact(t, result.Basis.Facts, DecisionFact{Code: FactCandidateScore, ProposalID: "safe", Value: "gov=0,fail=0,warn=0,pass=1"})
	assertHasFact(t, result.Basis.Facts, DecisionFact{Code: FactWinningRule, Value: "preference"})
	assertHasFact(t, result.Basis.Facts, DecisionFact{Code: FactDecisionMode, Value: "evidence_driven"})
	assertHasFact(t, result.Basis.Facts, DecisionFact{Code: FactLosingReason, ProposalID: "risky", Value: string(DropReasonSuperseded)})
	assertHasFact(t, result.Basis.Facts, DecisionFact{Code: FactEvidenceOutcome, Source: "acceptance", Value: "passed=false,severity=warning,code=warn"})
	assertHasFact(t, result.Basis.Facts, DecisionFact{Code: FactEvidenceOutcome, Source: "acceptance", Value: "passed=true,severity=info,code=ready"})
}

func TestReconcilerNeedsHumanForValueConflictWithoutRuleAdvantage(t *testing.T) {
	a := candidate("sync", "sync_download", model.DimensionUX)
	b := candidate("async", "async_job", model.DimensionUX)
	conflicts := []model.Conflict{{
		ID:         "c1",
		Topic:      "csv export",
		Dimension:  model.DimensionUX,
		NeedsHuman: true,
		Unresolved: true,
		Options:    []model.ConflictOption{{Position: "sync_download"}, {Position: "async_job"}},
	}}

	result := Reconciler{}.Reconcile(Input{Candidates: []Candidate{a, b}, Conflicts: conflicts})
	if result.Status != StatusNeedsHuman {
		t.Fatalf("expected needs_human, got %+v", result)
	}
	if result.Basis.WinningRule != "value_conflict" {
		t.Fatalf("unexpected basis: %+v", result.Basis)
	}
	if !result.NeedsHuman || result.Reason == "" {
		t.Fatalf("expected human reason, got %+v", result)
	}
	if len(result.Dropped) != 0 {
		t.Fatalf("expected no dropped viable proposals before human decision, got %+v", result.Dropped)
	}
	assertHasFact(t, result.Basis.Facts, DecisionFact{Code: FactConflictSnapshot, ConflictID: "c1", Dimension: model.DimensionUX, Value: "options=2,needs_human=true"})
	assertHasFact(t, result.Basis.Facts, DecisionFact{Code: FactDecisionKind, Value: "needs_human"})
	assertHasFact(t, result.Basis.Facts, DecisionFact{Code: FactDecisionMode, Value: "value_driven"})
}

func assertHasFact(t *testing.T, facts []DecisionFact, want DecisionFact) {
	t.Helper()
	for _, got := range facts {
		if got == want {
			return
		}
	}
	t.Fatalf("expected fact %+v, got %+v", want, facts)
}

func TestReconcilerNeedsHumanPreservesOnlyPriorNonViableDrops(t *testing.T) {
	viableA := candidate("a", "sync_download", model.DimensionUX)
	viableB := candidate("b", "async_job", model.DimensionUX)
	dead := candidate("dead", "legacy", model.DimensionUX)
	dead.Critiques = []model.Critique{criticalCritique("dead")}

	conflicts := []model.Conflict{{
		ID:         "c1",
		Topic:      "csv export",
		Dimension:  model.DimensionUX,
		NeedsHuman: true,
		Unresolved: true,
		Options:    []model.ConflictOption{{Position: "sync_download"}, {Position: "async_job"}},
	}}

	result := Reconciler{}.Reconcile(Input{Candidates: []Candidate{viableA, viableB, dead}, Conflicts: conflicts})
	if result.Status != StatusNeedsHuman {
		t.Fatalf("expected needs_human, got %+v", result)
	}
	if len(result.Dropped) != 1 || result.Dropped[0].ProposalID != "dead" || result.Dropped[0].Code != DropReasonNonViable {
		t.Fatalf("unexpected structured drops: %+v", result.Dropped)
	}
}

func TestReconcilerReplansWhenNoCandidateIsViable(t *testing.T) {
	a := candidate("a", "one", model.DimensionWorkflow)
	a.Critiques = []model.Critique{criticalCritique("a")}
	a.Evidence = []model.Evidence{criticalEvidence()}

	b := candidate("b", "two", model.DimensionWorkflow)
	b.Critiques = []model.Critique{criticalCritique("b")}
	b.Evidence = []model.Evidence{warningEvidence(), criticalEvidence()}

	result := Reconciler{}.Reconcile(Input{Candidates: []Candidate{a, b}})
	if result.Status != StatusReplan {
		t.Fatalf("expected replan, got %+v", result)
	}
	if result.Basis.WinningRule != "viability" {
		t.Fatalf("unexpected basis: %+v", result.Basis)
	}
	if len(result.Dropped) != 2 {
		t.Fatalf("expected two structured drops, got %+v", result.Dropped)
	}
	for _, d := range result.Dropped {
		if d.Code != DropReasonNonViable {
			t.Fatalf("expected non-viable drop, got %+v", d)
		}
	}
	assertHasFact(t, result.Basis.Facts, DecisionFact{Code: FactDecisionKind, Value: "replan"})
	assertHasFact(t, result.Basis.Facts, DecisionFact{Code: FactWinningRule, Value: "viability"})
	assertHasFact(t, result.Basis.Facts, DecisionFact{Code: FactDecisionMode, Value: "evidence_driven"})
	assertHasFact(t, result.Basis.Facts, DecisionFact{Code: FactLosingReason, ProposalID: "a", Value: string(DropReasonNonViable)})
	assertHasFact(t, result.Basis.Facts, DecisionFact{Code: FactLosingReason, ProposalID: "b", Value: string(DropReasonNonViable)})
}

func TestReconcilerReplansWhenNoCandidates(t *testing.T) {
	result := Reconciler{}.Reconcile(Input{})
	if result.Status != StatusReplan {
		t.Fatalf("expected replan, got %+v", result)
	}
	assertHasFact(t, result.Basis.Facts, DecisionFact{Code: FactDecisionKind, Value: "replan"})
	assertHasFact(t, result.Basis.Facts, DecisionFact{Code: FactWinningRule, Value: "no_candidates"})
}

func TestReconcilerSelectsSingleViableCandidate(t *testing.T) {
	viable := candidate("viable", "new_api", model.DimensionWorkflow)
	dead := candidate("dead", "legacy", model.DimensionWorkflow)
	dead.Critiques = []model.Critique{criticalCritique("dead")}

	result := Reconciler{}.Reconcile(Input{Candidates: []Candidate{viable, dead}})
	if result.Status != StatusSelected {
		t.Fatalf("expected selected, got %+v", result)
	}
	assertHasFact(t, result.Basis.Facts, DecisionFact{Code: FactDecisionKind, Value: "selected"})
	assertHasFact(t, result.Basis.Facts, DecisionFact{Code: FactWinningRule, Value: "viability"})
	assertHasFact(t, result.Basis.Facts, DecisionFact{Code: FactLosingReason, ProposalID: "dead", Value: string(DropReasonNonViable)})
}

func TestReconcilerNeedsHumanForUnresolvedNonValueConflict(t *testing.T) {
	a := candidate("a", "option_a", model.DimensionAPI)
	b := candidate("b", "option_b", model.DimensionAPI)
	conflicts := []model.Conflict{{
		ID:         "api-c1",
		Topic:      "csv export",
		Dimension:  model.DimensionAPI,
		NeedsHuman: true,
		Unresolved: true,
		Options:    []model.ConflictOption{{Position: "option_a"}, {Position: "option_b"}},
	}}

	result := Reconciler{}.Reconcile(Input{Candidates: []Candidate{a, b}, Conflicts: conflicts})
	if result.Status != StatusNeedsHuman {
		t.Fatalf("expected needs_human, got %+v", result)
	}
	assertHasFact(t, result.Basis.Facts, DecisionFact{Code: FactDecisionKind, Value: "needs_human"})
	assertHasFact(t, result.Basis.Facts, DecisionFact{Code: FactWinningRule, Value: "unresolved_conflict"})
	assertHasFact(t, result.Basis.Facts, DecisionFact{Code: FactConsideredConflict, ConflictID: "api-c1"})
}

func TestReconcilerFactsUseOnlyKnownCodes(t *testing.T) {
	allowed := map[string]struct{}{
		FactDecisionKind:       {},
		FactWinningRule:        {},
		FactDecisionMode:       {},
		FactConsideredConflict: {},
		FactConsideredEvidence: {},
		FactSelectionDriver:    {},
		FactSelectedProposal:   {},
		FactCandidateScore:     {},
		FactConflictSnapshot:   {},
		FactLosingReason:       {},
		FactEvidenceOutcome:    {},
	}
	scenarios := []Result{
		Reconciler{}.Reconcile(Input{}),
		Reconciler{}.Reconcile(Input{Candidates: []Candidate{candidate("a", "x", model.DimensionWorkflow)}}),
		Reconciler{}.Reconcile(Input{Candidates: []Candidate{
			candidate("a", "x", model.DimensionUX),
			candidate("b", "y", model.DimensionUX),
		}, Conflicts: []model.Conflict{{
			ID: "c1", Dimension: model.DimensionUX, Unresolved: true, NeedsHuman: true, Options: []model.ConflictOption{{Position: "x"}, {Position: "y"}},
		}}}),
	}
	for i, r := range scenarios {
		for _, f := range r.Basis.Facts {
			if _, ok := allowed[f.Code]; !ok {
				t.Fatalf("scenario %d emitted unknown fact code %q in %+v", i, f.Code, r.Basis.Facts)
			}
		}
	}
}

func TestResultToConflict(t *testing.T) {
	c := (Result{Status: StatusNeedsHuman, SelectedProposalIDs: []string{"a"}, DroppedProposalIDs: []string{"b"}, Reason: "needs a judge", NeedsHuman: true}).ToConflict("csv export")
	if !c.NeedsHuman || c.DecisionScope != "reconciliation" || len(c.Options) != 2 {
		t.Fatalf("unexpected conflict: %+v", c)
	}
}
