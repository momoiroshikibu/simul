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

func warningEvidence() model.Evidence  { return model.Evidence{Source: "acceptance", Passed: false, Severity: model.SeverityWarning, Summary: "warning"} }
func criticalEvidence() model.Evidence { return model.Evidence{Source: "acceptance", Passed: false, Severity: model.SeverityCritical, Summary: "critical"} }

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
}

func TestReconcilerSelectsCandidateWithClearRuleAdvantage(t *testing.T) {
    safe := candidate("safe", "async_job", model.DimensionAPI)
    risky := candidate("risky", "sync_download", model.DimensionAPI)
    risky.GovernanceCases = []governance.EscalationCase{{ProposalID: "risky", Reasons: []governance.EscalationReason{governance.ReasonBreaksPublicAPI}, Summary: "breaks api"}}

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
}

func TestResultToConflict(t *testing.T) {
    c := (Result{Status: StatusNeedsHuman, SelectedProposalIDs: []string{"a"}, DroppedProposalIDs: []string{"b"}, Reason: "needs a judge", NeedsHuman: true}).ToConflict("csv export")
    if !c.NeedsHuman || c.DecisionScope != "reconciliation" || len(c.Options) != 2 {
        t.Fatalf("unexpected conflict: %+v", c)
    }
}
