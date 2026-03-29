package gate

import (
    "testing"

    "simul/evaluator"
    "simul/governance"
    "simul/model"
)

func TestSimplePolicyStatuses(t *testing.T) {
    if got := (SimplePolicy{}).Decide(Input{Summary: evaluator.Summary{PassedAll: false, CriticalFailures: 1}}); got.Status != StatusRejected {
        t.Fatalf("got %v", got)
    }
    if got := (SimplePolicy{}).Decide(Input{Summary: evaluator.Summary{PassedAll: true}, Conflicts: []model.Conflict{{Topic: "x", NeedsHuman: true}}}); got.Status != StatusNeedsHuman {
        t.Fatalf("got %v", got)
    }
    if got := (SimplePolicy{}).Decide(Input{Summary: evaluator.Summary{PassedAll: true}}); got.Status != StatusApproved {
        t.Fatalf("got %v", got)
    }
}

func TestGovernedPolicyProjectsGovernanceEscalation(t *testing.T) {
    p := GovernedPolicy{Project: governance.Project{Name: "simul"}, Governance: governance.NewPolicy(governance.HighRiskRule{}), Base: SimplePolicy{}, Topic: "simul-self-change"}
    decision, cases := p.DecideSelfChange(evaluator.Summary{PassedAll: true}, nil, governance.ChangeProposal{ID: "cp-1", Title: "risky", RiskLevel: governance.RiskHigh, Reversible: true}, nil)
    if decision.Status != StatusNeedsHuman || len(cases) != 1 {
        t.Fatalf("unexpected: %+v %+v", decision, cases)
    }
}


func TestGovernedPolicyProjectsHistoryEscalation(t *testing.T) {
    p := GovernedPolicy{Project: governance.Project{Name: "simul"}, Governance: governance.DefaultFoundationPolicy().WithHistoryRules(governance.RepeatedDropPatternRule{Threshold: 2, Source: "reconciliation_drop_reasons", Patterns: []string{"non_viable"}}), Base: SimplePolicy{}, Topic: "simul-self-change"}
    history := []model.Evidence{{Source: "reconciliation_drop_reasons", Pattern: "non_viable", Passed: false, Severity: model.SeverityCritical, Summary: "a"}, {Source: "reconciliation_drop_reasons", Pattern: "non_viable", Passed: false, Severity: model.SeverityCritical, Summary: "b"}}
    decision, cases := p.DecideSelfChange(evaluator.Summary{PassedAll: true}, nil, governance.ChangeProposal{ID: "cp-2", Title: "docs", Rationale: "x", ImpactedPackages: []string{"README"}, Reversible: true}, history)
    if decision.Status != StatusNeedsHuman || len(cases) != 1 {
        t.Fatalf("unexpected: %+v %+v", decision, cases)
    }
}
