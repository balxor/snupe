# Definition of Done

A task is `done` only when every item applies or is marked not applicable with a reason in the PR.

## Code

- [ ] All acceptance criteria in the task file have a test that asserts them.
- [ ] `make task-verify ID=<task-id>` exits 0.
- [ ] No files changed outside the task's `Allowed paths`.
- [ ] No new `TODO` without a linked task ID.
- [ ] Unit test coverage of changed packages at least 80% (Go: `go test -cover`; Python: `pytest --cov`).

## Contracts

- [ ] Any change to API, events, DB schema or LLM output schema is in `specs/` and passes `make contract-test`.
- [ ] Breaking changes follow `.agents/skills/contract-change/SKILL.md`.

## Security

- [ ] New tables have `tenant_id` and RLS.
- [ ] `make scan-self` reports no new high or critical findings.
- [ ] No secrets, customer data or external LLM calls added.

## Operations

- [ ] New metrics, logs and alerts follow `docs/06-operations/observability.md`.
- [ ] New config values documented in the service `README.md`.

## Docs and tracking

- [ ] Architecture docs updated if behaviour differs from them.
- [ ] `make trace-check` passes; every document listed by `make trace-impact` is updated or named in a `Trace-Reviewed:` commit trailer.
- [ ] `CHANGELOG.md` line added under `Unreleased` if behaviour changed.
- [ ] New shipped dependency listed in `THIRD_PARTY_NOTICES.md` with an allowed licence.
- [ ] `progress/log.md` entry added.
- [ ] `tasks/backlog.md` status set to `review`; a human reviewer sets `done` after merge.
