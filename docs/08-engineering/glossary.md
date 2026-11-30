# Glossary

| Term | Meaning in this project |
|------|-------------------------|
| Tenant | A customer organisation. All data is scoped by `tenant_id`. |
| Project | One repository registered in a tenant. |
| Scan | One execution of the pipeline for a project at a commit. Types: `diff` (MR) or `full`. |
| Analyzer | A tool run inside a runner: `opengrep`, `joern`, `gitleaks`, `trivy`, `gosec`, `bandit`, `spotbugs`. |
| Analyzer run | One analyzer's execution within a scan. |
| Result | One SARIF result from one analyzer run. |
| Finding | A deduplicated, tracked issue built from one or more results, identified by fingerprint. |
| Fingerprint | SHA-256 over rule ID, normalized snippet and enclosing symbol. Stable across line shifts and renames. |
| Rule | An Opengrep rule (YAML) or Joern query with metadata (CWE, OWASP, severity, confidence). |
| Rule pack | A signed, versioned bundle of rules. Channels: `stable`, `canary`. |
| Taint rule | Rule that tracks data from a source to a sink, optionally through sanitizers. |
| Source / sink / sanitizer | Untrusted input origin / dangerous operation / function that makes data safe. |
| Gate | Policy decision on a scan: `pass`, `warn`, `fail`. |
| Partial scan | Scan where at least one analyzer failed. |
| Runner | Ephemeral pod that clones code and runs one analyzer. |
| Agent (customer-side) | Binary in the customer network that pulls jobs. Not to be confused with a coding agent. |
| Coding agent | An LLM-based development tool working on this repository (see `AGENTS.md`). |
| Verdict (P2) | LLM triage output: `true_positive`, `false_positive`, `uncertain`. |
| Evaluation set (P2) | Analyst-labelled findings used to measure LLM functions. |
