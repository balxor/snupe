# ADR-0004: Self-Hosted LLM Inference, No External API

- Status: Accepted
- Date: 2026-11-30

## Context

Phase 2 sends code to an LLM. Tenants in regulated sectors do not allow source code to leave the deployment boundary. External APIs also add per-token cost that varies with scan volume and a dependency on third-party availability.

## Decision

All LLM inference runs on vLLM inside the platform cluster, or inside the customer network for agent-mode tenants. Workers call an internal gateway that exposes an OpenAI-compatible API. No component calls an external model API.

## Consequences

- GPU capacity must be provisioned and operated (see [sizing.md](../docs/04-infrastructure/sizing.md)).
- Model choice is limited to open-weight models whose licences allow hosted commercial use.
- Results depend on open-weight model quality; the evaluation harness decides whether a function ships.
- The gateway API keeps the option to route to another backend later without worker changes.
