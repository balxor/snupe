# Data Model

```mermaid
erDiagram
    TENANT ||--o{ PROJECT : owns
    TENANT ||--o{ USER_ROLE : grants
    PROJECT ||--o{ SCAN : has
    PROJECT ||--o{ FINDING : has
    PROJECT }o--|| POLICY : uses
    SCAN ||--o{ ANALYZER_RUN : contains
    ANALYZER_RUN ||--o{ RESULT : emits
    RESULT }o--|| FINDING : maps_to
    FINDING ||--o{ FINDING_EVENT : history
    FINDING ||--o| LLM_VERDICT : triaged_by
    FINDING ||--o{ FIX_PROPOSAL : fixed_by
    RULE ||--o{ RESULT : triggers
    RULE_PACK ||--o{ RULE : contains
```

## Core tables

### `finding`

| Column | Type | Notes |
|--------|------|-------|
| `id` | `uuid` | Primary key |
| `tenant_id` | `uuid` | RLS key |
| `project_id` | `uuid` | |
| `fingerprint` | `char(64)` | SHA-256, unique per `(project_id, fingerprint)` |
| `rule_id` | `text` | Internal rule ID, e.g. `java.sqli.jdbc-string-concat` |
| `cwe` | `int[]` | e.g. `{89}` |
| `severity` | `enum` | `critical`, `high`, `medium`, `low`, `info` |
| `state` | `enum` | `open`, `confirmed`, `false_positive`, `accepted_risk`, `fixed` |
| `file_path` | `text` | Relative to repo root |
| `start_line`, `end_line` | `int` | From latest occurrence |
| `sources` | `text[]` | Analyzers that reported it |
| `first_seen_scan_id` | `uuid` | |
| `last_seen_scan_id` | `uuid` | |
| `branch` | `text` | Default branch or MR source branch |
| `created_at`, `updated_at` | `timestamptz` | |

### `finding_event` (append-only)

| Column | Type | Notes |
|--------|------|-------|
| `id` | `bigserial` | |
| `finding_id` | `uuid` | |
| `actor_type` | `enum` | `user`, `system`, `llm` |
| `actor_id` | `text` | User ID, service name, or model version |
| `from_state`, `to_state` | `enum` | |
| `reason` | `text` | Required for user actions |
| `created_at` | `timestamptz` | |

UPDATE and DELETE on `finding_event` are revoked from the application role.

### `llm_verdict` (Phase 2)

| Column | Type | Notes |
|--------|------|-------|
| `finding_id` | `uuid` | |
| `verdict` | `enum` | `true_positive`, `false_positive`, `uncertain` |
| `confidence` | `numeric(3,2)` | 0.00 to 1.00 |
| `rationale` | `text` | |
| `evidence` | `jsonb` | List of `{file, start_line, end_line}` cited |
| `model_id` | `text` | e.g. `qwen2.5-coder-32b-instruct@sha256:...` |
| `prompt_version` | `text` | e.g. `triage/v3` |
| `analyst_decision` | `enum` | `accepted`, `rejected`, `null` |

## Tenancy enforcement

Every table carries `tenant_id`. PostgreSQL Row-Level Security is enabled on all tenant tables:

```sql
ALTER TABLE finding ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON finding
    USING (tenant_id = current_setting('app.tenant_id')::uuid);
```

Services set `app.tenant_id` per transaction from the authenticated token. Connections without the setting return zero rows.
