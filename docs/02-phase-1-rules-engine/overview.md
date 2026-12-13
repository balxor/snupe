# Phase 1 Overview: Rule-Based SAST

## Scope

Phase 1 delivers deterministic detection. Every finding comes from a rule that a human wrote and tested. The same code and rule pack produce the same findings on every run.

Detection types:

| Type | Example | Engine |
|------|---------|--------|
| Syntactic pattern | `MessageDigest.getInstance("MD5")` | Opengrep |
| Behaviour (taint) within a file | HTTP parameter reaches `Statement.executeQuery` without sanitizer | Opengrep taint mode, intra-file |
| Behaviour (taint) across files | Controller input reaches DAO query in another module | Joern (Phase 1), Opengrep inter-file when stable `[VERIFY]` |
| Secret | AWS access key in source | Gitleaks |
| Vulnerable dependency | `log4j-core 2.14.1` | Trivy |
| Misconfiguration (IaC) | Kubernetes pod with `privileged: true` | Trivy config |
| Logic bug | Approval flow lets a user approve their own request | Not covered in Phase 1; see logic review (Phase 3) |

## Deliverables

1. Scan pipeline: webhook to MR comment ([data-flow.md](../01-architecture/data-flow.md)).
2. Analyzer runner images: [analyzer-stack.md](analyzer-stack.md).
3. Rule repository with CI and versioned packs: [rule-management.md](rule-management.md).
4. SARIF normalization, fingerprinting and deduplication: [sarif-normalization.md](sarif-normalization.md).
5. SCM integrations and quality gates: [ci-scm-integration.md](ci-scm-integration.md).
6. Analyst triage UI and API: [triage-workflow.md](triage-workflow.md).

## Exit criteria

| ID | Criterion | Measurement |
|----|-----------|-------------|
| EC1-01 | Supported languages: Java, Kotlin, JavaScript/TypeScript, Python, Go, PHP, C# | Rule pack coverage report |
| EC1-02 | Rule pack at least 400 internal rules, each with positive and negative test cases | Rule CI report |
| EC1-03 | OWASP Benchmark (Java) true positive rate at least 0.70 with false positive rate at most 0.25 | Benchmark job in CI |
| EC1-04 | NFR-001 and NFR-002 met on reference repositories | Load test report |
| EC1-05 | Tenant isolation test suite passes | Release pipeline |
| EC1-06 | GitLab and GitHub integrations GA; Bitbucket beta | Integration test suite |
