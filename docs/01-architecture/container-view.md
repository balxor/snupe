# Container View (C4 Level 2)

```mermaid
flowchart LR
    subgraph Edge
        GW[API Gateway<br/>Envoy]
        UI[Web UI<br/>React SPA]
    end
    subgraph Core["Core services (Go)"]
        API[platform-api]
        WH[webhook-receiver]
        ORC[scan-orchestrator]
        ING[findings-ingestor]
        POL[policy-engine]
        SCMN[scm-notifier]
        RPT[report-service]
        RULE[rule-registry]
    end
    subgraph Runners["Scan runners (ephemeral pods)"]
        R1[runner: opengrep]
        R2[runner: joern]
        R3[runner: gitleaks / trivy]
    end
    subgraph Phase2["Phase 2 (Python)"]
        TRI[triage-worker]
        FIX[autofix-worker]
        SPEC[spec-inference-worker]
        IDX[code-indexer]
        LLM[vLLM inference]
    end
    subgraph Data
        PG[(PostgreSQL 16<br/>+ pgvector)]
        OBJ[(Object storage<br/>S3 API)]
        MQ[[NATS JetStream]]
        RED[(Valkey cache)]
    end
    UI --> GW --> API
    WH --> MQ
    API --> PG
    ORC --> MQ
    MQ --> R1 & R2 & R3
    R1 & R2 & R3 --> OBJ
    R1 & R2 & R3 --> MQ
    MQ --> ING --> PG
    ING --> POL --> SCMN
    RULE --> OBJ
    MQ --> TRI & FIX & SPEC
    TRI & FIX & SPEC --> LLM
    IDX --> PG
    TRI & FIX & SPEC --> PG
```

## Containers

| Container | Language | Responsibility | Scaling |
|-----------|----------|----------------|---------|
| `webhook-receiver` | Go | Validates SCM signatures, writes `scan.requested` events | HPA on request rate |
| `platform-api` | Go | REST API, RBAC enforcement, tenant context | HPA on CPU |
| `scan-orchestrator` | Go | Plans scans (which analyzers, diff or full), creates runner Jobs, tracks timeouts | 2 replicas, leader election |
| `scan runner` | Container per analyzer | Clones code, runs one analyzer, uploads SARIF | KEDA on queue depth |
| `findings-ingestor` | Go | Parses SARIF, computes fingerprints, deduplicates, writes findings | HPA on queue lag |
| `policy-engine` | Go + OPA (Rego) | Evaluates gate policies per project | Stateless, HPA |
| `scm-notifier` | Go | Posts MR comments and commit status, handles SCM rate limits | HPA on queue lag |
| `rule-registry` | Go | Stores rule packs, serves signed bundles to runners | 2 replicas |
| `report-service` | Go | Generates SARIF, CSV, PDF exports | Job-based |
| `web UI` | TypeScript, React | Triage, dashboards, configuration | Static assets behind gateway |
| `triage-worker` (P2) | Python | Builds context, calls LLM, writes verdict | KEDA on queue depth |
| `autofix-worker` (P2) | Python | Generates and validates patches in sandbox | KEDA, capped per tenant |
| `spec-inference-worker` (P2) | Python | Proposes taint specs per project | Scheduled |
| `code-indexer` (P2) | Python | Chunks code, computes embeddings, writes to pgvector | KEDA |
| `vLLM inference` (P2) | Python | Serves models via OpenAI-compatible API | GPU node pool |

## Data stores

| Store | Usage |
|-------|-------|
| PostgreSQL 16 | Tenants, projects, scans, findings, audit log, policies. Row-level security per tenant. |
| pgvector extension | Code embeddings (Phase 2). Separate schema per tenant. |
| Blob storage (`ephemeral` mode or DCloud S3, ADR-0009) | Raw SARIF, logs, SBOM, reports, rule bundles. Bucket prefix per tenant. |
| NATS JetStream | Work queues and events. Subject prefix per tenant for quota and isolation. |
| Valkey | Rate limit counters, session cache. No source code. |

Event subjects are listed in [data-flow.md](data-flow.md).
