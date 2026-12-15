# settings: Pengaturan

- Task: T-1.5.08 (tenant settings), T-1.7.07 (platform console and SOC queue)
- Route: `/pengaturan/<bagian>`, project settings at `/project/<id>/pengaturan`
- Persona: tenant_admin; project settings also editable by tenant_admin only
- Requirements: FR-016, FR-017
- Access model: [identity-and-access.md](../../05-security/identity-and-access.md), ADR-0011

## Levels

| Level | Where | Owner |
|-------|-------|-------|
| Platform | Separate operator console | DTrust (`platform_admin`, `rule_author`) |
| Tenant | Side nav item Pengaturan | `tenant_admin` |
| Project | Tab Pengaturan on the project page | `tenant_admin` |

## Tenant settings (Pengaturan)

Left list of sections (second navigation level), content on the right. Each section saves on its own; impactful changes open a confirmation modal.

| Section (label) | Content | Permission | Source |
|-----------------|---------|------------|--------|
| Organisasi | Tenant name, time zone (default Asia/Jakarta), date format; deployment class read only | `tenant:configure` | multi-tenancy.md |
| Pengguna dan akses | Users, IdP group to role mapping, project-scoped assignments, SCIM status, MFA requirement, break-glass history | `user:manage` | identity-and-access.md |
| Identity provider | OIDC/SAML configuration, test sign-in, client secret rotation | `integration:manage` | identity-and-access.md |
| Integrasi SCM | GitHub App, GitLab token, Bitbucket; connection status, webhook secret rotation, connected repositories | `integration:manage` | ci-scm-integration.md |
| Scan agent | Register agent, certificate expiry, online status, revoke | `integration:manage` | scan-runners.md |
| API token | Create and revoke, permissions, projects, expiry (max 1 year) | `integration:manage` | identity-and-access.md |
| Policy dan gate | Default Rego policy, partial scan rule, failing severities | `policy:write` | component-view.md |
| Rule pack | Default channel, rules disabled tenant-wide, mandatory rules | `policy:write` | rule-management.md |
| SLA dan retensi | SLA per severity, max accepted-risk duration, finding retention | `tenant:configure` | triage-workflow.md |
| Notifikasi | Email, webhook, SLA breach alerts, weekly summary | `tenant:configure` | triage-workflow.md |
| Integrasi lain | Jira, SIEM (syslog over TLS) | `integration:manage` | system-context.md |
| Layanan SOC DTrust | Enable or disable SOC access, list of SOC actions (from audit log) | `tenant:configure` | ADR-0011 |
| Fitur LLM | Enable or disable, auto-close and threshold, code context mode, debug capture | `llm:configure` | triage-assistant.md, rag-context.md |
| Logic review | Enable or disable, invariants per domain, schedule, budget per module | `llm:configure` | logic-review.md |
| Kuota dan penggunaan | Read only: concurrent scans, runner CPU, LLM tokens per function | `tenant:configure` | multi-tenancy.md |
| Audit log | View, filter, export; hash chain status | `audit:read` | data-model.md |
| Data dan keamanan | Key rotation schedule, full tenant data export, tenant closure request (danger modal, needs DTrust approval) | `tenant:configure` | secrets-and-keys.md |

Sections the user has no permission for are hidden, not disabled.

## Project settings (tab Pengaturan)

| Field | Notes |
|-------|-------|
| Repository URL, default branch | Branch change triggers a full scan |
| Tags | `critical`, `pii`, `internet_facing` |
| Scan mode | central, agent, ci |
| Full scan schedule | Cron-style presets: harian, mingguan, custom |
| Path exclusions | Globs such as `tests/**`, `vendor/**` |
| Disabled rules | Mandatory rules cannot be disabled (shown locked) |
| Policy override | Optional, else tenant default |
| Rule pack channel | stable or canary |
| Notifications | Recipients for this project |
| Role assignments | developer, analyst, risk_owner, viewer for this project |

## Platform console (DTrust)

| Section | Content | Role |
|---------|---------|------|
| Tenant | Onboarding, deployment class, quotas, closure approval | `platform_admin` |
| Rule pack | Canary to stable promotion, regression results | `rule_author` |
| Model LLM | Enable a model version after it passes evaluation | `platform_admin` |
| Storage | Blob mode per deployment (`ephemeral`, `dcloud`) | `platform_admin` |
| Break-glass | Requests, approvals, active sessions | `platform_admin` |
| SOC | Analyst assignments (tenant lists), SOC work queue across tenants | `platform_admin`, `soc_analyst` |
| Kesehatan sistem | Links to dashboards and alerts | `sre` |

## States

| State | Behaviour |
|-------|-----------|
| Loading | Skeleton per section |
| Unsaved changes | Inline notification with Simpan and Batal; leaving asks for confirmation |
| Validation error | Inline at the field, on blur |
| Integration failure | Inline error with the provider message and Coba lagi |
| No permission | Section hidden from the list |
