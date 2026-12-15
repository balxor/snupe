# Multi-Tenancy

## Isolation model

The platform uses a pooled control plane and isolated execution. Decision recorded in [ADR-0005](../../adr/0005-tenant-isolation-model.md).

| Layer | Isolation mechanism |
|-------|---------------------|
| API | Tenant ID taken from the signed token only, never from request parameters. `soc_analyst` sessions get a tenant list instead (ADR-0011) |
| Database | Row-Level Security on every tenant table; per-tenant schema for pgvector |
| Object storage | Prefix `tenants/<tenant_id>/`; IAM policy per service scoped by prefix; SSE with per-tenant key |
| Queue | Subject prefix `t.<tenant_id>.`; NATS accounts per tenant with per-account limits |
| Scan execution | One Kubernetes namespace per tenant for runner pods; NetworkPolicy deny-all except SCM egress and object storage |
| Encryption keys | Per-tenant data key in OpenBao Transit; key rotation every 90 days |
| LLM (Phase 2) | Shared inference pool, stateless requests; no prompt caching across tenants (`enable_prefix_caching` scoped by tenant, or disabled) |

## Dedicated tenant option

Tenants with a contractual requirement for dedicated infrastructure get:

- Dedicated node pool (taints and tolerations) for runners.
- Dedicated PostgreSQL database (same schema).
- Dedicated vLLM deployment in Phase 2.

The application code is the same. Routing is resolved from the tenant record (`tenant.deployment_class = pooled | dedicated`).

## Quotas

| Resource | Default limit per tenant |
|----------|--------------------------|
| Concurrent scans | 20 |
| Runner CPU | 40 vCPU |
| SARIF upload size | 200 MB per file |
| LLM requests (P2) | 2,000 per hour |
| Autofix jobs (P2) | 5 concurrent |

Quota breaches queue the work; they do not drop it.

## Isolation tests

A test suite runs on every release in a staging cluster with two synthetic tenants. It asserts that tenant A cannot:

1. Read tenant B findings through any API endpoint (fuzzed IDs).
2. Read tenant B objects with tenant A service credentials.
3. Subscribe to tenant B NATS subjects.
4. Reach tenant B runner pods over the network.
5. Retrieve tenant B code chunks through the RAG API (Phase 2).
6. As `soc_analyst`, read tenant B data when tenant B has SOC access disabled or is not on the analyst's list (ADR-0011).
