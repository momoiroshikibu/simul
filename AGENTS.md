# AGENTS.md

## Repository purpose

`simul` is a Go library for simultaneous-engineering style software design workflows.

It must be developed using its own principles:
- explicit feature charters
- structured critique
- conflict mapping
- deterministic gates
- human escalation only for value conflicts, irreversible changes, and governance updates

## Working agreements

- Treat the deterministic core as the center of the system.
- Keep external model/runtime concerns at the edges.
- Prefer small, typed artifacts over free-form prose.
- Preserve clean architecture boundaries.
- Do not hide unresolved tradeoffs; surface them as typed conflicts.
- When editing the repo, update docs and tests together when behavior changes.

## Architecture rules

- `model`, `workflow`, `gate`, `conflict`, and `governance` are core-oriented packages.
- Keep prompts, HTTP clients, and vendor-specific model concerns out of the core.
- New adapters must depend inward on core abstractions, never the reverse.
- Public API changes require an explicit governance review.
- Any change that weakens human escalation or deterministic gating must be treated as high risk.

## Required checks

Before proposing completion:
- run `go test ./...`
- explain any package boundary changes
- list unresolved conflicts explicitly
- state whether the change affects public API, clean architecture boundaries, or governance rules

## Review style

Always include:
1. what changed
2. what architectural boundary was touched
3. what risks remain
4. whether human escalation is required

## Codex-specific guidance

When a task is broad or multi-perspective:
- spawn a `critic` subagent for adversarial review
- spawn a `governance` subagent if public API, escalation policy, or architecture rules are affected
- use the `critic-review`, `conflict-mapper`, and `governance-review` skills when relevant

Do not treat style-only feedback as completion-blocking unless it hides a real correctness, safety, or architecture issue.
