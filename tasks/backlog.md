# Backlog

Phase 1 tasks. Phase 2 tasks are added when Phase 1 reaches M1.7 (see `docs/07-roadmap/phase-plan.md`).

## M1.1 Foundation

| ID | Title | Requirements | Depends on | Status |
|----|-------|--------------|------------|--------|
| T-1.1.01 | Repo scaffold, `scripts/bootstrap.sh`, verify scripts | n/a | none | done |
| T-1.1.02 | Local stack (`deploy/local/compose.yaml`) | NFR-009 | T-1.1.01 | done |
| T-1.1.03 | NATS JetStream streams and accounts | NFR-003, NFR-005 | T-1.1.02 | done |
| T-1.1.04 | DB baseline migration from `specs/db/schema.sql` with RLS test | NFR-005, NFR-008 | T-1.1.02 | done |
| T-1.1.05 | CI pipeline (lint, test, contract, scan-self) | n/a | T-1.1.01 | done |
| T-1.1.06 | Internal guard rules (no external LLM, no tenant from request) | ADR-0004, NFR-005 | T-1.1.05 | done |
| T-1.1.07 | Helm chart skeleton and `kubeconform` check | NFR-009 | T-1.1.01 | done |
| T-1.1.08 | Shared Go package: config, slog, OpenTelemetry, metrics, tenant context | NFR-005 | T-1.1.01 | done |
| T-1.1.09 | `pkg/blobstore` with `ephemeral` and `dcloud` drivers, guard rule against direct S3 SDK use | ADR-0009, NFR-005 | T-1.1.08 | review |

## M1.2 Scan pipeline

| ID | Title | Requirements | Depends on | Status |
|----|-------|--------------|------------|--------|
| T-1.2.01 | webhook-receiver: GitHub signature validation and event publish | FR-001 | T-1.1.03, T-1.1.08 | todo |
| T-1.2.02 | webhook-receiver: GitLab token validation and event publish | FR-001 | T-1.2.01 | todo |
| T-1.2.03 | scan-orchestrator: scan planner (language detection, profile) | FR-003 | T-1.1.03, T-1.1.04 | todo |
| T-1.2.04 | scan-orchestrator: Kubernetes job dispatcher and watcher | FR-003, NFR-004 | T-1.2.03 | todo |
| T-1.2.05 | findings-ingestor: SARIF parser, validation, examples | FR-004 | T-1.1.03, T-1.1.04 | todo |
| T-1.2.06 | findings-ingestor: normalizer (paths, rule map, severity, CWE) | FR-004, FR-013 | T-1.2.05 | todo |
| T-1.2.07 | findings-ingestor: fingerprinter with enclosing symbol | FR-005 | T-1.2.06 | todo |
| T-1.2.08 | findings-ingestor: deduplicator and lifecycle matcher | FR-005, FR-006 | T-1.2.07 | todo |
| T-1.2.09 | runner-base entrypoint (clone, run, upload, cleanup, exit codes) | NFR-006 | T-1.1.08 | todo |
| T-1.2.10 | runner-opengrep image and adapter | FR-003, NFR-002 | T-1.2.09 | todo |
| T-1.2.11 | platform-api: auth middleware (OIDC, RBAC, tenant context) | NFR-005, NFR-007 | T-1.1.04, T-1.1.08 | todo |
| T-1.2.12 | platform-api: projects and scans endpoints | FR-014 | T-1.2.11 | todo |
| T-1.2.13 | platform-api: findings endpoints and state change with audit | FR-009, NFR-008 | T-1.2.12, T-1.2.08 | todo |

## M1.3 SCM integration and gates

| ID | Title | Requirements | Depends on | Status |
|----|-------|--------------|------------|--------|
| T-1.3.01 | policy-engine: embedded OPA, default policy, `partial` handling | FR-008 | T-1.2.08 | refine |
| T-1.3.02 | scm-notifier: GitHub Checks API annotations and summary | FR-007, FR-008 | T-1.3.01 | refine |
| T-1.3.03 | scm-notifier: GitLab discussions and commit status | FR-007, FR-008 | T-1.3.01 | refine |
| T-1.3.04 | scm-notifier: rate limiting and retry | FR-007 | T-1.3.02 | refine |
| T-1.3.05 | sast-cli: CI mode (local run, SARIF upload, wait for gate) | FR-001 | T-1.2.12 | refine |
| T-1.3.06 | End-to-end test with fake GitHub and GitLab servers | NFR-001 | T-1.3.02, T-1.3.03 | refine |

