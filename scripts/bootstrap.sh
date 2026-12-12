#!/usr/bin/env bash
# Resolve the latest stable release once, verify SHA-256, then run its installer.
set -euo pipefail
version=""
verify_only=false
archive_dir=""
while [[ $# -gt 0 ]]; do
  case "$1" in
    --version) version="${2:?Missing version}"; shift 2 ;;
    --verify-only) verify_only=true; shift ;;
    --archive-dir) archive_dir="${2:?Missing archive directory}"; shift 2 ;;
    *) break ;;
  esac
done
if [[ -z "$version" ]]; then
  [[ -z "$archive_dir" ]] || { echo "--archive-dir requires --version." >&2; exit 1; }
  # The latest stable release redirects to a versioned tag. Resolve exactly once
  # so a concurrent release cannot mix an archive with a different manifest.
  resolved="$(curl --proto '=https' --tlsv1.2 -fsSL --retry 2 -o /dev/null -w '%{url_effective}' https://github.com/yuanweize/DozeDesk/releases/latest)"
  prefix="https://github.com/yuanweize/DozeDesk/releases/tag/"
  [[ "$resolved" == "$prefix"* ]] || { echo "No stable DozeDesk release available." >&2; exit 1; }
  version="${resolved#"$prefix"}"
fi
[[ "$version" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]] || { echo "Invalid release version." >&2; exit 1; }
[[ "$(uname -s)" == Darwin ]] || { echo "Use bootstrap.ps1 on Windows." >&2; exit 1; }
arch="$(uname -m)"
# Rosetta may report x86_64 on an Apple Silicon Mac.
if [[ "$(sysctl -n hw.optional.arm64 2>/dev/null || true)" == 1 ]]; then arch=arm64; fi
case "$arch" in arm64) arch=arm64 ;; x86_64) arch=amd64 ;; *) echo "Unsupported CPU: $arch" >&2; exit 1 ;; esac
brand=DozeDesk; executable=dozedesk
case "$version" in v0.1.*|v0.2.*|v0.3.0) brand=ScreenOff; executable=screenoff;; esac
name="$brand-$version-darwin-$arch"
base="https://github.com/yuanweize/DozeDesk/releases/download/$version"
work="$(mktemp -d "${TMPDIR:-/tmp}/dozedesk.XXXXXXXX")"
trap 'rm -rf "$work"' EXIT
if [[ -n "$archive_dir" ]]; then
  cp "$archive_dir/$name.zip" "$archive_dir/SHA256SUMS.txt" "$work/"
else
  echo "Downloading DozeDesk $version (macOS $arch)…"
  curl --proto '=https' --tlsv1.2 -fsSL --retry 2 -o "$work/$name.zip" "$base/$name.zip"
  curl --proto '=https' --tlsv1.2 -fsSL --retry 2 -o "$work/SHA256SUMS.txt" "$base/SHA256SUMS.txt"
fi
expected="$(awk -v name="$name.zip" '$2==name || $2=="./"name {print $1}' "$work/SHA256SUMS.txt")"
[[ "$expected" =~ ^[0-9a-fA-F]{64}$ ]] || { echo "Missing or ambiguous SHA-256 entry." >&2; exit 1; }
actual="$(shasum -a 256 "$work/$name.zip" | awk '{print $1}')"
[[ "$(printf '%s' "$expected" | tr '[:upper:]' '[:lower:]')" == "$actual" ]] || { echo "SHA-256 mismatch; refusing to execute." >&2; exit 1; }
echo "SHA-256 verified."
unzip -q "$work/$name.zip" -d "$work"
bin="$work/$name/$executable"
[[ -x "$bin" ]] || { echo "Executable missing from archive." >&2; exit 1; }
[[ "$("$bin" version)" == "${version#v}" ]] || { echo "Release/binary version mismatch." >&2; exit 1; }
if "$verify_only"; then echo "Verified release $version ($arch); no installation performed."; exit 0; fi
# Use the terminal for interactive setup, even when the script is piped in.
if [[ -t 0 ]]; then
  "$bin" install "$@"
elif [[ -r /dev/tty ]] && ( : </dev/tty ) 2>/dev/null; then
  "$bin" install "$@" </dev/tty
else
  "$bin" install "$@"
fi
