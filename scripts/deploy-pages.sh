#!/usr/bin/env bash
set -euo pipefail

# Deploy frontend to Cloudflare Pages.
# Prerequisites:
#   - Wrangler v4 authenticated: npx wrangler login (or wrangler whoami)
#   - Bun installed (frontend uses bun) OR use npm run build
#   - Pages project exists: remainwith (custom domain: https://remainwith.aswanidev.xyz/, also remainwith.pages.dev)
#
# Frontend build config (Cloudflare Pages):
#   Build command: bun run build
#   Build output directory: dist
#   Root directory: frontend
#
# Free-tier guardrail: confirm Pages/Workers quotas in Cloudflare dashboard before production use.

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT/frontend"

echo "==> Wrangler version"
npx wrangler --version

echo "==> Building frontend"
if command -v bun >/dev/null 2>&1; then
  bun run build
else
  npm run build
fi

echo "==> Deploying to Cloudflare Pages (project: remainwith, production branch: main)"
npx wrangler pages deploy dist --project-name remainwith --branch main --commit-dirty=true