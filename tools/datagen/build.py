"""Generate assets/gamedata from the clean checkouts named in sources/sources.lock.json.

Usage: python tools/datagen/build.py <source directory> [--check]
--check compares the tree and checksums to the pinned sources without writing files.
"""
import argparse
from contextlib import nullcontext
import hashlib
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile

ROOT = Path(__file__).resolve().parents[2]
ASSETS = ROOT / "assets"
DATA = ASSETS / "gamedata"
SUMS = ASSETS / "checksums.sha256"
SKIP_FILES = {"composer.json", "enums.py", "README.md", "LICENSE", "biome_definitions_full.nbt",
              "nbt_upgrade_schema_schema.json", "id_meta_upgrade_schema_schema.json"}


def source_files(path, source):
    def git(*args):
        return subprocess.check_output(["git", "-C", path, *args])

    commit = git("rev-parse", "HEAD").decode().strip()
    if commit != source["commit"]:
        sys.exit(f"{path} is at {commit}, expected {source['commit']}")
    if git("status", "--porcelain"):
        sys.exit(f"{path} has local changes")

    for entry in git("ls-files", "-z").decode().split("\0"):
        if not entry:
            continue
        parts = entry.split("/")
        if any(p.startswith(".") or p == "enums" for p in parts):
            continue
        if parts[-1] in SKIP_FILES or parts[-1].startswith("r12_to_current"):
            continue
        name = source["prefix"] + entry
        if any(not p or p.startswith((".", "_")) for p in name.split("/")) or "\\" in name or ":" in name:
            sys.exit(f"Invalid embed path: {name}")
        raw = (path / entry).read_bytes()
        if entry.endswith(".json"):
            raw = json.dumps(json.loads(raw), separators=(",", ":"), ensure_ascii=False).encode()
        yield name, raw


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("folder", type=Path)
    parser.add_argument("--check", action="store_true")
    args = parser.parse_args()
    sources = json.loads((ROOT / "sources/sources.lock.json").read_text(encoding="utf8"))["sources"]
    hashes = {}
    changed = []
    actual = {p.relative_to(DATA).as_posix() for p in DATA.rglob("*") if p.is_file()}
    with tempfile.TemporaryDirectory(dir=ROOT) if not args.check else nullcontext() as temp:
        for source in sources:
            for name, raw in source_files(args.folder / source["name"], source):
                if name in hashes:
                    sys.exit(f"Duplicate asset: {name}")
                hashes[name] = hashlib.sha256(raw).hexdigest()
                if name in actual and (DATA / name).read_bytes() == raw:
                    continue
                changed.append(name)
                if not args.check:
                    target = Path(temp) / name
                    target.parent.mkdir(parents=True, exist_ok=True)
                    target.write_bytes(raw)

        extra = sorted(actual - hashes.keys())
        if extra:
            sys.exit("Review and remove obsolete files: " + ", ".join(extra))
        sums = "".join(f"{hashes[n]}  gamedata/{n}\n" for n in sorted(hashes)).encode()
        if args.check:
            if changed or SUMS.read_bytes() != sums:
                sys.exit("Data or checksums differ from pinned sources: " + ", ".join(changed))
        else:
            for name in changed:
                dest = DATA / name
                dest.parent.mkdir(parents=True, exist_ok=True)
                os.replace(Path(temp) / name, dest)
            tmp = Path(temp) / SUMS.name
            tmp.write_bytes(sums)
            os.replace(tmp, SUMS)
    print(f"{len(hashes)} files verified, {len(changed)} updated.")


if __name__ == "__main__":
    main()
