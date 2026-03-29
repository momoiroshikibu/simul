# Critical Status Report: Current Weaknesses, Ambiguities, and What To Do Next

## Status of this document

This is the current **critical review** of the product.  
It is intentionally skeptical and should be read as a corrective document, not marketing.

Related documents:

- `docs/SIMUL_PURPOSE_AND_FOUNDATIONS.md` — normative doctrine
- `docs/RECONCILIATION_RULES.md` — reconciliation doctrine
- `QUALITY_PROGRESS.md` — implementation timeline

---

## Executive summary

`simul` has become meaningfully better in structure:

- core flow concepts moved into `stages/`
- `reconciliation` was split internally
- `acceptance` was split into structural / process / behavioral
- history-aware governance exists
- dropped proposal reasons and drop evidence exist

However, the product still has major weaknesses:

1. **Judgment is more structured, but still not precise enough**
2. **Behavioral acceptance is too thin**
3. **Governance still mixes static and learning concerns**
4. **Conflict mapping still bundles extraction and projection**
5. **Learning is directionally correct but still crude**
6. **Product maturity is still “strong internal prototype,” not stable platform**

The project is in a good direction, but it is not yet a finished decision system.

---

## Current flow

The current intended flow is:

```text
change request / explicit proposal
→ proposal stage
→ critique stage
→ conflict stage
→ acceptance stage
→ reconciliation stage
→ decision stage
→ evidence / history / learning
```

This is much healthier than earlier versions where too much lived in `selfhost`.

---

## Where the product is strong

### 1. Stage concept now exists in core
This is a real improvement. Practical flow concepts are no longer trapped in `selfhost`.

### 2. Typed artifacts are consistently emphasized
Proposals, critiques, conflicts, evidence, reconciliation results, governance cases, and history all exist as real product concepts.

### 3. Reconciliation is now decomposed internally
This was essential. The old reconciler was too large.

### 4. Acceptance has started to separate concerns
Structural, process, and behavioral acceptance are now at least visible.

### 5. Learning is no longer only theoretical
Drop evidence influences governance.

These are not cosmetic wins. They move the product closer to its stated doctrine.

---

## The most important current weaknesses

## A. DecisionBasis still lacks enough precision
DecisionBasis now exists, which is a major step forward.

But it is still too coarse to fully support:
- strong learning
- strong governance strengthening
- reliable auditability
- high-quality human review

### Why this is a problem
If selection/merge/replan/human escalation cannot be tied to precise causes, then:
- dropped reasons stay shallow
- learning becomes crude
- governance changes risk overreaction
- humans receive incomplete context

### Symptoms
- winning rule is too high-level
- evidence references are too shallow
- conflict references are present but not sufficiently local
- losing reasons are still not rich enough

### What should happen
DecisionBasis must become precise enough to express:
- which candidate features mattered
- which evidence source blocked or helped
- which governance rule dominated
- which conflict option lost and why
- whether the judgment was rule-driven, evidence-driven, or value-driven

---

## B. Behavioral acceptance is underpowered
This is probably the biggest weakness after DecisionBasis.

Current behavioral acceptance is too thin.  
It currently protects something useful — proposal identity determinism — but that is far from enough.

### Why this is a problem
The current acceptance pipeline mostly ensures:
- structure exists
- process is explainable
- IDs are sane

But it does **not yet strongly ensure**:
- the end-to-end flow behaves correctly under meaningful scenarios
- multi-proposal outcomes remain stable
- history-aware governance does not overfire
- reconciliation decisions behave consistently over realistic cases

### What is missing
Behavioral acceptance should eventually include:
- end-to-end readiness scenarios
- deterministic replay scenarios
- regression scenarios for previously dropped patterns
- conflict-to-human-review scenarios
- replan scenarios
- merge and select correctness scenarios

---

## C. Governance is still two systems in one
Governance currently contains both:
- static constitutional rules
- learning-based strengthening behavior

This is a useful transitional state, but not a good end state.

### Why this is a problem
Static governance and learning governance have different natures:
- static rules should be stable and reviewable
- learning rules should be adaptive and carefully bounded

Mixing them too tightly creates confusion:
- what is permanent?
- what is learned?
- what can change automatically?
- what requires explicit human ratification?

