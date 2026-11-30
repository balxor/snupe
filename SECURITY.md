# Security Policy

Snupe is a security product that handles customer source code. Vulnerabilities in Snupe itself are handled with the process below.

## Reporting a vulnerability

| Reporter | Channel |
|----------|---------|
| DTrust employees and contractors | Internal security issue tracker, project `SNUPE-SEC`, visibility restricted `[VERIFY: tracker name]` |
| Customers and external researchers | `security@datacomm.co.id` `[VERIFY: address]`, PGP key published on request |

Do not open public GitHub issues or pull requests for vulnerabilities. Include: affected version, component, steps to reproduce, impact, and whether customer data may be exposed.

## Response targets

| Step | Target |
|------|--------|
| Acknowledge report | 2 business days |
| Triage and severity (CVSS 4.0) | 5 business days |
| Fix released, critical | 7 days |
| Fix released, high | 30 days |
| Fix released, medium | 90 days |
| Fix released, low | Next minor release |

Critical issues that expose customer source code or allow cross-tenant access are handled as incidents under `docs/06-operations/` runbooks, with customer notification per contract and per UU PDP when personal data is involved.

## Supported versions

Security fixes are provided for the current minor release and the previous minor release. See [release-policy.md](docs/06-operations/release-policy.md).

## Security controls in the development process

| Control | Where |
|---------|-------|
| Self scan on every PR (Opengrep, Gitleaks, Trivy) | `make scan-self`, CI |
| Guard rules (no external LLM, tenant from token only, no insecure TLS) | `rules/internal/` |
| Tenant isolation test suite as release gate | `tests/isolation/` |
| Signed images and SBOM attestations | `docs/06-operations/ci-cd-of-platform.md` |
| Threat model | `docs/05-security/threat-model.md` |
| LLM-specific threats and injection suite | `docs/03-phase-2-llm-features/llm-security.md` |

## Scope

In scope: all code in this repository, runner images, Helm charts, the customer-side agent, release bundles. Out of scope: third-party components (report upstream; we track and patch them through the SBOM and Trivy), customer infrastructure.
