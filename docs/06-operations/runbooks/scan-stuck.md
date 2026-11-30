# Runbook: Scan Stuck in `running`

**Alert:** `SastScanExceededDeadline` (scan running longer than plan deadline plus 10 minutes).

## Diagnose

```bash
kubectl -n sast-run-<tenant> get jobs -l sast.scan-id=<scan-id>
kubectl -n sast-run-<tenant> describe pod -l sast.scan-id=<scan-id>
kubectl -n sast-run-<tenant> logs -l sast.scan-id=<scan-id> --tail=200
```

| Symptom | Cause | Action |
|---------|-------|--------|
| Pod `Pending` | No runner capacity | Check autoscaler events; check tenant CPU quota |
| Pod `OOMKilled` | Repo too large for limits | Orchestrator retries with 2x memory; if repeated, set project override `runner.memory` |
| Exit code 20 | Clone failed | Check SCM token validity and SCM status |
| Job complete, scan still running | `sarif.uploaded` event lost or ingest failing | Check `INGEST` consumer lag and DLQ |

## Recover

```bash
sast-admin scan retry --scan-id <scan-id>
# or mark failed and notify SCM:
sast-admin scan fail --scan-id <scan-id> --reason "<text>"
```
