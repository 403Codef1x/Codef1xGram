#!/usr/bin/env bash
# Копирует оверлей поверх дерева tdesktop и применяет патчи.
#
#   bash scripts/apply-overlay.sh <tdesktop-tree> [platform]
#
# platform по умолчанию desktop.
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
tree="${1:?usage: apply-overlay.sh <tdesktop-tree> [platform]}"
platform="${2:-desktop}"

overlay="$root/platform/$platform/overlay"
patches="$root/patches/$platform"

if [[ ! -d "$tree" ]]; then
    echo "нет дерева: $tree" >&2
    exit 1
fi

if [[ ! -d "$overlay" ]]; then
    echo "нет оверлея: $overlay" >&2
    exit 1
fi

echo "==> копирую оверлей $platform"
cp -R "$overlay/." "$tree/"

shopt -s nullglob
for patch in "$patches"/*.patch; do
    echo "==> применяю $(basename "$patch")"
    if ! git -C "$tree" apply --whitespace=nowarn "$patch"; then
        echo "патч не применился: $patch" >&2
        exit 1
    fi
done

echo "готово"
