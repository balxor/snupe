---
name: contract-change
description: Change an API (OpenAPI), event (AsyncAPI), database schema or LLM JSON schema without breaking consumers. Use for any change under specs/.
---

# Change a contract

## Classify the change

| Change | Class |
|--------|-------|
| Add optional field, add endpoint, add event type | Non-breaking |
| Add required request field, remove or rename field, change type, change enum values | Breaking |

## Non-breaking

1. Edit the spec in `specs/`.
2. Regenerate code: `make generate` (runs `oapi-codegen`, `sqlc`).
3. `make contract-test`.
4. Update consumers if they should use the new field.

## Breaking

1. Do not edit the existing version in place.
   - API: add the new shape under `/v2/...` or as a new field, keep the old one, mark old as `deprecated: true`.
   - Event: publish a new payload version with `schema_version` incremented; consumers accept both for one release.
   - DB: follow `.agents/skills/db-migration/SKILL.md` (expand, migrate, contract).
2. Add an ADR if the change alters a documented decision.
3. List every consumer in the PR description (search for the operation ID, subject or table name).
4. Removal of the old version happens in a later task, at least one release after.
