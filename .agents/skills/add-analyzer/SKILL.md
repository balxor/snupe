---
name: add-analyzer
description: Add a new analyzer to the platform (runner image, SARIF output or converter, rule ID map, orchestrator registration). Use when integrating a new scanning tool.
---

# Add an analyzer

## Preconditions
- The analyzer meets the selection criteria in `docs/02-phase-1-rules-engine/analyzer-stack.md` (licence allows hosted third-party use, release within 12 months, headless, SARIF or convertible).
- Licence recorded in `docs/09-agents/tool-catalog.md` and `analyzer-stack.md` in the same PR.

## Steps

1. Create `runners/<analyzer>/Dockerfile` from `runners/base`. Non-root UID 65532, pinned version and checksum.
2. Implement the analyzer adapter in `runners/base/entrypoint/analyzers/<analyzer>.go`:
   - Build the command line from the job spec.
   - Map exit codes to the contract (`0`, `10`, `20`, `30`, `40`).
3. If the tool has no SARIF output, add a converter in `runners/base/entrypoint/convert/<analyzer>.go` with tests that compare against `specs/sarif/examples/valid/<analyzer>.sarif`.
4. Add a rule ID map `specs/sarif/maps/<analyzer>.yaml` (tool rule ID to internal rule ID, CWE, severity).
5. Register the analyzer in `services/scan-orchestrator/internal/app/analyzers.go` with language triggers and default resources.
6. Add a valid SARIF example to `specs/sarif/examples/valid/` and run `make contract-test`.
7. Add an integration test that runs the image on `tests/fixtures/repos/<lang>-vuln` and asserts at least one known finding.

## Output
- Image builds in CI, integration test passes, docs updated.
