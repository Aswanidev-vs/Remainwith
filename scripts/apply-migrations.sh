#!/usr/bin/env bash
set -euo pipefail
# Usage: ./scripts/apply-migrations.sh <DB_NAME> [--local|--remote]
DB_NAME="${1:-remainwith-dev}"
MODE="${2:---local}"
cd "$(dirname "$0")/../backend"
npx wrangler d1 migrations apply "$DB_NAME" "$MODE"
