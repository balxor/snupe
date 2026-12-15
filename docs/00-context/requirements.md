# Requirements

## Functional requirements

### Phase 1

| ID | Requirement | Priority |
|----|-------------|----------|
| FR-001 | The platform MUST trigger a scan on merge request events from GitLab, GitHub and Bitbucket. | MUST |
| FR-002 | The platform MUST support scheduled full scans per project (cron expression). | MUST |
| FR-003 | The platform MUST run a diff-aware scan on merge requests and report only findings introduced by the change. | MUST |
| FR-004 | Every analyzer MUST emit SARIF 2.1.0, or its output MUST be converted to SARIF before ingestion. | MUST |
| FR-005 | The platform MUST assign each finding a stable fingerprint that survives line shifts and file renames. | MUST |
| FR-006 | The platform MUST deduplicate findings reported by more than one analyzer for the same location and CWE. | MUST |
| FR-007 | The platform MUST post inline comments and a summary on the merge request. | MUST |
| FR-008 | The platform MUST expose a pass/fail commit status based on a per-project policy. | MUST |
| FR-009 | Analysts MUST be able to set a finding state: `open`, `confirmed`, `false_positive`, `accepted_risk`, `fixed`. Each change requires a reason and is logged. | MUST |
| FR-010 | Rules MUST be stored in a versioned repository, and each scan MUST record the rule pack version used. | MUST |
| FR-011 | The platform MUST support in-code suppression (`nosemgrep`-style comments) and central suppression, both visible in reports. | MUST |
| FR-012 | The platform MUST export findings as SARIF, CSV and PDF reports per project and per tenant. | MUST |
| FR-013 | The platform SHOULD map each rule to CWE and OWASP Top 10 2021 categories. | SHOULD |
| FR-014 | The platform SHOULD offer a REST API covering every UI function. | SHOULD |
| FR-015 | The platform MAY integrate with Jira for ticket creation. | MAY |
| FR-016 | Access MUST follow scoped role assignments (platform, tenant, project) with the permission matrix and separation of duties in `identity-and-access.md`. | MUST |
| FR-017 | DTrust SOC analysts MUST be able to triage findings of several tenants in one work queue, only for tenants whose administrator enabled SOC access. | MUST |

### Phase 2

| ID | Requirement | Priority |
|----|-------------|----------|
| FR-101 | The triage assistant MUST attach a verdict, a confidence score (0 to 1) and a rationale citing file and line evidence to each analysed finding. | MUST |
| FR-102 | LLM verdicts MUST NOT change a finding state without analyst confirmation, unless the tenant enables auto-close for verdicts above a configured threshold. | MUST |
| FR-103 | Autofix MUST validate a patch by applying it, building the project, running tests if defined, and rescanning the changed files. | MUST |
| FR-104 | Autofix MUST deliver patches as merge request suggestions or a separate branch. It MUST NOT push to protected branches. | MUST |
| FR-105 | Taint spec inference MUST output candidate rules in Opengrep YAML for human review. | MUST |
| FR-106 | Every LLM call MUST be recorded in `llm_call` with: prompt template version, model version, retrieval config version, IDs of the retrieved chunks, input hash, output, prompt and completion tokens, latency, cache hit flag. | MUST |
| FR-107 | Tenants MUST be able to disable all LLM functions. | MUST |
| FR-108 | Retrieval configuration (chunking rules, embedding model, retrieval order, top-k, context cap) MUST be a versioned artifact. A change MUST pass the evaluation harness and MUST be reversible by switching the active version. | MUST |
| FR-109 | LLM results MUST be cached by exact key `(tenant_id, function, finding fingerprint, context hash, model version, prompt version, retrieval config version)`. Similarity-based reuse of results is not allowed. | MUST |
| FR-110 | Token and GPU usage MUST be measured per tenant and per LLM function, and enforced against tenant quotas. | MUST |

## Non-functional requirements

| ID | Category | Requirement |
|----|----------|-------------|
| NFR-001 | Performance | Diff scan on a merge request of up to 50 changed files: p95 under 5 minutes from webhook to MR comment. |
| NFR-002 | Performance | Full Opengrep scan: at least 100k LOC per minute per runner (4 vCPU, 8 GB). |
| NFR-003 | Capacity | 500 concurrent scans per cluster without queue loss. |
| NFR-004 | Availability | API and UI: 99.5% monthly. Scan pipeline: queued jobs survive any single node failure. |
| NFR-005 | Isolation | No tenant can read another tenant's code, findings or logs. Verified by automated tests on every release. |
| NFR-006 | Data retention | Cloned source code deleted within 15 minutes after scan completion. Findings retained per tenant policy (default 3 years). |
| NFR-007 | Security | All service-to-service traffic uses mTLS. All data at rest encrypted with per-tenant keys. |
| NFR-008 | Auditability | All state changes on findings, rules, policies and users written to an append-only audit log. |
| NFR-009 | Portability | Runs on any CNCF-conformant Kubernetes, including air-gapped clusters. |
| NFR-010 | LLM latency | Triage verdict per finding: p95 under 30 seconds. |
| NFR-011 | LLM quality | Triage assistant precision on false-positive verdicts at least 0.90 on the internal evaluation set before auto-close is offered. |
