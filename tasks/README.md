# Tasks

## Files

| File | Purpose |
|------|---------|
| `backlog.md` | All tasks with status, dependencies and requirement links. Single source of status. |
| `TEMPLATE.md` | Format of a task file |
| `phase-1/T-*.md` | Detailed task files |

## Task size

0.5 to 2 days of work for one agent. A task that needs more is split before it starts.

## Status values

| Status | Set by | Meaning |
|--------|--------|---------|
| `todo` | Planner | Ready when dependencies are `done` |
| `refine` | Planner | Row exists, detailed task file not written yet |
| `in_progress` | Agent | Being worked on; one agent per task |
| `review` | Agent | PR open |
| `blocked` | Agent | Stopped; reason in `progress/log.md` |
| `done` | Human reviewer | PR merged |

## Refining a task

Rows with status `refine` have no task file yet. To refine one:

1. Copy `TEMPLATE.md` to `phase-<n>/<ID>-<short-name>.md`.
2. Fill every section from the backlog row, the linked requirements and the architecture docs.
3. Acceptance criteria must be testable statements (input, expected output or measurable threshold).
4. Open a PR with only the task file and the backlog status change to `todo`. A human approves it.

Refinement and implementation of the same task are separate PRs, so a human reviews the plan before code is written.

## Picking order

Lowest milestone first, then lowest task number, skipping tasks with open dependencies.
