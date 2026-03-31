package reconciliation

import (
	"sort"

	"simul/governance"
	"simul/model"
)

type Status string

const (
	StatusMerged     Status = "merged"
	StatusSelected   Status = "selected"
	StatusNeedsHuman Status = "needs_human"
	StatusReplan     Status = "replan"
)

type DropReasonCode string

const (
	DropReasonNonViable  DropReasonCode = "non_viable"
	DropReasonSuperseded DropReasonCode = "superseded"
	DropReasonReplan     DropReasonCode = "replan_required"
)

type DroppedProposal struct {
	ProposalID string
	Code       DropReasonCode
	Message    string
}

type Candidate struct {
	Proposal        model.Proposal
	Critiques       []model.Critique
	Evidence        []model.Evidence
	GovernanceCases []governance.EscalationCase
}

type Input struct {
	Candidates []Candidate
	Conflicts  []model.Conflict
}

type DecisionBasis struct {
	Kind                string
	WinningRule         string
	ConsideredConflicts []string
	ConsideredEvidence  []string
	Facts               []DecisionFact
	Notes               []string
}

type DecisionFact struct {
	Code       string
	ProposalID string
	ConflictID string
	Dimension  model.Dimension
	Source     string
	Value      string
}

const (
	FactDecisionKind       = "decision_kind"
	FactWinningRule        = "winning_rule"
	FactDecisionMode       = "decision_mode"
	FactConsideredConflict = "considered_conflict"
	FactConsideredEvidence = "considered_evidence"
	FactSelectionDriver    = "selection_driver"
	FactSelectedProposal   = "selected_proposal"
	FactCandidateScore     = "candidate_score"
	FactConflictSnapshot   = "conflict_snapshot"
	FactLosingReason       = "losing_reason"
	FactEvidenceOutcome    = "evidence_outcome"
)

type Result struct {
	Status              Status
	SelectedProposalIDs []string
	DroppedProposalIDs  []string
	Dropped             []DroppedProposal
	Reason              string
	NeedsHuman          bool
	Basis               DecisionBasis
}

func (r Result) ToConflict(topic string) model.Conflict {
	positions := append(append([]string(nil), r.SelectedProposalIDs...), r.DroppedProposalIDs...)
	options := make([]model.ConflictOption, 0, len(positions))
	for _, id := range r.SelectedProposalIDs {
		options = append(options, model.ConflictOption{Position: id, SupportingDisciplines: []string{"reconciliation"}})
	}
	if len(r.Dropped) > 0 {
		for _, d := range r.Dropped {
			options = append(options, model.ConflictOption{
				Position:               d.ProposalID,
				ChallengingDisciplines: []string{"reconciliation:" + string(d.Code)},
			})
		}
	} else {
		for _, id := range r.DroppedProposalIDs {
			options = append(options, model.ConflictOption{
				Position:               id,
				ChallengingDisciplines: []string{"reconciliation"},
			})
		}
	}
	sort.Strings(positions)
	sort.Slice(options, func(i, j int) bool { return options[i].Position < options[j].Position })
	return model.Conflict{
		ID:            "reconciliation:" + slug(topic),
		Topic:         topic,
		Dimension:     model.DimensionWorkflow,
		Severity:      model.SeverityWarning,
		Summary:       r.Reason,
		Positions:     positions,
		Options:       options,
		NeedsHuman:    r.Status == StatusNeedsHuman,
		Unresolved:    r.Status == StatusNeedsHuman || r.Status == StatusReplan,
		DecisionScope: "reconciliation",
	}
}
