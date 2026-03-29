package adapter

import (
	"context"
	"errors"
	"testing"
)

type stubModel struct {
	output string
	err    error
}

func (m stubModel) Generate(context.Context, []Message) (string, error) {
	if m.err != nil {
		return "", m.err
	}
	return m.output, nil
}

func TestRouterUsesActorRouteAndFallback(t *testing.T) {
	registry := MapRegistry{
		"critic-primary":  stubModel{err: errors.New("boom")},
		"critic-fallback": stubModel{output: "ok"},
	}
	router := NewRouter(registry, ActorRoutes{
		Default: Route{Primary: "default"},
		ByActor: map[string]Route{
			"critic": {Primary: "critic-primary", Fallbacks: []string{"critic-fallback"}},
		},
	})

	inv, err := router.GenerateForActor(context.Background(), "critic", []Message{{Role: "user", Content: "hi"}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if inv.Model != "critic-fallback" {
		t.Fatalf("expected fallback model, got %s", inv.Model)
	}
	if len(inv.Candidates) != 2 {
		t.Fatalf("expected 2 candidates, got %d", len(inv.Candidates))
	}
}

func TestRouterOverrideWins(t *testing.T) {
	registry := MapRegistry{
		"override": stubModel{output: "override-output"},
		"default":  stubModel{output: "default-output"},
	}
	router := NewRouter(registry, ActorRoutes{Default: Route{Primary: "default"}})

	inv, err := router.GenerateForActor(context.Background(), "critic", nil, "override")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if inv.Model != "override" {
		t.Fatalf("expected override model, got %s", inv.Model)
	}
}
