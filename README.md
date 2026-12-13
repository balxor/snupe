# SAST Platform: System Architecture

Self-hosted Static Application Security Testing (SAST) platform, delivered in two phases:

| Phase | Scope | Detection basis |
|-------|-------|-----------------|
| Phase 1 | Rule-based SAST | Pattern rules, behaviour (taint) rules, secret and dependency scanning |
| Phase 2 | LLM-assisted SAST | Phase 1 plus LLM triage, autofix, taint specification inference and context retrieval |

All components run inside the operator's infrastructure. Source code, findings and model inference never leave the deployment boundary. Phase 2 uses self-hosted models only; no external LLM API is called.

## Status

| Item | Value |
|------|-------|
| Document status | Draft for engineering review |
| Version | 0.1.0 |
| Audience | Platform engineers, backend engineers, security engineers, SRE |
| Out of scope | Pricing, commercial packaging, go-to-market |

## Document map

| Path | Content |
|------|---------|
| [docs/00-context](docs/00-context) | Scope, requirements, control mapping |
| [docs/01-architecture](docs/01-architecture) | C4 views, data model, data flow, tenancy |
| [docs/02-phase-1-rules-engine](docs/02-phase-1-rules-engine) | Analyzer stack, rules, SARIF pipeline, CI/SCM, triage |
| [docs/03-phase-2-llm-features](docs/03-phase-2-llm-features) | LLM serving, triage assistant, autofix, discovery, RAG, LLM security |
| [docs/04-infrastructure](docs/04-infrastructure) | Kubernetes topology, runners, storage, networking, sizing |
| [docs/05-security](docs/05-security) | Threat model, IAM, secrets and source code handling |
| [docs/06-operations](docs/06-operations) | Observability, platform CI/CD, backup and DR, runbooks |
| [docs/07-roadmap](docs/07-roadmap) | Phase plan, exit criteria, technical risks |
| [docs/08-engineering](docs/08-engineering) | Conventions, definition of done, testing strategy, glossary |
| [docs/09-agents](docs/09-agents) | Coding agent harness setup, tool catalog, guardrails |
| [docs/10-ui](docs/10-ui) | UI standard (Carbon v11 based), templates, checklist |
| [AGENTS.md](AGENTS.md) | Entry point for coding agents (any harness, any model) |
| [specs](specs) | Contracts: OpenAPI, AsyncAPI, DB schema, SARIF profile, LLM output schemas |
| [tasks](tasks) | Backlog and task files |
| [skills](skills) | Agent procedures (`SKILL.md`) |
| [progress](progress) | Progress log |
| [docs/traceability.md](docs/traceability.md) | Generated traceability matrix (IDs, where defined, where referenced) |
| [adr](adr) | Architecture Decision Records |
| [LICENSE](LICENSE), [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) | Proprietary licence (internal DTrust) and third-party licence policy |
| [CHANGELOG.md](CHANGELOG.md) | Changes per release ([release policy](docs/06-operations/release-policy.md)) |
| [diagrams](diagrams) | Mermaid sources |

## Conventions

- Diagrams use Mermaid and render on GitHub and GitLab.
- Requirement IDs: `FR-xxx` (functional), `NFR-xxx` (non-functional).
- Decisions are recorded as ADRs in Nygard format. A change to a decision creates a new ADR that supersedes the old one.
- Key words MUST, SHOULD and MAY follow RFC 2119.
- Items marked `[VERIFY]` depend on upstream facts (licence terms, release status) that must be rechecked before implementation.

## Component summary

| Layer | Phase 1 | Phase 2 addition |
|-------|---------|------------------|
| Analyzers | Opengrep, Joern, Gitleaks, Trivy, per-language linters | LLM taint spec inference |
| Pipeline | Scan orchestrator, SARIF normalizer, deduplicator | Triage assistant, autofix worker |
| Data | PostgreSQL, object storage, NATS JetStream | pgvector code index |
| Serving | API gateway, web UI, SCM integration | vLLM inference cluster (GPU) |
| Ops | Prometheus, Loki, Tempo, Argo CD, OpenBao | LLM evaluation harness, prompt registry |
