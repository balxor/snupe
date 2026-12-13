# AGENTS.md

Instructions for any coding agent working in this repository (DeepSeek Harness, Claude Code, OpenCode, Aider, Cline, Roo Code, Codex, Cursor), regardless of the model behind it (Claude, DeepSeek, Qwen, GPT or others). The primary harness is DeepSeek Harness Desktop (setup: `docs/09-agents/harness-setup.md`). This file is the single source of agent instructions. Tool-specific files (`CLAUDE.md`, `CONVENTIONS.md`, `.cursor/rules/`) only point here.

## 1. Project

Snupe is a self-hosted, multi-tenant SAST platform. Phase 1: rule-based detection (Opengrep, Joern, Gitleaks, Trivy). Phase 2: self-hosted LLM triage, autofix and taint spec inference. Architecture is in `docs/`.

## 2. Read order before any task

Read these files in this order. Do not start coding before step 4.

0. Run `make agent-check`. If it fails, stop and ask the developer to run `make agent-setup` (installs pinned DeepSeek Harness plugins). Do not install plugins yourself.
1. `AGENTS.md` (this file)
2. `docs/09-agents/guardrails.md`
3. `docs/08-engineering/conventions.md` and `docs/08-engineering/definition-of-done.md`
4. The task file `tasks/phase-*/T-*.md` you are assigned
5. Every spec and doc listed under `Spec` and `Docs` in that task file
6. `progress/log.md` (last 20 entries) to see the current state

## 3. Workflow per task

Follow these steps in order. Each step has an expected output.

| Step | Action | Expected output |
|------|--------|-----------------|
| 1 | Pick a task whose status is `todo` in `tasks/backlog.md` and whose dependencies are all `done` | Task ID |
| 2 | Set status to `in_progress` in `tasks/backlog.md` | One-line diff |
| 3 | Create branch `task/<task-id>-<short-name>` | Branch |
| 4 | Read the task file and its specs | List of files you plan to change |
| 5 | Check the planned files against `Allowed paths` in the task file | Stop and report if any file is outside |
| 6 | Write tests from the acceptance criteria first | Failing tests |
| 7 | Implement | Passing tests |
| 8 | Run `make task-verify ID=<task-id>` | Exit code 0 |
| 9 | Update docs if behaviour or contracts changed | Doc diff |
| 10 | Append an entry to `progress/log.md` | Log entry |
| 11 | Set status to `review`, open PR with `.github/pull_request_template.md` | PR URL |

If a step fails three times, stop, write the failure in `progress/log.md` with status `blocked`, and report. Do not work around a failing test by changing the test unless the task says the test is wrong.

## 4. Commands

| Purpose | Command |
|---------|---------|
| Install toolchain | `make bootstrap` |
| Lint all | `make lint` |
| Unit tests for one service | `make test SERVICE=<name>` |
| All unit tests | `make test` |
| Contract tests (OpenAPI, AsyncAPI, JSON schema) | `make contract-test` |
| Integration tests (needs `make dev-up`) | `make integration-test` |
| Local stack up / down | `make dev-up` / `make dev-down` |
| Self scan (Opengrep, Gitleaks, Trivy) | `make scan-self` |
| Verify one task | `make task-verify ID=<task-id>` |
| Generate code from specs | `make generate` |
| Documents affected by a change | `make trace-impact FILES="a.md b.md"` |
| Regenerate and check traceability | `make trace-matrix && make trace-check` |

Until T-1.1.01 is done, `make bootstrap` and the scripts it calls do not exist yet. T-1.1.01 creates them; it is verified with the commands in its own `Verify` block only.
| Rule tests | `make rules-test` |

Never call tools directly when a `make` target exists. The targets pin versions and flags.

## 5. Repository layout

```
pkg/                    Shared Go modules (platform, natsx)
services/<name>/        Go services (one module per service)
workers/<name>/         Python Phase 2 workers
runners/<analyzer>/     Runner Dockerfiles and entrypoint
rules/                  Opengrep rules and tests (moves to sast-rules repo later)
specs/                  Contracts: OpenAPI, AsyncAPI, SQL, JSON schema
deploy/                 Helm charts, local compose
docs/                   Architecture, engineering, agent and UI docs (docs/10-ui)
web/                    Web UI (React, Carbon)
tasks/                  Task backlog and task files
.agents/skills/                 Agent skills (procedures)
progress/               Progress log
```

## 6. Hard rules

These come from `docs/09-agents/guardrails.md`. Breaking any of them fails review.

- Do not add CodeQL, SonarQube analyzers, Bearer or Semgrep-maintained rules to any image or dependency (ADR-0003).
- Do not add any call to an external LLM API in platform runtime code (ADR-0004). Phase 2 code calls `llm-gateway` only.
- Do not read `tenant_id` from request parameters. Take it from the authenticated context (multi-tenancy.md).
- Every new table carries `tenant_id` and an RLS policy.
- Do not commit secrets, tokens, `.env` files or customer data.
- Do not change files outside the task's `Allowed paths`.
- UI work follows `docs/10-ui/standard.md`; every UI PR includes `docs/10-ui/checklist.md` filled in. Deviations from Carbon need an ADR (ADR-0007).
- Every document change follows `.agents/skills/doc-change/SKILL.md`: affected documents are updated in the same commit or acknowledged with `Trace-Reviewed: <path>`.
- Do not change `specs/` without following `.agents/skills/contract-change/SKILL.md`.

## 7. Skills

Procedures for recurring work live in `.agents/skills/<name>/SKILL.md`. If your harness supports Agent Skills, it loads them. If not, read the matching file before doing that kind of work.

| Work | Skill file |
|------|------------|
| Implementing any task | `.agents/skills/implement-task/SKILL.md` |
| Writing or changing an Opengrep rule | `.agents/skills/write-opengrep-rule/SKILL.md` |
| Adding an analyzer | `.agents/skills/add-analyzer/SKILL.md` |
| Changing OpenAPI, AsyncAPI or JSON schema | `.agents/skills/contract-change/SKILL.md` |
| Database migration | `.agents/skills/db-migration/SKILL.md` |
| Changing an LLM prompt or model (Phase 2) | `.agents/skills/llm-prompt-change/SKILL.md` |
| Changing any document (docs, ADR, task, spec, skill) | `.agents/skills/doc-change/SKILL.md` |
| Adding or upgrading a DeepSeek Harness plugin | `.agents/skills/add-dsh-plugin/SKILL.md` |

## 8. Tools

Allowed tools and MCP servers, with permissions, are listed in `docs/09-agents/tool-catalog.md`. Do not install or call tools that are not in that catalog without adding them to it in the same PR.

## 9. When unsure

Ask in the PR or stop with status `blocked`. Do not guess a contract, a requirement or a security decision.
