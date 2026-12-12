#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
VERSION="$(go run ./cmd/dozedesk version)"
OUT="$PWD/dist/release/v$VERSION"
mkdir -p "$OUT"
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT
for os in darwin windows; do
  for arch in amd64 arm64; do
    name="DozeDesk-v$VERSION-$os-$arch"
    dir="$WORK/$name"; mkdir -p "$dir/scripts"
    cp LICENSE THIRD_PARTY_NOTICES.md CONTRIBUTING.md SECURITY.md CHANGELOG.md "$dir/"
    cp scripts/bootstrap.sh scripts/bootstrap.ps1 "$dir/scripts/"
    sed 's|internal/dozedesk/assets/icon.svg|DozeDesk-icon.svg|g' README.md > "$dir/README.md"
    cp -R docs "$dir/"
    cp internal/dozedesk/assets/icon.svg "$dir/DozeDesk-icon.svg"
    if [ "$os" = darwin ]; then
      GOOS="$os" GOARCH="$arch" CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o "$dir/dozedesk" ./cmd/dozedesk
      cp scripts/install.sh "$dir/scripts/"
    else
      GOOS="$os" GOARCH="$arch" CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o "$dir/dozedesk.exe" ./cmd/dozedesk
      GOOS="$os" GOARCH="$arch" CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -H=windowsgui" -o "$dir/dozedesk-agent.exe" ./cmd/dozedesk
      cp install.cmd "$dir/"
      cp scripts/install.ps1 "$dir/scripts/"
    fi
    python3 scripts/check-docs.py --root "$dir"
    (cd "$WORK" && zip -q -r "$OUT/$name.zip" "$name")
    printf 'Built %s\n' "$OUT/$name.zip"
  done
done
git archive --format=zip --prefix="DozeDesk-v$VERSION/" -o "$OUT/DozeDesk-v$VERSION-source.zip" HEAD
cp scripts/bootstrap.sh scripts/bootstrap.ps1 "$OUT/"
(cd "$OUT" && shasum -a 256 ./*.zip ./bootstrap.sh ./bootstrap.ps1 > SHA256SUMS.txt)
