# Phase 2 Overview: LLM-Assisted SAST

## Design principle

The deterministic engine finds candidates. The LLM reasons over them. A validation step checks the LLM output before any human sees it. A human approves every state change and every code change.

```mermaid
flowchart LR
    A[Phase 1 findings] --> B[Context builder<br/>code-indexer]
    B --> C[LLM]
    C --> D[Output validator]
    D --> E[Analyst / Developer]
    E -->|accept / reject| F[(Feedback store)]
    F --> G[Evaluation set]
    G --> C
```

Published results support this order. In the IRIS study (CodeQL plus LLM-inferred taint specifications), detected vulnerabilities on CWE-Bench-Java rose from 27 to 55 out of 120, while the false discovery rate stayed above 80%. On SastBench (January 2026), LLM triage of real SAST output reached precision between 0.10 and 0.17. Both results argue against letting an LLM close findings without validation and review.

## Functions

| Function | Input | Output | Doc |
|----------|-------|--------|-----|
| Triage assistant | One finding plus code context | Verdict, confidence, rationale, evidence lines | [triage-assistant.md](triage-assistant.md) |
| Autofix | Confirmed finding plus code context | Validated patch | [autofix.md](autofix.md) |
| Taint spec inference | Project code and dependency list | Candidate sources, sinks, sanitizers as Opengrep YAML | [llm-discovery.md](llm-discovery.md) |
| Code context retrieval | Finding location | Relevant functions, callers, definitions | [rag-context.md](rag-context.md) |

Model serving: [llm-serving.md](llm-serving.md). Threats specific to LLM use: [llm-security.md](llm-security.md).

## Out of scope: logic bugs

Logic bugs (authorization, business rules, validation, state transitions) are handled by a separate capability, logic review, planned as Phase 3 and gated by model evaluation. See [logic-review.md](logic-review.md) and ADR-0010.

## Exit criteria

| ID | Criterion |
|----|-----------|
| EC2-01 | Internal evaluation set: at least 2,000 analyst-labelled findings across 5 languages |
| EC2-02 | Triage assistant: precision on `false_positive` verdicts at least 0.90 at the operating threshold; recall reported |
| EC2-03 | Autofix: at least 60% of generated patches pass build, tests and rescan on the evaluation set |
| EC2-04 | Zero cross-tenant context leakage in isolation tests |
| EC2-05 | NFR-010 met under 200 concurrent triage requests |
| EC2-06 | Prompt injection test suite (see [llm-security.md](llm-security.md)) passes |
