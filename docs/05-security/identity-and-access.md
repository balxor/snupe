# Identity and Access

## Users

- Authentication through OIDC (Keycloak bundled, or customer IdP) and SAML 2.0.
- MFA enforced at the IdP; the platform checks the `amr` claim when the tenant requires MFA.
- Group-to-role mapping per tenant (`idp_group` to platform role).
- SCIM 2.0 provisioning endpoint for user lifecycle.

## Roles

Defined in [triage-workflow.md](../02-phase-1-rules-engine/triage-workflow.md). Platform-level roles (`platform_admin`, `rule_author`, `sre`) are separate from tenant roles and cannot read tenant code views without break-glass access.

## Break-glass access

- Request with ticket reference, approved by a second `platform_admin`.
- Time-boxed (max 4 hours), logged, and reported to the tenant admin.

## Machine identities

| Identity | Mechanism | Lifetime |
|----------|-----------|----------|
| Service to service | Mesh mTLS (SPIFFE IDs) | Hours, auto-rotated |
| Service to PostgreSQL | OpenBao database secrets engine | 1 hour |
| Runner to SCM | Per-job token minted from GitHub App or GitLab token | 15 minutes |
| Runner to object storage | Pre-signed URL | 30 minutes |
| CI CLI to API | Project-scoped API token, hashed at rest (Argon2id) | Until revoked, max 1 year |
| Agent to platform | OpenBao PKI certificate | 30 days |

## API tokens

Format: `sast_<env>_<base62 random 32 bytes>`. Prefix allows secret scanners to detect leaks. Tokens store scope (`scan:write`, `findings:read`) and project list.
