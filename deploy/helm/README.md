# Helm charts

| Chart | Purpose |
|-------|---------|
| `snupe` | Umbrella chart: namespaces, NetworkPolicies, one subchart per Phase 1 core service under `snupe/charts/` |
| `snupe-lib` | Library chart: ServiceAccount, Deployment and Service template shared by the service charts |

PostgreSQL (CloudNativePG), NATS, OpenBao, the gateway and observability are installed by their own charts into the namespaces this chart creates.

## Values

| Key | Meaning |
|-----|---------|
| `global.image.registry` | Registry for all images (`registry.dtrust.local` by default; mirror for air-gapped sites) |
| `global.image.tag` | Tag for all services; empty means each chart's `appVersion` |
| `<service>.image.digest` | `sha256:<64 hex>`; when set the image is referenced by digest |
| `<service>.enabled` | Render the service or not |
| `global.namespaces.*` | Platform, data and gateway namespaces; `runnerTemplate` builds `sast-run-<tenant>` |
| `tenants[].key` | Tenants that get a runner namespace (DNS label, at most 42 characters) |
| `global.blobstore.mode` | `ephemeral` now, `dcloud` later (ADR-0009) |

## Guarantees checked by `make helm-check`

- `helm lint --strict` for the umbrella and every service chart.
- Rendered manifests valid for Kubernetes 1.29 (`kubeconform -strict`).
- Every container: `runAsNonRoot`, read-only root filesystem, no privilege escalation, all capabilities dropped, CPU and memory requests and limits. Namespaces are labelled for Pod Security `restricted`.
- Every namespace has a `default-deny` NetworkPolicy (ingress and egress), plus DNS egress and the Phase 1 flows of `docs/04-infrastructure/networking.md`.
- Digest pinning, tenant key format and missing limits are rejected at render time.

SCM clone egress (FQDN allowlist) and DCloud object storage egress come with the runner and blobstore work.
