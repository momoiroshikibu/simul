package selfhost

import (
    "context"
    "strings"
    "os"
    "path/filepath"
    "testing"

    "simul/acceptance"
    "simul/agent"
    "simul/gate"
    "simul/governance"
    "simul/model"
    "simul/reconciliation"
    "simul/workflow"
)

func writeFile(t *testing.T, root, rel, body string) {
    t.Helper()
    path := filepath.Join(root, rel)
    _ = os.MkdirAll(filepath.Dir(path), 0o755)
    if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
        t.Fatalf("write: %v", err)
    }
}

func makeValidRepo(t *testing.T) string {
    root := t.TempDir()
    writeFile(t, root, "AGENTS.md", "root")
    writeFile(t, root, "CODEX_SETUP.md", "setup")
    writeFile(t, root, ".codex/config.toml", `mode='strict'
`)
    writeFile(t, root, ".codex/agents/proposer.toml", `name='proposer'
description='d'
developer_instructions='i'
`)
    writeFile(t, root, ".codex/agents/critic.toml", `name='critic'
description='d'
developer_instructions='i'
`)
    writeFile(t, root, ".codex/agents/governance.toml", `name='governance'
description='d'
developer_instructions='i'
`)
    writeFile(t, root, ".agents/skills/critic-review/SKILL.md", "critic")
    writeFile(t, root, ".agents/skills/conflict-mapper/SKILL.md", "conflicts")
    writeFile(t, root, ".agents/skills/governance-review/SKILL.md", "governance")
    packageAGENTS := `## Boundaries
body
## Testing
body
## Review focus
body
`
    for _, pkg := range []string{"adapter", "agent", "governance", "conflict", "prompt", "workflow"} {
        writeFile(t, root, filepath.Join(pkg, "AGENTS.md"), packageAGENTS)
    }
    return root
}

func foundationsValidators() []acceptance.Validator {
    return []acceptance.Validator{
        acceptance.CodexRepoValidator{},
        acceptance.CritiqueCoverageValidator{},
        acceptance.ConflictArtifactValidator{},
        acceptance.HumanEscalationExplainabilityValidator{},
    }
}

func TestRunnerApprovedFlowIncludesCritiques(t *testing.T) {
    critic := agent.NewStructuredCritic("critic", agent.RequiredStructureRule{})
    runner := Runner{
        Critics: []agent.Agent{critic},
        Acceptance: acceptance.Suite{Validators: foundationsValidators()},
        Gate: gate.GovernedPolicy{Base: gate.SimplePolicy{}},
    }

    okResult, err := runner.Run(context.Background(), Request{
        Topic:    "simul-self-change",
        RepoRoot: makeValidRepo(t),
        Project:  governance.Project{Name: "simul"},
        Proposal: governance.ChangeProposal{
            ID:               "p1",
            Title:            "add docs",
            Rationale:        "improve docs",
            ImpactedPackages: []string{"README"},
            RiskLevel:        governance.RiskLow,
            Reversible:       true,
            Claims: []model.Claim{{
                Dimension: model.DimensionWorkflow,
                Position:  "docs_change",
                Stance:    model.StanceSupport,
            }},
        },
        Governance: governance.DefaultFoundationPolicy(),
    })
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if okResult.Decision.Status != gate.StatusApproved || okResult.States[len(okResult.States)-1] != workflow.StateApproved {
        t.Fatalf("unexpected ok result: %+v", okResult)
    }
    if len(okResult.Critiques) != 1 || okResult.Critiques[0].Summary != "no findings" {
        t.Fatalf("expected one no-findings critique, got %+v", okResult.Critiques)
    }
    if okResult.Reconciliation.Status != reconciliation.StatusSelected {
        t.Fatalf("expected selected reconciliation, got %+v", okResult.Reconciliation)
    }
}

