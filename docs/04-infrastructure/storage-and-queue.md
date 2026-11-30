# Storage and Queue

## PostgreSQL

| Item | Value |
|------|-------|
| Operator | CloudNativePG |
| Version | PostgreSQL 16 |
| Topology | 1 primary, 2 synchronous-capable replicas (`synchronous_commit = remote_apply` for audit tables via `SET LOCAL`) |
| Extensions | `pgcrypto`, `pgvector` (P2), `pg_partman` |
| Partitioning | `finding_event` and `audit_log` partitioned monthly |
| Connection pooling | PgBouncer in transaction mode; `app.tenant_id` set with `SET LOCAL` inside each transaction |
| Backup | Barman to object storage, WAL archiving, daily base backup |

Migrations use `goose` (Go services) and run as a pre-upgrade Helm hook. Migrations must be backward compatible with the previous release (expand, migrate, contract).

## Object storage

| Prefix | Content | Retention |
|--------|---------|-----------|
| `tenants/<t>/scans/<s>/` | SARIF, analyzer logs | 1 year, then lifecycle delete |
| `tenants/<t>/sbom/` | CycloneDX SBOM | Tenant policy |
| `tenants/<t>/reports/` | Generated reports | 1 year |
| `tenants/<t>/cpg/` | Joern CPG cache | 14 days |
| `platform/rules/` | Signed rule bundles | Permanent |
| `platform/models/` (P2) | Model weights | Permanent, versioned |

Object Lock (compliance mode) on `tenants/<t>/reports/` when a tenant requires immutable reports.

## NATS JetStream

| Stream | Subjects | Retention | Replicas |
|--------|----------|-----------|----------|
| `SCAN` | `t.*.scan.>` | WorkQueue | 3 |
| `ANALYZER` | `t.*.analyzer.job` | WorkQueue | 3 |
| `INGEST` | `t.*.sarif.uploaded` | WorkQueue | 3 |
| `FINDINGS` | `t.*.findings.updated` | Interest | 3 |
| `LLM` (P2) | `t.*.fix.requested`, `t.*.triage.requested` | WorkQueue | 3 |
| `DLQ` | `t.*.dlq` | Limits, 14 days | 3 |

Consumers use explicit ack, `ack_wait` 10 minutes for ingest, `max_deliver` 5.
