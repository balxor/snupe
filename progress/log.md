# Progress Log

Append one entry per task attempt, newest at the bottom. Do not edit earlier entries.

## Entry format

```
### <YYYY-MM-DD> <task-id> <status>
- Agent: <harness> + <model>
- Branch / PR: <branch> / <url or none>
- Done: <what was completed, one line per AC>
- Open: <what is left, or none>
- Blocked by: <reason, or none>
- Notes for next agent: <decisions, gotchas, files to read first>
```

## Entries

### 2026-11-30 docs bootstrap done
- Agent: Claude (claude.ai)
- Branch / PR: docs/agent-dev-kit
- Done: architecture docs, AGENTS.md, engineering docs, agent docs, skills, specs, Phase 1 backlog, task files for M1.1 and M1.2
- Open: task files for M1.3 to M1.7 (status `refine` in backlog); Phase 2 backlog
- Blocked by: none
- Notes for next agent: start with T-1.1.01. Items marked `[VERIFY]` in docs need a licence or version check before use.

### 2026-12-14 T-1.1.01 review
- Agent: Claude (cloud workspace, Linux amd64)
- Branch / PR: pushed to main (no PR, by owner decision)
- Done: AC1 Go tools via `go install` (checksum database), Node contract tools via npm, Opengrep via release plus pinned checksum; AC2 idempotent stamp file; AC3 contract-test.sh for OpenAPI, AsyncAPI, JSON Schema with broken fixtures; AC4 integration-test.sh; AC5 rules-regression.sh usage; AC6 make generate no-op; AC7 make help; AC8 check-mcp-sync.sh in make lint. Acceptance script: tests/scripts/repo_scaffold_test.sh (20 of 20 pass, Opengrep skipped).
- Open: Opengrep download and checksum not tested (GitHub Releases blocked in this workspace); scripts/tool-checksums.txt has no Opengrep entry yet. First `make bootstrap` on a machine with GitHub access prints the checksum to verify and add.
- Blocked by: none
- Notes for next agent: contract test found and fixed unquoted comma values in specs/events/asyncapi.yaml (separate commit). Full bootstrap takes about 13 minutes on 2 cores because trivy is compiled from source.

### 2026-12-14 T-1.1.01 done
- Reviewed and accepted by owner.

### 2026-12-15 T-1.1.08 review
- Agent: Claude (cloud workspace, Linux amd64)
- Branch / PR: pushed to main (no PR, by owner decision)
- Done: module `pkg/platform` (added to go.work) with packages platform (slog JSON logger), config, tenant, db, telemetry, metrics. AC1 to AC5 covered by tests; `go test -race -cover` total 96.9% (db 85%, run against PostgreSQL 16). AC3 test fails when the setting is made session-level (checked by mutation). golangci-lint: 0 issues.
- Open: `make dev-up` does not exist yet (T-1.1.02); the db tests need `SNUPE_TEST_DATABASE_URL`, which the local stack should export.
- Blocked by: none
- Notes for next agent: dependencies pinned to Go 1.24-compatible releases (otel v1.37.0, pgx v5.7.5, client_golang v1.22.0); latest releases need Go 1.26. `soc_analyst` sessions (`app.soc_tenants`, ADR-0011) are not in WithTenantTx; T-1.2.11 adds them.

### 2026-12-15 T-1.1.02 review
- Agent: Claude (cloud workspace, Linux amd64, Docker 29.9 / Compose 5.7)
- Branch / PR: pushed to main (no PR, by owner decision)
- Done: `deploy/local/compose.yaml` with PostgreSQL 16 + pgvector, NATS 2.11 JetStream (file store on volume `nats-data`), OpenBao 2.4.1 dev mode (root token `snupe-dev`), S3 profile with SeaweedFS 3.97 and bucket `snupe-local`. Init script creates `snupe_owner`, `snupe_app`, `agent_ro` plus `pgcrypto` and `vector`. `scripts/dev-env.sh` prints connection exports; `scripts/dev-check.sh` (`make dev-check`) checks AC1, AC2, AC3, AC4, AC6. `make dev-down` now includes the s3 profile so its volume is removed (AC5). `pkg/platform/db` tests pass against this stack.
- Open: the default PostgreSQL image `pgvector/pgvector:0.8.1-pg16` was not pulled in this workspace (Docker Hub 429). Verification used a stand-in built from `ghcr.io/cloudnative-pg/postgresql:16` (pgvector 0.8.6) via `SNUPE_POSTGRES_IMAGE`. Run `make dev-up && make dev-check` once on a machine with Docker Hub access.
- Blocked by: none
- Notes for next agent: MinIO replaced by SeaweedFS (ADR-0009 amended, THIRD_PARTY_NOTICES updated). `docker compose ps --format json` prints one JSON object per line; use `jq -s`.

