# Testing Strategy

| Level | Scope | Tooling | Runs on | Gate |
|-------|-------|---------|---------|------|
| Unit | Package logic, no I/O | `go test`, `pytest` | Every commit | Required |
| Contract | Specs valid; handlers and events match specs | Redocly CLI, AsyncAPI CLI, `jsonschema`, `kin-openapi` request/response validation | Every commit | Required |
| Integration | Service against real PostgreSQL, NATS, S3 (SeaweedFS, dev only) | `testcontainers-go`, `testcontainers-python` | Every PR | Required |
| Rule tests | Each rule's `ruleid`/`ok` annotations | `opengrep test` | Every PR in `rules/` | Required |
| Isolation | Cross-tenant access attempts | Go test suite in `tests/isolation/` | Release pipeline | Release gate |
| End-to-end | Webhook to MR comment with a fake SCM | `tests/e2e/`, fake GitHub/GitLab server | Nightly, release | Release gate |
| Benchmark | OWASP Benchmark Java, regression corpus | `tests/benchmark/` | Nightly | Tracked, EC1-03 |
| Load | NFR-001 to NFR-003 | k6 | Before release | Release gate |
| LLM eval (P2) | Triage precision, autofix pass rate, injection suite | `workers/eval-harness/` | Every prompt or model change | Required for P2 |

## Rules for agents writing tests

1. Write the test from the acceptance criterion text first, then implement.
2. One acceptance criterion maps to at least one named test: `TestWebhook_InvalidSignature_Returns401`.
3. Do not mock the database in integration tests; use testcontainers.
4. Tests must be deterministic: no sleeps for synchronisation, use polling with timeout.
5. Fixtures live in `testdata/` next to the test.

## Fixtures provided

| Path | Content |
|------|---------|
| `specs/sarif/examples/valid/` | Valid SARIF files from each analyzer |
| `specs/sarif/examples/invalid/` | Files the ingestor must reject |
| `tests/fixtures/repos/` | Small vulnerable repos per language (to be added in T-1.4.01) |
| `tests/fixtures/webhooks/` | Recorded GitHub and GitLab webhook payloads (to be added in T-1.2.01) |
