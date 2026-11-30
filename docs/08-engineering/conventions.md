# Engineering Conventions

## Languages and versions

| Area | Language | Version | Tooling |
|------|----------|---------|---------|
| Core services | Go | 1.23+ | `golangci-lint`, `gofumpt` |
| Phase 2 workers | Python | 3.12 | `ruff` (lint and format), `mypy --strict`, `pytest` |
| Web UI | TypeScript | 5.x, React 18 | `eslint`, `prettier`, `vitest` |
| Infra | Helm, YAML | Helm 3 | `yamllint`, `helm lint`, `kubeconform` |

## Go service layout

```
services/<name>/
├── cmd/<name>/main.go          # wiring only
├── internal/
│   ├── app/                    # use cases, no I/O imports
│   ├── adapters/               # postgres, nats, s3, scm clients
│   ├── http/ or grpc/          # transport
│   └── config/                 # env parsing (envconfig)
├── go.mod
└── README.md                   # purpose, env vars, local run
```

- Dependencies point inward: `http` and `adapters` import `app`, never the reverse.
- Interfaces are defined in the package that uses them.
- Generated code (`oapi-codegen`, `sqlc`) goes under `internal/gen/` and is committed.

## Naming

| Item | Rule | Example |
|------|------|---------|
| Service | kebab-case | `findings-ingestor` |
| Go package | lower, single word | `ingest` |
| DB table | snake_case, singular | `finding_event` |
| NATS subject | `t.<tenant>.<domain>.<event>` | `t.7f3c.sarif.uploaded` |
| Env var | `SNUPE_<SERVICE>_<NAME>` | `SNUPE_INGESTOR_MAX_SARIF_MB` |
| Metric | `sast_<subject>_<unit>` | `sast_scan_duration_seconds` |
| Rule ID | `<lang>.<category>.<name>` | `java.sqli.jdbc-string-concat` |
| Branch | `task/<task-id>-<short-name>` | `task/T-1.2.01-webhook-github` |

## Errors

- Go: wrap with `fmt.Errorf("context: %w", err)`. Define sentinel errors in `app` for expected cases.
- HTTP errors use RFC 9457 problem details (`application/problem+json`).
- Never return internal error text to API clients; log it with `trace_id`.

## Logging

- Structured JSON via `log/slog` (Go) and `structlog` (Python).
- Required fields: `ts`, `level`, `service`, `trace_id`, `tenant_id` (when known), `msg`.
- Never log source code, SARIF snippets, tokens, prompts or LLM outputs.

## Configuration

- Twelve-factor: configuration from environment only.
- Secrets read from files mounted by External Secrets Operator from OpenBao (`*_FILE` env vars), never from plain env vars in production.

## Tests

See [testing-strategy.md](testing-strategy.md).

## Commits

Conventional Commits: `feat(ingestor): compute location fingerprint`. Reference task ID in the body: `Task: T-1.2.05`.
