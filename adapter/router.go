package adapter

import (
	"context"
	"fmt"
)

// ModelRegistry resolves named model adapters.
type ModelRegistry interface {
	Get(name string) (Model, bool)
}

// MapRegistry is a simple in-memory model registry.
type MapRegistry map[string]Model

// Get resolves a model by name.
func (r MapRegistry) Get(name string) (Model, bool) {
	m, ok := r[name]
	return m, ok
}

// Route defines an ordered list of model names to try.
type Route struct {
	Primary   string
	Fallbacks []string
}

// Ordered returns the model names in try order with duplicates removed.
func (r Route) Ordered() []string {
	seen := map[string]struct{}{}
	out := make([]string, 0, 1+len(r.Fallbacks))
	appendName := func(name string) {
		if name == "" {
			return
		}
		if _, ok := seen[name]; ok {
			return
		}
		seen[name] = struct{}{}
		out = append(out, name)
	}
	appendName(r.Primary)
	for _, name := range r.Fallbacks {
		appendName(name)
	}
	return out
}

// ActorRoutes configures which models are preferred by each actor/discipline.
type ActorRoutes struct {
	Default Route
	ByActor map[string]Route
}

// RouteFor returns the actor-specific route, falling back to Default.
func (c ActorRoutes) RouteFor(actor string) Route {
	if route, ok := c.ByActor[actor]; ok {
		return route
	}
	return c.Default
}

// Invocation records which model was used and which candidates were attempted.
type Invocation struct {
	Actor      string
	Model      string
	Candidates []string
	Output     string
}

// Router selects a model for an actor and executes generation with fallback.
type Router struct {
	registry ModelRegistry
	routes   ActorRoutes
}

// NewRouter creates a model router.
func NewRouter(registry ModelRegistry, routes ActorRoutes) Router {
	copied := map[string]Route{}
	for actor, route := range routes.ByActor {
		copied[actor] = Route{Primary: route.Primary, Fallbacks: append([]string(nil), route.Fallbacks...)}
	}
	return Router{
		registry: registry,
		routes: ActorRoutes{
			Default: Route{Primary: routes.Default.Primary, Fallbacks: append([]string(nil), routes.Default.Fallbacks...)},
			ByActor: copied,
		},
	}
}

// GenerateForActor selects a model using actor routes and optional overrides.
func (r Router) GenerateForActor(ctx context.Context, actor string, messages []Message, override ...string) (Invocation, error) {
	candidates := orderedCandidates(override, r.routes.RouteFor(actor))
	if len(candidates) == 0 {
		return Invocation{}, fmt.Errorf("no model candidates configured for actor %q", actor)
	}

	var lastErr error
	for _, name := range candidates {
		model, ok := r.registry.Get(name)
		if !ok {
			lastErr = fmt.Errorf("model %q not found", name)
			continue
		}
		output, err := model.Generate(ctx, messages)
		if err != nil {
			lastErr = err
			continue
		}
		return Invocation{Actor: actor, Model: name, Candidates: candidates, Output: output}, nil
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("no candidate model could be resolved")
	}
	return Invocation{}, fmt.Errorf("generation failed for actor %q after trying %v: %w", actor, candidates, lastErr)
}

func orderedCandidates(override []string, route Route) []string {
	seen := map[string]struct{}{}
	out := make([]string, 0, len(override)+1+len(route.Fallbacks))
	appendName := func(name string) {
		if name == "" {
			return
		}
		if _, ok := seen[name]; ok {
			return
		}
		seen[name] = struct{}{}
		out = append(out, name)
	}
	for _, name := range override {
		appendName(name)
	}
	for _, name := range route.Ordered() {
		appendName(name)
	}
	return out
}
