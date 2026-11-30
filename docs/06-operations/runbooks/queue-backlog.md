# Runbook: Queue Backlog

**Alert:** `SastQueuePendingHigh` (`sast_queue_pending` above 500 for 10 minutes).

## Diagnose

```bash
nats consumer info ANALYZER opengrep
nats consumer info INGEST findings-ingestor
kubectl -n sast-platform get hpa,scaledjob
```

| Consumer | Typical cause | Action |
|----------|---------------|--------|
| `ANALYZER/*` | Runner pool at max, node scale-up slow | Raise `maxReplicaCount`, check node pool limits |
| `INGEST` | Ingestor slow on PostgreSQL | Check `pg_stat_activity`, lock waits, PgBouncer pool saturation |
| `FINDINGS` | scm-notifier rate limited | Check `sast_scm_api_errors_total{status_code="429"}`; backlog drains when limits reset |
| `LLM` (P2) | GPU saturated | Check DCGM utilisation; enable queue priority for MR triage over full-scan triage |

## DLQ

```bash
nats stream view DLQ --subject 't.<tenant>.dlq' --last 20
sast-admin dlq replay --tenant <tenant> --since 1h
```
