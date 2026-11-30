# ADR-0005: Pooled Control Plane with Isolated Execution

- Status: Accepted
- Date: 2026-11-30

## Context

Options considered:

1. Fully pooled: shared namespaces, shared database, logical separation only.
2. Pooled control plane, isolated execution: shared services and database with RLS; per-tenant runner namespaces, keys, storage prefixes and queue accounts.
3. Silo per tenant: full stack per tenant.

Option 1 runs untrusted repository code analysis for many tenants in one network space. Option 3 multiplies operating cost by tenant count.

## Decision

Use option 2 by default. Offer a dedicated deployment class (dedicated runner pool, database and LLM deployment) on the same code base for tenants that require it.

## Consequences

- RLS and tenant-scoped credentials become security-critical; the isolation test suite is a release gate.
- Per-tenant namespaces increase Kubernetes object count; namespace provisioning is automated by the platform API.
- The `deployment_class` field drives routing; code paths must not assume a shared database.
