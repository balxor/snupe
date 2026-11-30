# System Context (C4 Level 1)

```mermaid
C4Context
    title SAST Platform: System Context
    Person(dev, "Developer", "Pushes code, reads MR comments")
    Person(analyst, "Security Analyst", "Triages findings, manages rules")
    Person(admin, "Tenant Admin", "Manages projects, policies, users")
    System(sast, "SAST Platform", "Scans code, stores findings, enforces policy")
    System_Ext(scm, "SCM", "GitLab / GitHub / Bitbucket")
    System_Ext(ci, "CI System", "GitLab CI, GitHub Actions, Jenkins")
    System_Ext(idp, "Identity Provider", "OIDC / SAML")
    System_Ext(ticket, "Issue Tracker", "Jira")
    System_Ext(siem, "SIEM", "Receives audit events")
    Rel(dev, scm, "Pushes, opens MR")
    Rel(scm, sast, "Webhook events", "HTTPS")
    Rel(sast, scm, "Clone, MR comments, commit status", "HTTPS")
    Rel(ci, sast, "Triggers scan via CLI/API", "HTTPS")
    Rel(analyst, sast, "Triage, rule management", "HTTPS")
    Rel(admin, sast, "Configuration", "HTTPS")
    Rel(sast, idp, "Authenticates users", "OIDC")
    Rel(sast, ticket, "Creates issues", "HTTPS")
    Rel(sast, siem, "Audit log stream", "Syslog/TLS")
```

## External interfaces

| Interface | Direction | Protocol | Auth |
|-----------|-----------|----------|------|
| SCM webhook | Inbound | HTTPS POST | HMAC signature (GitHub `X-Hub-Signature-256`, GitLab `X-Gitlab-Token`) |
| SCM API | Outbound | HTTPS REST/GraphQL | GitHub App installation token, GitLab project/group access token |
| CI trigger | Inbound | HTTPS REST | Project-scoped API token |
| IdP | Outbound | OIDC Authorization Code + PKCE, SAML 2.0 | Client credentials |
| SIEM | Outbound | Syslog over TLS (RFC 5425) or HTTPS | mTLS |
| Customer-side agent | Outbound from customer | gRPC over TLS 1.3 | mTLS with per-agent certificate |

## Deployment modes

| Mode | Description | Code location during scan |
|------|-------------|---------------------------|
| Central | Platform clones repositories and scans in its own runner pool | Platform runner (ephemeral) |
| Agent | Scan agent runs in the customer network, pulls jobs, uploads SARIF only | Customer network |
| CI-embedded | CLI runs inside the customer CI job and uploads SARIF | Customer CI runner |

In agent and CI-embedded modes, source code never reaches the platform. Phase 2 LLM functions need code snippets; in these modes, the tenant chooses between sending bounded snippets (see [rag-context.md](../03-phase-2-llm-features/rag-context.md)) or running an inference node in its own network.
