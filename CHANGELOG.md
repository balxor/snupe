# Changelog

All notable changes to Snupe are documented here. Format: [Keep a Changelog](https://keepachangelog.com/en/1.1.0/). Versioning: [release policy](docs/06-operations/release-policy.md).

## [Unreleased]

### Added
- Baseline database migration with monthly partitions (`snupe_ensure_partitions`) and Row-Level Security isolation tests.
- NATS JetStream streams (`deploy/nats/streams.yaml`), per-tenant accounts in the local stack, and Go package `pkg/natsx` (subject builder, schema-validated publish, consumer with dead-letter queue).
- Local development stack (`make dev-up`, `make dev-check`, `make dev-down`): PostgreSQL 16 with pgvector, NATS JetStream, OpenBao dev mode, optional S3 profile with SeaweedFS.
- Shared Go module `pkg/platform`: config, JSON logging, tracing, metrics, tenant transactions.
- Scoped RBAC with permission matrix, separation of duties and cross-tenant SOC analyst role (ADR-0011); settings and platform console mapping.
- Documentation traceability: `scripts/trace.py`, generated matrix, CI check and `doc-change` skill.
- Logic review design (Phase 3), gated by self-hosted model evaluation (ADR-0010).
- Architecture documentation for Phase 1 (rule-based SAST) and Phase 2 (LLM-assisted SAST).
- Agent development kit: `AGENTS.md`, specs, skills, Phase 1 backlog, DeepSeek Harness setup.
- UI standard based on Carbon Design System v11 (ADR-0007).
- Licence, third-party notices and release policy.

### Changed
- Secrets, PKI and Transit encryption use OpenBao instead of HashiCorp Vault (ADR-0008).
- Blob storage has two modes: `ephemeral` now, DCloud object storage for production; MinIO is development only (ADR-0009).
