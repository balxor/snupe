# Vision and Scope

## Problem

Development teams in regulated environments need static code analysis that runs on every merge request, keeps source code on premises, and produces findings that analysts can triage and auditors can trace. Hosted SAST products send code or metadata to third-party infrastructure. Free engines run as isolated CLI tools without tenancy, deduplication, history or workflow.

## Goal

Build a self-hosted, multi-tenant SAST platform that:

1. Scans repositories on push, merge request and schedule.
2. Normalises results from several analyzers into one finding model (SARIF 2.1.0 at ingestion).
3. Tracks each finding across scans with a stable fingerprint.
4. Reports findings back into the merge request and blocks merges that violate policy.
5. Gives analysts a triage workflow with audit trail.
6. In Phase 2, adds self-hosted LLM functions that reduce triage load and propose fixes, with a human approving every change.

## Phases

### Phase 1: rule-based SAST

- Pattern rules and taint (source to sink) rules on Opengrep.
- Deep dataflow analysis with Joern for repositories tagged `critical`.
- Secret detection (Gitleaks) and dependency scanning (Trivy) in the same pipeline.
- Internal rule repository with tests and versioned releases.
- Merge request decoration and quality gates.

### Phase 2: LLM-assisted SAST

- Triage assistant: classifies each finding as likely true positive, likely false positive or uncertain, with a written rationale and the code evidence it used.
- Autofix: generates a patch, validates it (build, tests, rescan) and opens a suggestion. It never merges.
- Taint specification inference: proposes new sources, sinks and sanitizers for project-specific frameworks, which become Opengrep rules after review.
- Code context retrieval (RAG) for the functions above.

## Non-goals

- Dynamic testing (DAST), fuzzing and runtime protection.
- Binary-only analysis.
- Automatic merge of generated code.
- Use of any external LLM API.
- Commercial packaging and pricing.

## Assumptions

| ID | Assumption |
|----|------------|
| A-01 | Customers use GitLab (self-managed or SaaS), GitHub or Bitbucket. |
| A-02 | Deployment target is Kubernetes 1.29 or later on operator-controlled infrastructure. |
| A-03 | Phase 2 has access to at least 2 GPUs with 80 GB memory each, or an equivalent pool. |
| A-04 | Some customers require a scan agent inside their own network, with no inbound connection from the platform. |
