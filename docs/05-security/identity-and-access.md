# Identity and Access

Decision record: [ADR-0011](../../adr/0011-rbac-and-soc-access.md).

## Users

- Authentication through OIDC (Keycloak bundled, or customer IdP) and SAML 2.0.
- MFA enforced at the IdP; the platform checks the `amr` claim when the tenant requires MFA. MFA is always required for platform roles.
- Group-to-role mapping per tenant (`idp_group` to role and scope).
- SCIM 2.0 provisioning endpoint for user lifecycle.
- DTrust staff with platform roles authenticate against the DTrust IdP, never a customer IdP.

## Authorization model

- An assignment is `(principal, role, scope)`.
  - Principal: user, IdP group or service account.
  - Scope: `platform`, `tenant:<id>` or `project:<id>`.
- A role is a fixed set of permissions named `resource:action`. Roles cannot be edited by tenants.
- Default deny. A permission applies only inside the scope of the assignment.
- Enforcement: the API checks the permission of every operation (table `operationId` to permission), and PostgreSQL Row-Level Security limits rows to the session's tenant scope.

## Tenant roles

| Role | Intended for | Assignable scope |
|------|--------------|------------------|
| `viewer` | Management, stakeholders | Tenant or project |
| `developer` | Customer development teams | Project |
| `analyst` | Customer security analysts | Tenant or project |
| `risk_owner` | Application risk owner | Project |
| `tenant_admin` | Customer administrator | Tenant |

## Platform roles (DTrust only)

| Role | Purpose | Tenant data access |
|------|---------|--------------------|
| `platform_admin` | Tenants, quotas, platform settings | Metadata only |
| `rule_author` | Write and promote rule packs | None |
| `sre` | Operations, metrics, logs without code | None |
| `support` | Break-glass troubleshooting | One tenant, time-boxed, approved by a second `platform_admin` |
| `soc_analyst` | DTrust SOC triage across tenants | Analyst permissions in tenants with SOC access enabled and on the analyst's list |

## Permission matrix (tenant scope)

✓ allowed · P only in assigned projects · – not allowed

| Permission | viewer | developer | analyst | risk_owner | tenant_admin | soc_analyst |
|------------|:-:|:-:|:-:|:-:|:-:|:-:|
| `finding:read` (dashboard, findings) | ✓ | P | ✓ | P | ✓ | ✓ |
| `finding:read_code` (snippets, code flow) | – | P | ✓ | P | – | ✓ |
| `scan:run` | – | P | ✓ | – | ✓ | ✓ |
| `fix:request` (Phase 2) | – | P | ✓ | – | – | ✓ |
| `finding:triage` (`confirmed`, `false_positive`) | – | – | ✓ | – | – | ✓ |
| `finding:accept_risk` | – | – | – | P | – | – |
| `suppression:write` | – | – | ✓ | – | ✓ | ✓ |
| `project:configure` | – | – | – | – | ✓ | – |
| `policy:write` | – | – | – | – | ✓ | – |
| `integration:manage` (SCM, IdP, agents, API tokens) | – | – | – | – | ✓ | – |
| `user:manage` (users, roles) | – | – | – | – | ✓ | – |
| `llm:configure` (LLM features, logic review) | – | – | – | – | ✓ | – |
| `tenant:configure` (organisation, SLA, retention, notifications, SOC access) | – | – | – | – | ✓ | – |
| `audit:read` | – | – | – | – | ✓ | – |
| `report:export` | ✓ | P | ✓ | P | ✓ | ✓ |

## Separation of duties

1. `tenant_admin` does not get `finding:read_code` or `finding:triage` unless also assigned `analyst`.
2. The user who set a finding to `confirmed` cannot set it to `accepted_risk`.
3. A tenant keeps at least one active `tenant_admin`; removing the last one is refused.
4. Rules marked mandatory at tenant level cannot be disabled per project, including through `.sast.yml`.
5. Role changes and impactful actions are written to the audit log and confirmed in a modal first (UI-36, UI-37).

## DTrust SOC access

- The tenant setting **Layanan SOC DTrust** (`soc_access_enabled`, default off) allows `soc_analyst` access. Only `tenant_admin` can change it.
- A `soc_analyst` assignment carries a tenant list: `all` or explicit tenant IDs. Effective tenants = list ∩ tenants with SOC access enabled.
- The API sets `app.soc_tenants` for these sessions; RLS allows rows of those tenants only. Normal sessions set `app.tenant_id` only.
- The SOC work queue shows findings from all effective tenants, with the tenant name on every row.
- Controls: MFA, 8-hour sessions, SOC network IP allowlist, every action recorded in the tenant's audit log with role `soc_analyst`.

## Break-glass access

- `support` request with ticket reference, approved by a second `platform_admin`.
- Time-boxed (max 4 hours), logged, and reported to the tenant admin.

## Machine identities

| Identity | Mechanism | Permissions | Lifetime |
|----------|-----------|-------------|----------|
| Service to service | Mesh mTLS (SPIFFE IDs) | Per service policy | Hours, auto-rotated |
| Service to PostgreSQL | OpenBao database secrets engine | `snupe_app` role (tenant services), `snupe_platform` (platform console only) | 1 hour |
| Runner to SCM | Per-job token minted from GitHub App or GitLab token | Read repository | 15 minutes |
| Runner to blob storage | Pre-signed URL (`dcloud` mode) or API stream (`ephemeral`) | Upload one SARIF | 30 minutes |
| CI CLI to API | Project-scoped API token, hashed at rest (Argon2id) | `scan:run`, `finding:read` | Until revoked, max 1 year |
| Customer-side agent | OpenBao PKI certificate (mTLS) | `job:pull`, `sarif:upload` for its tenant | 30 days |
| SCM webhook | Signature (HMAC) | `scan:request` | n/a |

## API tokens

Format: `sast_<env>_<base62 random 32 bytes>`. Prefix allows secret scanners to detect leaks. Tokens store permissions and project list. Tokens never carry triage, configuration or user permissions.
