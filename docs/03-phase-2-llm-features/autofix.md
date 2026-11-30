# Autofix

## Trigger

- Developer or analyst clicks "Propose fix" on a finding in state `open` or `confirmed`.
- Optional per project: automatic proposal for new `high` and `critical` findings on MR scans.

## Pipeline

```mermaid
sequenceDiagram
    participant API as platform-api
    participant FIX as autofix-worker
    participant SB as sandbox pod (gVisor)
    participant LLM as vLLM
    participant SCM
    API->>FIX: fix.requested
    FIX->>SB: clone repo at scan commit
    FIX->>LLM: fix prompt (finding, context, rule guidance), n=3
    LLM-->>FIX: 3 unified diffs
    loop each candidate
        FIX->>SB: git apply --check, apply
        FIX->>SB: build (detected build tool)
        FIX->>SB: run tests (if configured, timeout 15 min)
        FIX->>SB: rescan changed files with Phase 1 rules
        SB-->>FIX: result
    end
    FIX->>FIX: pick first passing candidate
    FIX->>SCM: MR suggestion or branch sast-fix/<finding-id>
    FIX->>API: fix_proposal stored with validation log
```

## Validation gates

| Gate | Pass condition |
|------|----------------|
| Apply | `git apply --check` succeeds |
| Scope | Patch touches only files in the taint trace, plus import lines; max 60 changed lines |
| Build | Build command exits 0 (`mvn -q -DskipTests package`, `npm ci && npm run build`, `go build ./...`, etc.) |
| Tests | Project test command exits 0, or no tests configured (marked `untested`) |
| Rescan | Original rule no longer fires at that location; no new findings of severity medium or above in changed files |

A proposal with status `untested` is labelled in the UI and in the MR.

## Sandbox

- Pod with `runtimeClassName: gvisor`, no service account token, read-only root filesystem except `/workspace`.
- Egress allowed only to the internal package mirror (Nexus/Artifactory) for build dependencies.
- CPU 4, memory 8 Gi, timeout 30 minutes.
- Workspace deleted on completion.

## Delivery

| SCM | Method |
|-----|--------|
| GitHub | PR review comment with `suggestion` block when patch is within one hunk; otherwise branch plus draft PR |
| GitLab | MR suggestion when single hunk; otherwise branch plus draft MR |
| Bitbucket | Branch plus draft PR |

Autofix never pushes to protected branches and never approves or merges.
