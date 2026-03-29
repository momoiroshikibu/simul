package prompt

import "simul/model"

type Builder interface {
	BuildProposalPrompt(m model.DesignModel) string
	BuildCritiquePrompt(m model.DesignModel, p model.Proposal) string
}
