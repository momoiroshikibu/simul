package conflict

import (
    "fmt"
    "sort"
    "strings"

    "simul/model"
)

type Mapper interface {
    Map(m model.DesignModel) []model.Conflict
}

type SmartMapper struct{}

type topicDimensionKey struct {
    topic     string
    dimension model.Dimension
}

type stanceBucket struct {
    positiveByPosition map[string]map[string]struct{}
    negativeByPosition map[string]map[string]struct{}
    proposalIDs        map[string]struct{}
    critiqueIDs        map[string]struct{}
    severity           model.Severity
    needsHuman         bool
    summaries          []string
}

func (SmartMapper) Map(m model.DesignModel) []model.Conflict {
    buckets := map[topicDimensionKey]*stanceBucket{}

    for _, p := range m.Proposals {
        for _, claim := range p.Claims {
            key := topicDimensionKey{topic: p.Topic, dimension: claim.Dimension}
            bucket := ensureBucket(buckets, key)
            bucket.proposalIDs[p.ID] = struct{}{}
            position := normalizePosition(claim.Position)
            if isAffirmative(claim.Stance) {
                ensureSet(bucket.positiveByPosition, position)[p.Discipline] = struct{}{}
            } else {
                ensureSet(bucket.negativeByPosition, position)[p.Discipline] = struct{}{}
            }
        }
    }

    for _, c := range m.Critiques {
        if len(c.Findings) == 0 {
            key := topicDimensionKey{topic: c.Topic, dimension: model.DimensionScope}
            bucket := ensureBucket(buckets, key)
            bucket.critiqueIDs[c.ID] = struct{}{}
            bucket.severity = maxSeverity(bucket.severity, c.Severity)
            bucket.needsHuman = bucket.needsHuman || c.NeedsHuman
            if c.Summary != "" && c.Summary != "no findings" {
                bucket.summaries = append(bucket.summaries, c.Summary)
            }
            continue
        }
        for _, f := range c.Findings {
            dim := f.Dimension
            if dim == "" {
                dim = model.DimensionScope
            }
            key := topicDimensionKey{topic: c.Topic, dimension: dim}
            bucket := ensureBucket(buckets, key)
            bucket.critiqueIDs[c.ID] = struct{}{}
            bucket.severity = maxSeverity(bucket.severity, f.Severity)
            bucket.needsHuman = bucket.needsHuman || f.NeedsHuman
            bucket.summaries = append(bucket.summaries, f.Message)
            ensureSet(bucket.negativeByPosition, normalizePosition(f.Position))[c.Discipline] = struct{}{}
        }
    }

    conflicts := make([]model.Conflict, 0)
    for key, bucket := range buckets {
        positions := unionPositions(bucket.positiveByPosition, bucket.negativeByPosition)
        positiveOptions := countNonEmpty(bucket.positiveByPosition)
        hasContradiction := overlap(bucket.positiveByPosition, bucket.negativeByPosition)
        shouldSurface := hasContradiction || positiveOptions > 1 || bucket.needsHuman || rankSeverity(bucket.severity) >= rankSeverity(model.SeverityCritical)
        if !shouldSurface {
            continue
        }

        severity := bucket.severity
        if severity == "" {
            severity = model.SeverityWarning
        }
        if positiveOptions > 1 || hasContradiction {
            severity = maxSeverity(severity, model.SeverityWarning)
        }

        conflicts = append(conflicts, model.Conflict{
            ID:            fmt.Sprintf("conflict:%s:%s", slug(key.topic), key.dimension),
            Topic:         key.topic,
            Dimension:     key.dimension,
            Severity:      severity,
            Summary:       summarizeConflict(key, positions, positiveOptions, hasContradiction, bucket.summaries),
            ProposalIDs:   sortedKeys(bucket.proposalIDs),
            CritiqueIDs:   sortedKeys(bucket.critiqueIDs),
            Positions:     positions,
            Options:       buildOptions(bucket),
            NeedsHuman:    bucket.needsHuman || positiveOptions > 1 || hasContradiction,
            Unresolved:    true,
            DecisionScope: key.topic + ":" + string(key.dimension),
        })
    }

    sort.Slice(conflicts, func(i, j int) bool { return conflicts[i].ID < conflicts[j].ID })
    return conflicts
}

