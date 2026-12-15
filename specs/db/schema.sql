-- Snupe target schema (Phase 1). Migrations in specs/db/migrations/ must produce this schema.
-- Every tenant table: tenant_id + RLS. Application role: snupe_app (no DDL, no BYPASSRLS).

CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TYPE severity AS ENUM ('critical', 'high', 'medium', 'low', 'info');
CREATE TYPE finding_state AS ENUM ('open', 'confirmed', 'false_positive', 'accepted_risk', 'fixed');
CREATE TYPE scan_type AS ENUM ('diff', 'full');
CREATE TYPE scan_status AS ENUM ('queued', 'running', 'completed', 'partial', 'failed');
CREATE TYPE run_status AS ENUM ('queued', 'running', 'succeeded', 'failed', 'timeout');
CREATE TYPE actor_type AS ENUM ('user', 'system', 'llm');

CREATE TABLE tenant (
    id               uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name             text NOT NULL,
    deployment_class text NOT NULL DEFAULT 'pooled' CHECK (deployment_class IN ('pooled', 'dedicated')),
    soc_access_enabled boolean NOT NULL DEFAULT false,
    created_at       timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE project (
    id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id         uuid NOT NULL REFERENCES tenant(id),
    name              text NOT NULL,
    scm_provider      text NOT NULL CHECK (scm_provider IN ('github', 'gitlab', 'bitbucket', 'generic_git')),
    repo_url          text NOT NULL,
    default_branch    text NOT NULL DEFAULT 'main',
    tags              text[] NOT NULL DEFAULT '{}',
    scan_mode         text NOT NULL DEFAULT 'central' CHECK (scan_mode IN ('central', 'agent', 'ci')),
    rule_pack_channel text NOT NULL DEFAULT 'stable' CHECK (rule_pack_channel IN ('stable', 'canary')),
    created_at        timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, repo_url)
);

CREATE TABLE scan (
    id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id         uuid NOT NULL,
    project_id        uuid NOT NULL REFERENCES project(id),
    type              scan_type NOT NULL,
    status            scan_status NOT NULL DEFAULT 'queued',
    head_sha          char(40) NOT NULL,
    base_sha          char(40),
    ref               text,
    mr_iid            int,
    trigger           text NOT NULL,
    rule_pack_version text,
    rule_pack_digest  text,
    created_at        timestamptz NOT NULL DEFAULT now(),
    finished_at       timestamptz
);
CREATE INDEX scan_tenant_project_idx ON scan (tenant_id, project_id, created_at DESC);

CREATE TABLE analyzer_run (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id   uuid NOT NULL,
    scan_id     uuid NOT NULL REFERENCES scan(id),
    analyzer    text NOT NULL,
    status      run_status NOT NULL DEFAULT 'queued',
    exit_code   int,
    sarif_key   text,
    sarif_sha256 char(64),
    attempts    int NOT NULL DEFAULT 0,
    started_at  timestamptz,
    finished_at timestamptz
);
CREATE INDEX analyzer_run_scan_idx ON analyzer_run (tenant_id, scan_id);

CREATE TABLE finding (
    id                 uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id          uuid NOT NULL,
    project_id         uuid NOT NULL REFERENCES project(id),
    fingerprint        char(64) NOT NULL,
    rule_id            text NOT NULL,
    cwe                int[] NOT NULL DEFAULT '{}',
    owasp              text[] NOT NULL DEFAULT '{}',
    severity           severity NOT NULL,
    state              finding_state NOT NULL DEFAULT 'open',
    message            text NOT NULL,
    file_path          text NOT NULL,
    start_line         int NOT NULL,
    end_line           int NOT NULL,
    enclosing_symbol   text,
    snippet_enc        bytea,
    code_flow          jsonb,
    sources            text[] NOT NULL,
    branch             text NOT NULL,
    first_seen_scan_id uuid NOT NULL REFERENCES scan(id),
    last_seen_scan_id  uuid NOT NULL REFERENCES scan(id),
    accepted_until     timestamptz,
    created_at         timestamptz NOT NULL DEFAULT now(),
    updated_at         timestamptz NOT NULL DEFAULT now(),
    UNIQUE (project_id, branch, fingerprint)
);
CREATE INDEX finding_tenant_state_idx ON finding (tenant_id, project_id, state, severity);

CREATE TABLE finding_event (
    id          bigserial,
    tenant_id   uuid NOT NULL,
    finding_id  uuid NOT NULL,
    actor_type  actor_type NOT NULL,
    actor_id    text NOT NULL,
    from_state  finding_state,
    to_state    finding_state NOT NULL,
    reason      text,
    created_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (id, created_at)
) PARTITION BY RANGE (created_at);

