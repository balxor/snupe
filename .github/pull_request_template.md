## Task

- Task ID: T-
- Requirements: FR-/NFR-
- Agent and model (if any): e.g. OpenCode + deepseek-chat, Claude Code + claude-sonnet

## Change

Short description of what changed and why.

## Acceptance criteria

| AC | Test that covers it |
|----|---------------------|
| AC1 | `TestName` |

## Verification

```
paste the last lines of: make task-verify ID=T-...
```

## Definition of Done

- [ ] All acceptance criteria covered by tests
- [ ] `make task-verify` passes
- [ ] Only files inside `Allowed paths` changed
- [ ] Contracts in `specs/` updated and `make contract-test` passes (or n/a)
- [ ] New tables have `tenant_id` and RLS (or n/a)
- [ ] No secrets, customer data or external LLM endpoints added
- [ ] Docs updated if behaviour changed (or n/a)
- [ ] UI change: `docs/10-ui/checklist.md` completed below (or n/a)
- [ ] `progress/log.md` entry added
