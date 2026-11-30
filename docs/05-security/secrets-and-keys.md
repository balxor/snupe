# Secrets, Keys and Source Code Handling

## Secrets

- OpenBao in HA mode with integrated storage (Raft).
- Kubernetes workloads authenticate through the OpenBao Kubernetes auth method.
- Secrets injected by External Secrets Operator (OpenBao provider) into Kubernetes Secrets, or read at runtime by services.
- SCM app private keys and webhook secrets stored per tenant integration under `kv/tenants/<t>/scm/<integration>`.

## Encryption keys

| Data | Key | Rotation |
|------|-----|----------|
| Object storage (tenant prefixes) | Per-tenant key in OpenBao Transit, SSE-KMS through the object store KMS integration [VERIFY: OpenBao Transit support in the chosen object store] | 90 days |
| PostgreSQL columns with code (snippets, RAG chunks) | Per-tenant data key, envelope encryption via OpenBao Transit | 90 days |
| Disk encryption | Node-level (LUKS) or storage-layer encryption | Per infrastructure policy |
| Backups | Separate backup key | 1 year |

Tenant offboarding destroys the tenant key in OpenBao Transit, which renders remaining encrypted tenant data unreadable (crypto-shredding), followed by physical deletion.

## Source code handling

| Stage | Where code exists | Removal |
|-------|-------------------|---------|
| Clone | Runner `emptyDir` | Pod termination, `ttlSecondsAfterFinished: 300` |
| Findings | Snippet of ±2 lines per finding, encrypted | With finding retention |
| Joern CPG cache | Object storage, encrypted | 14 days |
| RAG index (P2) | pgvector chunks, encrypted | 30 days after commit is no longer tracked |
| Autofix sandbox (P2) | Sandbox `emptyDir` | Pod termination |
| LLM inference (P2) | GPU memory, request only | Not persisted; vLLM request logging disabled |

NFR-006 is verified by a nightly job that lists runner pods older than 15 minutes after completion and leftover workspace volumes.
