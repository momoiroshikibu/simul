package agent

import (
	"context"
	"encoding/json"
	"fmt"

	"simul/adapter"
	"simul/model"
	"simul/prompt"
)

// ArtifactDecoder converts model output into typed artifacts.
type ArtifactDecoder interface {
	DecodeProposal(raw string) (model.Proposal, error)
	DecodeCritique(raw string) (model.Critique, error)
}

// JSONDecoder decodes typed artifacts from JSON.
type JSONDecoder struct{}

func (JSONDecoder) DecodeProposal(raw string) (model.Proposal, error) {
	var rp rawProposal
	if err := json.Unmarshal([]byte(raw), &rp); err != nil {
		return model.Proposal{}, fmt.Errorf("decode proposal: %w", err)
	}
	return rp.toModel(), nil
}

func (JSONDecoder) DecodeCritique(raw string) (model.Critique, error) {
	var rc rawCritique
	if err := json.Unmarshal([]byte(raw), &rc); err != nil {
		return model.Critique{}, fmt.Errorf("decode critique: %w", err)
	}
	critique := rc.toModel()
	for _, finding := range critique.Findings {
		if finding.NeedsHuman {
			critique.NeedsHuman = true
			break
		}
	}
	return critique, nil
}

type rawClaim struct {
	Dimension model.Dimension `json:"dimension"`
	Position  string          `json:"position"`
	Stance    model.Stance    `json:"stance"`
	Reason    string          `json:"reason"`
}

type rawProposal struct {
	ID          string     `json:"id"`
	Discipline  string     `json:"discipline"`
	Topic       string     `json:"topic"`
	Summary     string     `json:"summary"`
	Changes     []string   `json:"changes"`
	Assumptions []string   `json:"assumptions"`
	Claims      []rawClaim `json:"claims"`
}

func (r rawProposal) toModel() model.Proposal {
	claims := make([]model.Claim, 0, len(r.Claims))
	for _, c := range r.Claims {
		claims = append(claims, model.Claim{Dimension: c.Dimension, Position: c.Position, Stance: c.Stance, Reason: c.Reason})
	}
	return model.Proposal{ID: r.ID, Discipline: r.Discipline, Topic: r.Topic, Summary: r.Summary, Changes: r.Changes, Assumptions: r.Assumptions, Claims: claims}
}

type rawFinding struct {
	Code           string          `json:"code"`
	Severity       model.Severity  `json:"severity"`
	Dimension      model.Dimension `json:"dimension"`
	Position       string          `json:"position"`
	Message        string          `json:"message"`
	Recommendation string          `json:"recommendation"`
	NeedsHuman     bool            `json:"needs_human"`
}

type rawCritique struct {
	ID             string         `json:"id"`
	SourceProposal string         `json:"source_proposal"`
	Discipline     string         `json:"discipline"`
	Topic          string         `json:"topic"`
	Severity       model.Severity `json:"severity"`
	Summary        string         `json:"summary"`
	Concerns       []string       `json:"concerns"`
	NeedsHuman     bool           `json:"needs_human"`
	Findings       []rawFinding   `json:"findings"`
}

func (r rawCritique) toModel() model.Critique {
	findings := make([]model.Finding, 0, len(r.Findings))
	for _, f := range r.Findings {
		findings = append(findings, model.Finding{Code: f.Code, Severity: f.Severity, Dimension: f.Dimension, Position: f.Position, Message: f.Message, Recommendation: f.Recommendation, NeedsHuman: f.NeedsHuman})
	}
	return model.Critique{ID: r.ID, SourceProposal: r.SourceProposal, Discipline: r.Discipline, Topic: r.Topic, Severity: r.Severity, Summary: r.Summary, Concerns: r.Concerns, NeedsHuman: r.NeedsHuman, Findings: findings}
}

// LLMAgent uses a routed model backend while keeping typed artifacts at the boundary.
type LLMAgent struct {
	name            string
	actor           string
	router          adapter.Router
	prompts         prompt.Builder
	decoder         ArtifactDecoder
	preferredModels []string
}

// LLMAgentOptions configures optional model routing preferences for an agent instance.
type LLMAgentOptions struct {
	PreferredModels []string
}

// NewLLMAgent creates an agent backed by a replaceable model router.
func NewLLMAgent(name, actor string, router adapter.Router, prompts prompt.Builder, decoder ArtifactDecoder) LLMAgent {
	return NewLLMAgentWithOptions(name, actor, router, prompts, decoder, LLMAgentOptions{})
}

// NewLLMAgentWithOptions creates an agent with explicit per-instance model preferences.
func NewLLMAgentWithOptions(name, actor string, router adapter.Router, prompts prompt.Builder, decoder ArtifactDecoder, opts LLMAgentOptions) LLMAgent {
	if decoder == nil {
		decoder = JSONDecoder{}
	}
	return LLMAgent{
		name:            name,
		actor:           actor,
		router:          router,
		prompts:         prompts,
		decoder:         decoder,
		preferredModels: append([]string(nil), opts.PreferredModels...),
	}
}

// Name returns the agent name.
func (a LLMAgent) Name() string {
	if a.name != "" {
		return a.name
	}
	return a.actor
}

// Propose asks the configured actor route to produce a proposal.
func (a LLMAgent) Propose(ctx context.Context, m model.DesignModel) (model.Proposal, error) {
	raw, err := a.generate(ctx, a.prompts.BuildProposalPrompt(m))
	if err != nil {
		return model.Proposal{}, err
	}
	proposal, err := a.decoder.DecodeProposal(raw)
	if err != nil {
		return model.Proposal{}, err
	}
	if proposal.Discipline == "" {
		proposal.Discipline = a.Name()
	}
	return proposal, nil
}

// Critique asks the configured actor route to produce a critique.
func (a LLMAgent) Critique(ctx context.Context, m model.DesignModel, p model.Proposal) (model.Critique, error) {
	raw, err := a.generate(ctx, a.prompts.BuildCritiquePrompt(m, p))
	if err != nil {
		return model.Critique{}, err
	}
	critique, err := a.decoder.DecodeCritique(raw)
	if err != nil {
		return model.Critique{}, err
	}
	if critique.Discipline == "" {
		critique.Discipline = a.Name()
	}
	if critique.SourceProposal == "" {
		critique.SourceProposal = p.ID
	}
	if critique.Topic == "" {
		critique.Topic = p.Topic
	}
	for _, finding := range critique.Findings {
		if finding.NeedsHuman {
			critique.NeedsHuman = true
			break
		}
	}
	return critique, nil
}

func (a LLMAgent) generate(ctx context.Context, prompt string) (string, error) {
	inv, err := a.router.GenerateForActor(ctx, a.actor, []adapter.Message{{Role: "user", Content: prompt}}, a.preferredModels...)
	if err != nil {
		return "", fmt.Errorf("%s generate: %w", a.Name(), err)
	}
	return inv.Output, nil
}
