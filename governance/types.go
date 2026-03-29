package governance

import "simul/model"

// RiskLevel communicates blast radius for a self-hosted simul change.
type RiskLevel string

const (
	RiskLow    RiskLevel = "low"
	RiskMedium RiskLevel = "medium"
	RiskHigh   RiskLevel = "high"
)

// EscalationReason explains why a change cannot be auto-approved for simul itself.
type EscalationReason string

const (
	ReasonBreaksPublicAPI  EscalationReason = "breaks_public_api"
	ReasonHighRiskChange   EscalationReason = "high_risk_change"
	ReasonNonReversible    EscalationReason = "non_reversible_change"
	ReasonArchitectureRisk EscalationReason = "architecture_risk"
	ReasonMissingRationale EscalationReason = "missing_rationale"
	ReasonMissingImpacts   EscalationReason = "missing_impacted_packages"
	ReasonRepeatedDropPattern EscalationReason = "repeated_drop_pattern"
)

// Project describes simul as a governed software project.
type Project struct {
	Name              string
	PublicAPIPackages []string
	ArchitectureRules []ArchitectureRule
}

// ArchitectureRule captures a project-specific architectural constitution rule.
type ArchitectureRule struct {
	ID             string
	Description    string
	Severity       model.Severity
	RestrictedDeps []DependencyRule
}

// DependencyRule forbids one package group from depending on another.
type DependencyRule struct {
	From string
	To   string
}

// ChangeProposal describes a proposed change to simul itself.
type ChangeProposal struct {
	ID               string
	Title            string
	Rationale        string
	ImpactedPackages []string
	RiskLevel        RiskLevel
	Reversible       bool
	BreaksPublicAPI  bool
	Claims           []model.Claim
}

// EscalationCase is a typed artifact that can be fed into simul's conflict and gate flow.
type EscalationCase struct {
	ProposalID string
	Reasons    []EscalationReason
	Summary    string
}
