#!/usr/bin/env bash
# Собирает Go-ядро Codef1xLink в разделяемую библиотеку.
#
#   bash scripts/build-core.sh [output-dir]
#
# Linux: libcodef1xlink.so, macOS: libcodef1xlink.dylib,
# Windows (MSYS2/MinGW): codef1xlink.dll.
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
out="${1:-$root/build/core}"

mkdir -p "$out"

case "$(uname -s)" in
    MINGW*|MSYS*|CYGWIN*) ext="dll" ;;
    Darwin*)              ext="dylib" ;;
    *)                    ext="so" ;;
esac

cd "$root/bind"

echo "==> тесты ядра"
go test ./... >/dev/null

echo "==> сборка codef1xlink.$ext"
CGO_ENABLED=1 go build \
    -trimpath \
    -buildmode=c-shared \
    -o "$out/codef1xlink.$ext" \
    ./cabi

echo "готово: $out/codef1xlink.$ext"
