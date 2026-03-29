package stages

import (
    "sort"

    "simul/governance"
    "simul/model"
    "simul/reconciliation"
)

type ReconciliationInput struct {
    Topic         string
    ChangeRequest string
    Proposals     []model.Proposal
    Critiques     []model.Critique
    Evidence      []model.Evidence
    Policy        governance.Policy
    Project       governance.Project
    History       []model.Evidence
    Conflicts     []model.Conflict
}

type ReconciliationOutput struct {
    Result         reconciliation.Result
    Selected       []model.Proposal
    ChangeProposal governance.ChangeProposal
    DropEvidence   []model.Evidence
}

type ReconciliationStage struct {
    Reconciler reconciliation.Reconciler
}

func (s ReconciliationStage) Run(in ReconciliationInput) (ReconciliationOutput, error) {
    candidates := buildCandidates(in.Proposals, in.Critiques, in.Evidence, in.ChangeRequest, in.Policy, in.Project, in.History)
    rec := s.Reconciler.Reconcile(reconciliation.Input{Candidates: candidates, Conflicts: in.Conflicts})
    selected := selectProposals(in.Proposals, rec.SelectedProposalIDs)
    cp := governance.ChangeProposal{}
    if len(selected) > 0 {
        cp = synthesizeChangeProposal(in.Topic, in.ChangeRequest, selected)
    }
    return ReconciliationOutput{
        Result:         rec,
        Selected:       selected,
        ChangeProposal: cp,
        DropEvidence:   DropReasonsEvidence(rec),
    }, nil
}

func buildCandidates(proposals []model.Proposal, critiques []model.Critique, evidence []model.Evidence, changeRequest string, policy governance.Policy, project governance.Project, history []model.Evidence) []reconciliation.Candidate {
    critiqueIndex := map[string][]model.Critique{}
    for _, critique := range critiques {
        critiqueIndex[critique.SourceProposal] = append(critiqueIndex[critique.SourceProposal], critique)
    }
    candidates := make([]reconciliation.Candidate, 0, len(proposals))
    for _, proposal := range proposals {
        cp := ProposalToChangeProposal(changeRequest, proposal)
        cases := make([]governance.EscalationCase, 0, 1)
        if esc, ok := policy.EvaluateWithHistory(project, cp, history); ok {
            cases = append(cases, esc)
        }
        candidates = append(candidates, reconciliation.Candidate{
            Proposal:        proposal,
            Critiques:       critiqueIndex[proposal.ID],
            Evidence:        append([]model.Evidence(nil), evidence...),
            GovernanceCases: cases,
        })
    }
    return candidates
}

func ProposalToChangeProposal(changeRequest string, proposal model.Proposal) governance.ChangeProposal {
    return governance.ChangeProposal{
        ID:               proposal.ID,
        Title:            firstNonEmpty(proposal.Summary, proposal.Topic),
        Rationale:        firstNonEmpty(changeRequest, proposal.Summary),
        ImpactedPackages: append([]string(nil), proposal.Changes...),
        RiskLevel:        governance.RiskLow,
        Reversible:       true,
        Claims:           append([]model.Claim(nil), proposal.Claims...),
    }
}

func selectProposals(all []model.Proposal, selectedIDs []string) []model.Proposal {
    wanted := map[string]struct{}{}
    for _, id := range selectedIDs {
        wanted[id] = struct{}{}
    }
    selected := make([]model.Proposal, 0, len(selectedIDs))
    for _, proposal := range all {
        if _, ok := wanted[proposal.ID]; ok {
            selected = append(selected, proposal)
        }
    }
    sort.Slice(selected, func(i, j int) bool { return selected[i].ID < selected[j].ID })
    return selected
}
