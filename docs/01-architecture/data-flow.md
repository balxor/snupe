# Data Flow

## Merge request scan (Phase 1)

```mermaid
sequenceDiagram
    autonumber
    participant SCM
    participant WH as webhook-receiver
    participant MQ as NATS
    participant ORC as scan-orchestrator
    participant RUN as runner (opengrep)
    participant OBJ as object storage
    participant ING as findings-ingestor
    participant POL as policy-engine
    participant NOT as scm-notifier
    SCM->>WH: merge_request event
    WH->>WH: verify HMAC, resolve project
    WH->>MQ: scan.requested
    WH-->>SCM: 202 Accepted
    MQ->>ORC: scan.requested
    ORC->>NOT: commit status = pending
    ORC->>RUN: create Job (base, head, rule pack v)
    RUN->>SCM: shallow clone (head, depth 50)
    RUN->>RUN: opengrep scan --baseline-commit base --sarif
    RUN->>OBJ: put sarif.json
    RUN->>MQ: sarif.uploaded
    RUN->>RUN: delete workspace, exit
    MQ->>ING: sarif.uploaded
    ING->>ING: parse, fingerprint, dedup, match
    ING->>MQ: findings.updated
    MQ->>POL: evaluate gate
    POL->>NOT: decision + new findings
    NOT->>SCM: inline comments, summary, commit status
```

## Phase 2 additions

```mermaid
sequenceDiagram
    participant MQ as NATS
    participant TRI as triage-worker
    participant IDX as code-indexer
    participant LLM as vLLM
    participant DB as PostgreSQL
    participant UI as Analyst UI
    MQ->>TRI: findings.updated (new findings)
    TRI->>IDX: get context (function, callers, sanitizers)
    IDX-->>TRI: code chunks
    TRI->>LLM: triage prompt (structured output)
    LLM-->>TRI: verdict JSON
    TRI->>TRI: validate schema, check cited lines exist
    TRI->>DB: insert llm_verdict
    UI->>DB: analyst accepts or rejects
```

## Event subjects

| Subject | Producer | Consumer | Payload |
|---------|----------|----------|---------|
| `t.<tenant>.scan.requested` | webhook-receiver, platform-api | scan-orchestrator | project, ref, base, head, trigger |
| `t.<tenant>.analyzer.job` | scan-orchestrator | runner (pull mode, agent) | job spec |
| `t.<tenant>.sarif.uploaded` | runner | findings-ingestor | object key, analyzer, scan id |
| `t.<tenant>.findings.updated` | findings-ingestor | policy-engine, triage-worker | scan id, new/fixed IDs |
| `t.<tenant>.scan.completed` | scan-orchestrator | scm-notifier, report-service | scan id, status |
| `t.<tenant>.fix.requested` | platform-api | autofix-worker | finding id |

JetStream streams use `WorkQueue` retention with `max_deliver = 5` and a dead-letter subject `t.<tenant>.dlq`.
