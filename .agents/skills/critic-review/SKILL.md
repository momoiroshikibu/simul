---
name: critic-review
description: Use when a simul change needs adversarial review for correctness, architecture boundary violations, hidden coupling, missing tests, or weak escalation. Do not use for purely stylistic cleanup.
---

Run an adversarial review of the current change.

Checklist:
1. Identify the changed packages and the architectural boundary touched.
2. Look for hidden inward dependencies from core packages to edge concerns.
3. Check whether deterministic behavior is preserved.
4. Check whether structured critique, conflict mapping, or gate semantics were weakened.
5. Check whether tests cover the changed behavior.

Output format:
- Findings by severity
- Evidence paths
- Whether governance review is required
- What remains unresolved

Use the provided scripts where useful.
