package agent

import (
    "context"
    "fmt"
    "strings"

    "simul/model"
)

// StaticProposer is a deterministic proposer for self-hosted and test workflows.
type StaticProposer struct {
    NameValue    string
    Discipline   string
    Topic        string
    Summary      string
    Changes      []string
    Assumptions  []string
    DefaultClaim model.Claim
}

func (p StaticProposer) Name() string {
    if strings.TrimSpace(p.NameValue) == "" {
        return "static_proposer"
    }
    return p.NameValue
}

func (p StaticProposer) Propose(_ context.Context, m model.DesignModel) (model.Proposal, error) {
    topic := firstNonEmpty(p.Topic, m.Goal)
    summary := firstNonEmpty(p.Summary, m.Goal)
    if strings.TrimSpace(topic) == "" {
        return model.Proposal{}, fmt.Errorf("%s requires a topic or design goal", p.Name())
    }
    discipline := firstNonEmpty(p.Discipline, string(RoleProposer))
    proposal := model.Proposal{
        ID:          p.Name() + ":" + slug(topic),
        Discipline:  discipline,
        Topic:       topic,
        Summary:     summary,
        Changes:     append([]string(nil), p.Changes...),
        Assumptions: append([]string(nil), p.Assumptions...),
    }
    if !isEmptyClaim(p.DefaultClaim) {
        proposal.Claims = []model.Claim{p.DefaultClaim}
    }
    return proposal, nil
}

func (p StaticProposer) Critique(context.Context, model.DesignModel, model.Proposal) (model.Critique, error) {
    return model.Critique{}, fmt.Errorf("%s cannot critique", p.Name())
}

func firstNonEmpty(values ...string) string {
    for _, value := range values {
        if strings.TrimSpace(value) != "" {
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
    s = strings.ReplaceAll(s, " ", "_")
    s = strings.ReplaceAll(s, "/", "_")
    return s
}

func isEmptyClaim(c model.Claim) bool {
    return c.Dimension == "" && c.Position == "" && c.Stance == "" && c.Reason == ""
}