func TestRunnerNeedsHumanFromCritiqueAndGovernance(t *testing.T) {
    critic := agent.NewStructuredCritic(
        "critic",
        agent.RequiredStructureRule{},
        agent.RiskyDimensionRule{Dimensions: map[model.Dimension]struct{}{model.DimensionSecurity: {}}},
    )
    runner := Runner{
        Critics: []agent.Agent{critic},
        Acceptance: acceptance.Suite{Validators: foundationsValidators()},
        Gate: gate.GovernedPolicy{Base: gate.SimplePolicy{}},
    }

    badResult, err := runner.Run(context.Background(), Request{
        Topic:    "simul-self-change",
        RepoRoot: makeValidRepo(t),
        Project: governance.Project{
            Name: "simul",
            ArchitectureRules: []governance.ArchitectureRule{{
                ID: "boundary",
                RestrictedDeps: []governance.DependencyRule{{From: "adapter", To: "model"}},
            }},
        },
        Proposal: governance.ChangeProposal{
            ID:               "p2",
            Title:            "break api",
            Rationale:        "big change",
            ImpactedPackages: []string{"adapter"},
            RiskLevel:        governance.RiskHigh,
            Reversible:       false,
            BreaksPublicAPI:  true,
            Claims: []model.Claim{{
                Dimension: model.DimensionSecurity,
                Position:  "provider_override",
                Stance:    model.StanceSupport,
            }},
        },
        Governance: governance.DefaultFoundationPolicy(),
    })
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if badResult.Decision.Status != gate.StatusNeedsHuman || badResult.States[len(badResult.States)-1] != workflow.StateRejected {
        t.Fatalf("unexpected bad result: %+v", badResult)
    }
    if len(badResult.Critiques) != 1 || !badResult.Critiques[0].NeedsHuman {
        t.Fatalf("expected critique-driven human need, got %+v", badResult.Critiques)
    }
    if len(badResult.Model.Conflicts) == 0 || len(badResult.GovernanceCases) == 0 || len(badResult.GovernanceConflicts) == 0 {
        t.Fatalf("expected conflicts and governance escalations, got %+v", badResult)
    }
}

func TestRunnerUsesFoundationsDefaultsWhenNotExplicitlyConfigured(t *testing.T) {
    critic := agent.NewStructuredCritic("critic", agent.RequiredStructureRule{})
    runner := Runner{
        Critics: []agent.Agent{critic},
        Gate:    gate.GovernedPolicy{Base: gate.SimplePolicy{}},
    }

    result, err := runner.Run(context.Background(), Request{
        Topic:    "simul-self-change",
        RepoRoot: makeValidRepo(t),
        Project:  governance.Project{Name: "simul"},
        Proposal: governance.ChangeProposal{
            ID:               "p1",
            Title:            "add docs",
            Rationale:        "improve docs",
            ImpactedPackages: []string{"README"},
            Reversible:       true,
            Claims: []model.Claim{{
                Dimension: model.DimensionWorkflow,
                Position:  "docs_change",
                Stance:    model.StanceSupport,
            }},
        },
    })
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if result.Decision.Status != gate.StatusApproved {
        t.Fatalf("expected approved, got %+v", result.Decision)
    }
    if len(result.Evidence) == 0 {
        t.Fatal("expected evidence from default foundation suite")
    }
}

func TestRunnerRejectsWhenCritiqueBypassed(t *testing.T) {
    runner := Runner{
        Gate: gate.GovernedPolicy{Base: gate.SimplePolicy{}},
    }
    result, err := runner.Run(context.Background(), Request{
        Topic:    "simul-self-change",
        RepoRoot: makeValidRepo(t),
        Project:  governance.Project{Name: "simul"},
        Proposal: governance.ChangeProposal{
            ID:               "p1",
            Title:            "add docs",
            Rationale:        "improve docs",
            ImpactedPackages: []string{"README"},
            Reversible:       true,
            Claims: []model.Claim{{
                Dimension: model.DimensionWorkflow,
                Position:  "docs_change",
                Stance:    model.StanceSupport,
            }},
        },
    })
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if result.Decision.Status != gate.StatusRejected || result.Summary.CriticalFailures == 0 {
        t.Fatalf("expected rejection from missing critique, got %+v", result)
    }
}

