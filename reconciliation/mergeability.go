package reconciliation

import (
    "strings"

    "simul/model"
)

func unresolvedConflicts(conflicts []model.Conflict) []model.Conflict {
    out := make([]model.Conflict, 0, len(conflicts))
    for _, conflict := range conflicts {
        if conflict.Unresolved && len(conflict.Options) > 1 {
            out = append(out, conflict)
        }
    }
    return out
}

func mergeable(conflicts []model.Conflict) bool {
    return len(unresolvedConflicts(conflicts)) == 0
}

func isValueConflict(conflicts []model.Conflict) bool {
    for _, conflict := range conflicts {
        switch conflict.Dimension {
        case model.DimensionUX, model.DimensionPerformance, model.DimensionSafety, model.DimensionCompliance, model.DimensionObservability:
            return true
        }
        if strings.Contains(strings.ToLower(conflict.Summary), "value conflict") {
            return true
        }
    }
    return false
}

func conflictIDs(conflicts []model.Conflict) []string {
    ids := make([]string, 0, len(conflicts))
    for _, c := range conflicts {
        ids = append(ids, c.ID)
    }
    return ids
}
