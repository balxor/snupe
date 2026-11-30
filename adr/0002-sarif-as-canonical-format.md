# ADR-0002: SARIF 2.1.0 as Canonical Ingestion Format

- Status: Accepted
- Date: 2026-11-30

## Context

The platform runs several analyzers with different output formats. Downstream components (ingestor, SCM notifier, reports) need one input model. SARIF 2.1.0 is an OASIS standard and is emitted by Opengrep, Gitleaks, Trivy, Gosec and SpotBugs, and it is accepted by GitHub code scanning.

## Decision

All analyzer output is SARIF 2.1.0 at the ingestion boundary. Analyzers without native SARIF get a converter in the runner image. The ingestor rejects files that fail schema validation.

## Consequences

- Adding an analyzer requires only a runner image and a rule ID map.
- SARIF lacks some fields the platform needs (enclosing symbol, internal severity); these are computed during normalization and stored outside SARIF.
- Large SARIF files require a streaming parser.
