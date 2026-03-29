package acceptance

import (
    "context"
    "strings"

    "simul/model"
)

func ProcessSuite() Suite {
    return Suite{Validators: []Validator{
        CritiqueCoverageValidator{},
        ConflictArtifactValidator{},
        HumanEscalationExplainabilityValidator{},
    }}
}

type CritiqueCoverageValidator struct{}

func (CritiqueCoverageValidator) Name() string { return "critique_coverage" }

func (CritiqueCoverageValidator) Validate(_ context.Context, subject Subject) (model.Evidence, error) {
    if len(subject.Model.Proposals) == 0 {
        return model.Evidence{Source: "critique_coverage", Passed: false, Severity: model.SeverityCritical, Summary: "no proposals to critique"}, nil
    }
    covered := map[string]int{}
    for _, c := range subject.Model.Critiques {
        if strings.TrimSpace(c.SourceProposal) != "" {
            covered[c.SourceProposal]++
        }
    }
    missing := make([]string, 0)
    for _, p := range subject.Model.Proposals {
        if covered[p.ID] == 0 {
            missing = append(missing, p.ID)
        }
    }
    if len(missing) > 0 {
        return model.Evidence{Source: "critique_coverage", Passed: false, Severity: model.SeverityCritical, Summary: "proposals missing critique: " + strings.Join(missing, ",")}, nil
    }
    return model.Evidence{Source: "critique_coverage", Passed: true, Severity: model.SeverityInfo, Summary: "every proposal has at least one critique"}, nil
}

type ConflictArtifactValidator struct{}

func (ConflictArtifactValidator) Name() string { return "conflict_artifacts" }

func (ConflictArtifactValidator) Validate(_ context.Context, subject Subject) (model.Evidence, error) {
    for _, c := range subject.Model.Conflicts {
        if c.Summary == "" || c.DecisionScope == "" || len(c.Options) == 0 {
            return model.Evidence{Source: "conflict_artifacts", Passed: false, Severity: model.SeverityWarning, Summary: "conflict artifacts are incomplete"}, nil
        }
    }
    return model.Evidence{Source: "conflict_artifacts", Passed: true, Severity: model.SeverityInfo, Summary: "conflict artifacts are actionable"}, nil
}

type HumanEscalationExplainabilityValidator struct{}

func (HumanEscalationExplainabilityValidator) Name() string { return "human_escalation_explainability" }

func (HumanEscalationExplainabilityValidator) Validate(_ context.Context, subject Subject) (model.Evidence, error) {
    for _, c := range subject.Model.Conflicts {
        if c.NeedsHuman {
            if strings.TrimSpace(c.Summary) == "" || strings.TrimSpace(c.DecisionScope) == "" || len(c.Options) == 0 {
                return model.Evidence{Source: "human_escalation_explainability", Passed: false, Severity: model.SeverityCritical, Summary: "human escalation conflict is not explainable"}, nil
            }
        }
    }
    return model.Evidence{Source: "human_escalation_explainability", Passed: true, Severity: model.SeverityInfo, Summary: "human escalations are explainable"}, nil
}
