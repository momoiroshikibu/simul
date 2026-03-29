package stages

import (
    "context"
    "fmt"

    "simul/acceptance"
    "simul/evaluator"
    "simul/model"
)

type AcceptanceOutput struct {
    Evidence []model.Evidence
    Summary  evaluator.Summary
}

type AcceptanceStage struct{}

func (AcceptanceStage) Run(ctx context.Context, suite acceptance.Suite, subject acceptance.Subject) (AcceptanceOutput, error) {
    if suite.IsZero() {
        suite = acceptance.DefaultFoundationSuite()
    }
    evidence, err := suite.Evaluate(ctx, subject)
    if err != nil {
        return AcceptanceOutput{}, fmt.Errorf("acceptance evaluate: %w", err)
    }
    return AcceptanceOutput{Evidence: evidence, Summary: evaluator.Aggregate(evidence)}, nil
}
