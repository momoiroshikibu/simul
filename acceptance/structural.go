package acceptance

import (
    "context"
    "strings"

    "simul/codexrepo"
    "simul/model"
)

func StructuralSuite() Suite {
    return Suite{Validators: []Validator{
        CodexRepoValidator{},
    }}
}

type CodexRepoValidator struct{}

func (CodexRepoValidator) Name() string { return "codex_repo" }

func (CodexRepoValidator) Validate(_ context.Context, subject Subject) (model.Evidence, error) {
    issues := codexrepo.Validate(subject.RepoRoot)
    if len(issues) == 0 {
        return model.Evidence{Source: "codex_repo", Passed: true, Severity: model.SeverityInfo, Summary: "codex repo requirements satisfied"}, nil
    }
    codes := make([]string, 0, len(issues))
    for _, issue := range issues {
        codes = append(codes, issue.Code)
    }
    return model.Evidence{Source: "codex_repo", Passed: false, Severity: model.SeverityCritical, Summary: "codex repo issues: " + strings.Join(codes, ",")}, nil
}
