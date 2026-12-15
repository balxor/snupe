# Triage Workflow

## Finding states

```mermaid
stateDiagram-v2
    [*] --> open
    open --> confirmed: analyst confirms
    open --> false_positive: analyst rejects (reason required)
    open --> accepted_risk: owner accepts (expiry date required)
    confirmed --> fixed: absent in full scan
    open --> fixed: absent in full scan
    accepted_risk --> open: expiry reached
    fixed --> open: reappears
    false_positive --> open: rule or code changes fingerprint
```

## Roles

Roles, scopes and the full permission matrix are defined in [identity-and-access.md](../05-security/identity-and-access.md) (ADR-0011). For triage:

| Action | Role |
|--------|------|
| Set `confirmed` or `false_positive` | `analyst`, `soc_analyst` |
| Set `accepted_risk` with expiry | `risk_owner` (not the user who confirmed the finding) |
| Create suppressions | `analyst`, `soc_analyst`, `tenant_admin` |

## Suppression

| Type | Scope | Stored in | Visible in reports |
|------|-------|-----------|--------------------|
| In-code | One location | Source code comment `// nosast: <rule-id> <reason>` | Yes, as suppressed |
| Finding state | One fingerprint | Database | Yes |
| Path rule | Glob, per project | Project config (`tests/**`, `vendor/**`) | Yes, count only |
| Rule disable | Rule ID, per project | Project config | Yes, listed |

Every suppression stores who created it and why.

## SLA tracking

Per project policy, default values:

| Severity | Time to triage | Time to fix |
|----------|----------------|-------------|
| critical | 1 business day | 7 days |
| high | 3 business days | 30 days |
| medium | 10 business days | 90 days |
| low | none | none |

Breaches generate events for the notification service and appear in reports.

## Triage feedback to rules

Each `false_positive` decision feeds rule precision metrics ([rule-management.md](rule-management.md)). In Phase 2, these decisions also build the evaluation set for the triage assistant.
