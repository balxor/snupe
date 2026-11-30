# Component View (C4 Level 3)

## scan-orchestrator

```mermaid
flowchart TB
    EV[scan.requested] --> PLAN[Scan Planner]
    PLAN --> LANG[Language Detector<br/>linguist + manifest files]
    PLAN --> PROF[Profile Resolver<br/>project tags, policy]
    PLAN --> DIFF[Diff Resolver<br/>base..head commit]
    PLAN --> DISP[Job Dispatcher]
    DISP --> K8S[Kubernetes Job API]
    DISP --> MQ[analyzer.job.*]
    WATCH[Job Watcher] --> K8S
    WATCH --> STATE[(scan state)]
    WATCH --> DONE[scan.completed / scan.failed]
```

| Component | Function |
|-----------|----------|
| Scan Planner | Builds a scan plan: list of analyzer jobs, rule packs, timeouts. |
| Language Detector | Detects languages from file extensions and manifest files (`pom.xml`, `package.json`, `go.mod`, `requirements.txt`). Selects analyzers accordingly. |
| Profile Resolver | Applies project tags. `critical` adds Joern. `pii` adds the personal-data rule pack. |
| Diff Resolver | For MR scans, resolves merge base and changed files. Passes `--baseline-commit` to Opengrep. |
| Job Dispatcher | Creates one Kubernetes Job per analyzer with resource limits and `activeDeadlineSeconds`. |
| Job Watcher | Tracks job state. Retries once on infrastructure failure (node loss, OOMKill with higher limit). Marks analyzer `failed` after retry. |

A scan completes when every analyzer job reaches a terminal state. A failed analyzer does not block the others; the scan is marked `partial` and the gate policy decides whether `partial` passes.

## findings-ingestor

```mermaid
flowchart LR
    IN[sarif.uploaded] --> PARSE[SARIF Parser<br/>schema validation]
    PARSE --> NORM[Normalizer<br/>CWE, severity, path]
    NORM --> FP[Fingerprinter]
    FP --> DEDUP[Deduplicator]
    DEDUP --> MATCH[Lifecycle Matcher]
    MATCH --> DB[(findings)]
    MATCH --> OUT[findings.updated]
```

| Component | Function |
|-----------|----------|
| SARIF Parser | Validates against SARIF 2.1.0 JSON schema. Rejects files over 200 MB. |
| Normalizer | Maps analyzer rule IDs to internal rule IDs, CWE and severity. Rewrites paths relative to repo root. |
| Fingerprinter | Computes fingerprints as defined in [sarif-normalization.md](../02-phase-1-rules-engine/sarif-normalization.md). |
| Deduplicator | Merges results with equal location fingerprint and CWE from different analyzers into one finding with multiple `sources`. |
| Lifecycle Matcher | Compares with the previous scan of the same branch: new, existing, or fixed (absent in a full scan). |

## policy-engine

Policies are Rego modules evaluated by an embedded OPA library. Input is the scan summary and the list of new findings. Output is `pass`, `warn` or `fail` with reasons.

```rego
package sast.gate

default decision := "pass"

decision := "fail" if {
    some f in input.new_findings
    f.severity in {"critical", "high"}
    f.state == "open"
}

decision := "warn" if {
    not decision == "fail"
    count([f | some f in input.new_findings; f.severity == "medium"]) > 5
}
```
