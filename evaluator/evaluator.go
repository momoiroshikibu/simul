package evaluator

import (
	"context"

	"simul/model"
)

// Evaluator produces deterministic evidence.
type Evaluator interface {
	Name() string
	Evaluate(ctx context.Context, m model.DesignModel) (model.Evidence, error)
}

// Summary aggregates evidence for gate decisions.
type Summary struct {
	PassedAll        bool
	CriticalFailures int
	Warnings         int
	Evidence         []model.Evidence
}

// Aggregate converts evidence into a gate-friendly summary.
func Aggregate(evidence []model.Evidence) Summary {
	s := Summary{PassedAll: true, Evidence: append([]model.Evidence(nil), evidence...)}
	for _, ev := range evidence {
		if !ev.Passed {
			s.PassedAll = false
			if ev.Severity == model.SeverityCritical {
				s.CriticalFailures++
			} else if ev.Severity == model.SeverityWarning {
				s.Warnings++
			}
		}
	}
	return s
}
