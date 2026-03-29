package stages

import (
    "context"
    "fmt"
    "sort"
    "strings"

    "simul/agent"
    "simul/governance"
    "simul/model"
)

type ProposalInput struct {
    Topic         string
    ChangeRequest string
    DesignModel   model.DesignModel
    Explicit      governance.ChangeProposal
    Proposers     []agent.Agent
}

type ProposalOutput struct {
    Proposals      []model.Proposal
    ChangeProposal governance.ChangeProposal
}

type ProposalStage struct{}

func (ProposalStage) Run(ctx context.Context, in ProposalInput) (ProposalOutput, error) {
    topic := in.Topic
    if topic == "" {
        topic = "simul-self-change"
    }
    if in.Explicit.ID != "" || in.Explicit.Title != "" || len(in.Explicit.Claims) > 0 || len(in.Explicit.ImpactedPackages) > 0 {
        return ProposalOutput{
            Proposals:      []model.Proposal{in.Explicit.ToProposal(topic)},
            ChangeProposal: in.Explicit,
        }, nil
    }
    if len(in.Proposers) == 0 {
        return ProposalOutput{}, fmt.Errorf("no change proposal or proposer available")
    }
    proposals, err := runProposers(ctx, in.DesignModel, in.Proposers)
    if err != nil {
        return ProposalOutput{}, fmt.Errorf("run proposers: %w", err)
    }
    cp := synthesizeChangeProposal(topic, in.ChangeRequest, proposals)
    return ProposalOutput{Proposals: proposals, ChangeProposal: cp}, nil
}

func runProposers(ctx context.Context, m model.DesignModel, proposers []agent.Agent) ([]model.Proposal, error) {
    proposals := make([]model.Proposal, 0, len(proposers))
    var errs []string
    for _, proposer := range proposers {
        proposal, err := proposer.Propose(ctx, m)
        if err != nil {
            errs = append(errs, fmt.Sprintf("%s: %v", proposer.Name(), err))
            continue
        }
        proposals = append(proposals, proposal)
    }
    if len(proposals) == 0 {
        return nil, fmt.Errorf(strings.Join(errs, "; "))
    }
    return proposals, nil
}

func synthesizeChangeProposal(topic, changeRequest string, proposals []model.Proposal) governance.ChangeProposal {
    impactedSet := map[string]struct{}{}
    claims := make([]model.Claim, 0)
    ids := make([]string, 0, len(proposals))
    for _, proposal := range proposals {
        ids = append(ids, proposal.ID)
        for _, change := range proposal.Changes {
            impactedSet[change] = struct{}{}
        }
        claims = append(claims, proposal.Claims...)
    }
    impacted := make([]string, 0, len(impactedSet))
    for change := range impactedSet {
        impacted = append(impacted, change)
    }
    sort.Strings(impacted)
    sort.Strings(ids)
    id := "proposal:" + slug(firstNonEmpty(topic, changeRequest))
    if len(ids) == 1 {
        id = ids[0]
    }
    title := firstNonEmpty(changeRequest, proposals[0].Summary, topic)
    return governance.ChangeProposal{
        ID:               id,
        Title:            title,
        Rationale:        changeRequest,
        ImpactedPackages: impacted,
        RiskLevel:        governance.RiskLow,
        Reversible:       true,
        Claims:           append([]model.Claim(nil), claims...),
    }
}

func firstNonEmpty(values ...string) string {
    for _, value := range values {
        if value != "" {
            return value
        }
    }
    return ""
}

func slug(s string) string {
    s = strings.TrimSpace(strings.ToLower(s))
    if s == "" {
        return "unnamed"
    }
    s = strings.ReplaceAll(s, " ", "-")
    s = strings.ReplaceAll(s, "/", "-")
    return s
}
