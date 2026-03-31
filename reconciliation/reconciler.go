package reconciliation

import "strings"

type Reconciler struct{}

func (Reconciler) Reconcile(in Input) Result {
	if len(in.Candidates) == 0 {
		return finalize(Result{
			Status: StatusReplan,
			Reason: "no candidate proposals available for reconciliation",
			Basis: withFacts(
				basis("replan", "no_candidates", nil, nil, "no candidate proposals supplied"),
				DecisionFact{Code: FactLosingReason, Value: "no_candidates"},
			),
		})
	}

	viable, dropped := filterViable(in.Candidates)

	if len(viable) == 0 {
		return finalize(Result{
			Status:  StatusReplan,
			Dropped: dropped,
			Reason:  "all proposals are non-viable; replan required",
			Basis: withFacts(
				basis("replan", "viability", nil, evidenceSources(in.Candidates), "all candidates failed viability"),
				append(losingReasonFacts(dropped), evidenceOutcomeFacts(in.Candidates)...)...,
			),
		})
	}
	if len(viable) == 1 {
		return finalize(Result{
			Status:              StatusSelected,
			SelectedProposalIDs: []string{viable[0].Proposal.ID},
			Dropped:             dropped,
			Reason:              "only one viable proposal remains after critique/evidence filtering",
			Basis: withFacts(
				basis("selected", "viability", nil, evidenceSources(viable), "single viable candidate remained"),
				append(losingReasonFacts(dropped), evidenceOutcomeFacts(in.Candidates)...)...,
			),
		})
	}

	unresolved := unresolvedConflicts(in.Conflicts)
	if mergeable(in.Conflicts) {
		return finalize(Result{
			Status:              StatusMerged,
			SelectedProposalIDs: proposalIDs(viable),
			Dropped:             dropped,
			Reason:              "multiple viable proposals are compatible and can be merged",
			Basis: withFacts(
				basis("merged", "mergeability", nil, evidenceSources(viable), "no unresolved conflicts remained"),
				evidenceOutcomeFacts(viable)...,
			),
		})
	}

	bestIdx, clear := uniqueBestCandidate(viable)
	if clear {
		selectedID := viable[bestIdx].Proposal.ID
		dropped = append(dropped, dropOthers(viable, selectedID, DropReasonSuperseded, "proposal was superseded by a candidate with clearer rule/evidence advantage")...)
		notes := append(preferenceNotes(viable, selectedID), "selected candidate had the best score")
		return finalize(Result{
			Status:              StatusSelected,
			SelectedProposalIDs: []string{selectedID},
			Dropped:             dropped,
			Reason:              "auto-selected proposal with clear rule/evidence advantage",
			Basis: withFacts(
				basis("selected", "preference", conflictIDs(unresolved), evidenceSources(viable), notes...),
				append(append(preferenceFacts(viable, selectedID), losingReasonFacts(dropped)...), evidenceOutcomeFacts(viable)...)...,
			),
		})
	}

	if isValueConflict(unresolved) {
		if hasJudgementMaterial(viable) {
			notes := append(conflictNotes(unresolved), "conflict touches value dimensions and no clear preference winner exists")
			return finalize(Result{
				Status:              StatusNeedsHuman,
				SelectedProposalIDs: proposalIDs(viable),
				Dropped:             dropped,
				Reason:              "value conflict requires human prioritization",
				NeedsHuman:          true,
				Basis: withFacts(
					basis("needs_human", "value_conflict", conflictIDs(unresolved), evidenceSources(viable), notes...),
					append(conflictFacts(unresolved), evidenceOutcomeFacts(viable)...)...,
				),
			})
		}
		dropped = append(dropped, dropAll(viable, DropReasonReplan, "value conflict lacks judgement material; proposal returned for replanning")...)
		return finalize(Result{
			Status:  StatusReplan,
			Dropped: dropped,
			Reason:  "value conflict lacks judgement material; replan required",
			Basis: withFacts(
				basis("replan", "value_conflict_no_material", conflictIDs(unresolved), evidenceSources(viable), "not enough judgement material to reconcile value conflict"),
				append(losingReasonFacts(dropped), evidenceOutcomeFacts(viable)...)...,
			),
		})
	}

	if hasJudgementMaterial(viable) {
		return finalize(Result{
			Status:              StatusNeedsHuman,
			SelectedProposalIDs: proposalIDs(viable),
			Dropped:             dropped,
			Reason:              "conflict could not be auto-selected and requires human reconciliation",
			NeedsHuman:          true,
			Basis: withFacts(
				basis("needs_human", "unresolved_conflict", conflictIDs(unresolved), evidenceSources(viable), "unresolved non-value conflict remains without clear winner"),
				evidenceOutcomeFacts(viable)...,
			),
		})
	}

	dropped = append(dropped, dropAll(viable, DropReasonReplan, "conflict unresolved and insufficient material to decide; proposal returned for replanning")...)
	return finalize(Result{
		Status:  StatusReplan,
		Dropped: dropped,
		Reason:  "conflict unresolved and insufficient material to decide; replan required",
		Basis: withFacts(
			basis("replan", "insufficient_material", conflictIDs(unresolved), evidenceSources(viable), "unresolved conflict and no judgement material"),
			append(losingReasonFacts(dropped), evidenceOutcomeFacts(viable)...)...,
		),
	})
}

func slug(s string) string {
	s = strings.TrimSpace(strings.ToLower(s))
	if s == "" {
		return "unnamed"
	}
	s = strings.ReplaceAll(s, " ", "-")
	s = strings.ReplaceAll(s, "/", "-")
	return s
}
