# Deployment Topology

```mermaid
flowchart TB
    subgraph Cluster["Kubernetes cluster"]
        subgraph ns-platform["ns: sast-platform"]
            GW[Envoy Gateway]
            SVC[Core services]
        end
        subgraph ns-data["ns: sast-data"]
            PG[(CloudNativePG<br/>3 instances)]
            NATS[[NATS JetStream<br/>3 nodes]]
            MINIO[(Blob store: ephemeral or DCloud S3)]
            BAO[OpenBao HA]
        end
        subgraph ns-runners["ns: sast-run-<tenant> (one per tenant)"]
            JOBS[Runner Jobs]
        end
        subgraph ns-llm["ns: sast-llm (Phase 2)"]
            VLLM[vLLM]
            TEI[TEI embeddings]
        end
        subgraph ns-obs["ns: observability"]
            PROM[Prometheus]
            LOKI[Loki]
            TEMPO[Tempo]
            GRAF[Grafana]
        end
    end
    GW --> SVC --> PG & NATS & MINIO & BAO
    SVC --> JOBS
    SVC --> VLLM
```

## Node pools

| Pool | Purpose | Example size | Taint |
|------|---------|--------------|-------|
| `system` | Core services, gateway, observability | 3 x (8 vCPU, 32 GB) | none |
| `data` | PostgreSQL, NATS, object storage | 3 x (16 vCPU, 64 GB, NVMe) | `role=data:NoSchedule` |
| `runner` | Scan jobs | Autoscaled 2 to 30 x (16 vCPU, 64 GB) | `role=runner:NoSchedule` |
| `gpu` (P2) | vLLM, TEI | 1 to 4 x (2 x 80 GB GPU) | `nvidia.com/gpu:NoSchedule` |
| `sandbox` (P2) | Autofix builds, gVisor | 2 to 10 x (16 vCPU, 64 GB) | `role=sandbox:NoSchedule` |

## Environments

| Environment | Purpose | Data |
|-------------|---------|------|
| `dev` | Feature testing | Synthetic repos |
| `staging` | Release candidate, isolation tests, load tests | Synthetic tenants, reference repos |
| `prod` | Production | Customer data |
| `airgap-template` | Packaged release for disconnected sites | None |

## Air-gapped installation

Release bundle contents:

- Helm charts and values for all components.
- OCI image archive (`images.tar.zst`), signed with cosign.
- Rule bundle and Trivy vulnerability database snapshot.
- Model weights (Phase 2) with SHA-256 manifest.
- Install script using `zarf` or `hauler` `[VERIFY: pick one]`.

Trivy DB and rule bundles are updated by importing a signed delta bundle.
