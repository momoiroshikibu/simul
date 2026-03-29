# simul Feature Charter

## Name

simul

## One-line purpose

A Go library for expressing a Simultaneous Engineering style software design flow with a deterministic core and replaceable AI/tooling boundaries.

## Problem

Current AI coding tools often collapse everything into one chat loop:

- goals are ambiguous
- review is unstructured
- conflicts across disciplines are hard to see
- escalation to humans is ad hoc
- the boundary between deterministic control and probabilistic generation is blurry

That makes it hard to practice Simultaneous Engineering faithfully.

## Goal

Provide a library that can represent:

- a shared design model
- proposals from multiple discipline agents
- structured critiques
- normalized conflicts
- evaluator evidence
- gate decisions with explicit human escalation
- workflow states for the overall process

## Non-goals for MVP

- real LLM integration
- persistent storage
- distributed orchestration
- web UI
- production-grade policy language
- fully autonomous release execution

## Primary users

- teams building AI-assisted design/review systems
- researchers prototyping concurrent software design flows
- internal platform teams exploring control-plane-first AI engineering

## Acceptance criteria for v0.1.0

- shared design model can be created and updated
- proposals and critiques are first-class typed artifacts
- conflicts can be normalized from critiques
- evaluator results can be aggregated deterministically
- gate can return `approved`, `rejected`, or `needs_human`
- workflow rejects invalid transitions
- all core packages compile and have basic unit tests

## Key constraints

- deterministic core
- Go-idiomatic public API
- bounded replaceability, not universal pluginization
- human escalation is built-in, not optional theater

## Where humans should intervene

Humans should intervene only for:

- goal approval
- unresolved value conflicts
- irreversible or high-risk change approval
- public API freeze
- release approval

## Bounded replaceability rule

Replaceability is allowed only at the boundary, not in the core domain model.

Allowed extension points:

1. model adapters
2. prompt builders / prompt sets
3. tool runners
4. gate policies

Not allowed in MVP:

- pluggable workflow semantics
- pluggable domain invariants
- arbitrary event-bus-first redesign
