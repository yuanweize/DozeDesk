#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
if [[ "$(uname -s)" != Darwin ]]; then echo "Use scripts/install.ps1 on Windows." >&2; exit 1; fi
if [[ -x ./dozedesk ]]; then exec ./dozedesk install "$@"; fi
if ! command -v go >/dev/null; then echo "Install Go 1.23+ or use a prebuilt macOS release." >&2; exit 1; fi
mkdir -p dist
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o dist/dozedesk ./cmd/dozedesk
exec dist/dozedesk install "$@"
