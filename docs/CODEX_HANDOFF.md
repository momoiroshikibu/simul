# Codex Handoff Guide

## Read these first

1. `docs/SIMUL_PURPOSE_AND_FOUNDATIONS.md`
2. `docs/CRITICAL_STATUS_REPORT.md`
3. `docs/RECONCILIATION_RULES.md`
4. `README.md`

## Current status

The project direction is correct.  
The most important improvements already made are:

- stage concepts moved into core
- reconciliation was internally decomposed
- acceptance was split into structural / process / behavioral
- drop reasons and drop evidence exist
- history-aware governance exists

## What to preserve

- keep `selfhost` thin
- keep typed artifacts central
- do not regress to chat-as-state
- do not remove critique as a requirement
- do not weaken explainable human escalation
- do not let learning silently strengthen policy

## What to prioritize next

1. refine `DecisionBasis`
2. strengthen behavioral acceptance
3. separate governance static vs learning more clearly

Detailed issue backlog:
- `docs/IMPLEMENTATION_ISSUES.md`

## What to avoid

- adding shiny integrations first
- growing adapters before core judgment improves
- moving core logic back into `selfhost`
- adding new abstract concepts without sharpening existing ones
