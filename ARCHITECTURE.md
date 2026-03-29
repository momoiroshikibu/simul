# simul Architecture

## Overview

`simul` is structured as a deterministic core plus bounded replaceable edges.

```text
                 ┌──────────────────────────────┐
                 │        Human decision         │
                 │ goal / API freeze / release   │
                 └──────────────▲───────────────┘
                                │ escalation
┌─────────────┐  proposals  ┌────┴─────┐ critiques/findings ┌──────────────┐
│ agent roles │────────────▶│  model   │───────────────────▶│   conflict   │
└──────▲──────┘             └────┬─────┘                    └──────▲───────┘
       │ prompt/tool/model        │ evidence                         │
       │ adapters                 ▼                                 │
┌──────┴─────────────┐      ┌──────────────┐                ┌──────┴───────┐
│ replaceable edge   │      │ evaluator    │───────────────▶│    gate      │
│ prompts/tools/LLMs │      │ aggregation  │                │ policy       │
└────────────────────┘      └──────▲───────┘                └──────▲───────┘
                                     │                                │
                                     └──────── workflow ──────────────┘
```

## Core packages

### 1. `model`
Holds the shared design model and typed artifacts.

Key idea:
- the design state is the source of truth
- agents do not directly mutate workflow state
- structured claims and findings are first-class artifacts

Main types:
- `DesignModel`
- `Proposal`
- `Claim`
- `Critique`
- `Finding`
- `Conflict`
- `Evidence`

### 2. `agent`
Owns deterministic proposal critique behavior.

The new default direction is:
- critics emit structured `Finding`s
- review logic is built from deterministic `ReviewRule`s
- LLM-backed criticism can exist later, but must still land in typed artifacts

Why:
- critique text alone is too mushy for gating
- structured review allows conflict mapping and escalation to remain deterministic

### 3. `workflow`
Owns allowed state transitions.

Reason:
- Simultaneous Engineering should not devolve into freeform chat
- the system needs an explicit stage model

States:
- `proposed`
- `framed`
- `concurrent_design`
- `api_frozen`
- `parallel_implementation`
- `integrated_evaluation`
- `release_candidate`
- `approved`
- `rejected`

### 4. `evaluator`
Aggregates deterministic checks.

Reason:
- evidence should be computable even if proposals/criticisms came from stochastic systems

### 5. `conflict`
Normalizes structured proposals and critiques into decision-worthy conflicts.

New mapping stance:
- compare `Proposal.Claims` by `topic + dimension`
- detect competing positive positions
- detect proposal support vs critique challenge on the same position
- surface human escalation findings even without proposal-vs-proposal clashes

### 6. `gate`
Combines evidence, conflicts, and policy into a decision.

Decisions:
- `approved`
- `rejected`
- `needs_human`

## Replaceable edge design

The user asked whether tools and prompts should be swappable.
The answer is yes, but only in a bounded way.

### Swappable points kept in MVP

#### A. Prompt building
Different teams may want different prompt styles.

Kept swappable through:
- `agent.PromptBuilder`
- `adapter.PromptSet`

#### B. Model client
Different teams may use different LLM backends.

Kept swappable through:
- `adapter.Model`

#### C. Tool execution
Agents may call external analyzers, repo tools, or retrieval systems.

Kept swappable through:
- `adapter.ToolRunner`

#### D. Gate policy
Different organizations tolerate different risk.

Kept swappable through:
- `gate.Policy`

## What is intentionally NOT swappable yet

### Workflow semantics
Making workflow itself fully pluggable in v0.1.0 would overcomplicate the core.
The state machine should stay opinionated first.

### Core domain invariants
The meaning of `Conflict`, `Critique`, `Finding`, and `Evidence` must remain stable.
Otherwise downstream policy and evaluator code becomes mushy.

### Everything-via-plugin architecture
This is explicitly avoided.
That path would raise complexity too early and likely break Go ergonomics.

## Is replaceability too hard here?

Not if bounded.

It becomes too hard when:
- every package depends on abstract factories
- workflow semantics are user-defined from day one
- prompts and tools can mutate core state directly
- the public API is designed for unknown futures rather than current invariants

It stays manageable when:
- the core owns the canonical data model
- adapters live only at the edge
- all adapter outputs are translated into stable typed artifacts
- the workflow and gate remain deterministic

## Critical review of this architecture

### Critique 1: risk of premature framework-ization
If we add too many replaceable points now, `simul` becomes a framework skeleton with little real behavior.

Response:
- keep only four extension points
- keep the state machine fixed for MVP
- require adapter outputs to map into concrete core types

### Critique 2: structured critique may still be shallow
That is true. A deterministic critic catches shape and risk signaling before it catches deep design flaws.

Response:
- make `ReviewRule` extensible
- keep typed artifacts stable
- allow richer critics later without weakening the core

### Critique 3: conflict mapping can over-surface issues
A stance-based mapper may escalate too much if claims are too coarse.

Response:
- require explicit `dimension` and `position`
- keep escalation logic deterministic and inspectable
- refine grouping heuristics only after observing real usage

### Critique 4: prompts are not the real abstraction boundary
Prompt swapping is useful, but the deeper boundary is artifact production.

Response:
- prompt builders are edge-level helpers only
- all meaningful behavior must land in typed `Proposal` / `Critique` artifacts

### Critique 5: real systems often need persistence early
That is true, but introducing persistence now would distort the core API.

Response:
- keep persistence out of v0.1.0
- design value objects that are serializable later

## Recommended near-term evolution

### v0.1.x
- deterministic core
- bounded replaceability
- typed claims and findings
- smarter conflict mapping
- thin CLI

### v0.2
- persistence adapters
- richer conflict classification
- event recording
- LLM-backed critics that still emit typed findings

### v0.3
- retrieval/memory edges
- organization policy packs
- richer human escalation workflows


## Self-governance

`simul` is expected to dogfood itself gradually. The `governance` package models `simul` as a governed project and typed self-change proposals. Its job is not to replace the general conflict/gate flow, but to convert self-hosting decisions into normalized escalation artifacts that the rest of the system can process.

The first self-hosting boundary is intentionally small:

- represent `simul` as a governed project
- represent a self-change as a typed proposal
- deterministically decide when human review is mandatory
- project that decision back into a standard `model.Conflict`

## Actor-specific model routing

The replaceable edge now supports not only swappable model implementations, but also **actor-specific model selection**.

Mechanisms:
- `adapter.ModelRegistry` resolves named model adapters
- `adapter.Route` defines primary + fallback models
- `adapter.ActorRoutes` binds routes to actors like `critic` or `proposer`
- `adapter.Router` executes generation with actor-aware fallback
- `adapter/mockllm` provides deterministic testing without a real provider

This means the architecture can express ideas like:
- critics prefer a slower stronger reasoning model
- proposers prefer a faster cheaper drafting model
- a specific invocation can still override the configured model order

The important boundary remains unchanged: routed model output must still decode into typed `Proposal` or `Critique` artifacts before it touches the core.


### Concrete model adapters

The core library does not depend on any vendor SDK. Concrete adapters live at the outer edge:

- `adapter/mockllm` for deterministic tests
- `adapter/openai` for OpenAI-compatible chat completion APIs
- `adapter/anthropic` for Anthropic Messages APIs

Routing stays vendor-agnostic through `adapter.Router`. Actor routes choose default models per discipline, while `agent.LLMAgentOptions` can provide local overrides for a specific agent instance.