func TestRunnerAutoSelectsLowerRiskProposalViaReconciliation(t *testing.T) {
    critic := agent.NewStructuredCritic("critic", agent.RequiredStructureRule{})
    safe := agent.StaticProposer{
        NameValue:  "safe",
        Discipline: "architecture",
        Topic:      "csv export",
        Summary:    "async job export",
        Changes:    []string{"workflow"},
        DefaultClaim: model.Claim{Dimension: model.DimensionAPI, Position: "async_job", Stance: model.StanceSupport},
    }
    risky := agent.StaticProposer{
        NameValue:  "risky",
        Discipline: "architecture",
        Topic:      "csv export",
        Summary:    "sync export",
        Changes:    []string{"adapter"},
        DefaultClaim: model.Claim{Dimension: model.DimensionAPI, Position: "sync_download", Stance: model.StanceSupport},
    }
    runner := Runner{
        Proposers: []agent.Agent{safe, risky},
        Critics:   []agent.Agent{critic},
        Acceptance: acceptance.Suite{Validators: foundationsValidators()},
        Gate:      gate.GovernedPolicy{Base: gate.SimplePolicy{}},
    }
    result, err := runner.Run(context.Background(), Request{
        Topic:         "csv export",
        ChangeRequest: "improve csv export",
        RepoRoot:      makeValidRepo(t),
        Project: governance.Project{
            Name: "simul",
            ArchitectureRules: []governance.ArchitectureRule{{
                ID: "boundary",
                RestrictedDeps: []governance.DependencyRule{{From: "adapter", To: "model"}},
            }},
        },
        Governance: governance.DefaultFoundationPolicy(),
    })
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if result.Reconciliation.Status != reconciliation.StatusSelected {
        t.Fatalf("expected selected reconciliation, got %+v", result.Reconciliation)
    }
    if len(result.Reconciliation.SelectedProposalIDs) != 1 || result.Reconciliation.SelectedProposalIDs[0] != "safe:csv_export" {
        t.Fatalf("unexpected selection: %+v", result.Reconciliation)
    }
    if result.Decision.Status != gate.StatusApproved || result.States[len(result.States)-1] != workflow.StateApproved {
        t.Fatalf("unexpected final result: %+v", result)
    }
}

func TestRunnerRequestsHumanForValueConflictViaReconciliation(t *testing.T) {
    critic := agent.NewStructuredCritic("critic", agent.RequiredStructureRule{})
    syncProposal := agent.StaticProposer{
        NameValue:  "sync",
        Discipline: "product",
        Topic:      "csv export",
        Summary:    "simple ux",
        Changes:    []string{"workflow"},
        DefaultClaim: model.Claim{Dimension: model.DimensionUX, Position: "sync_download", Stance: model.StanceSupport},
    }
    asyncProposal := agent.StaticProposer{
        NameValue:  "async",
        Discipline: "sre",
        Topic:      "csv export",
        Summary:    "safe ux",
        Changes:    []string{"workflow"},
        DefaultClaim: model.Claim{Dimension: model.DimensionUX, Position: "async_job", Stance: model.StanceSupport},
    }
    runner := Runner{
        Proposers: []agent.Agent{syncProposal, asyncProposal},
        Critics:   []agent.Agent{critic},
        Acceptance: acceptance.Suite{Validators: foundationsValidators()},
        Gate:      gate.GovernedPolicy{Base: gate.SimplePolicy{}},
    }
    result, err := runner.Run(context.Background(), Request{
        Topic:         "csv export",
        ChangeRequest: "improve csv export",
        RepoRoot:      makeValidRepo(t),
        Project:       governance.Project{Name: "simul"},
        Governance:    governance.DefaultFoundationPolicy(),
    })
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if result.Reconciliation.Status != reconciliation.StatusNeedsHuman {
        t.Fatalf("expected needs_human reconciliation, got %+v", result.Reconciliation)
    }
    if result.Decision.Status != gate.StatusNeedsHuman || result.States[len(result.States)-1] != workflow.StateRejected {
        t.Fatalf("unexpected final result: %+v", result)
    }
    found := false
    for _, c := range result.Model.Conflicts {
        if c.DecisionScope == "reconciliation" {
            found = true
            break
        }
    }
    if !found {
        t.Fatalf("expected reconciliation conflict in model: %+v", result.Model.Conflicts)
    }
}


