package governance

import (
    "fmt"
    "sort"
    "strings"

    "simul/model"
)

type Rule interface {
    Name() string
    Evaluate(project Project, proposal ChangeProposal) []EscalationReason
}

type HistoryRule interface {
    Name() string
    EvaluateWithHistory(project Project, proposal ChangeProposal, history []model.Evidence) []EscalationReason
}

type Policy struct {
    rules        []Rule
    historyRules []HistoryRule
}

func NewPolicy(rules ...Rule) Policy {
    copied := append([]Rule(nil), rules...)
    return Policy{rules: copied}
}

func (p Policy) WithHistoryRules(historyRules ...HistoryRule) Policy {
    out := Policy{rules: append([]Rule(nil), p.rules...), historyRules: append([]HistoryRule(nil), p.historyRules...)}
    out.historyRules = append(out.historyRules, historyRules...)
    return out
}

func DefaultFoundationPolicy() Policy {
    return NewPolicy(
        MissingRationaleRule{},
        MissingImpactsRule{},
        BreaksPublicAPIRule{},
        HighRiskRule{},
        ReversibilityRule{},
        ArchitectureTouchRule{},
    )
}

func (p Policy) IsZero() bool { return len(p.rules) == 0 && len(p.historyRules) == 0 }

func (p Policy) Evaluate(project Project, proposal ChangeProposal) (EscalationCase, bool) {
    return p.EvaluateWithHistory(project, proposal, nil)
}

func (p Policy) EvaluateWithHistory(project Project, proposal ChangeProposal, history []model.Evidence) (EscalationCase, bool) {
    reasonSet := map[EscalationReason]struct{}{}
    for _, rule := range p.rules {
        for _, reason := range rule.Evaluate(project, proposal) {
            reasonSet[reason] = struct{}{}
        }
    }
    for _, rule := range p.historyRules {
        for _, reason := range rule.EvaluateWithHistory(project, proposal, history) {
            reasonSet[reason] = struct{}{}
        }
    }
    if len(reasonSet) == 0 {
        return EscalationCase{}, false
    }
    reasons := make([]EscalationReason, 0, len(reasonSet))
    for reason := range reasonSet {
        reasons = append(reasons, reason)
    }
    sort.Slice(reasons, func(i, j int) bool { return reasons[i] < reasons[j] })
    return EscalationCase{ProposalID: proposal.ID, Reasons: reasons, Summary: summarizeEscalation(proposal, reasons)}, true
}

func (e EscalationCase) ToConflict(topic string) model.Conflict {
    positions := make([]string, 0, len(e.Reasons))
    options := make([]model.ConflictOption, 0, len(e.Reasons))
    for _, reason := range e.Reasons {
        pos := string(reason)
        positions = append(positions, pos)
        options = append(options, model.ConflictOption{Position: pos, ChallengingDisciplines: []string{"governance"}})
    }
    sort.Strings(positions)
    sort.Slice(options, func(i, j int) bool { return options[i].Position < options[j].Position })
    return model.Conflict{
        ID:            "governance:" + e.ProposalID,
        Topic:         topic,
        Dimension:     model.DimensionWorkflow,
        Severity:      model.SeverityWarning,
        Summary:       e.Summary,
        ProposalIDs:   []string{e.ProposalID},
        Positions:     positions,
        Options:       options,
        NeedsHuman:    true,
        Unresolved:    true,
        DecisionScope: "simul-self-governance",
    }
}

func (p ChangeProposal) ToProposal(topic string) model.Proposal {
    claims := append([]model.Claim(nil), p.Claims...)
    if len(claims) == 0 {
        claims = []model.Claim{{
            Dimension: model.DimensionWorkflow,
            Position:  defaultPosition(p.Title),
            Stance:    model.StanceSupport,
            Reason:    p.Rationale,
        }}
    }
    return model.Proposal{
        ID:         p.ID,
        Discipline: "governance",
        Topic:      topic,
        Summary:    p.Title,
        Changes:    append([]string(nil), p.ImpactedPackages...),
        Claims:     claims,
    }
}

