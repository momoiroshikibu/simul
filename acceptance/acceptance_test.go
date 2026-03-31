package acceptance

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"simul/model"
)

type stubValidator struct {
	name string
	ev   model.Evidence
}

func (s stubValidator) Name() string                                              { return s.name }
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
	if !reflect.DeepEqual(behavioral, []string{"proposal_identity", "value_conflict_human_escalation", "deterministic_replay_signature", "reconciliation_outcome_readiness"}) {
		t.Fatalf("unexpected behavioral suite: %+v", behavioral)
	}
	if !reflect.DeepEqual(foundation, []string{"codex_repo", "critique_coverage", "conflict_artifacts", "human_escalation_explainability", "proposal_identity", "value_conflict_human_escalation", "deterministic_replay_signature", "reconciliation_outcome_readiness"}) {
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

func TestBehavioralValueConflictHumanEscalationValidator(t *testing.T) {
	failing := Subject{Model: model.DesignModel{
		Conflicts: []model.Conflict{{
			ID:         "c1",
			Topic:      "csv export",
			Dimension:  model.DimensionUX,
			Unresolved: true,
			NeedsHuman: false,
			Options:    []model.ConflictOption{{Position: "a"}, {Position: "b"}},
		}},
	}}
	bad, _ := (ValueConflictHumanEscalationValidator{}).Validate(context.Background(), failing)
	if bad.Passed || bad.Severity != model.SeverityCritical {
		t.Fatalf("expected critical evidence, got %+v", bad)
	}

	passing := Subject{Model: model.DesignModel{
		Conflicts: []model.Conflict{{
			ID:            "c1",
			Topic:         "csv export",
			Dimension:     model.DimensionUX,
			Unresolved:    true,
			NeedsHuman:    true,
			DecisionScope: "reconciliation",
			Options:       []model.ConflictOption{{Position: "a"}, {Position: "b"}},
		}},
	}}
	ok, _ := (ValueConflictHumanEscalationValidator{}).Validate(context.Background(), passing)
	if !ok.Passed {
		t.Fatalf("expected pass evidence, got %+v", ok)
	}
}

func TestBehavioralDeterministicReplaySignatureValidator(t *testing.T) {
	subject := Subject{Model: model.DesignModel{
		Proposals: []model.Proposal{{ID: "b"}, {ID: "a"}},
		Conflicts: []model.Conflict{{ID: "z"}, {ID: "m"}},
	}}
	v := DeterministicReplaySignatureValidator{}
	first, _ := v.Validate(context.Background(), subject)
	second, _ := v.Validate(context.Background(), subject)
	if !first.Passed || !second.Passed {
		t.Fatalf("expected passing evidence: %+v %+v", first, second)
	}
	if first.Summary != second.Summary {
		t.Fatalf("expected deterministic signature summary, got %q vs %q", first.Summary, second.Summary)
	}
}

func TestBehavioralReconciliationOutcomeReadinessValidator(t *testing.T) {
	mergeReady := Subject{Model: model.DesignModel{
		Proposals: []model.Proposal{{ID: "a"}, {ID: "b"}},
		Conflicts: []model.Conflict{{ID: "c1", Unresolved: false, Options: []model.ConflictOption{{Position: "a"}}}},
	}}
	mergeEv, _ := (ReconciliationOutcomeReadinessValidator{}).Validate(context.Background(), mergeReady)
	if !mergeEv.Passed {
		t.Fatalf("expected merge readiness pass, got %+v", mergeEv)
	}

	replanReady := Subject{Model: model.DesignModel{
		Proposals: []model.Proposal{{ID: "a"}, {ID: "b"}},
		Critiques: []model.Critique{
			{SourceProposal: "a", Severity: model.SeverityCritical},
			{SourceProposal: "b", Severity: model.SeverityCritical},
		},
	}}
	replanEv, _ := (ReconciliationOutcomeReadinessValidator{}).Validate(context.Background(), replanReady)
	if !replanEv.Passed {
		t.Fatalf("expected replan readiness pass, got %+v", replanEv)
	}
}