CREATE TABLE suppression (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id   uuid NOT NULL,
    project_id  uuid NOT NULL REFERENCES project(id),
    kind        text NOT NULL CHECK (kind IN ('path', 'rule')),
    value       text NOT NULL,
    reason      text NOT NULL,
    created_by  text NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE policy (
    project_id          uuid PRIMARY KEY REFERENCES project(id),
    tenant_id           uuid NOT NULL,
    version             int NOT NULL DEFAULT 1,
    rego                text NOT NULL,
    partial_scan_passes boolean NOT NULL DEFAULT false,
    updated_at          timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE audit_log (
    id          bigserial,
    tenant_id   uuid,
    actor       text NOT NULL,
    action      text NOT NULL,
    target      text NOT NULL,
    detail      jsonb,
    prev_hash   char(64),
    hash        char(64) NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (id, created_at)
) PARTITION BY RANGE (created_at);

CREATE TABLE role_assignment (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id      uuid REFERENCES tenant(id),
    principal_type text NOT NULL CHECK (principal_type IN ('user', 'group', 'service_account')),
    principal_id   text NOT NULL,
    role           text NOT NULL CHECK (role IN ('viewer', 'developer', 'analyst', 'risk_owner', 'tenant_admin',
                                                 'platform_admin', 'rule_author', 'sre', 'support', 'soc_analyst')),
    scope          text NOT NULL CHECK (scope = 'platform' OR scope = 'tenant' OR scope LIKE 'project:%'),
    soc_tenants    uuid[],
    created_by     text NOT NULL,
    created_at     timestamptz NOT NULL DEFAULT now(),
    CHECK ((scope = 'platform') = (tenant_id IS NULL)),
    -- Platform roles only at platform scope, tenant roles never there.
    CONSTRAINT role_assignment_role_scope_check CHECK ((role IN ('platform_admin', 'rule_author', 'sre', 'support', 'soc_analyst')) = (scope = 'platform')),
    UNIQUE (tenant_id, principal_type, principal_id, role, scope)
);

-- Monthly partitions for finding_event and audit_log. Creates the partitions
-- from the current month to months_ahead months later, if missing. Partitions
-- are reachable only through the parent table: direct privileges are revoked
-- and RLS is forced with no policy. Run monthly (CronJob) by snupe_owner.
CREATE FUNCTION snupe_ensure_partitions(parent regclass, months_ahead int) RETURNS int
LANGUAGE plpgsql AS $$
DECLARE
  start date := date_trunc('month', now())::date;
  lo date;
  part text;
  r text;
  created int := 0;
BEGIN
  FOR i IN 0..months_ahead LOOP
    lo := (start + make_interval(months => i))::date;
    part := format('%s_p%s', parent::text, to_char(lo, 'YYYYMM'));
    CONTINUE WHEN to_regclass(part) IS NOT NULL;
    EXECUTE format('CREATE TABLE %I PARTITION OF %s FOR VALUES FROM (%L) TO (%L)',
                   part, parent, lo, (lo + make_interval(months => 1))::date);
    EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', part);
    EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', part);
    EXECUTE format('REVOKE ALL ON %I FROM PUBLIC', part);
    FOR r IN SELECT rolname FROM pg_roles WHERE rolname IN ('snupe_app', 'agent_ro') LOOP
      EXECUTE format('REVOKE ALL ON %I FROM %I', part, r);
    END LOOP;
    created := created + 1;
  END LOOP;
  RETURN created;
END $$;
REVOKE EXECUTE ON FUNCTION snupe_ensure_partitions(regclass, int) FROM PUBLIC;

-- Row-Level Security
DO $$
DECLARE t text;
BEGIN
  FOREACH t IN ARRAY ARRAY['project','scan','analyzer_run','finding','finding_event','suppression','policy','role_assignment'] LOOP
    EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
    EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', t);
    EXECUTE format($p$CREATE POLICY tenant_isolation ON %I
                    USING (tenant_id = current_setting('app.tenant_id', true)::uuid
                           OR tenant_id = ANY (string_to_array(nullif(current_setting('app.soc_tenants', true), ''), ',')::uuid[]))
                    WITH CHECK (tenant_id = current_setting('app.tenant_id', true)::uuid
                           OR tenant_id = ANY (string_to_array(nullif(current_setting('app.soc_tenants', true), ''), ',')::uuid[]))$p$, t);
  END LOOP;
END $$;

-- tenant and audit_log. A tenant session sees its
-- own tenant row and audit rows; platform rows (tenant_id NULL) and other
-- tenants are visible only to snupe_platform (platform console).
DO $$
DECLARE t text;
BEGIN
  FOREACH t IN ARRAY ARRAY['tenant','audit_log'] LOOP
    EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
    EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', t);
  END LOOP;
END $$;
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

-- Append-only tables
REVOKE UPDATE, DELETE ON finding_event, audit_log FROM snupe_app;

-- snupe_app may change only these tenant columns; deployment_class and the
-- rest are set by the platform console (snupe_platform).
REVOKE UPDATE ON tenant FROM snupe_app;
GRANT UPDATE (name, soc_access_enabled) ON tenant TO snupe_app;
