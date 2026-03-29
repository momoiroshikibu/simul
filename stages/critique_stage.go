package stages

import (
    "context"
    "fmt"

    "simul/agent"
    "simul/model"
)

type CritiqueStage struct{}

func (CritiqueStage) Run(ctx context.Context, critics []agent.Agent, m model.DesignModel, proposals []model.Proposal) ([]model.Critique, error) {
    if len(critics) == 0 || len(proposals) == 0 {
        return nil, nil
    }
    critiques := make([]model.Critique, 0, len(critics)*len(proposals))
    for _, proposal := range proposals {
        for _, critic := range critics {
            critique, err := critic.Critique(ctx, m, proposal)
            if err != nil {
                return nil, fmt.Errorf("%s: %w", critic.Name(), err)
            }
            critiques = append(critiques, critique)
        }
    }
    return critiques, nil
}
