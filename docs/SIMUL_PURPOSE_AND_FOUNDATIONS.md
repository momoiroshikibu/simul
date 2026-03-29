# SIMUL: Purpose, Philosophy, and What It Must Embody

## Status of this document

This is the **normative document** for the purpose and philosophy of `simul`.

If another document conflicts with this one, this document wins unless a newer document explicitly supersedes it.

Related documents:

- `docs/RECONCILIATION_RULES.md` — reconciliation-specific policy
- `docs/CRITICAL_STATUS_REPORT.md` — current critical review and remediation
- `QUALITY_PROGRESS.md` — implementation history, not normative truth
- `README.md` — onboarding and summary, not full doctrine

---

## One-sentence purpose

`simul` exists to make **Simultaneous Engineering** executable as software: multiple competing proposals, critiques, conflicts, acceptance checks, governance constraints, and decisions must be represented as typed artifacts and driven through an explainable pipeline.

---

## What `simul` is not

`simul` is **not**:

- just an agent orchestration layer
- just a workflow engine
- just a governance rule engine
- just a code review tool
- just a Copilot-like UI
- just "multiple AIs talking to each other"

Those may be parts of a deployment, but they are not the essence.

The essence is:

> **A deterministic, inspectable control plane for concurrent software design and decision-making.**

---

## The core problem `simul` is trying to solve

Typical AI coding workflows are weak in exactly the places where real software organizations fail:

- proposals are generated, but trade-offs are not preserved
- critiques happen, but are not structured or reusable
- conflicts exist, but remain implicit in chat or PR discussion
- human escalation happens, but is poorly explained and not reusable
- failures happen, but do not reliably become stronger rules
- orchestration exists, but governance is bolted on
- history exists, but cannot be turned into better future judgment

`simul` exists to solve those failures as a **product and architecture**, not as a prompt trick.

---

## The minimum conceptual pipeline

The intended pipeline is:

```text
change request or explicit proposal
→ proposal stage
→ critique stage
→ conflict stage
→ acceptance stage
→ reconciliation stage
→ decision stage
→ evidence / history / learning
```

This flow is core. It must not be trapped inside a special-case runner like `selfhost`.

---

## The core artifacts

The product must revolve around **typed artifacts**, not chat logs.

### Proposal
A candidate change with explicit claims, scope, and intended positions.

### Critique
A typed review of a proposal, including findings and human-escalation signals.

### Conflict
An explicit representation of competing positions, unresolved choices, or governance-triggered escalations.

### Evidence
Machine-readable support or failure artifacts from acceptance, reconciliation, governance, or later learning.

### Reconciliation result
The structured result of trying to move from competing options to an executable next state.

### Governance case
A typed escalation artifact representing why automatic approval is not allowed.

### History
Past evidence and past decisions that may strengthen future governance or learning.

---

## Non-negotiable principles

### 1. Chat is not the source of truth
The system must not depend on reviewing conversational transcripts as the primary state of the process.

Artifacts are the source of truth.

### 2. Conflicts must not disappear
If proposals disagree, or proposals and critiques disagree, the disagreement must remain explicit until resolved, merged, escalated, or replanned.

### 3. Critique is mandatory, not optional
A proposal without critique is incomplete.

### 4. Human escalation must be explainable
If the system asks for a human decision, it must say:
- what is in conflict
- why automation stopped
- what options exist
- what decision scope is affected

### 5. Reconciliation is not winner-picking
Reconciliation must support:
- merged
- selected
- needs_human
- replan

If it only picks a winner, it is incomplete.

### 6. Learning must not be silent
If repeated failures change governance, the reason must be inspectable.

### 7. Deterministic core, replaceable edge
The core decision and artifact flow should remain deterministic.
LLMs, tools, and external services must remain edge-replaceable.

### 8. Self-hosting is not the product core
`selfhost` is a dogfooding adapter.
It may reveal useful concepts, but those concepts belong in the core if they are general.

---

## The most important architectural intent

`simul` should be understood as:

- **control plane**, not an app shell
- **decision system**, not a chat session
- **artifact pipeline**, not a loose set of packages
- **governed concurrent design**, not "AI agents collaborating"

---

## What the product must embody

`simul` must embody the following behaviors in code, not just in docs.

### It must preserve multiple possibilities
If two valid proposals exist, both must be representable.

### It must preserve criticism
Critiques must survive as artifacts, not vanish into free text.

### It must preserve disagreement
Conflicts must be typed and inspectable.

### It must preserve why something was dropped
Dropped proposal IDs are not enough.
The reason must be structured.

### It must preserve why something was selected
Decision basis must be explicit enough for future learning and governance.

### It must preserve why humans were needed
Human escalation is part of the process, not a failure to be hidden.

### It must preserve what future policy learned
History must affect future governance in a controlled and explainable way.

---

## What success looks like

A successful `simul` instance makes it possible to answer:

- What proposals were considered?
- What critiques existed?
- What conflicts remained unresolved?
- Why was this proposal selected, merged, escalated, or replanned?
- Which evidence blocked approval?
- Which governance rule applied?
- Which failure pattern repeated often enough to strengthen policy?
- Which parts required a human and why?

If those questions cannot be answered from artifacts, `simul` has failed.

---

## Current architectural direction

As of the current state of the product, the direction is:

- `selfhost` should become thin
- practical flow concepts belong in `stages/`
- `reconciliation` should be internally decomposed
- `acceptance` should be layered into structural/process/behavioral
- `governance` should split into static and learning concerns
- evidence should remain first-class and machine-readable

This direction is correct, but incomplete.

---

## What must not happen next

The following are considered design regressions:

- adding more concepts without clarifying current ones
- growing `selfhost` again as the primary home of core logic
- using chat summaries as a substitute for artifacts
- weakening deterministic decision paths for convenience
- treating `merged` and `selected` as the same thing
- hiding drop reasons in prose only
- letting learning strengthen policy without inspectable cause
- bloating adapters before the core judgment path is stable

---

## Product maturity model

### Phase 1 — Concept capture
Artifacts exist, but flow is still improvised.

### Phase 2 — Controlled pipeline
Stages, conflicts, governance, and evidence are all typed and connected.

### Phase 3 — Governed self-hosting
The product can apply itself to itself without collapsing into special-case logic.

### Phase 4 — Reliable learning system
Repeated failures produce controlled, explainable policy strengthening.

### Phase 5 — Production-grade design factory
The system governs real software evolution with strong history, policy, and auditability.

Current state is somewhere between **Phase 2 and Phase 3**.

---

## Why this matters for Codex handoff

Whoever continues development in Codex must preserve the following mental model:

- do not optimize for flashy features first
- optimize for clarity of artifacts and quality of decisions
- treat `selfhost` as a thin adapter
- strengthen the core pipeline before adding more edges
- prefer sharper boundaries over more abstraction
- prefer typed evidence over free-form explanation
- prefer inspectable judgment over cleverness

---

## Immediate priorities implied by this document

1. Make decision basis more precise.
2. Strengthen behavioral acceptance.
3. Separate static governance from learning governance.
4. Further decompose conflict mapping if needed.
5. Keep `selfhost` thin and non-central.

---

## Final statement

`simul` is valuable only if it turns simultaneous engineering into something **governed, inspectable, reusable, and learnable**.

If it becomes merely another complex orchestration stack, it has failed its purpose.