func defaultPosition(title string) string {
    t := strings.TrimSpace(strings.ToLower(title))
    if t == "" {
        return "self_change"
    }
    return strings.ReplaceAll(t, " ", "_")
}

func summarizeEscalation(proposal ChangeProposal, reasons []EscalationReason) string {
    parts := make([]string, 0, len(reasons))
    for _, reason := range reasons {
        parts = append(parts, string(reason))
    }
    return fmt.Sprintf("proposal %q requires human review: %s", proposal.Title, strings.Join(parts, ", "))
}

type MissingRationaleRule struct{}
func (MissingRationaleRule) Name() string { return "missing_rationale" }
func (MissingRationaleRule) Evaluate(_ Project, proposal ChangeProposal) []EscalationReason {
    if strings.TrimSpace(proposal.Rationale) == "" {
        return []EscalationReason{ReasonMissingRationale}
    }
    return nil
}

type MissingImpactsRule struct{}
func (MissingImpactsRule) Name() string { return "missing_impacted_packages" }
func (MissingImpactsRule) Evaluate(_ Project, proposal ChangeProposal) []EscalationReason {
    if len(proposal.ImpactedPackages) == 0 {
        return []EscalationReason{ReasonMissingImpacts}
    }
    return nil
}

type BreaksPublicAPIRule struct{}
func (BreaksPublicAPIRule) Name() string { return "breaks_public_api" }
func (BreaksPublicAPIRule) Evaluate(_ Project, proposal ChangeProposal) []EscalationReason {
    if proposal.BreaksPublicAPI {
        return []EscalationReason{ReasonBreaksPublicAPI}
    }
    return nil
}

type HighRiskRule struct{}
func (HighRiskRule) Name() string { return "high_risk_change" }
func (HighRiskRule) Evaluate(_ Project, proposal ChangeProposal) []EscalationReason {
    if proposal.RiskLevel == RiskHigh {
        return []EscalationReason{ReasonHighRiskChange}
    }
    return nil
}

type ReversibilityRule struct{}
func (ReversibilityRule) Name() string { return "non_reversible_change" }
func (ReversibilityRule) Evaluate(_ Project, proposal ChangeProposal) []EscalationReason {
    if !proposal.Reversible {
        return []EscalationReason{ReasonNonReversible}
    }
    return nil
}

type ArchitectureTouchRule struct{}
func (ArchitectureTouchRule) Name() string { return "architecture_risk" }
func (ArchitectureTouchRule) Evaluate(project Project, proposal ChangeProposal) []EscalationReason {
    impacted := make(map[string]struct{}, len(proposal.ImpactedPackages))
    for _, pkg := range proposal.ImpactedPackages {
        impacted[pkg] = struct{}{}
    }
    for _, rule := range project.ArchitectureRules {
        for _, dep := range rule.RestrictedDeps {
            if _, ok := impacted[dep.From]; ok {
                return []EscalationReason{ReasonArchitectureRisk}
            }
        }
    }
    return nil
}

type RepeatedDropPatternRule struct {
    Threshold int
    Source    string
    Patterns  []string
}
func (RepeatedDropPatternRule) Name() string { return "repeated_drop_pattern" }
func (r RepeatedDropPatternRule) EvaluateWithHistory(_ Project, _ ChangeProposal, history []model.Evidence) []EscalationReason {
    threshold := r.Threshold
    if threshold <= 0 {
        threshold = 2
    }
    patternSet := map[string]struct{}{}
    for _, p := range r.Patterns {
        patternSet[p] = struct{}{}
    }
    counts := map[string]int{}
    for _, ev := range history {
        if r.Source != "" && ev.Source != r.Source {
            continue
        }
        if ev.Passed {
            continue
        }
        if len(patternSet) > 0 {
            if _, ok := patternSet[ev.Pattern]; !ok {
                continue
            }
        }
        counts[ev.Pattern]++
        if counts[ev.Pattern] >= threshold {
            return []EscalationReason{ReasonRepeatedDropPattern}
        }
    }
    return nil
}
