package agent

import (
	"context"
	"testing"

	"simul/adapter"
	"simul/adapter/mockllm"
	"simul/model"
)

type staticPromptBuilder struct{}

func (staticPromptBuilder) BuildProposalPrompt(model.DesignModel) string {
	return `{"id":"p1","topic":"api","summary":"proposal","claims":[{"dimension":"api","position":"route-a","stance":"support","reason":"fit"}]}`
}

func (staticPromptBuilder) BuildCritiquePrompt(model.DesignModel, model.Proposal) string {
	return `{"id":"c1","severity":"warning","summary":"critique","findings":[{"code":"needs-review","severity":"warning","dimension":"security","message":"check auth","needs_human":true}]}`
}

func TestLLMAgentProposalUsesActorRoute(t *testing.T) {
	router := adapter.NewRouter(adapter.MapRegistry{
		"mock-proposer": mockllm.Model{Name: "mock-proposer", Default: staticPromptBuilder{}.BuildProposalPrompt(model.DesignModel{})},
	}, adapter.ActorRoutes{ByActor: map[string]adapter.Route{
		"proposer": {Primary: "mock-proposer"},
	}})

	a := NewLLMAgent("proposal_agent", "proposer", router, staticPromptBuilder{}, JSONDecoder{})
	proposal, err := a.Propose(context.Background(), model.DesignModel{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if proposal.Topic != "api" {
		t.Fatalf("unexpected topic: %s", proposal.Topic)
	}
	if proposal.Discipline != "proposal_agent" {
		t.Fatalf("unexpected discipline: %s", proposal.Discipline)
	}
}

func TestLLMAgentCritiqueSetsDefaults(t *testing.T) {
	router := adapter.NewRouter(adapter.MapRegistry{
		"mock-critic": mockllm.Model{Name: "mock-critic", Default: staticPromptBuilder{}.BuildCritiquePrompt(model.DesignModel{}, model.Proposal{})},
	}, adapter.ActorRoutes{ByActor: map[string]adapter.Route{
		"critic": {Primary: "mock-critic"},
	}})

	a := NewLLMAgent("critic_agent", "critic", router, staticPromptBuilder{}, JSONDecoder{})
	critique, err := a.Critique(context.Background(), model.DesignModel{}, model.Proposal{ID: "p-1", Topic: "api"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if critique.SourceProposal != "p-1" {
		t.Fatalf("unexpected source proposal: %s", critique.SourceProposal)
	}
	if critique.Topic != "api" {
		t.Fatalf("unexpected topic: %s", critique.Topic)
	}
	if !critique.NeedsHuman {
		t.Fatal("expected needs human from finding")
	}
}

func TestLLMAgentPreferredModelsOverrideActorRoute(t *testing.T) {
	router := adapter.NewRouter(adapter.MapRegistry{
		"preferred": mockllm.Model{Name: "preferred", Default: `{"id":"p1","topic":"t","summary":"from preferred","claims":[]}`},
		"default":   mockllm.Model{Name: "default", Default: `{"id":"p1","topic":"t","summary":"from default","claims":[]}`},
	}, adapter.ActorRoutes{Default: adapter.Route{Primary: "default"}})

	a := NewLLMAgentWithOptions("prop", "proposer", router, staticPromptBuilder{}, JSONDecoder{}, LLMAgentOptions{PreferredModels: []string{"preferred"}})
	proposal, err := a.Propose(context.Background(), model.DesignModel{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if proposal.Summary != "from preferred" {
		t.Fatalf("expected preferred model output, got %q", proposal.Summary)
	}
}
