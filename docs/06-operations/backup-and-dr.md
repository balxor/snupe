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

## Mode dependency

The objectives above apply to `dcloud` blob mode. In `ephemeral` mode (ADR-0009) there is no off-site copy: PostgreSQL backups are volume snapshots of a separate backup PVC, raw SARIF and reports are not retained, and the PostgreSQL RPO equals the snapshot interval (default 1 hour). Switch to `dcloud` before onboarding customer repositories under contract.

## Mechanisms

- PostgreSQL (`dcloud`): CloudNativePG continuous WAL archiving to a DCloud bucket in a second site; daily base backups; 35-day retention.
- PostgreSQL (`ephemeral`): CSI volume snapshot of the backup PVC every hour, 7-day retention `[VERIFY: CSI snapshot support in the cluster]`.
- Object storage (`dcloud` only): DCloud bucket replication to second site.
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
