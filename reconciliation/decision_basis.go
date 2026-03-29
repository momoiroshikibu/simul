package reconciliation

func basis(kind, rule string, conflicts []string, evidence []string, notes ...string) DecisionBasis {
    return DecisionBasis{
        Kind:                kind,
        WinningRule:         rule,
        ConsideredConflicts: append([]string(nil), conflicts...),
        ConsideredEvidence:  append([]string(nil), evidence...),
        Notes:               append([]string(nil), notes...),
    }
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
