# Observability

## Stack

| Signal | Tool | Retention |
|--------|------|-----------|
| Metrics | Prometheus (with Thanos or Mimir for long-term) | 15 days local, 13 months long-term |
| Logs | Loki, JSON logs with `tenant_id`, `scan_id`, `trace_id` | 30 days |
| Traces | OpenTelemetry SDK to Tempo | 7 days |
| GPU | DCGM exporter | 15 days |
| Dashboards and alerts | Grafana, Alertmanager | n/a |

Source code and LLM prompts are never written to logs. LLM requests are logged as input hash plus metadata (FR-106); full prompts go to an encrypted, tenant-scoped audit bucket only when the tenant enables debug capture.

## Service level objectives

| SLI | SLO | Window |
|-----|-----|--------|
| API availability (non-5xx share of requests) | 99.5% | 30 days |
| MR scan latency, webhook to MR comment, p95 | under 5 min | 7 days |
| Scan success rate (completed or partial, excluding customer errors) | 99% | 7 days |
| Ingest lag (`sarif.uploaded` to `findings.updated`), p95 | under 60 s | 7 days |
| Triage verdict latency, p95 (P2) | under 30 s | 7 days |

Alerts use multi-window burn rate (1 h and 6 h windows).

## Key metrics

| Metric | Type | Labels |
|--------|------|--------|
| `sast_scan_duration_seconds` | histogram | tenant, analyzer, scan_type |
| `sast_scan_total` | counter | tenant, analyzer, status |
| `sast_findings_ingested_total` | counter | tenant, severity, rule_pack |
| `sast_queue_pending` | gauge | stream, consumer |
| `sast_scm_api_errors_total` | counter | scm, status_code |
| `sast_llm_request_seconds` | histogram | model, function |
| `sast_llm_tokens_total` | counter | tenant, function, model, direction |
| `sast_llm_verdict_total` | counter | model, verdict |
| `sast_llm_verdict_rejected_total` | counter | model, verdict |
| `sast_llm_gpu_seconds_total` | counter | tenant, function, model |
| `sast_llm_cache_requests_total` | counter | tenant, function, result |
| `sast_llm_retrieval_chunks` | histogram | function, retrieval_version |

## LLM request tracing (Phase 2)

Each LLM call is one OpenTelemetry span `llm.call` under the finding's trace, with child spans `rag.retrieve` and `llm.generate`. Span attributes carry IDs and versions only, never code or prompt text:

| Attribute | Example |
|-----------|---------|
| `snupe.function` | `triage` |
| `snupe.prompt_version` | `triage/v3` |
| `snupe.retrieval_version` | `retrieval/v3` |
| `snupe.model` | `coder-medium@sha256:...` |
| `snupe.chunk_ids` | list of chunk IDs |
| `snupe.cache_hit` | `false` |
| `gen_ai.usage.input_tokens`, `gen_ai.usage.output_tokens` | `6120`, `410` |

The full record (including output) is the `llm_call` row in PostgreSQL ([data-model.md](../01-architecture/data-model.md)); the span links to it by `llm_call.id`.

## LLM evaluation harness (Phase 2)

Evaluation method (ADR-0010):

- Differential grading where a fix exists: a case passes when the fixed and unfixed revisions behave differently on the model's input or patch. Used for autofix validation and logic review.
- Memorization probe: each model is asked about public cases without source; results are reported for recalled and not-recalled cases separately, and gates use the not-recalled subset.
- Informed and blind results are reported separately where the task allows hints.

- Evaluation set: analyst-labelled findings, frozen per quarter, split by language.
- Runs on every change of model, prompt version or context builder.
- Reports precision, recall and F1 per verdict class, calibration error, autofix pass rate, injection suite result.
- A change ships only if precision on `false_positive` does not drop by more than 0.02 and the injection suite passes.
