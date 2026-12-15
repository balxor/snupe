# ADR-0011: Scoped RBAC and Cross-Tenant Access for the DTrust SOC

- Status: Accepted
- Date: 2026-12-15

## Context

The first draft listed roles in one table (`viewer`, `developer`, `analyst`, `risk_owner`, `tenant_admin`, `rule_author`) without scopes, separation of duties or a model for the DTrust SOC. In the managed service, SOC analysts triage findings for many customers. Logging in to each tenant separately makes a shared work queue impossible and spreads accounts across customer identity providers.

## Decision

1. **Assignments are (principal, role, scope).** Principal: user, IdP group or service account. Scope: `platform`, `tenant:<id>` or `project:<id>`. Roles are fixed bundles of `resource:action` permissions. Default deny.
2. **Tenant roles:** `viewer`, `developer`, `analyst`, `risk_owner`, `tenant_admin`. No separate auditor role; audit log access is part of `tenant_admin`.
3. **Platform roles (DTrust only):** `platform_admin`, `rule_author`, `sre`, `support`, `soc_analyst`.
4. **`soc_analyst`** has analyst permissions in every tenant that (a) has SOC access enabled by its `tenant_admin` (setting "Layanan SOC DTrust", default off) and (b) is in the analyst's tenant list (`all` or explicit IDs). It sees one work queue across those tenants. It cannot change any tenant configuration, policy, user or integration.
5. **Separation of duties:**
   - `tenant_admin` does not see code snippets or triage unless also assigned `analyst`.
   - The user who set a finding to `confirmed` cannot set the same finding to `accepted_risk`.
   - A tenant always keeps at least one active `tenant_admin`.
   - `support` (break-glass) needs approval from a second `platform_admin`, lasts at most 4 hours and is reported to the tenant.
   - Rules marked mandatory at tenant level cannot be disabled per project or by repository config.
6. **Enforcement in two layers:** permission check per API operation, and PostgreSQL Row-Level Security. For `soc_analyst` sessions the API sets `app.soc_tenants` to the allowed tenant IDs; RLS allows rows whose `tenant_id` is in that list. Other sessions use `app.tenant_id` only.
7. Every action by a platform role inside a tenant is written to that tenant's audit log, visible to its `tenant_admin`, with the platform role named.

## Consequences

- New table `role_assignment`, new tenant setting `soc_access_enabled`, RLS policy extended (see `specs/db/schema.sql`).
- The isolation test suite covers `soc_analyst`: no access to tenants with SOC access disabled or outside the analyst's list.
- Customers control SOC access through the tenant setting; contracts for managed triage require it on.
- A compromised `soc_analyst` account exposes several tenants. Mitigations: MFA required for platform roles, short sessions (8 hours), IP allowlist for the SOC network, per-tenant audit trail.
