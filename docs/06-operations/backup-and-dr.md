# Backup and Disaster Recovery

## Objectives

| Data | RPO | RTO |
|------|-----|-----|
| PostgreSQL (findings, audit, config) | 5 minutes | 4 hours |
| Object storage (SARIF, reports, SBOM) | 24 hours | 8 hours |
| OpenBao | 1 hour | 2 hours |
| NATS JetStream | Not backed up; in-flight jobs re-triggered from scan state | 1 hour |
| RAG index (P2) | Not backed up; rebuilt | 24 hours |
| Model weights (P2) | Copy in secondary site | 4 hours |

## Mechanisms

- PostgreSQL: CloudNativePG continuous WAL archiving to object storage in a second site; daily base backups; 35-day retention.
- Object storage: bucket replication to second site.
- OpenBao: Raft snapshots every hour, encrypted, copied to second site.
- Cluster state: everything in Git (`sast-deploy`); cluster rebuilt by Argo CD.

## Restore test

Quarterly, in an isolated environment:

1. Rebuild cluster from `sast-deploy`.
2. Restore OpenBao snapshot, unseal.
3. Restore PostgreSQL to a point in time.
4. Verify row counts, audit log hash chain, and a sample of findings against SARIF in object storage.
5. Run a scan end to end.

Record results and measured RTO in the DR log.