### 2026-12-15 T-1.1.03 review
- Agent: Claude (cloud workspace, Linux amd64)
- Branch / PR: pushed to main (no PR, by owner decision)
- Done: `deploy/nats/streams.yaml` (SCAN, ANALYZER, INGEST, FINDINGS, DLQ); local `nats.conf` with account PLATFORM and dev tenant accounts TENANT_A, TENANT_B; module `pkg/natsx` (Subject, Publish with AsyncAPI validation and event_id dedup, Consume with DLQ after 5 deliveries, EnsureStreams, cmd natsx-apply); module `tests/integration` with account isolation tests. Unit tests on an embedded NATS server (coverage 88.3%), integration tests against `make dev-up`. golangci-lint 0 issues.
- Open: (resolved same day: `scan.completed` moved to Interest stream `SCAN_EVENTS`, owner chose option 1). Production operator/JWT accounts are not in this task. LLM stream waits for Phase 2.
- Blocked by: none
- Notes for next agent: `pkg/natsx/asyncapi.yaml` is a copy of `specs/events/asyncapi.yaml` (embedded); TestSchemaCopyInSync fails when they differ. Versions pinned for Go 1.24: nats.go v1.45.0, nats-server v2.11.8 (tests only), jsonschema v6.0.2.

### 2026-12-15 T-1.1.04 review
- Agent: Claude (cloud workspace, Linux amd64)
- Branch / PR: pushed to main (no PR, by owner decision)
- Done: `specs/db/migrations/20261215000000_baseline.sql` (up and down); `snupe_ensure_partitions` added to schema.sql and migration (current month + 12 for finding_event and audit_log; partitions locked to parent access). Module `tests/isolation` with 8 tests on scratch databases: pg_dump comparison with schema.sql (AC1), down/up (AC2), no tenant sees nothing (AC3), tenant isolation and RLS insert violation (AC4), append-only finding_event and audit_log (AC5), SOC tenant list, partition count, direct partition access denied. Mutation checks: schema drift and a missing RLS table both make tests fail.
- Open: (resolved same day: migration 20261215000100 adds RLS on `tenant` and `audit_log`, and DB role `snupe_platform` for the platform console, approved by owner). Monthly partition job (CronJob) belongs to the Helm work.
- Blocked by: none
- Notes for next agent: tests need SNUPE_TEST_ADMIN_URL (superuser, from scripts/dev-env.sh), bin/goose and pg_dump 16. FORCE RLS applies to snupe_owner too: seed data with app.tenant_id set.

### 2026-12-15 Review of T-1.1.02, T-1.1.03, T-1.1.04, T-1.1.08
- Agent: Claude (cloud workspace)
- Done: full rerun from a clean stack, all AC pass. Probes found three gaps not covered by AC: (1) tenant NATS accounts exported `t.<tenant>.>` to PLATFORM, so a tenant client could inject forged `sarif.uploaded`, `analyzer.job` and `dlq` messages; (2) `snupe_app` could insert platform roles at tenant scope; (3) `snupe_app` could update `tenant.deployment_class`. Fix (1): tenant accounts export nothing, and `natsx.Consume` validates schema and tenant before the handler (invalid messages go to the DLQ at once). Fixes (2) and (3): migration 20261215000200 adds CHECK `role_assignment_role_scope_check` and limits `snupe_app` UPDATE on `tenant` to `name`, `soc_access_enabled`; tests TestRoleScopeConstraint, TestTenantColumnUpdates.
- Notes for next agent: the scaffold test check for "no integration tests" now runs in an empty tree.

### 2026-12-15 T-1.1.02, T-1.1.03, T-1.1.04, T-1.1.08 done
- Reviewed and accepted by owner after the review fixes. Open: run `make dev-up && make dev-check` once with the default image `pgvector/pgvector:0.8.1-pg16` (Docker Hub was rate-limited in the workspace); CI in T-1.1.05 covers it.

### 2026-12-15 T-1.1.05 review
- Agent: Claude (cloud workspace; CI on GitHub Actions)
- Branch / PR: pushed to main (no PR, by owner decision)
- Done: `.github/workflows/ci.yml` with bootstrap (cached ./bin), then lint, test, contract-test, integration-test, scan-self in parallel. Actions pinned to commit SHAs (trace.yml too); workflow permissions `contents: read`, `security-events: write` only on scan-self. Run 49449780138 on e6154bd: all six jobs green, SARIF upload accepted by code scanning. integration-test ran the default image `pgvector/pgvector:0.8.1-pg16` with `make dev-check` including the s3 profile, which closes the open item of T-1.1.02. AC5 checked locally: a test file with a generated AWS key makes `make scan-self` exit non-zero (gitleaks).
- Also: Go floor 1.27 with toolchain go1.27.5 in go.work (Go 1.24 is out of support; its compatible library releases carried 5 critical and 74 high CVEs). bootstrap builds Go tools with the go.work toolchain. `make lint` and `make test` cover every Go module; `scripts/unit-test.sh` enforces 80% per package. Opengrep v1.30.0 checksums pinned for all bootstrap platforms (Linux x86 computed in CI, equal to the GitHub release digest).
- Open: Opengrep scan in scan-self runs once rules exist (T-1.1.06). AC5 not exercised through a real pull request (PR bodies get an automatic footer; owner chose direct pushes).
- Blocked by: none
- Notes for next agent: first bootstrap in CI takes about 7 minutes; cache key is the hash of Makefile, scripts/bootstrap.sh, scripts/tool-checksums.txt and go.work.

