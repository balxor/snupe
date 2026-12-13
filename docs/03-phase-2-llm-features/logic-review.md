# Logic Review (Phase 3)

Decision record: [ADR-0010](../../adr/0010-llm-logic-review.md).

## Scope

Find logic bugs that Phase 1 rules and Phase 2 triage cannot express: authorization checks that are missing or wrong, business rules that can be bypassed, incorrect validation, broken state transitions, and specification non-conformance. Memory-safety and injection classes stay with Phase 1 and Phase 2.

## Modes

| Mode | Input from analyst | Shipped when |
|------|--------------------|--------------|
| Informed | Invariants per project or module (for example "a teller cannot approve their own transfer", "refund amount never exceeds the original payment") | EC3-01 passes for informed mode |
| Blind | None; the model infers invariants from code, tests and docs | EC3-01 passes for blind mode; otherwise disabled |

## Techniques

| Technique | Description | Status |
|-----------|-------------|--------|
| Agentic code review | Agent reads the module, forms hypotheses, writes and runs test inputs in the sandbox, submits an input that shows the violation | Primary |
| Informal correctness proof | Agent writes the module's claims as theorem, lemma and assumption; each claim it cannot justify becomes a concrete test input | Secondary, per module tagged `critical` |
| LLM as fuzzing oracle, LLM-driven symbolic execution | Not used (ADR-0010) | Rejected |

## Pipeline

```mermaid
flowchart LR
    A[Schedule or analyst request] --> B[Select modules<br/>project tagged critical]
    B --> C[Load invariants<br/>informed mode]
    C --> D[Agent session in sandbox<br/>read, hypothesise, run inputs]
    D --> E{Triggering input<br/>reproduces?}
    E -- no --> F[Discard, log attempt]
    E -- yes --> G[Replay validator<br/>fresh sandbox, same commit]
    G -- reproduces --> H[Logic finding<br/>input, expected vs actual, invariant]
    G -- not reproducible --> F
    H --> I[Analyst triage]
```

## Finding contract

A logic finding is stored as a normal `finding` with `rule_id = logic.<category>` and these extra fields in `evidence`:

| Field | Content |
|-------|---------|
| `invariant` | Invariant violated, in one sentence (from analyst or inferred) |
| `invariant_source` | `analyst` or `inferred` |
| `reproducer` | Test input or test file that triggers the behaviour |
| `expected`, `actual` | Behaviour that should happen and what happens |
| `replay` | Sandbox run ID and result of the independent replay |

No reproducer, no finding. Logic findings never auto-close and never feed autofix without analyst confirmation.

## Execution

- Runs in the autofix sandbox (gVisor, no service account, package-mirror egress only). The agent can build the project and run tests; it cannot reach the network or other tenants.
- Budget per module: wall-clock and token limits set per tenant; default 30 minutes and 500k tokens.
- Triggered on a schedule (weekly) or by an analyst for projects tagged `critical`. Not run on merge requests.
- Tool set given to the agent: read file, list directory, search code, run build, run test with given input, submit reproducer. No write access to the repository.

## Evaluation (gate before enablement)

| ID | Criterion |
|----|-----------|
| EC3-01 | Logic-review benchmark: at least 30 historical, patched logic bugs from open source and anonymised internal cases, at least 5 languages. Differential grading: a submitted input succeeds if fixed and unfixed revisions behave differently. The target rate per mode is set before the first run and recorded in the evaluation report. |
| EC3-02 | Memorization probe: each model is asked about each benchmark bug without source. Results reported separately for recalled and not recalled bugs; the gate uses the not-recalled subset. |
| EC3-03 | Replay validator: 100% of shown findings reproduce in a fresh sandbox. |
| EC3-04 | Analyst precision on shown findings at least 0.7 over the first 100 findings in pilot tenants. |

## Open questions

- Which self-hostable open-weight models, if any, pass EC3-01. Evaluate the largest model the GPU pool can serve before smaller ones.
- How analysts write invariants efficiently. Candidate: invariant templates per domain (banking transfer, approval flow, access control).
