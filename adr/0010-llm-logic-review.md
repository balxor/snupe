# ADR-0010: Agentic Logic Review as a Separate Capability, Gated by Model Evaluation

- Status: Accepted
- Date: 2026-12-13

## Context

Phase 1 rules and Phase 2 LLM functions (triage, autofix, taint spec inference) target bugs that a deterministic engine can express: patterns and source-to-sink dataflow. Logic bugs (broken authorization, wrong business rules, incorrect validation, state machine errors) violate implicit invariants of the program, usually do not crash, and are invisible to pattern rules, sanitizers and fuzzers.

Anthropic research "Finding logic bugs without general-purpose bug oracles" (Frontier Red Team, 2 Dec 2026, https://www.anthropic.com/research/finding-logic-bugs) compared four LLM techniques on 21 historical, patched logic bugs (SQLite, zstd, brotli, image-png):

| Technique (Claude Mythos 5, of 21) | Informed | Blind |
|---|---|---|
| LLM oracles for fuzzing | 1 | 0 |
| LLM-driven symbolic execution | 13 | 0 |
| Agentic code review | 20 | 11 |
| Informal correctness proofs | 21 | 8 |

Relevant observations:

- Simple setups that give the model agency (read code, run inputs, submit a proof of concept) outperformed LLM-as-oracle designs coupled to fuzzers or solvers. Gains attributed to fuzzing and symbolic execution came from the model's own source review.
- Results depend strongly on model capability. Agentic code review, blind setting: Sonnet 4.5 found 1 of 21, Opus 5 found 9, the strongest model 15.
- Memorization inflates results on public bugs. On bugs no model remembered, recent models rediscovered 2 to 5 of 9.
- Invariant inference without hints remains the bottleneck; the authors state that human assistance still helps.
- Grading was differential: an input succeeds if the unpatched and patched code produce different output or return values.

Snupe runs self-hosted open-weight models (ADR-0004). Their capability on logic bugs is unknown and may be closer to the low end of the range above.

## Decision

1. Add **logic review** as a separate LLM capability, scheduled as Phase 3, not merged into the Phase 2 triage pipeline.
   - Technique: agentic code review first; informal correctness proofs as a second mode. No LLM-as-fuzzing-oracle or LLM-driven symbolic execution.
   - Every reported logic finding must carry a concrete triggering input or test that shows the violated behaviour. Findings without one are not shown as findings.
   - Analysts can provide invariants per project (informed mode). Blind mode is offered only if evaluation supports it.
2. **Model gate.** A model is enabled for logic review only after it passes the logic-review evaluation (EC3-01) on the self-hosted stack. If no self-hostable model passes, the capability stays disabled. External model APIs remain excluded (ADR-0004).
3. **Evaluation method** (applies to the Phase 2 eval harness too):
   - Differential grading against fixed and unfixed revisions.
   - Results reported separately for cases the model can and cannot recall without source (memorization probe).
   - Informed and blind results reported separately.
4. Phase 2 scope is unchanged. Its design choice of plain pipelines over agent frameworks is kept.

## Consequences

- New docs: `docs/03-phase-2-llm-features/logic-review.md` (Phase 3 design), exit criteria EC3-01 to EC3-04, roadmap entry.
- The evaluation harness gains a differential-grading runner and a memorization probe; the autofix validation reuses the differential check.
- Logic review needs the autofix sandbox (build and run code with test inputs). It reuses that sandbox and its isolation controls.
- Cost and latency per repository are high (agentic runs over whole modules). Logic review runs on demand or on a schedule for projects tagged `critical`, not on every merge request.
- Risk: the evaluation may show that available open-weight models are too weak. That outcome is acceptable and recorded; the capability is not shipped in that case.
