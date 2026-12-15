-- Local roles (T-1.1.02). Dev passwords equal the role name.
-- snupe_owner: owns the database and runs migrations (DDL).
-- snupe_app:   services; DML only, subject to Row-Level Security.
-- snupe_platform: platform console (all tenants, platform rows); grants come from migrations.
-- agent_ro:    read-only access for coding agents and debugging.

CREATE ROLE snupe_owner LOGIN PASSWORD 'snupe_owner' NOSUPERUSER NOCREATEDB NOCREATEROLE NOBYPASSRLS;
CREATE ROLE snupe_app   LOGIN PASSWORD 'snupe_app'   NOSUPERUSER NOCREATEDB NOCREATEROLE NOBYPASSRLS;
CREATE ROLE snupe_platform LOGIN PASSWORD 'snupe_platform' NOSUPERUSER NOCREATEDB NOCREATEROLE NOBYPASSRLS;
CREATE ROLE agent_ro    LOGIN PASSWORD 'agent_ro'    NOSUPERUSER NOCREATEDB NOCREATEROLE NOBYPASSRLS;

CREATE DATABASE snupe OWNER snupe_owner;

\connect snupe

-- Extensions need superuser; created here so migrations run as snupe_owner.
CREATE EXTENSION IF NOT EXISTS pgcrypto;
CREATE EXTENSION IF NOT EXISTS vector;

REVOKE ALL ON SCHEMA public FROM PUBLIC;
ALTER SCHEMA public OWNER TO snupe_owner;
GRANT USAGE ON SCHEMA public TO snupe_app, snupe_platform, agent_ro;

-- Objects created later by snupe_owner (migrations) get these grants.
ALTER DEFAULT PRIVILEGES FOR ROLE snupe_owner IN SCHEMA public
    GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO snupe_app;
ALTER DEFAULT PRIVILEGES FOR ROLE snupe_owner IN SCHEMA public
    GRANT USAGE, SELECT ON SEQUENCES TO snupe_app;
ALTER DEFAULT PRIVILEGES FOR ROLE snupe_owner IN SCHEMA public
    GRANT SELECT ON TABLES TO agent_ro;

ALTER ROLE agent_ro SET default_transaction_read_only = on;
