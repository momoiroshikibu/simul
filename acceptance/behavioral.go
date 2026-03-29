package acceptance

import (
    "context"

    "simul/model"
)

func BehavioralSuite() Suite {
    return Suite{Validators: []Validator{
        ProposalIdentityValidator{},
    }}
}

// ProposalIdentityValidator protects downstream deterministic behavior by requiring unique proposal IDs.
type ProposalIdentityValidator struct{}

func (ProposalIdentityValidator) Name() string { return "proposal_identity" }

func (ProposalIdentityValidator) Validate(_ context.Context, subject Subject) (model.Evidence, error) {
    seen := map[string]struct{}{}
    for _, p := range subject.Model.Proposals {
        if _, ok := seen[p.ID]; ok {
            return model.Evidence{Source: "proposal_identity", Passed: false, Severity: model.SeverityCritical, Summary: "proposal ids must be unique for deterministic downstream behavior"}, nil
        }
        seen[p.ID] = struct{}{}
    }
    return model.Evidence{Source: "proposal_identity", Passed: true, Severity: model.SeverityInfo, Summary: "proposal ids are unique"}, nil
}
