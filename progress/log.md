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
