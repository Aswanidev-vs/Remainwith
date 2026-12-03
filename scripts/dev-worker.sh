#!/usr/bin/env bash
set -euo pipefail

# Local development for backend Worker.
# Prerequisites: npm dependencies installed in backend/, wrangler authenticated for remote bindings if needed.
# Local D1/R2 emulation is used by default unless bindings are configured with remote: true.

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT/backend"

echo "==> Wrangler version"
npx wrangler --version

echo "==> Starting wrangler dev"
npm run dev
