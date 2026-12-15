-- RLS on tenant and audit_log, platform role access (T-1.1.04 follow-up).
-- Requires role snupe_platform (deploy/local/postgres/init/01-roles.sql).

-- +goose Up
-- tenant and audit_log (migration 20261215000100). A tenant session sees its
-- own tenant row and audit rows; platform rows (tenant_id NULL) and other
-- tenants are visible only to snupe_platform (platform console).
-- +goose StatementBegin
DO $$
DECLARE t text;
BEGIN
  FOREACH t IN ARRAY ARRAY['tenant','audit_log'] LOOP
    EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
    EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', t);
  END LOOP;
END $$;
-- +goose StatementEnd
CREATE POLICY tenant_isolation ON tenant
    USING (id = current_setting('app.tenant_id', true)::uuid
           OR id = ANY (string_to_array(nullif(current_setting('app.soc_tenants', true), ''), ',')::uuid[]))
    WITH CHECK (id = current_setting('app.tenant_id', true)::uuid);
CREATE POLICY tenant_isolation ON audit_log
    USING (tenant_id = current_setting('app.tenant_id', true)::uuid
           OR tenant_id = ANY (string_to_array(nullif(current_setting('app.soc_tenants', true), ''), ',')::uuid[]))
    WITH CHECK (tenant_id = current_setting('app.tenant_id', true)::uuid
           OR tenant_id = ANY (string_to_array(nullif(current_setting('app.soc_tenants', true), ''), ',')::uuid[]));
CREATE POLICY platform_access ON tenant TO snupe_platform USING (true) WITH CHECK (true);
CREATE POLICY platform_access ON audit_log TO snupe_platform USING (true) WITH CHECK (true);
CREATE POLICY platform_access ON role_assignment TO snupe_platform USING (true) WITH CHECK (true);
GRANT SELECT, INSERT, UPDATE ON tenant TO snupe_platform;
GRANT SELECT, INSERT ON audit_log TO snupe_platform;
GRANT USAGE ON SEQUENCE audit_log_id_seq TO snupe_platform;
GRANT SELECT, INSERT, UPDATE, DELETE ON role_assignment TO snupe_platform;

-- +goose Down
DROP POLICY IF EXISTS platform_access ON role_assignment;
DROP POLICY IF EXISTS platform_access ON audit_log;
DROP POLICY IF EXISTS platform_access ON tenant;
DROP POLICY IF EXISTS tenant_isolation ON audit_log;
DROP POLICY IF EXISTS tenant_isolation ON tenant;
REVOKE ALL ON tenant, audit_log, role_assignment FROM snupe_platform;
REVOKE ALL ON SEQUENCE audit_log_id_seq FROM snupe_platform;
ALTER TABLE audit_log NO FORCE ROW LEVEL SECURITY;
ALTER TABLE audit_log DISABLE ROW LEVEL SECURITY;
ALTER TABLE tenant NO FORCE ROW LEVEL SECURITY;
ALTER TABLE tenant DISABLE ROW LEVEL SECURITY;
