package reconciliation

import (
    "testing"

    "simul/governance"
    "simul/model"
)

func TestFilterViableSplitsCandidates(t *testing.T) {
    ok := candidate("ok", "a", model.DimensionWorkflow)
    bad := candidate("bad", "b", model.DimensionWorkflow)
    bad.Critiques = []model.Critique{criticalCritique("bad")}
    viable, dropped := filterViable([]Candidate{ok, bad})
    if len(viable) != 1 || viable[0].Proposal.ID != "ok" {
        t.Fatalf("unexpected viable: %+v", viable)
    }
    if len(dropped) != 1 || dropped[0].ProposalID != "bad" || dropped[0].Code != DropReasonNonViable {
        t.Fatalf("unexpected dropped: %+v", dropped)
    }
}

func TestMergeableAndValueConflict(t *testing.T) {
    if !mergeable(nil) {
        t.Fatal("expected mergeable with no conflicts")
    }
    conflicts := []model.Conflict{{
        ID:         "c1",
        Topic:      "csv export",
        Dimension:  model.DimensionUX,
        NeedsHuman: true,
        Unresolved: true,
        Options:    []model.ConflictOption{{Position: "a"}, {Position: "b"}},
    }}
    if mergeable(conflicts) {
        t.Fatal("expected not mergeable")
    }
    if !isValueConflict(conflicts) {
        t.Fatal("expected value conflict")
    }
}

func TestUniqueBestCandidate(t *testing.T) {
    safe := candidate("safe", "async", model.DimensionAPI)
    risky := candidate("risky", "sync", model.DimensionAPI)
    risky.GovernanceCases = []governance.EscalationCase{{ProposalID: "risky"}}
    idx, clear := uniqueBestCandidate([]Candidate{safe, risky})
    if !clear || idx != 0 {
        t.Fatalf("unexpected best candidate: %d %v", idx, clear)
    }
}

func TestDecisionBasisHelpers(t *testing.T) {
    c := candidate("a", "x", model.DimensionWorkflow)
    c.Evidence = []model.Evidence{{Source: "acceptance"}, {Source: "governance"}}
    b := basis("selected", "preference", []string{"c1"}, evidenceSources([]Candidate{c}), "note")
    if b.Kind != "selected" || b.WinningRule != "preference" || len(b.ConsideredEvidence) != 2 || len(b.Notes) != 1 {
        t.Fatalf("unexpected basis: %+v", b)
    }
}
