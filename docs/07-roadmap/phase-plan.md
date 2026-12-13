# Phase Plan

Durations assume one team of 6 engineers (3 backend, 1 frontend, 1 platform/SRE, 1 security/rule author). Adjust after sprint 2 velocity is known.

## Phase 1

| Milestone | Content | Duration | Depends on |
|-----------|---------|----------|------------|
| M1.1 Foundation | Cluster, Argo CD, PostgreSQL, NATS, object storage, OpenBao, observability | 4 weeks | none |
| M1.2 Scan pipeline | webhook-receiver, orchestrator, Opengrep runner, ingestor, fingerprinting | 6 weeks | M1.1 |
| M1.3 SCM integration | GitLab and GitHub apps, MR comments, commit status, policy engine | 4 weeks | M1.2 |
| M1.4 Rules v1 | 400 rules across 7 languages, rule CI, regression corpus | 10 weeks (parallel from M1.2) | M1.2 runner |
| M1.5 Triage UI | Finding views, states, suppression, reports | 5 weeks | M1.2 |
| M1.6 Additional analyzers | Gitleaks, Trivy, Joern nightly, deduplication | 4 weeks | M1.2 |
| M1.7 Hardening | Isolation suite, load test, agent mode, air-gap bundle | 4 weeks | M1.3 to M1.6 |

Phase 1 exit: criteria EC1-01 to EC1-06 in [overview.md](../02-phase-1-rules-engine/overview.md).

## Phase 2

| Milestone | Content | Duration | Depends on |
|-----------|---------|----------|------------|
| M2.1 Evaluation set | Export and label 2,000 findings from Phase 1 triage data | 4 weeks (start during M1.7) | Phase 1 triage data |
| M2.2 LLM infrastructure | GPU pool, vLLM, gateway, quotas, logging | 3 weeks | M1.1 |
| M2.3 Code indexer | tree-sitter chunking, symbol table, call graph, pgvector | 4 weeks | M2.2 |
| M2.4 Triage assistant | Prompt, validator, calibration, UI | 6 weeks | M2.1, M2.3 |
| M2.5 Autofix | Sandbox, validation gates, SCM delivery | 6 weeks | M2.3 |
| M2.6 Spec inference | Candidate extraction, LLM labelling, review flow | 5 weeks | M2.3 |
| M2.7 LLM security | Injection suite, output sanitisation, isolation tests | 3 weeks (parallel) | M2.4 |

## Phase 3 (gated)

| Milestone | Content | Duration | Depends on |
|-----------|---------|----------|------------|
| M3.1 Logic benchmark | 30+ patched logic bugs, differential runner, memorization probe | 4 weeks | M2.1 |
| M3.2 Model evaluation | Evaluate self-hostable models; go or no-go per mode (EC3-01, EC3-02) | 2 weeks | M3.1, M2.2 |
| M3.3 Logic review agent | Agent tools in sandbox, replay validator, finding contract, analyst invariants | 6 weeks | M3.2 go, M2.5 |
| M3.4 Pilot | Pilot tenants, analyst precision (EC3-03, EC3-04) | 4 weeks | M3.3 |

If M3.2 is no-go, M3.3 and M3.4 do not start; the result is recorded and re-evaluated when new models are available. See [logic-review.md](../03-phase-2-llm-features/logic-review.md).

Phase 2 exit: criteria EC2-01 to EC2-06 in [overview.md](../03-phase-2-llm-features/overview.md).

```mermaid
gantt
    dateFormat  YYYY-MM-DD
    title Phase plan (relative)
    section Phase 1
    Foundation          :m11, 2027-01-04, 4w
    Scan pipeline       :m12, after m11, 6w
    SCM integration     :m13, after m12, 4w
    Rules v1            :m14, after m11, 10w
    Triage UI           :m15, after m12, 5w
    More analyzers      :m16, after m12, 4w
    Hardening           :m17, after m15, 4w
    section Phase 2
    Evaluation set      :m21, after m15, 4w
    LLM infra           :m22, after m17, 3w
    Code indexer        :m23, after m22, 4w
    Triage assistant    :m24, after m23, 6w
    Autofix             :m25, after m23, 6w
    Spec inference      :m26, after m24, 5w
```

Dates are placeholders starting 2027-01-04.