## M1.4 Rules v1

| ID | Title | Requirements | Depends on | Status |
|----|-------|--------------|------------|--------|
| T-1.4.01 | Fixture vulnerable repos per language | EC1-01 | T-1.1.01 | refine |
| T-1.4.02 | Framework source/sink/sanitizer libraries | EC1-02 | T-1.4.01 | refine |
| T-1.4.03 | Rule pack: Java and Kotlin | EC1-02 | T-1.4.02 | refine |
| T-1.4.04 | Rule pack: JavaScript and TypeScript | EC1-02 | T-1.4.02 | refine |
| T-1.4.05 | Rule pack: Python | EC1-02 | T-1.4.02 | refine |
| T-1.4.06 | Rule pack: Go | EC1-02 | T-1.4.02 | refine |
| T-1.4.07 | Rule pack: PHP | EC1-02 | T-1.4.02 | refine |
| T-1.4.08 | Rule pack: C# | EC1-02 | T-1.4.02 | refine |
| T-1.4.09 | Rule pack: PII data-flow rules | FR-013 | T-1.4.02 | refine |
| T-1.4.10 | Rule CI, regression script, bundle build and cosign signing | FR-010 | T-1.1.05 | refine |
| T-1.4.11 | rule-registry service and channels | FR-010 | T-1.4.10 | refine |
| T-1.4.12 | OWASP Benchmark nightly job | EC1-03 | T-1.4.03 | refine |

## M1.5 Triage UI and reports

| ID | Title | Requirements | Depends on | Status |
|----|-------|--------------|------------|--------|
| T-1.5.00 | Carbon theme, tokens, UI shell and UI checks | ADR-0007 | T-1.1.01 | todo |
| T-1.5.01 | Web UI OIDC login | FR-014 | T-1.2.11, T-1.5.00 | refine |
| T-1.5.02 | Findings list with filters | FR-009 | T-1.5.01, T-1.2.13 | refine |
| T-1.5.03 | Finding detail with code flow view | FR-009 | T-1.5.02 | refine |
| T-1.5.04 | Triage actions and history | FR-009 | T-1.5.03 | refine |
| T-1.5.05 | Suppression management | FR-011 | T-1.5.04 | refine |
| T-1.5.06 | report-service: SARIF, CSV, PDF export | FR-012 | T-1.2.13 | refine |
| T-1.5.07 | SLA tracking and breach events | FR-009 | T-1.2.13 | refine |
| T-1.5.08 | Tenant and project settings screens | FR-016 | T-1.5.01, T-1.2.11 | refine |

## M1.6 Additional analyzers

| ID | Title | Requirements | Depends on | Status |
|----|-------|--------------|------------|--------|
| T-1.6.01 | runner-gitleaks | FR-004 | T-1.2.09 | refine |
| T-1.6.02 | runner-trivy with CycloneDX SBOM | FR-004 | T-1.2.09 | refine |
| T-1.6.03 | runner-joern with CPG cache and SARIF converter | FR-004 | T-1.2.09 | refine |
| T-1.6.04 | runners: gosec, bandit, spotbugs | FR-004 | T-1.2.09 | refine |
| T-1.6.05 | Cross-analyzer deduplication tests | FR-006 | T-1.6.03, T-1.2.08 | refine |

## M1.7 Hardening

| ID | Title | Requirements | Depends on | Status |
|----|-------|--------------|------------|--------|
| T-1.7.01 | Tenant isolation test suite | NFR-005, EC1-05 | T-1.2.13 | refine |
| T-1.7.02 | Load test (k6) for NFR-001 to NFR-003 | NFR-001..003 | T-1.3.06 | refine |
| T-1.7.03 | Customer-side agent and agent-gateway | A-04 | T-1.2.04 | refine |
| T-1.7.04 | Bitbucket integration (beta) | FR-001, FR-007 | T-1.3.04 | refine |
| T-1.7.05 | Air-gap release bundle | NFR-009 | T-1.1.07 | refine |
| T-1.7.06 | Automated restore test | backup-and-dr.md | T-1.1.04 | refine |
| T-1.7.07 | Platform console and SOC work queue across tenants | FR-017 | T-1.5.08 | refine |
