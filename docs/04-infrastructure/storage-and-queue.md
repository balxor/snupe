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

## Blob storage modes

Blob storage runs in one of two modes, set by `SNUPE_BLOBSTORE_MODE` ([ADR-0009](../../adr/0009-blob-storage-modes.md)):

| Mode | Use | Backend |
|------|-----|---------|
| `ephemeral` | Current deployment | Pod `emptyDir` and API streaming; SBOM in PostgreSQL; artifacts in the OCI registry |
| `dcloud` | Production with customer data | DCloud object storage (S3 API) with the prefixes below |

All services use `pkg/blobstore` (`blobstore.New`, `blobstore.Key`); the guard rule `internal.no-direct-s3` blocks S3 client libraries anywhere else. Keys are built from the tenant in the request context, and a store refuses keys of another tenant. The prefix table below applies to `dcloud` mode; `ephemeral` mode uses the same keys as paths under `SNUPE_BLOBSTORE_DIR` (pod `emptyDir`).

## Object storage (`dcloud` mode)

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
| `SCAN` | `t.*.scan.requested` | WorkQueue | 3 |
| `SCAN_EVENTS` | `t.*.scan.completed` | Interest | 3 |
| `ANALYZER` | `t.*.analyzer.job` | WorkQueue | 3 |
| `INGEST` | `t.*.sarif.uploaded` | WorkQueue | 3 |
| `FINDINGS` | `t.*.findings.updated` | Interest | 3 |
| `LLM` (P2) | `t.*.fix.requested`, `t.*.triage.requested` | WorkQueue | 3 |
| `DLQ` | `t.*.dlq` | Limits, 14 days | 3 |

A WorkQueue stream allows one consumer per subject. Events with more than one consumer (`scan.completed`, `findings.updated`) use Interest retention, so each consumer receives its own copy.

Consumers use explicit ack, `ack_wait` 10 minutes for ingest, `max_deliver` 5.
