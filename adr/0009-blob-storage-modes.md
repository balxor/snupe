# ADR-0009: Blob Storage Modes (Ephemeral Now, DCloud Object Storage Later)

- Status: Accepted
- Date: 2026-11-30

## Context

The first draft used an S3-compatible object store (MinIO or Ceph RGW) for SARIF files, reports, SBOMs, Joern CPG caches, rule bundles, model weights and database backups. MinIO is AGPL-3.0 and is not allowed as a shipped component (`THIRD_PARTY_NOTICES.md`). The current deployment runs without a durable object store. The long-term production deployment will use DCloud object storage (S3-compatible).

## Decision

All blob access goes through one internal interface, `pkg/blobstore`, with two drivers selected by `SNUPE_BLOBSTORE_MODE`:

| Data | `ephemeral` (current) | `dcloud` (target production) |
|------|-----------------------|------------------------------|
| Runner workspace | Pod `emptyDir` | Pod `emptyDir` |
| SARIF from runners | Streamed to `findings-ingestor` over the API, held in a per-pod `emptyDir` until ingest commits, then deleted | Stored in DCloud bucket, 1 year |
| SARIF from CI CLI and customer agent | Direct upload to `platform-api` (max 200 MB, streamed) | Pre-signed URL to DCloud bucket |
| Files referenced by results (fingerprinting) | Uploaded with the SARIF in the same stream | Stored next to SARIF |
| Joern CPG cache | Not cached; rebuilt per nightly scan | DCloud bucket, 14 days |
| Reports (PDF, CSV, SARIF export) | Generated on request, streamed, not stored | Generated and stored, 1 year |
| SBOM (CycloneDX) | PostgreSQL `sbom` table (JSONB) | PostgreSQL plus copy in bucket |
| Rule bundles | OCI artifacts in the internal registry, signed with cosign | Same |
| Model weights (Phase 2) | OCI artifacts in the internal registry | Same |
| PostgreSQL data | PersistentVolume (not ephemeral) | PersistentVolume |
| PostgreSQL backups (WAL, base backups) | Volume snapshot of a separate backup PVC `[VERIFY: CSI snapshot support]` | DCloud bucket, second site |

The data of record (tenants, projects, scans, findings, events, audit log, policies, SBOM) is always in PostgreSQL. Blob storage only holds raw inputs, caches, exports and backups.

## Consequences

- MinIO and Ceph are not shipped. Local development tests the `dcloud` driver against SeaweedFS (Apache-2.0) in the `s3` compose profile. MinIO was the first choice but stopped publishing container images in October 2025 (amended 2026-12-15).
- In `ephemeral` mode raw SARIF is not retained. Audits rely on normalized findings, `finding_event` and `audit_log`.
- In `ephemeral` mode there is no off-site backup. A node or storage failure on the backup volume can lose data since the last snapshot. This mode is acceptable only while the deployment holds no customer data that requires the RPO in `backup-and-dr.md`. Switching to `dcloud` is required before onboarding customer repositories under contract.
- Switching modes is a configuration change plus a migration job that starts writing new blobs to the bucket. No backfill is needed for ephemeral data.
- Every service that reads or writes blobs uses `pkg/blobstore`; direct S3 SDK calls outside the package are blocked by a guard rule.
