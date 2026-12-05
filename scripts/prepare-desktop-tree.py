#!/usr/bin/env python3
"""Готовит чистое дерево tdesktop для сборки Codef1xGram.

Клонирует апстрим в отдельный каталог (vendor не трогается), копирует оверлей
и применяет патчи. Пример:

    python scripts/prepare-desktop-tree.py --destination build/desktop
    python scripts/prepare-desktop-tree.py --destination build/desktop --ref v6.0.0

Ревизию лучше фиксировать тегом или SHA, а не плавающим master.
"""

from __future__ import annotations

import argparse
import json
import shutil
import subprocess
import sys
import time
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
DEFAULT_URL = "https://github.com/telegramdesktop/tdesktop.git"


def run(cmd: list[str], cwd: Path | None = None) -> None:
    print("+", " ".join(cmd))
    subprocess.run(cmd, cwd=cwd, check=True)


def is_git_checkout(path: Path) -> bool:
    return (path / ".git").exists()


def checkout(url: str, ref: str, destination: Path) -> None:
    if is_git_checkout(destination):
        print(f"==> использую существующее дерево {destination}")
        run(["git", "fetch", "--depth", "1", "origin", ref], cwd=destination)
        run(["git", "checkout", "--detach", "FETCH_HEAD"], cwd=destination)
    else:
        if destination.exists() and any(destination.iterdir()):
            raise SystemExit(f"каталог не пуст: {destination}")
        destination.mkdir(parents=True, exist_ok=True)
        run(["git", "init", str(destination)])
        run(["git", "-C", str(destination), "remote", "add", "origin", url])
        run(["git", "-C", str(destination), "fetch", "--depth", "1", "origin", ref])
        run(["git", "-C", str(destination), "checkout", "--detach", "FETCH_HEAD"])

    run(
        [
            "git",
            "-C",
            str(destination),
            "submodule",
            "update",
            "--init",
            "--recursive",
            "--depth",
            "1",
        ]
    )


def copy_overlay(destination: Path) -> None:
    overlay = ROOT / "platform" / "desktop" / "overlay"
    if not overlay.is_dir():
        raise SystemExit(f"нет оверлея: {overlay}")
    print(f"==> копирую оверлей из {overlay}")
    shutil.copytree(overlay, destination, dirs_exist_ok=True)


def apply_patches(destination: Path) -> None:
    patches = sorted((ROOT / "patches" / "desktop").glob("*.patch"))
    if not patches:
        print("==> патчей нет, пропускаю")
        return

    for patch in patches:
        print(f"==> применяю {patch.name}")
        result = None
        for args in (["apply", "--whitespace=nowarn"], ["apply", "--3way"]):
            result = subprocess.run(
                ["git", "-C", str(destination), *args, str(patch)],
                text=True,
                capture_output=True,
            )
            if result.returncode == 0:
                break
        if result is None or result.returncode != 0:
            if result is not None:
                sys.stderr.write(result.stderr)
            raise SystemExit(f"патч не применился: {patch.name}")


def write_metadata(destination: Path, url: str, ref: str) -> None:
    meta = {
        "url": url,
        "ref": ref,
        "prepared_at": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
    }
    (destination / ".codef1x-source.json").write_text(
        json.dumps(meta, indent=2) + "\n", encoding="utf-8"
    )


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument(
        "--destination",
        default=str(ROOT / "build" / "desktop"),
        help="куда клонировать tdesktop (по умолчанию build/desktop)",
    )
    parser.add_argument(
        "--ref",
        default="v7.5.1",
        help="тег, ветка или SHA tdesktop (по умолчанию v7.5.1)",
    )
    parser.add_argument("--url", default=DEFAULT_URL, help="URL репозитория tdesktop")
    args = parser.parse_args()

    destination = Path(args.destination).resolve()
    print(f"==> tdesktop {args.ref} -> {destination}")

    checkout(args.url, args.ref, destination)
    copy_overlay(destination)
    apply_patches(destination)
    write_metadata(destination, args.url, args.ref)

    print("готово. Собирайте:")
    print(f"  cmake -S {destination} -B {destination / 'out'}")
    print(f"  cmake --build {destination / 'out'} --config Release")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
