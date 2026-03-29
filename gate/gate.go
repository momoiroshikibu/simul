package gate

import (
    "simul/evaluator"
    "simul/governance"
    "simul/model"
)

type Status string

const (
    StatusApproved   Status = "approved"
    StatusRejected   Status = "rejected"
    StatusNeedsHuman Status = "needs_human"
)

type Decision struct {
    Status  Status
    Reasons []string
}

type Input struct {
    Summary             evaluator.Summary
    Conflicts           []model.Conflict
    GovernanceCases     []governance.EscalationCase
    GovernanceConflicts []model.Conflict
}

type Policy interface {
    Decide(input Input) Decision
}

type SimplePolicy struct{}

func (SimplePolicy) Decide(input Input) Decision {
    reasons := make([]string, 0)
    conflicts := append(append([]model.Conflict(nil), input.Conflicts...), input.GovernanceConflicts...)
    for _, c := range conflicts {
        if c.NeedsHuman {
            reasons = append(reasons, "human escalation required: "+c.Topic)
        }
    }
    if input.Summary.CriticalFailures > 0 {
        reasons = append(reasons, "critical evidence failures present")
        return Decision{Status: StatusRejected, Reasons: reasons}
    }
    if len(input.GovernanceCases) > 0 || len(reasons) > 0 {
        return Decision{Status: StatusNeedsHuman, Reasons: reasons}
    }
    if !input.Summary.PassedAll {
        reasons = append(reasons, "non-critical evidence failures present")
        return Decision{Status: StatusNeedsHuman, Reasons: reasons}
    }
    return Decision{Status: StatusApproved, Reasons: []string{"all evidence passed and no human escalation required"}}
}

type GovernedPolicy struct {
    Project    governance.Project
    Governance governance.Policy
    Base       Policy
    Topic      string
}

func (p GovernedPolicy) DecideSelfChange(summary evaluator.Summary, conflicts []model.Conflict, proposal governance.ChangeProposal, history []model.Evidence) (Decision, []governance.EscalationCase) {
    base := p.Base
    if base == nil {
        base = SimplePolicy{}
    }
    cases := make([]governance.EscalationCase, 0, 1)
    govConflicts := make([]model.Conflict, 0, 1)
    if esc, ok := p.Governance.EvaluateWithHistory(p.Project, proposal, history); ok {
        cases = append(cases, esc)
        topic := p.Topic
        if topic == "" {
            topic = proposal.Title
        }
        govConflicts = append(govConflicts, esc.ToConflict(topic))
    }
    decision := base.Decide(Input{Summary: summary, Conflicts: conflicts, GovernanceCases: cases, GovernanceConflicts: govConflicts})
    return decision, cases
}
