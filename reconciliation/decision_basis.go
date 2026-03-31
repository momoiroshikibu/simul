package reconciliation

import (
	"fmt"
	"sort"

	"simul/model"
)

func basis(kind, rule string, conflicts []string, evidence []string, notes ...string) DecisionBasis {
	facts := []DecisionFact{
		{Code: FactDecisionKind, Value: kind},
		{Code: FactWinningRule, Value: rule},
		{Code: FactDecisionMode, Value: decisionMode(rule)},
	}
	for _, id := range conflicts {
		facts = append(facts, DecisionFact{Code: FactConsideredConflict, ConflictID: id})
	}
	for _, source := range evidence {
		facts = append(facts, DecisionFact{Code: FactConsideredEvidence, Source: source})
	}
	return DecisionBasis{
		Kind:                kind,
		WinningRule:         rule,
		ConsideredConflicts: append([]string(nil), conflicts...),
		ConsideredEvidence:  append([]string(nil), evidence...),
		Facts:               facts,
		Notes:               append([]string(nil), notes...),
	}
}

func decisionMode(rule string) string {
	switch rule {
	case "mergeability", "no_candidates":
		return "rule_driven"
	case "viability", "preference":
		return "evidence_driven"
	case "value_conflict", "unresolved_conflict":
		return "value_driven"
	case "value_conflict_no_material", "insufficient_material":
		return "insufficient_material"
	default:
		return "mixed"
	}
}

func withFacts(b DecisionBasis, facts ...DecisionFact) DecisionBasis {
	b.Facts = append(append([]DecisionFact(nil), b.Facts...), facts...)
	return b
}

func evidenceSources(candidates []Candidate) []string {
	seen := map[string]struct{}{}
	out := make([]string, 0)
	for _, c := range candidates {
		for _, ev := range c.Evidence {
			if _, ok := seen[ev.Source]; ok {
				continue
			}
			seen[ev.Source] = struct{}{}
			out = append(out, ev.Source)
		}
	}
	return out
}

func preferenceNotes(candidates []Candidate, selectedID string) []string {
	notes := []string{"selection_driver=governance_escalations,evidence_failures,warnings,evidence_passes"}
	if selectedID != "" {
		notes = append(notes, "selected_proposal="+selectedID)
	}

	sorted := append([]Candidate(nil), candidates...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Proposal.ID < sorted[j].Proposal.ID })
	for _, c := range sorted {
		score := scoreCandidate(c)
		notes = append(notes, fmt.Sprintf(
			"candidate_score:%s:gov=%d,fail=%d,warn=%d,pass=%d",
			c.Proposal.ID,
			score.governanceEscalations,
			score.evidenceFailures,
			score.warnings,
			score.evidencePasses,
		))
	}
	return notes
}

func preferenceFacts(candidates []Candidate, selectedID string) []DecisionFact {
	facts := []DecisionFact{{Code: FactSelectionDriver, Value: "governance_escalations,evidence_failures,warnings,evidence_passes"}}
	if selectedID != "" {
		facts = append(facts, DecisionFact{Code: FactSelectedProposal, ProposalID: selectedID})
	}

	sorted := append([]Candidate(nil), candidates...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Proposal.ID < sorted[j].Proposal.ID })
	for _, c := range sorted {
		score := scoreCandidate(c)
		facts = append(facts, DecisionFact{
			Code:       FactCandidateScore,
			ProposalID: c.Proposal.ID,
			Value: fmt.Sprintf(
				"gov=%d,fail=%d,warn=%d,pass=%d",
				score.governanceEscalations,
				score.evidenceFailures,
				score.warnings,
				score.evidencePasses,
			),
		})
	}
	return facts
}

func conflictNotes(conflicts []model.Conflict) []string {
	if len(conflicts) == 0 {
		return nil
	}
	sorted := append([]model.Conflict(nil), conflicts...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].ID < sorted[j].ID })

	notes := make([]string, 0, len(sorted))
	for _, c := range sorted {
		notes = append(notes, fmt.Sprintf(
			"conflict:%s:dimension=%s:options=%d:needs_human=%t",
			c.ID,
			c.Dimension,
			len(c.Options),
			c.NeedsHuman,
		))
	}
	return notes
}

func conflictFacts(conflicts []model.Conflict) []DecisionFact {
	if len(conflicts) == 0 {
		return nil
	}
	sorted := append([]model.Conflict(nil), conflicts...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].ID < sorted[j].ID })

	facts := make([]DecisionFact, 0, len(sorted))
	for _, c := range sorted {
		facts = append(facts, DecisionFact{
			Code:       FactConflictSnapshot,
			ConflictID: c.ID,
			Dimension:  c.Dimension,
			Value:      fmt.Sprintf("options=%d,needs_human=%t", len(c.Options), c.NeedsHuman),
		})
	}
	return facts
}

func losingReasonFacts(dropped []DroppedProposal) []DecisionFact {
	if len(dropped) == 0 {
		return nil
	}
	out := make([]DecisionFact, 0, len(dropped))
	for _, d := range dropped {
		out = append(out, DecisionFact{
			Code:       FactLosingReason,
			ProposalID: d.ProposalID,
			Value:      string(d.Code),
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ProposalID < out[j].ProposalID })
	return out
}

func evidenceOutcomeFacts(candidates []Candidate) []DecisionFact {
	type entry struct {
		source   string
		passed   bool
		severity string
		code     string
	}
	entries := make([]entry, 0)
	for _, c := range candidates {
		for _, ev := range c.Evidence {
			entries = append(entries, entry{
				source:   ev.Source,
				passed:   ev.Passed,
				severity: string(ev.Severity),
				code:     ev.Code,
			})
		}
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].source != entries[j].source {
			return entries[i].source < entries[j].source
		}
		if entries[i].passed != entries[j].passed {
			return !entries[i].passed && entries[j].passed
		}
		if entries[i].severity != entries[j].severity {
			return entries[i].severity < entries[j].severity
		}
		return entries[i].code < entries[j].code
	})

	out := make([]DecisionFact, 0, len(entries))
	for _, e := range entries {
		out = append(out, DecisionFact{
			Code:   FactEvidenceOutcome,
			Source: e.source,
			Value:  fmt.Sprintf("passed=%t,severity=%s,code=%s", e.passed, e.severity, e.code),
		})
	}
	return out
}
