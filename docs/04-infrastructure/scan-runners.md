# Scan Runners

## Lifecycle

1. Orchestrator creates a Kubernetes `Job` in `sast-run-<tenant>`.
2. Init container fetches a short-lived SCM token from `platform-api` (bound to job ID, TTL 15 minutes).
3. Runner clones with `--depth 50 --filter=blob:limit=5m` (full history only for Gitleaks history scans).
4. The init container clones into the shared workspace. The analyzer then runs in the main container, whose egress is limited to object storage. Because NetworkPolicy applies per pod, the clone step uses a separate `clone` Job when strict separation is required, and the analyzer pod gets no SCM egress at all.
5. SARIF uploaded with a pre-signed URL.
6. `emptyDir` workspace deleted when the pod terminates. `ttlSecondsAfterFinished: 300`.

## Pod spec essentials

```yaml
spec:
  activeDeadlineSeconds: 1800
  automountServiceAccountToken: false
  securityContext:
    runAsNonRoot: true
    runAsUser: 65532
    seccompProfile: {type: RuntimeDefault}
  containers:
    - name: analyzer
      securityContext:
        allowPrivilegeEscalation: false
        readOnlyRootFilesystem: true
        capabilities: {drop: ["ALL"]}
      resources:
        requests: {cpu: "2", memory: 4Gi}
        limits: {cpu: "4", memory: 8Gi}
      volumeMounts:
        - {name: workspace, mountPath: /workspace}
  volumes:
    - name: workspace
      emptyDir: {sizeLimit: 10Gi}
```

Joern jobs use `limits.memory: 32Gi` and `activeDeadlineSeconds: 7200`.

## Autoscaling

KEDA `ScaledJob` on the NATS consumer pending count per analyzer:

```yaml
triggers:
  - type: nats-jetstream
    metadata:
      stream: ANALYZER
      consumer: opengrep
      lagThreshold: "5"
maxReplicaCount: 200
```

Cluster Autoscaler or Karpenter adds `runner` nodes when pods are pending.

## Customer-side agent

- Single binary or Helm chart deployed in the customer network.
- Outbound gRPC stream to `agent-gateway` with mTLS; no inbound ports.
- Pulls jobs for its tenant only, runs the same runner images locally (Docker or Kubernetes), uploads SARIF.
- Agent certificate issued by OpenBao PKI, TTL 30 days, auto-renewed.
