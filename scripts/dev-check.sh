#!/usr/bin/env bash
# Check the running local stack against T-1.1.02 (run after `make dev-up`).
# Exit code is non-zero on the first failed check.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
COMPOSE=(docker compose -f "$ROOT/deploy/local/compose.yaml" --profile s3)
eval "$("$ROOT/scripts/dev-env.sh")"
fail() { echo "FAIL: $*" >&2; exit 1; }
ok() { echo "ok   $*"; }

# AC1: every running service is healthy.
"${COMPOSE[@]}" ps --format json | jq -s -e 'length > 0 and all(.[]; .Health == "healthy")' >/dev/null \
  || fail "not all services healthy"
ok "all services healthy"

# AC6: every published port binds to 127.0.0.1, in the config and at runtime.
"${COMPOSE[@]}" config --format json \
  | jq -e '[.services[].ports[]? | .host_ip] | all(. == "127.0.0.1")' >/dev/null \
  || fail "a port in compose.yaml does not bind to 127.0.0.1"
"${COMPOSE[@]}" ps --format json \
  | jq -s -e '[.[].Publishers[]? | select(.PublishedPort > 0) | .URL] | all(. == "127.0.0.1")' >/dev/null \
  || fail "a running port binds outside 127.0.0.1"
ok "ports bound to 127.0.0.1"

# AC2: roles.
q() { psql "$1" -XAtqc "$2"; }
[ "$(q "$DATABASE_URL" "select count(*) from pg_roles where rolname in ('snupe_owner','snupe_app','snupe_platform','agent_ro') and not rolsuper and not rolbypassrls")" = 4 ] \
  || fail "roles missing or privileged"
q "$DATABASE_URL" "create table dev_check_probe(id int)" || fail "snupe_owner cannot run DDL"
trap 'q "$DATABASE_URL" "drop table if exists dev_check_probe" >/dev/null 2>&1 || true' EXIT
q "$SNUPE_DATABASE_URL" "insert into dev_check_probe values (1)" || fail "snupe_app cannot insert"
q "$SNUPE_DATABASE_URL" "create table dev_check_x(i int)" 2>/dev/null && fail "snupe_app can run DDL"
q "$SNUPE_AGENT_DATABASE_URL" "select count(*) from dev_check_probe" >/dev/null || fail "agent_ro cannot read"
q "$SNUPE_AGENT_DATABASE_URL" "insert into dev_check_probe values (2)" 2>/dev/null && fail "agent_ro can write"
[ "$(q "$DATABASE_URL" "select count(*) from pg_extension where extname in ('pgcrypto','vector')")" = 2 ] \
  || fail "pgcrypto or vector extension missing"
ok "roles snupe_owner, snupe_app, snupe_platform, agent_ro and extensions"

# AC4: JetStream with file storage on the named volume.
curl -fsS http://127.0.0.1:8222/jsz | jq -e '.config.store_dir == "/data/jetstream"' >/dev/null \
  || fail "JetStream not enabled on /data"
docker volume inspect snupe-local_nats-data >/dev/null || fail "volume snupe-local_nats-data missing"
ok "JetStream file storage on named volume"

# OpenBao dev server.
curl -fsS "$BAO_ADDR/v1/sys/health" | jq -e '.initialized and (.sealed | not)' >/dev/null \
  || fail "OpenBao not unsealed"
ok "OpenBao dev mode"

# AC3: S3 only with the s3 profile.
if "${COMPOSE[@]}" ps --services | grep -qx s3; then
  echo 's3.bucket.list' | "${COMPOSE[@]}" exec -T s3 weed shell -master=127.0.0.1:9333 2>/dev/null \
    | grep -q "$SNUPE_S3_BUCKET" || fail "bucket $SNUPE_S3_BUCKET missing"
  ok "s3 profile: bucket $SNUPE_S3_BUCKET"
else
  ok "s3 profile not started (ephemeral mode)"
fi
