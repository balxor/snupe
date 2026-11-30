---
name: db-migration
description: Write a PostgreSQL migration with goose using expand-migrate-contract, including tenant_id and RLS for new tables.
---

# Database migration

## Steps

1. Create `specs/db/migrations/<YYYYMMDDHHMMSS>_<name>.sql` with `-- +goose Up` and `-- +goose Down` sections.
2. New table checklist:
   - `tenant_id uuid NOT NULL`
   - `ALTER TABLE <t> ENABLE ROW LEVEL SECURITY;`
   - `CREATE POLICY tenant_isolation ON <t> USING (tenant_id = current_setting('app.tenant_id')::uuid);`
   - Index starting with `tenant_id`.
3. Changes to existing columns use three steps across releases:
   - Expand: add new column or table, nullable, no reads yet.
   - Migrate: write both, backfill in batches of 10,000 rows, read new.
   - Contract: drop old column in a later task.
4. Never run `UPDATE` without `WHERE` on large tables in one statement; batch it.
5. Update `specs/db/schema.sql` to the resulting schema and regenerate `sqlc` code.
6. Test: `make dev-up && make migrate`, then run down and up again to confirm reversibility.
7. Add an isolation test in `tests/isolation/` for any new tenant table.
