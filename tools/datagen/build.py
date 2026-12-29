"""Packs the game data into assets/gamedata.zip and writes assets/checksums.sha256.

usage: python tools/datagen/build.py <folder with the checked out sources> [--check]

The folder has one checkout for each source in sources/sources.lock.json, named like the source and at the commit
given there. With --check nothing is written: the files in the archive must be the same as those that are already here. The archive
itself may differ in a few bytes between computers, as they don't all have the same compression library.
"""
import hashlib, io, json, os, subprocess, sys, zipfile

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
SKIP_FILES = {"composer.json", "enums.py", "README.md", "LICENSE", "biome_definitions_full.nbt",
              "nbt_upgrade_schema_schema.json", "id_meta_upgrade_schema_schema.json"}


def check_commit(path, source):
    have = subprocess.run(["git", "-C", path, "rev-parse", "HEAD"], capture_output=True, text=True).stdout.strip()
    if have != source["commit"]:
        sys.exit("%s is at commit %s, but sources.lock.json says %s" % (path, have or "?", source["commit"]))
    if subprocess.run(["git", "-C", path, "status", "--porcelain"], capture_output=True, text=True).stdout.strip():
        sys.exit("%s has local changes" % path)


def add(z, base, prefix):
    for root, dirs, files in os.walk(base):
        dirs[:] = sorted(d for d in dirs if not d.startswith(".") and d != "enums")
        for f in sorted(files):
            if f in SKIP_FILES or f.startswith(".") or f.startswith("r12_to_current"):
                continue
            p = os.path.join(root, f)
            with open(p, "rb") as h:
                raw = h.read()
            if f.endswith(".json"):
                raw = json.dumps(json.loads(raw), separators=(",", ":"), ensure_ascii=False).encode()
            name = prefix + os.path.relpath(p, base).replace(os.sep, "/")
            # A fixed date keeps the archive identical when nothing changed.
            info = zipfile.ZipInfo(name, (2020, 1, 1, 0, 0, 0))
            info.create_system = 0  # else it depends on the system
            z.writestr(info, raw, zipfile.ZIP_DEFLATED, 9)


def checksums(archive):
    lines = ["%s  gamedata.zip" % hashlib.sha256(archive).hexdigest()]
    with zipfile.ZipFile(io.BytesIO(archive)) as z:
        lines += ["%s  gamedata.zip/%s" % (hashlib.sha256(z.read(n)).hexdigest(), n) for n in sorted(z.namelist())]
    return ("\n".join(lines) + "\n").encode()


def write(name, data):
    path = os.path.join(ROOT, "assets", name)
    with open(path + ".tmp", "wb") as h:
        h.write(data)
    os.replace(path + ".tmp", path)  # a failed run leaves the old file


def main():
    args = [a for a in sys.argv[1:] if a != "--check"]
    if len(args) != 1:
        sys.exit(__doc__)
    with open(os.path.join(ROOT, "sources", "sources.lock.json"), encoding="utf8") as h:
        sources = json.load(h)["sources"]
    out = io.BytesIO()
    with zipfile.ZipFile(out, "w") as z:
        for s in sources:
            path = os.path.join(args[0], s["name"])
            check_commit(path, s)
            add(z, path, s["prefix"])
    files = {"gamedata.zip": out.getvalue(), "checksums.sha256": checksums(out.getvalue())}
    if "--check" in sys.argv:
        with open(os.path.join(ROOT, "assets", "checksums.sha256"), encoding="utf8") as h:
            have = h.read().splitlines()
        want = files["checksums.sha256"].decode().splitlines()
        # The first line is the archive itself. That it fits to its checksum is up to go test.
        different = sorted(l.split("  ", 1)[1] for l in set(have[1:]) ^ set(want[1:]))
        if different:
            sys.exit("These files are not what the sources give:\n" + "\n".join(dict.fromkeys(different)))
        print("All files are what the sources give.")
        return
    for name, data in files.items():
        write(name, data)
    print(len(files["gamedata.zip"]) // 1024, "KB,", files["checksums.sha256"].count(b"\n") - 1, "files")


main()
