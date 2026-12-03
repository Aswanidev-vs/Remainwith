#!/usr/bin/env bash
set -euo pipefail

# Deploy the backend Go/WASM Worker to Cloudflare.
# Prerequisites:
#   - Wrangler v4 authenticated: npx wrangler login (or wrangler whoami)
#   - D1 database exists and database_id is set in backend/wrangler.jsonc
#   - R2 bucket exists ONLY after dashboard enablement (code 10042 blocker) - do not deploy with missing bucket
#   - Secrets set as needed: npx wrangler secret put JWT_SECRET --config backend/wrangler.jsonc
#
# Free-tier guardrail: confirm quotas in Cloudflare dashboard before production use.

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT/backend"

echo "==> Wrangler version"
npx wrangler --version

echo "==> Deploying backend worker (dry-run optional: npx wrangler deploy --dry-run)"
npm run deploy
