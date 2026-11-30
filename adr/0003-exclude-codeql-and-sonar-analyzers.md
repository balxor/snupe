# ADR-0003: Exclude CodeQL, SonarQube Analyzers, Bearer and Semgrep-Maintained Rules

- Status: Accepted
- Date: 2026-11-30

## Context

The platform scans private code for third parties as a hosted service.

| Component | Licence restriction |
|-----------|---------------------|
| CodeQL CLI and queries | Free use limited to open source code and research; private code requires GitHub Advanced Security; hosted use not permitted |
| SonarQube Community Build analyzers | SSALv1 since December 2024; prohibits offering a substantially similar product or service |
| Bearer CLI | Elastic License 2.0; prohibits providing it as a managed service |
| Semgrep-maintained rules | Semgrep Rules License v1.0; prohibits use in competing hosted products |

## Decision

None of these components are bundled, invoked or redistributed by the platform. Customers who own a CodeQL or Sonar licence may run those tools in their own CI and upload SARIF through the CI CLI; the platform treats that SARIF as customer-provided data.

## Consequences

- Detection depth relies on Opengrep, Joern and internal rules.
- A licence scan of all runner images runs in the release pipeline to prevent accidental inclusion.
- Recheck licence terms each year `[VERIFY]`.
