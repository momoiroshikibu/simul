package reconciliation

import "simul/model"

func filterViable(candidates []Candidate) (viable []Candidate, dropped []DroppedProposal) {
    viable = make([]Candidate, 0, len(candidates))
    dropped = make([]DroppedProposal, 0)
    for _, candidate := range candidates {
        if isViable(candidate) {
            viable = append(viable, candidate)
        } else {
            dropped = append(dropped, DroppedProposal{
                ProposalID: candidate.Proposal.ID,
                Code:       DropReasonNonViable,
                Message:    "proposal is non-viable due to critical critique or evidence failure",
            })
        }
    }
    return viable, dropped
}

func isViable(candidate Candidate) bool {
    for _, critique := range candidate.Critiques {
        if critique.Severity == model.SeverityCritical {
            return false
        }
        for _, finding := range critique.Findings {
            if finding.Severity == model.SeverityCritical {
                return false
            }
        }
    }
    for _, ev := range candidate.Evidence {
        if !ev.Passed && ev.Severity == model.SeverityCritical {
            return false
        }
    }
    return true
}
