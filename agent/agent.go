package agent

import (
	"context"

	"simul/model"
	"simul/prompt"
)

// Role identifies a discipline or responsibility.
type Role string

const (
	RoleProposer Role = "proposer"
	RoleCritic   Role = "critic"
)

// PromptBuilder is kept as a compatibility alias; prefer prompt.Builder in new code.
type PromptBuilder = prompt.Builder

// Agent expresses the behavior expected from a discipline agent.
type Agent interface {
	Name() string
	Propose(ctx context.Context, m model.DesignModel) (model.Proposal, error)
	Critique(ctx context.Context, m model.DesignModel, p model.Proposal) (model.Critique, error)
}
