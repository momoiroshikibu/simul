# Simul Implementation Issues (Execution Backlog)

## Status

This file converts the current forward plan into actionable issue-sized work items.

Current execution status:
- [x] ISSUE-001
- [x] ISSUE-002
- [x] ISSUE-003
- [x] ISSUE-004
- [x] ISSUE-005
- [x] ISSUE-006
- [x] ISSUE-007
- [x] ISSUE-008
- [x] ISSUE-009
- [x] ISSUE-010

Order is intentional:
1. DecisionBasis precision
2. Behavioral acceptance strengthening
3. Governance static/learning separation

---

## ISSUE-001: DecisionFact vocabulary governance

**Goal**
- Define and enforce allowed `DecisionFact.Code` values as canonical governance for reconciliation artifacts.

**Why**
- Prevent silent drift in fact semantics and keep downstream learning/audit stable.

**Scope**
- `reconciliation/types.go`
- `reconciliation/decision_basis.go`
- `reconciliation/*_test.go`

**Acceptance criteria**
- Fact code vocabulary is centralized and documented.
- Unknown code emission paths are blocked by tests.
- Reconciliation tests fail if an unexpected code appears.

**TDD checks**
- `go test ./reconciliation`

---

## ISSUE-002: Typed losing-reason coverage for every dropped proposal

**Goal**
- Ensure each dropped proposal has at least one typed losing-reason fact.

**Why**
- Current doctrine requires explicit, inspectable drop rationale.

**Scope**
- `reconciliation/reconciler.go`
- `reconciliation/decision_basis.go`
- `reconciliation/reconciler_test.go`

**Acceptance criteria**
- All replan/selection paths that drop proposals emit `losing_reason` facts.
- Facts are deterministic (stable order by proposal ID).

**TDD checks**
- `go test ./reconciliation`

---

## ISSUE-003: Evidence-outcome localization for selection paths

**Goal**
- Add typed evidence-outcome traces that explain pass/fail/severity influence.

**Why**
- Evidence references must be local enough for reliable audit and learning.

**Scope**
- `reconciliation/decision_basis.go`
- `reconciliation/reconciler.go`
- `reconciliation/reconciler_test.go`

**Acceptance criteria**
- Preference and viability decisions emit evidence-outcome facts.
- Outcome metadata is deterministic and machine-readable.

**TDD checks**
- `go test ./reconciliation`

---

## ISSUE-004: Rule/evidence/value decision-mode fact

**Goal**
- Emit an explicit typed fact describing whether decision resolution was primarily rule-driven, evidence-driven, or value-driven.

**Why**
- Critical status requires this distinction for governance and human review quality.

**Scope**
- `reconciliation/reconciler.go`
- `reconciliation/decision_basis.go`
- `reconciliation/reconciler_test.go`

**Acceptance criteria**
- `selected(preference)` => rule/evidence mode fact exists.
- `needs_human(value_conflict)` => value mode fact exists.
- `replan(insufficient_material)` => insufficient-material mode fact exists.

**TDD checks**
- `go test ./reconciliation`

---

## ISSUE-005: Behavioral acceptance scenario validator (value conflicts)

**Goal**
- Validate that unresolved value conflicts always provide explainable human escalation artifacts.

**Why**
- Behavioral acceptance is currently underpowered relative to reconciliation risk.

**Scope**
- `acceptance/behavioral.go`
- `acceptance/acceptance_test.go`

**Acceptance criteria**
- Behavioral suite includes value-conflict escalation validator.
- Failing and passing scenarios are both tested.

**TDD checks**
- `go test ./acceptance`

---

## ISSUE-006: Behavioral acceptance deterministic replay scenario

**Goal**
- Add a validator/test fixture that asserts deterministic replay for representative multi-proposal conflict scenarios.

**Why**
- Regression resistance requires stable outcomes for repeated identical inputs.

**Scope**
- `acceptance/behavioral.go`
- `acceptance/acceptance_test.go`
- `stages/stages_test.go` (if needed)

**Acceptance criteria**
- Same scenario evaluated twice yields equivalent evidence signatures.
- Replay check fails on non-deterministic divergence.

**TDD checks**
- `go test ./acceptance ./stages`

---

## ISSUE-007: Behavioral acceptance replan and merge correctness scenarios

**Goal**
- Add explicit scenario validators for `replan` and `merged` correctness expectations.

**Why**
- Behavioral acceptance should protect stage outcomes, not only proposal identity.

**Scope**
- `acceptance/behavioral.go`
- `acceptance/acceptance_test.go`

**Acceptance criteria**
- Replan scenario coverage includes non-viable-all and insufficient-material-all.
- Merge scenario coverage includes unresolved-conflict absence.

**TDD checks**
- `go test ./acceptance`

---

## ISSUE-008: Governance test boundary split (static vs learning)

**Goal**
- Make static-rule and history-rule behavior independently testable and reviewable.

**Why**
- Reduce conceptual mixing and clarify which policy parts are adaptive.

**Scope**
- `governance/policy_test.go`

**Acceptance criteria**
- Static-only tests do not depend on history inputs.
- History-only tests can trigger escalation without static rules.

**TDD checks**
- `go test ./governance`

---

## ISSUE-009: Governance internals separation seam

**Goal**
- Introduce explicit internal seams for static evaluation vs learning evaluation while preserving current public API.

**Why**
- Prepares future package split without breaking callers.

**Scope**
- `governance/policy.go`
- `governance/policy_test.go`

**Acceptance criteria**
- Internal functions make static/learning phases explicit.
- Existing external behavior remains unchanged.

**TDD checks**
- `go test ./governance`

---

## ISSUE-010: Backlog-to-governance traceability

**Goal**
- Ensure each policy-strengthening change can be traced back to typed evidence and decision facts.

**Why**
- Learning must not silently strengthen policy.

**Scope**
- `governance/*`
- `reconciliation/*`
- docs (`QUALITY_PROGRESS.md`, governance docs as needed)

**Acceptance criteria**
- Any new strengthening rule references explicit evidence/fact patterns.
- Tests show explainable escalation summaries for strengthened behavior.

**TDD checks**
- `go test ./reconciliation ./governance`

---

## Execution notes

- Keep `selfhost` thin; no core logic migration into selfhost.
- Prefer additive typed artifacts over free-form summaries.
- Avoid broad abstractions unless they remove clear responsibility bottlenecks.
- GitHub issue creation helper:
  - `scripts/create_github_issues.sh --repo owner/name --dry-run`
  - `scripts/create_github_issues.sh --repo owner/name`
