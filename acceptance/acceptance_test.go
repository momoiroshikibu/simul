package acceptance

import (
    "context"
    "os"
    "path/filepath"
    "reflect"
    "testing"

    "simul/model"
)

type stubValidator struct{ name string; ev model.Evidence }

func (s stubValidator) Name() string { return s.name }
func (s stubValidator) Validate(context.Context, Subject) (model.Evidence, error) { return s.ev, nil }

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

func TestSuiteEvaluateAndStructuralValidator(t *testing.T) {
    got, err := (Suite{Validators: []Validator{
        stubValidator{"a", model.Evidence{Source: "a", Passed: true}},
        stubValidator{"b", model.Evidence{Source: "b", Passed: false}},
    }}).Evaluate(context.Background(), Subject{})
    if err != nil || len(got) != 2 {
        t.Fatalf("unexpected: %v %+v", err, got)
    }

    root := makeValidRepo(t)
    if ev, _ := (CodexRepoValidator{}).Validate(context.Background(), Subject{RepoRoot: root}); !ev.Passed {
        t.Fatalf("unexpected: %+v", ev)
    }
}

func TestDefaultFoundationSuiteComposesThreeLayers(t *testing.T) {
    structural := validatorNames(StructuralSuite())
    process := validatorNames(ProcessSuite())
    behavioral := validatorNames(BehavioralSuite())
    foundation := validatorNames(DefaultFoundationSuite())

    if !reflect.DeepEqual(structural, []string{"codex_repo"}) {
        t.Fatalf("unexpected structural suite: %+v", structural)
    }
    if !reflect.DeepEqual(process, []string{"critique_coverage", "conflict_artifacts", "human_escalation_explainability"}) {
        t.Fatalf("unexpected process suite: %+v", process)
    }
    if !reflect.DeepEqual(behavioral, []string{"proposal_identity"}) {
        t.Fatalf("unexpected behavioral suite: %+v", behavioral)
    }
    if !reflect.DeepEqual(foundation, []string{"codex_repo", "critique_coverage", "conflict_artifacts", "human_escalation_explainability", "proposal_identity"}) {
        t.Fatalf("unexpected default foundation suite: %+v", foundation)
    }
}

func TestProcessValidators(t *testing.T) {
    subject := Subject{Model: model.DesignModel{Proposals: []model.Proposal{{ID: "p1"}}}}
    ev, _ := (CritiqueCoverageValidator{}).Validate(context.Background(), subject)
    if ev.Passed || ev.Severity != model.SeverityCritical {
        t.Fatalf("expected critical missing critique evidence, got %+v", ev)
    }
    explained, _ := (HumanEscalationExplainabilityValidator{}).Validate(context.Background(), Subject{Model: model.DesignModel{Conflicts: []model.Conflict{{NeedsHuman: true, Summary: "need review", DecisionScope: "scope", Options: []model.ConflictOption{{Position: "a"}}}}}})
    if !explained.Passed {
        t.Fatalf("unexpected: %+v", explained)
    }
    conflictReady, _ := (ConflictArtifactValidator{}).Validate(context.Background(), Subject{Model: model.DesignModel{Conflicts: []model.Conflict{{Summary: "ok", DecisionScope: "x", Options: []model.ConflictOption{{Position: "a"}}}}}})
    if !conflictReady.Passed {
        t.Fatalf("unexpected: %+v", conflictReady)
    }
}

func TestBehavioralProposalIdentityValidator(t *testing.T) {
    okSubject := Subject{Model: model.DesignModel{Proposals: []model.Proposal{{ID: "p1"}, {ID: "p2"}}}}
    okEvidence, _ := (ProposalIdentityValidator{}).Validate(context.Background(), okSubject)
    if !okEvidence.Passed {
        t.Fatalf("unexpected ok evidence: %+v", okEvidence)
    }

    badSubject := Subject{Model: model.DesignModel{Proposals: []model.Proposal{{ID: "same"}, {ID: "same"}}}}
    badEvidence, _ := (ProposalIdentityValidator{}).Validate(context.Background(), badSubject)
    if badEvidence.Passed || badEvidence.Severity != model.SeverityCritical {
        t.Fatalf("unexpected bad evidence: %+v", badEvidence)
    }
}
