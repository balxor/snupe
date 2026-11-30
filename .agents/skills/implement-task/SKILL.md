---
name: implement-task
description: Implement one task from tasks/ end to end (read spec, test first, implement, verify, log, PR). Use for any task ID T-x.y.zz.
---

# Implement a task

## Inputs
- Task ID, e.g. `T-1.2.01`.

## Steps

1. Open `tasks/backlog.md`. Confirm the task status is `todo` and every ID in its `Depends on` column is `done`. If not, stop and report which dependency is open.
2. Open the task file `tasks/phase-*/<ID>-*.md`. Note `Requirements`, `Spec`, `Docs`, `Allowed paths`, acceptance criteria and the `Verify` block.
3. Read every file listed in `Spec` and `Docs`.
4. Set the task row status to `in_progress` in `tasks/backlog.md`. Create branch `task/<ID>-<short-name>`.
5. Write a plan as a list of files to create or change. Every path must match `Allowed paths`. If one does not, stop with `blocked`.
6. For each acceptance criterion, write a test named after it. Run it and confirm it fails.
7. Implement the smallest change that makes the tests pass. Follow `docs/08-engineering/conventions.md`.
8. Run `make task-verify ID=<ID>`. Fix failures. After three failed attempts on the same error, stop with `blocked`.
9. If you changed a contract, follow `.agents/skills/contract-change/SKILL.md` before continuing.
10. Append to `progress/log.md` using the entry format in that file.
11. Set status to `review`. Commit with Conventional Commits and `Task: <ID>` in the body. Push and open a PR using `.github/pull_request_template.md`.

## Output
- PR URL, list of acceptance criteria with the test name that covers each one.
