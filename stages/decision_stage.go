package stages

import (
    "simul/evaluator"
    "simul/gate"
    "simul/governance"
    "simul/model"
)

type DecisionInput struct {
    Gate           gate.GovernedPolicy
    Project        governance.Project
    Policy         governance.Policy
    Topic          string
    Summary        evaluator.Summary
    Conflicts      []model.Conflict
    ChangeProposal governance.ChangeProposal
    History        []model.Evidence
}

type DecisionOutput struct {
    Decision            gate.Decision
    Cases               []governance.EscalationCase
    GovernanceConflicts []model.Conflict
}

type DecisionStage struct{}

func (DecisionStage) Run(in DecisionInput) DecisionOutput {
    gp := in.Gate
    gp.Project = in.Project
    gp.Governance = in.Policy
    gp.Topic = in.Topic
    decision, cases := gp.DecideSelfChange(in.Summary, in.Conflicts, in.ChangeProposal, in.History)
    govConflicts := make([]model.Conflict, 0, len(cases))
    for _, c := range cases {
        govConflicts = append(govConflicts, c.ToConflict(in.Topic))
    }
    return DecisionOutput{Decision: decision, Cases: cases, GovernanceConflicts: govConflicts}
}
