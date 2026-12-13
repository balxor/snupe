# Tool Catalog for Coding Agents

Every tool or MCP server an agent may use. Licences and maintenance status must be confirmed before first use `[VERIFY]`; a tool not listed here may not be used.

## Shell tools (through `make`)

| Tool | Purpose | Licence | Pinned in |
|------|---------|---------|-----------|
| Go toolchain | Build, test, `go install` of Go tools | BSD-3-Clause | `Makefile` `GO_MIN_VERSION` |
| golangci-lint | Go lint | GPL-3.0 (dev tool only, not shipped) | `GOLANGCI_VERSION` |
| ruff | Python lint and format | MIT | `workers/*/pyproject.toml` |
| pytest, mypy | Python test and types | MIT | same |
| Redocly CLI | OpenAPI lint | MIT | `npx` pinned in script |
| AsyncAPI CLI | AsyncAPI validate | Apache-2.0 | `npx` pinned in script |
| goose | DB migrations | MIT | `scripts/bootstrap.sh` |
| sqlc | Typed SQL for Go | MIT | `scripts/bootstrap.sh` |
| oapi-codegen | Go server/client from OpenAPI | Apache-2.0 | `scripts/bootstrap.sh` |
| testcontainers | Integration tests | MIT | Go/Python modules |
| Opengrep | Self scan and rule tests | LGPL-2.1 | `OPENGREP_VERSION` |
| Gitleaks | Secret scan | MIT | `GITLEAKS_VERSION` |
| Trivy | Vuln, licence, misconfig scan | Apache-2.0 | `TRIVY_VERSION` |
| k6 | Load tests | AGPL-3.0 (dev tool only, not shipped) | `tests/load/` |
| gh / glab | PR and CI status | MIT | system |
| kubectl, helm, kubeconform | Deploy checks against `dev` only | Apache-2.0 | system |

Dev-only tools under copyleft licences (GPL, AGPL) are allowed because they are not distributed with the platform. They must not be added to runner or service images.

## DeepSeek Harness plugins

Pinned in `.dsh/profile/plugins.lock.json`, installed by `make agent-setup` into profile `snupe`. Details and selection rules: [dsh-plugins.md](dsh-plugins.md).

| Plugin | Version | Purpose |
|--------|---------|---------|
| `dsh-workspace-mcp` | 0.2.1 | Mount `.dsh/mcp.json` MCP servers |

## MCP servers

Configuration: `.dsh/mcp.json` (source, read by DeepSeek Harness through a project-MCP plugin) and `.mcp.json` (identical copy for Claude Code and other harnesses). Secrets come from environment variables or the git-ignored `.dsh/.env`.

| Server | Source | Purpose | Permission granted | Environments |
|--------|--------|---------|--------------------|--------------|
| `github` | `github/github-mcp-server` (official) | Issues, PRs, CI status, file reads | Repo `balxor/snupe` only; fine-grained token: contents read/write, pull requests write, issues write, actions read | n/a |
| `postgres` | `crystaldba/postgres-mcp` or the reference Postgres server `[VERIFY: maintained option]` | Inspect schema, run read queries, check RLS | Read-only role on local `dev` database | local only |
| `kubernetes` | `containers/kubernetes-mcp-server` `[VERIFY]` | Read pods, jobs, logs | ServiceAccount with `view` role in `sast-*` namespaces of `dev` cluster | dev only |
| `fetch` | Reference `fetch` server (modelcontextprotocol/servers) | Read upstream docs (Opengrep, SARIF spec) | Network read | n/a |

Not allowed: any MCP server with write access to `staging` or `prod`, any server that sends repository content to third-party services other than the agent's own model provider.

## Agent permissions summary

| Action | Allowed without human approval |
|--------|-------------------------------|
| Read any file in repo | Yes |
| Edit files inside task `Allowed paths` | Yes |
| Run `make` targets | Yes |
| `git commit` on task branch | Yes |
| `git push` task branch, open PR | Yes |
| Merge PR | No |
| Push to `main` | No (branch protection) |
| Write to `dev` cluster | No |
| Any access to `staging`, `prod` | No |
| Install a tool not in this catalog | No |
