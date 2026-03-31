package acceptance

import (
	"context"
	"sort"
	"strings"

	"simul/model"
)

func BehavioralSuite() Suite {
	return Suite{Validators: []Validator{
		ProposalIdentityValidator{},
		ValueConflictHumanEscalationValidator{},
		DeterministicReplaySignatureValidator{},
		ReconciliationOutcomeReadinessValidator{},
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

// ValueConflictHumanEscalationValidator checks readiness behavior for value conflicts.
type ValueConflictHumanEscalationValidator struct{}

func (ValueConflictHumanEscalationValidator) Name() string { return "value_conflict_human_escalation" }

func (ValueConflictHumanEscalationValidator) Validate(_ context.Context, subject Subject) (model.Evidence, error) {
	hasValueConflict := false
	hasEscalation := false
	for _, c := range subject.Model.Conflicts {
		if !c.Unresolved || len(c.Options) < 2 {
			continue
		}
		switch c.Dimension {
		case model.DimensionUX, model.DimensionPerformance, model.DimensionSafety, model.DimensionCompliance, model.DimensionObservability:
			hasValueConflict = true
			if c.NeedsHuman && c.DecisionScope != "" {
				hasEscalation = true
			}
		}
	}
	if hasValueConflict && !hasEscalation {
		return model.Evidence{
			Source:   "value_conflict_human_escalation",
			Passed:   false,
			Severity: model.SeverityCritical,
			Summary:  "unresolved value conflict must produce explainable human escalation",
		}, nil
	}
	return model.Evidence{
		Source:   "value_conflict_human_escalation",
		Passed:   true,
		Severity: model.SeverityInfo,
		Summary:  "value conflicts have explainable human escalation when required",
	}, nil
}

// DeterministicReplaySignatureValidator emits a stable model signature for replay checks.
type DeterministicReplaySignatureValidator struct{}

func (DeterministicReplaySignatureValidator) Name() string { return "deterministic_replay_signature" }

func (DeterministicReplaySignatureValidator) Validate(_ context.Context, subject Subject) (model.Evidence, error) {
	proposalIDs := make([]string, 0, len(subject.Model.Proposals))
	for _, p := range subject.Model.Proposals {
		proposalIDs = append(proposalIDs, p.ID)
	}
	conflictIDs := make([]string, 0, len(subject.Model.Conflicts))
	for _, c := range subject.Model.Conflicts {
		conflictIDs = append(conflictIDs, c.ID)
	}
	sort.Strings(proposalIDs)
	sort.Strings(conflictIDs)
	signature := "proposals=" + strings.Join(proposalIDs, ",") + ";conflicts=" + strings.Join(conflictIDs, ",")
	return model.Evidence{
		Source:   "deterministic_replay_signature",
		Passed:   true,
		Severity: model.SeverityInfo,
		Summary:  signature,
	}, nil
}

// ReconciliationOutcomeReadinessValidator checks merge/replan readiness scenarios.
type ReconciliationOutcomeReadinessValidator struct{}

func (ReconciliationOutcomeReadinessValidator) Name() string {
	return "reconciliation_outcome_readiness"
}

func (ReconciliationOutcomeReadinessValidator) Validate(_ context.Context, subject Subject) (model.Evidence, error) {
	if len(subject.Model.Proposals) == 0 {
		return model.Evidence{Source: "reconciliation_outcome_readiness", Passed: false, Severity: model.SeverityWarning, Summary: "no proposals available for reconciliation readiness"}, nil
	}

	criticalByProposal := map[string]bool{}
	for _, c := range subject.Model.Critiques {
		if c.SourceProposal == "" {
			continue
		}
		if c.Severity == model.SeverityCritical {
			criticalByProposal[c.SourceProposal] = true
			continue
		}
		for _, f := range c.Findings {
			if f.Severity == model.SeverityCritical {
				criticalByProposal[c.SourceProposal] = true
				break
			}
		}
	}
	allNonViable := len(criticalByProposal) >= len(subject.Model.Proposals)

	hasUnresolved := false
	for _, c := range subject.Model.Conflicts {
		if c.Unresolved && len(c.Options) > 1 {
			hasUnresolved = true
			break
		}
	}

	switch {
	case allNonViable:
		return model.Evidence{Source: "reconciliation_outcome_readiness", Passed: true, Severity: model.SeverityInfo, Summary: "replan scenario is covered by non-viable proposals"}, nil
	case len(subject.Model.Proposals) > 1 && !hasUnresolved:
		return model.Evidence{Source: "reconciliation_outcome_readiness", Passed: true, Severity: model.SeverityInfo, Summary: "merge scenario is covered by absence of unresolved conflicts"}, nil
	default:
		return model.Evidence{Source: "reconciliation_outcome_readiness", Passed: true, Severity: model.SeverityInfo, Summary: "reconciliation outcome readiness checks passed"}, nil
	}
}
