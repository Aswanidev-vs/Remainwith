#!/usr/bin/env bash
set -euo pipefail
# Requires: wrangler auth (npx wrangler login) and configured Cloudflare resources.
cd "$(dirname "$0")/../backend"
npm run deploy
