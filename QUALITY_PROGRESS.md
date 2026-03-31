# QUALITY_PROGRESS

TDD target:
- split acceptance into structural / process / behavioral layers
- keep stage wiring stable
- make default foundation suite an explicit composition of those layers

Sub-split:
- `acceptance/suite.go`
- `acceptance/structural.go`
- `acceptance/process.go`
- `acceptance/behavioral.go`
- `acceptance/defaults.go`

Test command:
`go test ./acceptance ./stages ./selfhost ./governance ./gate ./reconciliation ./conflict ./workflow ./model ./agent`

Recent improvement (DecisionBasis precision):
- Reconciliation preference decisions now emit typed score notes per candidate:
  - `candidate_score:<proposal_id>:gov=<n>,fail=<n>,warn=<n>,pass=<n>`
  - `selected_proposal=<proposal_id>`
  - explicit `selection_driver=...` ordering
- Value-conflict human escalation now emits typed per-conflict notes:
  - `conflict:<conflict_id>:dimension=<dimension>:options=<n>:needs_human=<bool>`
- DecisionBasis now also stores these as typed `Facts` records (`DecisionFact`) so audit/learning paths do not rely on parsing note strings.
- Base `DecisionBasis` creation now emits typed facts for all branches (`decision_kind`, `winning_rule`, `considered_conflict`, `considered_evidence`) so non-preference outcomes remain auditable.
- Reconciliation now emits `losing_reason` and `evidence_outcome` facts to capture losing causes and local evidence outcomes used in decisions.
- Behavioral acceptance now includes a value-conflict escalation validator to ensure unresolved value conflicts require explainable human escalation artifacts.
- Governance tests now explicitly separate static-rule behavior checks from history-rule behavior checks.
- DecisionBasis now emits explicit `decision_mode` facts (`rule_driven`, `evidence_driven`, `value_driven`, `insufficient_material`, `mixed`).
- Behavioral acceptance now includes deterministic replay signature and reconciliation outcome readiness validators.
- Governance policy evaluation now has explicit static-reason and history-reason internal seams.
- Purpose: strengthen auditability without changing reconciliation status outcomes.
