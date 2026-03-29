---
name: governance-review
description: Use when a simul change affects public API, clean architecture boundaries, escalation policy, project rules, or other decisions that should be treated as governance rather than ordinary implementation detail.
---

Run a governance-oriented review.

Checklist:
1. Determine whether public API changes.
2. Determine whether reversibility changed.
3. Check whether architecture rules are affected.
4. Check whether human escalation semantics changed.
5. Decide whether the change should be blocked pending human approval.

Output format:
- governance summary
- impacted rules
- reversibility
- required human approvals
- residual risk
