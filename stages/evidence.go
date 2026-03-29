package stages

import (
    "simul/evaluator"
    "simul/model"
    "simul/reconciliation"
)

func MergeEvidence(groups ...[]model.Evidence) ([]model.Evidence, evaluator.Summary) {
    out := make([]model.Evidence, 0)
    for _, group := range groups {
        out = append(out, group...)
    }
    return out, evaluator.Aggregate(out)
}

func DropReasonsEvidence(result reconciliation.Result) []model.Evidence {
    evidence := make([]model.Evidence, 0, len(result.Dropped))
    for _, dropped := range result.Dropped {
        passed := false
        severity := model.SeverityWarning
        switch dropped.Code {
        case reconciliation.DropReasonSuperseded:
            passed = true
            severity = model.SeverityInfo
        case reconciliation.DropReasonNonViable:
            severity = model.SeverityCritical
        case reconciliation.DropReasonReplan:
            severity = model.SeverityCritical
        }
        summary := dropped.Message
        if summary == "" {
            summary = "proposal " + dropped.ProposalID + " dropped during reconciliation"
        }
        evidence = append(evidence, model.Evidence{
            Source:   "reconciliation_drop_reasons",
            Code:     "drop_reason",
            Pattern:  string(dropped.Code),
            Passed:   passed,
            Severity: severity,
            Summary:  dropped.ProposalID + ": " + summary,
        })
    }
    return evidence
}
