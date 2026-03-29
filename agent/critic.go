package agent

import (
	"context"
	"fmt"
	"strings"

	"simul/model"
)

// ReviewRule produces structured findings from a proposal.
type ReviewRule interface {
	Name() string
	Review(m model.DesignModel, p model.Proposal) []model.Finding
}

// StructuredCritic is a deterministic critic that applies rules and emits typed findings.
type StructuredCritic struct {
	name  string
	rules []ReviewRule
}

// NewStructuredCritic creates a deterministic critic.
func NewStructuredCritic(name string, rules ...ReviewRule) StructuredCritic {
	copied := append([]ReviewRule(nil), rules...)
	return StructuredCritic{name: name, rules: copied}
}

// Name returns the critic name.
func (c StructuredCritic) Name() string {
	if c.name == "" {
		return "structured_critic"
	}
	return c.name
}

// Propose is unsupported for a pure critic.
func (c StructuredCritic) Propose(context.Context, model.DesignModel) (model.Proposal, error) {
	return model.Proposal{}, fmt.Errorf("%s cannot propose", c.Name())
}

// Critique applies the configured review rules.
func (c StructuredCritic) Critique(_ context.Context, m model.DesignModel, p model.Proposal) (model.Critique, error) {
	findings := make([]model.Finding, 0)
	for _, rule := range c.rules {
		findings = append(findings, rule.Review(m, p)...)
	}

	severity := model.SeverityInfo
	concerns := make([]string, 0, len(findings))
	needsHuman := false
	for _, f := range findings {
		severity = maxSeverity(severity, f.Severity)
		concerns = append(concerns, fmt.Sprintf("%s: %s", f.Code, f.Message))
		needsHuman = needsHuman || f.NeedsHuman
	}

	summary := "no findings"
	if len(findings) > 0 {
		summary = fmt.Sprintf("%d finding(s) from %s", len(findings), c.Name())
	}

	return model.Critique{
		ID:             critiqueID(c.Name(), p.ID),
		SourceProposal: p.ID,
		Discipline:     c.Name(),
		Topic:          p.Topic,
		Severity:       severity,
		Summary:        summary,
		Concerns:       concerns,
		NeedsHuman:     needsHuman,
		Findings:       findings,
	}, nil
}

// RequiredStructureRule ensures proposals are well-formed enough to participate in the system.
type RequiredStructureRule struct{}

func (RequiredStructureRule) Name() string { return "required_structure" }

func (RequiredStructureRule) Review(_ model.DesignModel, p model.Proposal) []model.Finding {
	findings := make([]model.Finding, 0)
	if strings.TrimSpace(p.Topic) == "" {
		findings = append(findings, model.Finding{
			Code:           "missing_topic",
			Severity:       model.SeverityCritical,
			Dimension:      model.DimensionScope,
			Message:        "proposal topic is required",
			Recommendation: "set Proposal.Topic to the decision area under review",
		})
	}
	if strings.TrimSpace(p.Summary) == "" {
		findings = append(findings, model.Finding{
			Code:           "missing_summary",
			Severity:       model.SeverityWarning,
			Dimension:      model.DimensionScope,
			Message:        "proposal summary is empty",
			Recommendation: "provide a short summary explaining the proposal intent",
		})
	}
	if len(p.Changes) == 0 {
		findings = append(findings, model.Finding{
			Code:           "missing_changes",
			Severity:       model.SeverityWarning,
			Dimension:      model.DimensionWorkflow,
			Message:        "proposal has no declared changes",
			Recommendation: "list the concrete changes the proposal introduces",
		})
	}
	if len(p.Claims) == 0 {
		findings = append(findings, model.Finding{
			Code:           "missing_claims",
			Severity:       model.SeverityCritical,
			Dimension:      model.DimensionScope,
			Message:        "proposal has no structured claims",
			Recommendation: "add at least one Claim so cross-functional conflict mapping can compare positions",
		})
	}
	return findings
}

// RiskyDimensionRule escalates human review for high-risk dimensions.
type RiskyDimensionRule struct {
	Dimensions map[model.Dimension]struct{}
}

func (RiskyDimensionRule) Name() string { return "risky_dimension" }

func (r RiskyDimensionRule) Review(_ model.DesignModel, p model.Proposal) []model.Finding {
	findings := make([]model.Finding, 0)
	seen := map[model.Dimension]struct{}{}
	for _, claim := range p.Claims {
		if _, ok := r.Dimensions[claim.Dimension]; !ok {
			continue
		}
		if _, ok := seen[claim.Dimension]; ok {
			continue
		}
		seen[claim.Dimension] = struct{}{}
		findings = append(findings, model.Finding{
			Code:           "human_review_required",
			Severity:       model.SeverityWarning,
			Dimension:      claim.Dimension,
			Position:       claim.Position,
			Message:        fmt.Sprintf("proposal touches high-risk dimension %q", claim.Dimension),
			Recommendation: "escalate to human review before approval",
			NeedsHuman:     true,
		})
	}
	return findings
}

func critiqueID(criticName, proposalID string) string {
	return criticName + ":" + proposalID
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
