package agent

import (
    "context"
    "testing"

    "simul/model"
)

func TestStaticProposerUsesDesignModelGoalAsFallbackTopicAndSummary(t *testing.T) {
    p := StaticProposer{
        NameValue:  "proposer",
        Discipline: "proposer",
        DefaultClaim: model.Claim{
            Dimension: model.DimensionWorkflow,
            Position:  "self_change",
            Stance:    model.StanceSupport,
        },
    }

    got, err := p.Propose(context.Background(), model.DesignModel{Goal: "Refactor gate flow"})
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if got.Topic != "Refactor gate flow" || got.Summary != "Refactor gate flow" {
        t.Fatalf("unexpected proposal: %+v", got)
    }
    if len(got.Claims) != 1 || got.Claims[0].Dimension != model.DimensionWorkflow {
        t.Fatalf("unexpected claims: %+v", got.Claims)
    }
}

func TestStaticProposerCritiqueUnsupported(t *testing.T) {
    _, err := (StaticProposer{}).Critique(context.Background(), model.DesignModel{}, model.Proposal{})
    if err == nil {
        t.Fatal("expected error")
    }
}
