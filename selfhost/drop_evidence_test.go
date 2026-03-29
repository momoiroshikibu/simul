package selfhost

import (
    "strings"
    "testing"

    "simul/model"
    "simul/reconciliation"
)

func TestDropReasonsEvidenceEmptyWhenNoDrops(t *testing.T) {
    evidence := dropReasonsEvidence(reconciliation.Result{
        Status:              reconciliation.StatusMerged,
        SelectedProposalIDs: []string{"a", "b"},
    })
    if len(evidence) != 0 {
        t.Fatalf("expected no evidence, got %+v", evidence)
    }
}

func TestDropReasonsEvidenceProjectsStructuredDrops(t *testing.T) {
    evidence := dropReasonsEvidence(reconciliation.Result{
        Status: reconciliation.StatusSelected,
        Dropped: []reconciliation.DroppedProposal{
            {ProposalID: "risky", Code: reconciliation.DropReasonSuperseded, Message: "superseded by safer proposal"},
            {ProposalID: "legacy", Code: reconciliation.DropReasonNonViable, Message: "critical evidence failure"},
            {ProposalID: "unknown", Code: reconciliation.DropReasonReplan, Message: "needs replanning"},
        },
    })
    if len(evidence) != 3 {
        t.Fatalf("expected 3 evidence entries, got %+v", evidence)
    }
    if evidence[0].Source != "reconciliation_drop_reasons" {
        t.Fatalf("unexpected evidence source: %+v", evidence[0])
    }
    if !evidence[0].Passed || evidence[0].Severity != model.SeverityInfo {
        t.Fatalf("expected informational superseded evidence, got %+v", evidence[0])
    }
    if evidence[1].Passed || evidence[1].Severity != model.SeverityCritical {
        t.Fatalf("expected critical failing evidence for non_viable, got %+v", evidence[1])
    }
    if evidence[2].Passed || evidence[2].Severity != model.SeverityCritical {
        t.Fatalf("expected critical failing evidence for replan, got %+v", evidence[2])
    }
    if !strings.Contains(evidence[1].Summary, "legacy") {
        t.Fatalf("expected proposal id in summary, got %+v", evidence[1])
    }
}
