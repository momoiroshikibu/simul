#!/usr/bin/env bash
set -euo pipefail

# Create GitHub issues from docs/IMPLEMENTATION_ISSUES.md backlog.
# Usage:
#   scripts/create_github_issues.sh --repo owner/name
#   scripts/create_github_issues.sh --repo owner/name --dry-run

REPO=""
DRY_RUN=0

while [[ $# -gt 0 ]]; do
  case "$1" in
    --repo)
      REPO="${2:-}"
      shift 2
      ;;
    --dry-run)
      DRY_RUN=1
      shift
      ;;
    *)
      echo "unknown arg: $1" >&2
      exit 1
      ;;
  esac
done

if [[ -z "$REPO" ]]; then
  echo "usage: $0 --repo owner/name [--dry-run]" >&2
  exit 1
fi

if [[ "$DRY_RUN" -ne 1 ]] && ! command -v gh >/dev/null 2>&1; then
  echo "gh CLI is required but was not found." >&2
  exit 1
fi

create_issue() {
  local title="$1"
  local body="$2"
  local labels="$3"
  if [[ "$DRY_RUN" -eq 1 ]]; then
    echo "----"
    echo "TITLE: $title"
    echo "LABELS: $labels"
    echo "$body"
    echo
    return 0
  fi
  gh issue create \
    --repo "$REPO" \
    --title "$title" \
    --label "$labels" \
    --body "$body"
}

create_issue \
  "ISSUE-001: DecisionFact vocabulary governance" \
"Goal
- Define and enforce canonical DecisionFact.Code vocabulary.

Why
- Prevent semantic drift and stabilize audit/learning consumers.

Acceptance criteria
- Centralized code vocabulary.
- Tests fail on unexpected code emission.

TDD checks
- go test ./reconciliation" \
  "type:core,area:reconciliation,priority:p0"

create_issue \
  "ISSUE-002: Typed losing-reason coverage for dropped proposals" \
"Goal
- Ensure each dropped proposal emits at least one typed losing_reason fact.

Why
- Keep drop rationale inspectable and machine-readable.

Acceptance criteria
- All drop paths emit losing_reason facts.
- Output ordering is deterministic.

TDD checks
- go test ./reconciliation" \
  "type:core,area:reconciliation,priority:p0"

create_issue \
  "ISSUE-003: Evidence-outcome localization for selection paths" \
"Goal
- Emit typed evidence outcome facts (pass/fail/severity/code) for selection paths.

Why
- Improve local evidence traceability for audit and learning.

Acceptance criteria
- Preference/viability outcomes include evidence_outcome facts.
- Output ordering is deterministic.

TDD checks
- go test ./reconciliation" \
  "type:core,area:reconciliation,priority:p0"

create_issue \
  "ISSUE-004: Rule/evidence/value decision-mode fact" \
"Goal
- Emit explicit decision mode facts: rule-driven / evidence-driven / value-driven.

Why
- Improve review quality and downstream governance interpretation.

Acceptance criteria
- Relevant branches include the expected mode fact.

TDD checks
- go test ./reconciliation" \
  "type:core,area:reconciliation,priority:p1"

create_issue \
  "ISSUE-005: Behavioral validator for value-conflict escalation" \
"Goal
- Validate unresolved value conflicts have explainable human escalation artifacts.

Why
- Strengthen behavioral readiness beyond proposal identity checks.

Acceptance criteria
- Behavioral suite includes value-conflict validator.
- Passing and failing scenarios are tested.

TDD checks
- go test ./acceptance" \
  "type:acceptance,area:acceptance,priority:p1"

create_issue \
  "ISSUE-006: Behavioral deterministic replay scenario" \
"Goal
- Add deterministic replay scenario checks for representative conflict flows.

Why
- Catch regressions in repeated identical inputs.

Acceptance criteria
- Repeat evaluation yields equivalent evidence signatures.

TDD checks
- go test ./acceptance ./stages" \
  "type:acceptance,area:acceptance,priority:p1"

create_issue \
  "ISSUE-007: Behavioral replan/merge correctness scenarios" \
"Goal
- Add behavioral scenarios for replan and merge correctness.

Why
- Ensure acceptance protects stage outcome behavior.

Acceptance criteria
- Replan and merge scenarios are explicitly validated.

TDD checks
- go test ./acceptance" \
  "type:acceptance,area:acceptance,priority:p1"

create_issue \
  "ISSUE-008: Governance test boundary split (static vs learning)" \
"Goal
- Make static-rule and history-rule behavior independently testable.

Why
- Reduce conceptual mixing and improve reviewability.

Acceptance criteria
- Static tests independent from history inputs.
- History-only tests can escalate without static rules.

TDD checks
- go test ./governance" \
  "type:governance,area:governance,priority:p1"

create_issue \
  "ISSUE-009: Governance internals separation seam" \
"Goal
- Introduce explicit internal seams for static and learning evaluations.

Why
- Prepare future package split while preserving external behavior.

Acceptance criteria
- Internal separation exists and is tested.

TDD checks
- go test ./governance" \
  "type:governance,area:governance,priority:p2"

create_issue \
  "ISSUE-010: Backlog-to-governance traceability" \
"Goal
- Link governance strengthening to typed evidence and decision facts.

Why
- Ensure learning-driven policy strengthening is explainable and auditable.

Acceptance criteria
- Strengthening rules reference explicit evidence/fact patterns.

TDD checks
- go test ./reconciliation ./governance" \
  "type:governance,area:governance,priority:p2"

echo "done"
