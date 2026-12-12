#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
VERSION="$(go run . version)"
OUT="$PWD/dist/release/v$VERSION"
mkdir -p "$OUT"
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT
for os in darwin windows; do
  for arch in amd64 arm64; do
    name="ScreenOff-v$VERSION-$os-$arch"
    dir="$WORK/$name"; mkdir -p "$dir/scripts"
    cp README.md LICENSE THIRD_PARTY_NOTICES.md "$dir/"
    cp -R docs "$dir/"
    cp assets/icon.png "$dir/ScreenOff-icon.png"
    if [ "$os" = darwin ]; then
      GOOS="$os" GOARCH="$arch" CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o "$dir/screenoff" .
      cp scripts/install.sh "$dir/scripts/"
    else
      GOOS="$os" GOARCH="$arch" CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o "$dir/screenoff.exe" .
      GOOS="$os" GOARCH="$arch" CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -H=windowsgui" -o "$dir/screenoff-agent.exe" .
      cp install.cmd "$dir/"
      cp scripts/install.ps1 "$dir/scripts/"
    fi
    (cd "$WORK" && zip -q -r "$OUT/$name.zip" "$name")
    printf 'Built %s\n' "$OUT/$name.zip"
  done
done
git archive --format=zip --prefix="ScreenOff-v$VERSION/" -o "$OUT/ScreenOff-v$VERSION-source.zip" HEAD
(cd "$OUT" && shasum -a 256 ./*.zip > SHA256SUMS.txt)
