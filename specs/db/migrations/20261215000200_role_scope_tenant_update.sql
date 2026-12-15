-- Review fixes (T-1.1.04): platform roles only at platform scope; snupe_app
-- may update only tenant.name and tenant.soc_access_enabled.

-- +goose Up
ALTER TABLE role_assignment ADD CONSTRAINT role_assignment_role_scope_check CHECK ((role IN ('platform_admin', 'rule_author', 'sre', 'support', 'soc_analyst')) = (scope = 'platform'));
-- snupe_app may change only these tenant columns; deployment_class and the
-- rest are set by the platform console (snupe_platform).
REVOKE UPDATE ON tenant FROM snupe_app;
GRANT UPDATE (name, soc_access_enabled) ON tenant TO snupe_app;

-- +goose Down
REVOKE UPDATE (name, soc_access_enabled) ON tenant FROM snupe_app;
GRANT UPDATE ON tenant TO snupe_app;
ALTER TABLE role_assignment DROP CONSTRAINT IF EXISTS role_assignment_role_scope_check;
