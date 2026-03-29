package reconciliation

import "sort"

func proposalIDs(candidates []Candidate) []string {
    ids := make([]string, 0, len(candidates))
    for _, candidate := range candidates {
        ids = append(ids, candidate.Proposal.ID)
    }
    sort.Strings(ids)
    return ids
}

func dropOthers(candidates []Candidate, selectedID string, code DropReasonCode, message string) []DroppedProposal {
    out := make([]DroppedProposal, 0, len(candidates))
    for _, candidate := range candidates {
        if candidate.Proposal.ID == selectedID {
            continue
        }
        out = append(out, DroppedProposal{ProposalID: candidate.Proposal.ID, Code: code, Message: message})
    }
    sort.Slice(out, func(i, j int) bool { return out[i].ProposalID < out[j].ProposalID })
    return out
}

func dropAll(candidates []Candidate, code DropReasonCode, message string) []DroppedProposal {
    out := make([]DroppedProposal, 0, len(candidates))
    for _, candidate := range candidates {
        out = append(out, DroppedProposal{ProposalID: candidate.Proposal.ID, Code: code, Message: message})
    }
    sort.Slice(out, func(i, j int) bool { return out[i].ProposalID < out[j].ProposalID })
    return out
}

func finalize(r Result) Result {
    ids := make([]string, 0, len(r.Dropped))
    for _, d := range r.Dropped {
        ids = append(ids, d.ProposalID)
    }
    sort.Strings(r.SelectedProposalIDs)
    sort.Strings(ids)
    r.DroppedProposalIDs = ids
    sort.Slice(r.Dropped, func(i, j int) bool { return r.Dropped[i].ProposalID < r.Dropped[j].ProposalID })
    return r
}
