package acceptance

import (
    "context"
    "fmt"

    "simul/model"
)

type Subject struct {
    RepoRoot string
    Model    model.DesignModel
}

type Validator interface {
    Name() string
    Validate(ctx context.Context, subject Subject) (model.Evidence, error)
}

type Suite struct {
    Validators []Validator
}

func (s Suite) IsZero() bool { return len(s.Validators) == 0 }

func (s Suite) Evaluate(ctx context.Context, subject Subject) ([]model.Evidence, error) {
    evidence := make([]model.Evidence, 0, len(s.Validators))
    for _, validator := range s.Validators {
        ev, err := validator.Validate(ctx, subject)
        if err != nil {
            return nil, fmt.Errorf("%s: %w", validator.Name(), err)
        }
        evidence = append(evidence, ev)
    }
    return evidence, nil
}

func composeSuites(suites ...Suite) Suite {
    validators := make([]Validator, 0)
    for _, suite := range suites {
        validators = append(validators, suite.Validators...)
    }
    return Suite{Validators: validators}
}

func validatorNames(s Suite) []string {
    out := make([]string, 0, len(s.Validators))
    for _, v := range s.Validators {
        out = append(out, v.Name())
    }
    return out
}
