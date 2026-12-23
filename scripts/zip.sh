#!/usr/bin/env bash
# Package a launcher binary into a release zip. RetroArch is NOT included.
#
# Usage: scripts/zip.sh <binary> [arch-label] [version]
# The zip is FLAT (binary at the archive root) on purpose, matching the
# doscapsule release layout.
set -euo pipefail

BIN="${1:?usage: scripts/zip.sh <binary> [arch-label] [version]}"
ARCH="${2:-}"
VERSION_ARG="${3:-}"

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"
mkdir -p "$ROOT/out"

if [[ ! -f "$BIN" ]]; then
  echo "error: binary not found: $BIN (run 'make build' first)" >&2
  exit 1
fi

NAME="$(basename "$BIN")"
if [[ -n "$ARCH" ]]; then NAME="${NAME}-${ARCH}"; fi
if [[ -z "$VERSION_ARG" ]]; then
  VERSION_ARG="$("$BIN" version 2>/dev/null | awk '{print $2}' || true)"
fi
[[ -z "$VERSION_ARG" ]] && VERSION_ARG="$(date +%Y%m%d-%H%M%S)"

ZIP="$ROOT/out/${NAME}-${VERSION_ARG}.zip"
rm -f "$ZIP"
zip -j "$ZIP" "$BIN"
echo "packaged: $ZIP"