func TestRunnerProjectsDropReasonsIntoFinalEvidence(t *testing.T) {
    critic := agent.NewStructuredCritic("critic", agent.RequiredStructureRule{})
    safe := agent.StaticProposer{
        NameValue:  "safe",
        Discipline: "architecture",
        Topic:      "csv export",
        Summary:    "async job export",
        Changes:    []string{"workflow"},
        DefaultClaim: model.Claim{Dimension: model.DimensionAPI, Position: "async_job", Stance: model.StanceSupport},
    }
    risky := agent.StaticProposer{
        NameValue:  "risky",
        Discipline: "architecture",
        Topic:      "csv export",
        Summary:    "sync export",
        Changes:    []string{"adapter"},
        DefaultClaim: model.Claim{Dimension: model.DimensionAPI, Position: "sync_download", Stance: model.StanceSupport},
    }
    runner := Runner{
        Proposers: []agent.Agent{safe, risky},
        Critics:   []agent.Agent{critic},
        Acceptance: acceptance.Suite{Validators: foundationsValidators()},
        Gate:      gate.GovernedPolicy{Base: gate.SimplePolicy{}},
    }
    result, err := runner.Run(context.Background(), Request{
        Topic:         "csv export",
        ChangeRequest: "improve csv export",
        RepoRoot:      makeValidRepo(t),
        Project: governance.Project{
            Name: "simul",
            ArchitectureRules: []governance.ArchitectureRule{{
                ID: "boundary",
                RestrictedDeps: []governance.DependencyRule{{From: "adapter", To: "model"}},
            }},
        },
        Governance: governance.DefaultFoundationPolicy(),
    })
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    found := false
    for _, ev := range result.Evidence {
        if ev.Source == "reconciliation_drop_reasons" {
            found = true
            if !strings.Contains(ev.Summary, "risky") {
                t.Fatalf("unexpected drop evidence summary: %+v", ev)
            }
        }
    }
    if !found {
        t.Fatalf("expected reconciliation drop evidence, got %+v", result.Evidence)
    }
}

func TestRunnerEscalatesWhenLearningPolicySeesRepeatedDropPattern(t *testing.T) {
    critic := agent.NewStructuredCritic("critic", agent.RequiredStructureRule{})
    runner := Runner{
        Critics: []agent.Agent{critic},
        Acceptance: acceptance.Suite{Validators: foundationsValidators()},
        Gate: gate.GovernedPolicy{Base: gate.SimplePolicy{}},
    }

    history := []model.Evidence{
        {Source: "reconciliation_drop_reasons", Pattern: "non_viable", Passed: false, Severity: model.SeverityCritical, Summary: "old-1"},
        {Source: "reconciliation_drop_reasons", Pattern: "non_viable", Passed: false, Severity: model.SeverityCritical, Summary: "old-2"},
    }

    result, err := runner.Run(context.Background(), Request{
        Topic:    "simul-self-change",
        RepoRoot: makeValidRepo(t),
        Project:  governance.Project{Name: "simul"},
        Proposal: governance.ChangeProposal{
            ID:               "p-learning",
            Title:            "add docs",
            Rationale:        "improve docs",
            ImpactedPackages: []string{"README"},
            RiskLevel:        governance.RiskLow,
            Reversible:       true,
            Claims: []model.Claim{{
                Dimension: model.DimensionWorkflow,
                Position:  "docs_change",
                Stance:    model.StanceSupport,
            }},
        },
        Governance: governance.DefaultFoundationPolicy().WithHistoryRules(
            governance.RepeatedDropPatternRule{Threshold: 2, Source: "reconciliation_drop_reasons", Patterns: []string{"non_viable"}},
        ),
        History: history,
    })
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if result.Decision.Status != gate.StatusNeedsHuman {
        t.Fatalf("expected needs_human due to learning policy, got %+v", result.Decision)
    }
    found := false
    for _, c := range result.GovernanceCases {
        for _, reason := range c.Reasons {
            if reason == governance.ReasonRepeatedDropPattern {
                found = true
            }
        }
    }
    if !found {
        t.Fatalf("expected repeated drop pattern governance case, got %+v", result.GovernanceCases)
    }
}
