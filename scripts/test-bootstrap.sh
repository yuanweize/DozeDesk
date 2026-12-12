#!/usr/bin/env bash
# Test the installer with a locally generated release archive, without installation.
set -euo pipefail
cd "$(dirname "$0")/.."
version="v$(go run ./cmd/screenoff version)"
case "$(uname -m)" in arm64) arch=arm64;; x86_64) arch=amd64;; *) exit 1;; esac
name="ScreenOff-$version-darwin-$arch"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
mkdir -p "$work/$name"
CGO_ENABLED=0 go build -o "$work/$name/screenoff" ./cmd/screenoff
(cd "$work"; zip -q -r "$name.zip" "$name"; shasum -a 256 "$name.zip" > SHA256SUMS.txt)
bash scripts/bootstrap.sh --version "$version" --archive-dir "$work" --verify-only
printf 'corrupt' >> "$work/$name.zip"
if bash scripts/bootstrap.sh --version "$version" --archive-dir "$work" --verify-only; then
  echo "Corrupted archive was accepted" >&2; exit 1
fi
echo "PASS: macOS bootstrap verifies valid archives and rejects a modified archive."
