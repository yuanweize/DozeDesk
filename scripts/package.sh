#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
VERSION="$(go run ./cmd/screenoff version)"
OUT="$PWD/dist/release/v$VERSION"
mkdir -p "$OUT"
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT
for os in darwin windows; do
  for arch in amd64 arm64; do
    name="ScreenOff-v$VERSION-$os-$arch"
    dir="$WORK/$name"; mkdir -p "$dir/scripts"
    cp LICENSE THIRD_PARTY_NOTICES.md "$dir/"
    sed 's|internal/screenoff/assets/icon.svg|ScreenOff-icon.svg|g' README.md > "$dir/README.md"
    cp -R docs "$dir/"
    cp internal/screenoff/assets/icon.svg "$dir/ScreenOff-icon.svg"
    if [ "$os" = darwin ]; then
      GOOS="$os" GOARCH="$arch" CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o "$dir/screenoff" ./cmd/screenoff
      cp scripts/install.sh scripts/bootstrap.sh "$dir/scripts/"
    else
      GOOS="$os" GOARCH="$arch" CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o "$dir/screenoff.exe" ./cmd/screenoff
      GOOS="$os" GOARCH="$arch" CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -H=windowsgui" -o "$dir/screenoff-agent.exe" ./cmd/screenoff
      cp install.cmd "$dir/"
      cp scripts/install.ps1 scripts/bootstrap.ps1 "$dir/scripts/"
    fi
    (cd "$WORK" && zip -q -r "$OUT/$name.zip" "$name")
    printf 'Built %s\n' "$OUT/$name.zip"
  done
done
git archive --format=zip --prefix="ScreenOff-v$VERSION/" -o "$OUT/ScreenOff-v$VERSION-source.zip" HEAD
cp scripts/bootstrap.sh scripts/bootstrap.ps1 "$OUT/"
(cd "$OUT" && shasum -a 256 ./*.zip ./bootstrap.sh ./bootstrap.ps1 > SHA256SUMS.txt)
