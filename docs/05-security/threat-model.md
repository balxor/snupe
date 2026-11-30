# Threat Model (STRIDE)

Scope: platform components in [container-view.md](../01-architecture/container-view.md). LLM-specific threats are in [llm-security.md](../03-phase-2-llm-features/llm-security.md).

| Component | S | T | R | I | D | E |
|-----------|---|---|---|---|---|---|
| webhook-receiver | Forged webhook: HMAC check, replay window 5 min by delivery ID | Payload tampering: HMAC | Delivery IDs logged | None stored beyond event | Flood: rate limit per installation, 202 then queue | n/a |
| platform-api | Token theft: OIDC, short-lived access tokens (15 min), refresh rotation | Request tampering: TLS, input validation | Audit log per mutation | IDOR across tenants: RLS plus tenant from token only | Rate limit per user and token | RBAC checks in handler and RLS |
| scan runner | Malicious repo impersonating config: platform config only from DB, never from repo | Analyzer binary tampering: signed images, admission policy (Kyverno verifyImages) | Job logs retained | Code exfiltration: egress denied after clone, no SA token | Zip bombs, huge repos: size limits, `activeDeadlineSeconds` | Container escape: non-root, seccomp, no capabilities; gVisor optional |
| findings-ingestor | Fake SARIF upload: pre-signed URL bound to job ID; job ID checked | SARIF modification: object checksum verified | Ingest events logged | n/a | Oversized SARIF: 200 MB cap, streaming parser | n/a |
| rule-registry | Fake rule bundle: cosign signature verified by runner | Bundle tampering: digest pinned per scan | Publishing logged with author | n/a | n/a | Rule author role separate from tenant roles |
| PostgreSQL | Credential theft: OpenBao dynamic credentials, 1 h TTL | n/a | `pgaudit` for DDL and role changes | Per-tenant RLS, encryption at rest | Connection limits via PgBouncer | App role has no DDL rights |
| customer agent | Stolen agent cert: short TTL, revocation via OpenBao CRL | mTLS | Agent actions logged | Agent sees only its tenant jobs | n/a | Agent runs non-root |

## Malicious repository content

Repositories are untrusted. Controls:

- Analyzers never execute repository code. Build steps run only in Phase 2 autofix sandbox.
- Repository-level config files (`.sast.yml`) may only narrow scope (exclude paths); they cannot disable rules marked `mandatory` by the tenant policy.
- Symlinks pointing outside the workspace are removed before scanning.
