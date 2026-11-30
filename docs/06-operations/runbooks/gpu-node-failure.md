# Runbook: GPU Node Failure (Phase 2)

**Alert:** `SastLlmEndpointDown` or `DCGM_FI_DEV_XID_ERRORS > 0`.

## Impact

Triage, autofix and spec inference queue up. Phase 1 scanning and gates are not affected.

## Diagnose

```bash
kubectl -n sast-llm get pods -o wide
kubectl describe node <gpu-node>
kubectl -n gpu-operator logs -l app=nvidia-dcgm-exporter --tail=100
```

## Actions

1. Cordon the node: `kubectl cordon <gpu-node>`.
2. If XID errors indicate a hardware fault (for example XID 79, GPU fell off the bus), drain the node and open a hardware ticket.
3. If capacity drops below demand, set feature flag `llm.triage.full_scan = false` so only MR findings are triaged.
4. After replacement, confirm model checksum verification passed in vLLM startup logs before uncordoning.