### Ideal direction
Governance should separate into:
- `static governance`
- `learning governance`

Even if they remain under one package for now, the conceptual split should become explicit in structure and tests.

---

## D. Conflict mapping is still too “smart” in one place
Conflict mapping still performs multiple roles:
- gathering
- grouping
- severity inference
- option projection
- human-need signaling
- summary generation

This is workable, but it is still broader than ideal.

### Why this matters
If conflict mapping stays too bundled:
- future learning cannot easily improve one part without affecting all others
- summary quality and extraction quality remain tied together
- conflict semantics become harder to audit

### Ideal direction
Longer-term, conflict mapping should separate:
- extraction
- normalization
- projection

This is not the first next step, but it is real future work.

---

## E. Learning remains crude
The learning step is real, but not mature.

Currently, repeated drop patterns strengthen escalation.  
That direction is correct, but the learning unit is still too coarse.

### Problem
A repeated pattern like `non_viable` may hide multiple distinct realities:
- different dimensions
- different packages
- different actors
- different proposal qualities
- different evidence causes

If all of them strengthen the same governance reaction, the system may overfit or overreact.

### Required evolution
Learning should move toward keys like:
- Pattern × Dimension
- Pattern × Topic / Package
- optionally Pattern × Actor

It should also eventually support:
- decay / windows
- suggested rule strengthening before automatic strengthening
- stronger explainability of learned escalation

---

## F. `selfhost` is improved, but still dangerous if expanded again
`selfhost` is no longer the main problem, which is good.  
But it remains risky if developers start putting core logic back into it.

### Rule
`selfhost` must remain a thin dogfooding adapter.

If future work expands `selfhost` as the primary place where practical flow lives, that would be a regression.

---

## Current ambiguity list

### 1. What is the minimum production-ready acceptance set?
Still not fully defined.

### 2. When should learning strengthen policy automatically vs merely suggest strengthening?
Not fully defined.

### 3. How rich should DecisionBasis become before it is considered “good enough”?
Not fully defined.

### 4. How much of human review should become typed artifact vs external procedure?
Still open.

### 5. How far should conflict decomposition go before it becomes overengineering?
Still open.

### 6. Where should future scenario replay live — acceptance, stages, or a separate testing subsystem?
Still open.

---

## Critical debt list

## Critical
1. DecisionBasis is not yet precise enough
2. Behavioral acceptance is too thin
3. Governance still mixes static and learning concepts

## High
4. Conflict mapping still bundles too much
5. Learning keys are too coarse
6. Human review lifecycle is still under-modeled

## Medium
7. Agent quality assurance is still weak compared to artifact quality assurance
8. Documentation authority and synchronization need discipline
9. Historical replay / regression capability is still underdeveloped

## Low
10. Adapter realism and external runtime concerns
11. UI / visualization
12. Broad integration ergonomics

---

## What should not be done next

The following would be mistakes right now:

- adding more flashy integrations
- expanding `selfhost`
- growing adapters first
- building dashboards before judgment quality improves
- adding more concepts before sharpening current ones
- over-abstracting stages before DecisionBasis and acceptance mature

---

## Recommended next actions

### 1. Strengthen DecisionBasis
This remains the best next move.
It unlocks:
- better drop reasons
- stronger learning
- better human review packets
- more precise governance reactions

### 2. Strengthen behavioral acceptance
Turn the flow into something testable at scenario level.

### 3. Split governance more clearly into static vs learning
This reduces conceptual confusion.

### 4. Only after that, consider deeper conflict decomposition
Because better DecisionBasis and acceptance may clarify exactly what conflict needs.

---

## Suggested Codex working order

1. **DecisionBasis refinement**
2. **Behavioral acceptance expansion**
3. **Governance static/learning separation**
4. **Conflict extraction/normalization/projection split**
5. **Human review lifecycle modeling**
6. **Learning-key localization**

---

## Bottom line

The product is now structurally serious.  
It is no longer just a concept pile.

But it is still at the stage where:
- the architecture is promising
- the doctrine is strong
- the artifacts are real
- the judgment quality is not yet strong enough to claim maturity

In other words:

> `simul` is now a credible foundation for a governed design system, but it is not yet a finished governed design system.
