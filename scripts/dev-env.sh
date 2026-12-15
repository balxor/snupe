#!/usr/bin/env bash
# Print shell exports for the local stack (deploy/local/compose.yaml).
# Usage: eval "$(scripts/dev-env.sh)"
cat <<'EOF'
export SNUPE_DATABASE_URL="postgres://snupe_app:snupe_app@127.0.0.1:5432/snupe?sslmode=disable"
export SNUPE_TEST_DATABASE_URL="$SNUPE_DATABASE_URL"
export DATABASE_URL="postgres://snupe_owner:snupe_owner@127.0.0.1:5432/snupe?sslmode=disable"
export SNUPE_PLATFORM_DATABASE_URL="postgres://snupe_platform:snupe_platform@127.0.0.1:5432/snupe?sslmode=disable"
export SNUPE_TEST_ADMIN_URL="postgres://postgres:postgres@127.0.0.1:5432/postgres?sslmode=disable"
export SNUPE_AGENT_DATABASE_URL="postgres://agent_ro:agent_ro@127.0.0.1:5432/snupe?sslmode=disable"
export SNUPE_NATS_URL="nats://platform:platform@127.0.0.1:4222"
# Dev tenants (deploy/local/nats/nats.conf):
export SNUPE_DEV_TENANT_A="0a000000-0000-4000-8000-00000000000a"
export SNUPE_DEV_TENANT_A_NATS_URL="nats://tenant-a:tenant-a@127.0.0.1:4222"
export SNUPE_DEV_TENANT_B="0b000000-0000-4000-8000-00000000000b"
export SNUPE_DEV_TENANT_B_NATS_URL="nats://tenant-b:tenant-b@127.0.0.1:4222"
export BAO_ADDR="http://127.0.0.1:8200"
export BAO_TOKEN="snupe-dev"
export SNUPE_BLOBSTORE_MODE="ephemeral"
# With --profile s3 (dcloud driver tests):
export SNUPE_S3_ENDPOINT="http://127.0.0.1:8333"
export SNUPE_S3_BUCKET="snupe-local"
export SNUPE_S3_ACCESS_KEY="snupe-local"
export SNUPE_S3_SECRET_KEY="snupe-local-secret"
EOF
