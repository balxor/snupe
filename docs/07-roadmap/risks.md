# Technical Risks

| ID | Risk | Likelihood | Impact | Mitigation | Owner |
|----|------|------------|--------|------------|-------|
| R-01 | Opengrep inter-file taint stays in alpha through 2027 | Medium | Medium | Joern covers cross-file dataflow for `critical` projects; architecture treats analyzers as pluggable | Tech lead |
| R-02 | Licence change in an upstream analyzer (as with Semgrep rules and Sonar analyzers in Dec 2024) | Medium | High | Licence check in release pipeline (SBOM licence scan); pin versions; keep rules in internal format convertible to other engines | Security lead |
| R-03 | Rule authoring effort underestimated | High | High | Track rules per week from sprint 1; reuse framework source/sink libraries; prioritise languages by customer repo share | Rule author |
| R-04 | High FP rate drives developer rejection | Medium | High | Canary channel, per-rule precision metrics, MR comments only for medium and above | Rule author |
| R-05 | LLM triage precision below 0.90 target | High | Medium | Keep auto-close off; use LLM output as analyst aid only; revisit model tier | ML engineer |
| R-06 | GPU capacity shortfall | Medium | Medium | Queue priority (MR before full scan), feature flags, medium model tier for triage | SRE |
| R-07 | Prompt injection through scanned code | Medium | High | Controls in [llm-security.md](../03-phase-2-llm-features/llm-security.md); injection suite as release gate | Security lead |
| R-08 | Joern memory and time on large monorepos | High | Medium | Run nightly only, per-module CPG, 32 Gi limit, skip with `partial` status | Platform engineer |
| R-09 | SCM API rate limits on large tenants | Medium | Medium | Token bucket per installation, batched check annotations, summary-first comments | Backend engineer |
| R-10 | Model licence restricts hosted commercial use | Low | High | Licence review before enabling any model; keep two approved model families | Tech lead |
