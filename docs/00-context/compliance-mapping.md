# Control Mapping

This file maps external control requirements to platform features. It lists what the platform must produce as evidence. It does not interpret the regulations.

| Source | Control | Platform feature | Evidence produced |
|--------|---------|------------------|-------------------|
| SEOJK 29/SEOJK.03/2022 | Secure coding applied and verified in in-house software; static and dynamic analysis named as methods | Phase 1 SAST on every MR, quality gates | Scan history per release, gate decisions, rule pack version |
| SEOJK 29/SEOJK.03/2022 | Security in every phase of the development life cycle | CI/SCM integration, IDE-side rule pack (planned) | Per-commit scan records |
| PCI DSS 4.0.1 Req 6.2.3 / 6.2.4 | Review of bespoke and custom software for vulnerabilities before release | Diff scan plus full scan before release tag | Signed scan report attached to release |
| PCI DSS 4.0.1 Req 6.3.1 | Vulnerabilities identified and risk-ranked | Severity model plus project criticality and exposure tags | Risk-ranked findings export |
| PCI DSS 4.0.1 Req 6.3.2 | Inventory of bespoke software and third-party components | Trivy SBOM (CycloneDX) per scan | SBOM artefact per commit |
| UU PDP (Law 27/2022) | Protection of personal data processing | Data-flow rules for personal data sinks (logging, external calls) | Findings tagged `pii` |

`[VERIFY]` Recheck clause numbers against the current text of each regulation before release of compliance reports.