func buildOptions(bucket *stanceBucket) []model.ConflictOption {
    positions := unionPositions(bucket.positiveByPosition, bucket.negativeByPosition)
    options := make([]model.ConflictOption, 0, len(positions))
    for _, position := range positions {
        options = append(options, model.ConflictOption{
            Position:               position,
            SupportingDisciplines:  sortedKeys(bucket.positiveByPosition[position]),
            ChallengingDisciplines: sortedKeys(bucket.negativeByPosition[position]),
        })
    }
    return options
}

func ensureBucket(buckets map[topicDimensionKey]*stanceBucket, key topicDimensionKey) *stanceBucket {
    if bucket, ok := buckets[key]; ok {
        return bucket
    }
    bucket := &stanceBucket{
        positiveByPosition: map[string]map[string]struct{}{},
        negativeByPosition: map[string]map[string]struct{}{},
        proposalIDs:        map[string]struct{}{},
        critiqueIDs:        map[string]struct{}{},
    }
    buckets[key] = bucket
    return bucket
}

func ensureSet(index map[string]map[string]struct{}, key string) map[string]struct{} {
    if set, ok := index[key]; ok {
        return set
    }
    set := map[string]struct{}{}
    index[key] = set
    return set
}

func normalizePosition(pos string) string {
    trimmed := strings.TrimSpace(strings.ToLower(pos))
    if trimmed == "" {
        return "unspecified"
    }
    return trimmed
}

func isAffirmative(s model.Stance) bool {
    switch s {
    case model.StanceSupport, model.StancePrefer:
        return true
    default:
        return false
    }
}

func unionPositions(positive, negative map[string]map[string]struct{}) []string {
    merged := map[string]struct{}{}
    for k := range positive {
        merged[k] = struct{}{}
    }
    for k := range negative {
        merged[k] = struct{}{}
    }
    return sortedKeys(merged)
}

func countNonEmpty(index map[string]map[string]struct{}) int {
    count := 0
    for _, disciplines := range index {
        if len(disciplines) > 0 {
            count++
        }
    }
    return count
}

func overlap(a, b map[string]map[string]struct{}) bool {
    for key := range a {
        if _, ok := b[key]; ok {
            return true
        }
    }
    return false
}

func summarizeConflict(key topicDimensionKey, positions []string, positiveOptions int, contradiction bool, summaries []string) string {
    if contradiction {
        return fmt.Sprintf("conflicting support and critique detected for %s/%s across positions %s", key.topic, key.dimension, strings.Join(positions, ", "))
    }
    if positiveOptions > 1 {
        return fmt.Sprintf("multiple competing positions detected for %s/%s: %s", key.topic, key.dimension, strings.Join(positions, ", "))
    }
    if len(summaries) > 0 {
        return fmt.Sprintf("critique requires escalation for %s/%s: %s", key.topic, key.dimension, summaries[0])
    }
    return fmt.Sprintf("conflict detected for %s/%s", key.topic, key.dimension)
}

func slug(s string) string {
    s = strings.ToLower(strings.TrimSpace(s))
    s = strings.ReplaceAll(s, " ", "-")
    s = strings.ReplaceAll(s, "/", "-")
    if s == "" {
        return "unnamed"
    }
    return s
}

func sortedKeys[T any](m map[string]T) []string {
    keys := make([]string, 0, len(m))
    for k := range m {
        keys = append(keys, k)
    }
    sort.Strings(keys)
    return keys
}

func maxSeverity(a, b model.Severity) model.Severity {
    if rankSeverity(b) > rankSeverity(a) {
        return b
    }
    return a
}

func rankSeverity(s model.Severity) int {
    switch s {
    case model.SeverityCritical:
        return 3
    case model.SeverityWarning:
        return 2
    default:
        return 1
    }
}