### 2026-12-15 T-1.1.05 done
- Accepted by owner.

### 2026-12-15 T-1.1.06 review
- Agent: Claude (cloud workspace, Opengrep 1.30.0)
- Branch / PR: pushed to main (no PR, by owner decision)
- Done: rules `internal.no-external-llm` (generic regex, any file type), `internal.tenant-from-request` (Go: query, form, path params for net/http, chi, gorilla/mux, gin-style contexts, headers, and JSON bodies decoded then reading TenantID), `internal.insecure-tls` (Go and Python), `internal.forbidden-analyzer` (Dockerfiles: CodeQL, SonarQube scanner, Bearer as a tool, not the HTTP auth scheme). Each has at least 2 ruleid and 2 ok cases; `make rules-test` 4/4. A temporary file in services/ with InsecureSkipVerify and api.openai.com produced 2 findings and failed scan-self.
- Notes for next agent: Opengrep honours `paths:` in test mode, so the rules have no path filters; `make scan-self` scopes Opengrep to services, workers, runners, pkg, deploy, and Trivy skips rules/ (fixtures are vulnerable on purpose). Rule discovery in the Makefile now uses find (the old `ls` check failed when rules/opengrep did not exist).

### 2026-12-15 T-1.1.06 done
- Accepted by owner.

### 2026-12-15 T-1.1.07 review
- Agent: Claude (cloud workspace, Helm v4.3.3, kubeconform v0.8.0)
- Branch / PR: pushed to main (no PR, by owner decision)
- Done: umbrella `deploy/helm/snupe` (9 service charts: platform-api, webhook-receiver, scan-orchestrator, findings-ingestor, policy-engine, scm-notifier, rule-registry, report-service, web-ui), library `deploy/helm/snupe-lib`, Namespace objects (platform, data, one runner namespace per `tenants[].key`, Pod Security restricted), default-deny plus Phase 1 allow flows. `scripts/helm-check.sh`: lint --strict, template with default and ci/test-values.yaml, kubeconform -strict for Kubernetes 1.29 (78 resources valid), policy checks for AC3 to AC5, negative checks (bad digest, bad tenant key, missing limit). Helm and kubeconform added to bootstrap; `make lint` runs helm-check.
- Open: SCM egress (FQDN), DCloud egress, gateway routes, HPA/KEDA and PodDisruptionBudgets come with the service and runner tasks. Health endpoints /healthz and /readyz on port 8080 are assumed by the probes; services must implement them.
- Blocked by: none
- Notes for next agent: helm templates are excluded from yamllint; helm-check validates the rendered output. Subchart dependencies (snupe-lib .tgz) are built by helm-check and ignored by git.

### 2026-12-15 T-1.1.07 done
- Accepted by owner.

### 2026-12-15 T-1.1.09 review
- Agent: Claude (cloud workspace)
- Branch / PR: pushed to main (no PR, by owner decision)
- Done: task file written from the backlog entry (status was refine), then module `pkg/blobstore`: Store interface (Put, Get, Stat, Delete, PresignPut), `ephemeral` driver (files under SNUPE_BLOBSTORE_DIR, atomic rename, SHA-256 sidecar) and `dcloud` driver (AWS SDK v2 S3 client, path-style, spooled upload so size and SHA-256 are checked before the bucket sees anything, presigned PUT capped at 30 minutes). Keys only from `blobstore.Key` with the tenant from the context; other tenants' keys give ErrForbidden. One conformance suite for both drivers (dcloud against SeaweedFS), coverage 88%. Guard rule `internal.no-direct-s3` (5/5 rule tests). CI test job now starts the s3 profile so the coverage floor holds.
- Open: per-tenant server-side encryption key for DCloud (multi-tenancy.md) depends on what DCloud supports (SSE-C or KMS); not implemented. Retention and lifecycle rules are bucket configuration, not code.
- Blocked by: none
- Notes for next agent: the workspace disk filled during this task (SeaweedFS refuses writes below 1% free and returns 500); `go clean -modcache` freed space. Not a code issue.

### 2026-12-15 T-1.1.09 done, M1.1 complete
- Accepted by owner. All M1.1 tasks done. Next: M1.2 (start with T-1.2.11 auth middleware or T-1.2.01 webhook-receiver).
