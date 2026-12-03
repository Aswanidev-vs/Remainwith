#!/usr/bin/env bash
set -euo pipefail

# Apply D1 migrations for the backend worker.
# Usage:
#   ./scripts/apply-migrations.sh <DB_NAME> [--local|--remote]
# Examples:
#   ./scripts/apply-migrations.sh remainwith-dev --local
#   ./scripts/apply-migrations.sh remainwith-dev --remote
#
# Notes:
# - Requires wrangler v4.110.0+ (authenticated for --remote).
# - migrations_dir is configured in backend/wrangler.jsonc as ../migrations.
# - Free tier: monitor D1 read/write/row/storage quotas.

DB_NAME="${1:-remainwith-dev}"
MODE="${2:---local}"

if [[ "$MODE" != "--local" && "$MODE" != "--remote" ]]; then
  echo "ERROR: MODE must be --local or --remote" >&2
  exit 1
fi

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT/backend"

echo "==> Wrangler version"
npx wrangler --version

echo "==> Applying D1 migrations to $DB_NAME ($MODE)"
npx wrangler d1 migrations apply "$DB_NAME" "$MODE"
