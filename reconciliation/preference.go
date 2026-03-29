package reconciliation

import "simul/model"

type candidateScore struct {
    governanceEscalations int
    evidenceFailures      int
    warnings              int
    evidencePasses        int
}

func scoreCandidate(c Candidate) candidateScore {
    score := candidateScore{governanceEscalations: len(c.GovernanceCases)}
    for _, ev := range c.Evidence {
        if ev.Passed {
            score.evidencePasses++
            continue
        }
        score.evidenceFailures++
        if ev.Severity == model.SeverityWarning {
            score.warnings++
        }
    }
    return score
}

func (s candidateScore) betterThan(other candidateScore) bool {
    if s.governanceEscalations != other.governanceEscalations {
        return s.governanceEscalations < other.governanceEscalations
    }
    if s.evidenceFailures != other.evidenceFailures {
        return s.evidenceFailures < other.evidenceFailures
    }
    if s.warnings != other.warnings {
        return s.warnings < other.warnings
    }
    if s.evidencePasses != other.evidencePasses {
        return s.evidencePasses > other.evidencePasses
    }
    return false
}

func uniqueBestCandidate(candidates []Candidate) (int, bool) {
    if len(candidates) == 0 {
        return -1, false
    }
    bestIdx := 0
    tied := false
    bestScore := scoreCandidate(candidates[0])
    for i := 1; i < len(candidates); i++ {
        score := scoreCandidate(candidates[i])
        if score.betterThan(bestScore) {
            bestIdx = i
            bestScore = score
            tied = false
            continue
        }
        if !bestScore.betterThan(score) && !score.betterThan(bestScore) {
            tied = true
        }
    }
    return bestIdx, !tied
}

func hasJudgementMaterial(candidates []Candidate) bool {
    for _, candidate := range candidates {
        if len(candidate.Proposal.Claims) > 0 || len(candidate.Proposal.Changes) > 0 || candidate.Proposal.Summary != "" {
            return true
        }
        if len(candidate.Critiques) > 0 || len(candidate.Evidence) > 0 || len(candidate.GovernanceCases) > 0 {
            return true
        }
    }
    return false
}
