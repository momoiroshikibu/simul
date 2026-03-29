package stages

import (
    "context"
    "testing"

    "simul/acceptance"
    "simul/agent"
    "simul/conflict"
    "simul/evaluator"
    "simul/gate"
    "simul/governance"
    "simul/model"
    "simul/reconciliation"
)

func TestProposalStageUsesExplicitProposal(t *testing.T) {
    out, err := (ProposalStage{}).Run(context.Background(), ProposalInput{
        Topic: "x",
        ChangeRequest: "do x",
        Explicit: governance.ChangeProposal{
            ID: "p1", Title: "explicit", Rationale: "because", ImpactedPackages: []string{"a"}, Reversible: true,
        },
    })
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if out.ChangeProposal.ID != "p1" || len(out.Proposals) != 1 || out.Proposals[0].ID != "p1" {
        t.Fatalf("unexpected output: %+v", out)
    }
}

func TestProposalStageRunsProposers(t *testing.T) {
    prop := agent.StaticProposer{
        NameValue: "p",
        Discipline: "arch",
        Topic: "csv export",
        Summary: "async",
        Changes: []string{"workflow"},
        DefaultClaim: model.Claim{Dimension: model.DimensionAPI, Position: "async_job", Stance: model.StanceSupport},
    }
    out, err := (ProposalStage{}).Run(context.Background(), ProposalInput{
        Topic: "csv export",
        ChangeRequest: "improve csv export",
        Proposers: []agent.Agent{prop},
    })
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if len(out.Proposals) != 1 || out.ChangeProposal.Title == "" || out.ChangeProposal.Rationale != "improve csv export" {
        t.Fatalf("unexpected output: %+v", out)
    }
}

func TestCritiqueStageRunsCritics(t *testing.T) {
    crits, err := (CritiqueStage{}).Run(context.Background(),
        []agent.Agent{agent.NewStructuredCritic("critic", agent.RequiredStructureRule{})},
        model.DesignModel{},
        []model.Proposal{{ID: "p1", Topic: "csv export", Summary: "async", Claims: []model.Claim{{Dimension: model.DimensionAPI, Position: "async_job", Stance: model.StanceSupport}}}},
    )
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if len(crits) != 1 || crits[0].SourceProposal != "p1" {
        t.Fatalf("unexpected critiques: %+v", crits)
    }
}

type stubValidator struct{ ev model.Evidence }
func (s stubValidator) Name() string { return "stub" }
func (s stubValidator) Validate(context.Context, acceptance.Subject) (model.Evidence, error) { return s.ev, nil }

func TestAcceptanceStageAggregatesEvidence(t *testing.T) {
    out, err := (AcceptanceStage{}).Run(context.Background(),
        acceptance.Suite{Validators: []acceptance.Validator{
            stubValidator{ev: model.Evidence{Source: "a", Passed: true, Severity: model.SeverityInfo}},
            stubValidator{ev: model.Evidence{Source: "b", Passed: false, Severity: model.SeverityCritical}},
        }},
        acceptance.Subject{},
    )
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if len(out.Evidence) != 2 || out.Summary.CriticalFailures != 1 {
        t.Fatalf("unexpected output: %+v", out)
    }
}

func TestReconciliationStageProducesDropEvidence(t *testing.T) {
    proposals := []model.Proposal{
        {ID: "safe", Topic: "csv export", Summary: "safe", Changes: []string{"workflow"}, Claims: []model.Claim{{Dimension: model.DimensionAPI, Position: "async_job", Stance: model.StanceSupport}}},
        {ID: "risky", Topic: "csv export", Summary: "risky", Changes: []string{"adapter"}, Claims: []model.Claim{{Dimension: model.DimensionAPI, Position: "sync_download", Stance: model.StanceSupport}}},
    }
    critiques := []model.Critique{
        {ID: "c1", SourceProposal: "safe", Topic: "csv export", Summary: "ok"},
        {ID: "c2", SourceProposal: "risky", Topic: "csv export", Summary: "ok"},
    }
    out, err := (ReconciliationStage{}).Run(ReconciliationInput{
        Topic: "csv export",
        ChangeRequest: "improve csv export",
        Proposals: proposals,
        Critiques: critiques,
        Evidence: []model.Evidence{{Source: "acc", Passed: true, Severity: model.SeverityInfo}},
        Policy: governance.DefaultFoundationPolicy(),
        Project: governance.Project{
            Name: "simul",
            ArchitectureRules: []governance.ArchitectureRule{{ID:"boundary", RestrictedDeps: []governance.DependencyRule{{From:"adapter", To:"model"}}}},
        },
        Conflicts: []model.Conflict{{
            ID: "c1", Topic: "csv export", Dimension: model.DimensionAPI, NeedsHuman: true, Unresolved: true,
            Options: []model.ConflictOption{{Position: "async_job"}, {Position: "sync_download"}},
        }},
    })
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if out.Result.Status != reconciliation.StatusSelected || len(out.DropEvidence) == 0 {
        t.Fatalf("unexpected output: %+v", out)
    }
}

func TestDecisionStageProjectsGovernance(t *testing.T) {
    out := (DecisionStage{}).Run(DecisionInput{
        Gate: gate.GovernedPolicy{Base: gate.SimplePolicy{}},
        Project: governance.Project{Name: "simul"},
        Policy: governance.DefaultFoundationPolicy(),
        Topic: "simul-self-change",
        Summary: evaluator.Summary{PassedAll: true},
        ChangeProposal: governance.ChangeProposal{ID: "p1", Title: "weak", Reversible: true},
    })
    if out.Decision.Status != gate.StatusNeedsHuman || len(out.Cases) == 0 || len(out.GovernanceConflicts) == 0 {
        t.Fatalf("unexpected output: %+v", out)
    }
}

func TestConflictStageMapsConflicts(t *testing.T) {
    cs := (ConflictStage{Mapper: conflict.SmartMapper{}}).Run(model.DesignModel{
        Proposals: []model.Proposal{
            {ID:"a", Discipline:"product", Topic:"csv export", Claims: []model.Claim{{Dimension:model.DimensionUX, Position:"sync", Stance:model.StanceSupport}}},
            {ID:"b", Discipline:"sre", Topic:"csv export", Claims: []model.Claim{{Dimension:model.DimensionUX, Position:"async", Stance:model.StanceSupport}}},
        },
    })
    if len(cs) != 1 || !cs[0].NeedsHuman {
        t.Fatalf("unexpected conflicts: %+v", cs)
    }
}
