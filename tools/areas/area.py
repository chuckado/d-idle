#!/usr/bin/env python3
"""What an area session asks about its area. Standard library; `test` needs `go`, the rest only git.

  python3 -I tools/areas/area.py list                      # the areas and how many files each claims
  python3 -I tools/areas/area.py files bot/vault           # every tracked file of the area
  python3 -I tools/areas/area.py slice vault               # the same name in every lane (bot/vault, api/vault, ui/vault ...)
  python3 -I tools/areas/area.py pkgs bot/vault            # its Go packages as ./paths (whole directories only)
  python3 -I tools/areas/area.py of <path>...              # the area of each path
  python3 -I tools/areas/area.py touched [--base origin/main]   # areas the branch's diff touches, one per line
  python3 -I tools/areas/area.py test bot/vault [--base REF]    # the area's tests as CI runs them (short, no game tables, -p 1)

`test` runs `D2_TABLES_DIR=/nonexistent go test -short -count=1 -p 1` on the area's packages, then `go test ./tools/areas`
(the import rules). With --base it first prints the areas the diff touches and runs nothing when the area is not among them.
The area manifest is tools/areas/areas.tsv; the lane manifest is tools/lanes/lanes.tsv (the draft of the lanes proposal
until card lanemanifest lands).
"""
import collections
import os
import resource
import shutil
import subprocess
import sys
import time
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
AREAS = Path(__file__).with_name("areas.tsv")
LANES = [ROOT / "tools/lanes/lanes.tsv", ROOT / "docs/research/lane-drafts/lanes-draft.tsv"]


def load(path):
    rules = []
    for line in Path(path).read_text().splitlines():
        if line.strip() and not line.startswith("#"):
            f = line.split("\t")
            rules.append((f[0], f[1]))
    rules.sort(key=lambda r: -len(r[0]))
    return rules


def lane_of(path, lanes):
    for p, lane in lanes:
        if path == p or (p.endswith("/") and path.startswith(p)):
            return lane
    return "?"


def area_of(path, areas, lanes):
    for p, a in areas:
        if path.startswith(p):
            return a
    return lane_of(path, lanes) + "/-"


def git(*a):
    return subprocess.run(("git",) + a, cwd=ROOT, capture_output=True, text=True, check=True).stdout


def packages(area, areas, lanes, files):
    dirs = sorted({os.path.dirname(f) for f in files if f.endswith(".go")})
    return [d for d in dirs if area_of(d + "/", areas, lanes) == area]


def main(argv):
    if not argv or argv[0] in ("-h", "--help"):
        print(__doc__)
        return 2
    lanes = load(next(p for p in LANES if p.exists()))
    areas = load(AREAS)
    files = git("ls-files").splitlines()
    cmd, args = argv[0], [a for a in argv[1:] if not a.startswith("--")]
    base = argv[argv.index("--base") + 1] if "--base" in argv else None
    if base:
        args = [a for a in args if a != base]

    def touched(ref):
        mb = git("merge-base", ref, "HEAD").strip()
        return collections.Counter(area_of(f, areas, lanes) for f in git("diff", "--name-only", mb, "HEAD").splitlines())

    if cmd == "list":
        n = collections.Counter(area_of(f, areas, lanes) for f in files)
        for a in sorted(n):
            if not a.endswith("/-"):
                print(f"{a:14} {n[a]:5} files")
    elif cmd == "files":
        print("\n".join(f for f in files if area_of(f, areas, lanes) in args))
    elif cmd == "slice":
        for f in files:
            a = area_of(f, areas, lanes)
            if a.split("/")[1] in args:
                print(f"{a}\t{f}")
    elif cmd == "pkgs":
        print(" ".join("./" + d for a in args for d in packages(a, areas, lanes, files)))
    elif cmd == "of":
        for p in args:
            print(f"{area_of(p, areas, lanes)}\t{p}")
    elif cmd == "touched":
        for a, n in sorted(touched(base or "origin/main").items()):
            print(f"{a}\t{n}")
    elif cmd == "test":
        go = os.environ.get("GO") or shutil.which("go") or str(Path.home() / ".local/bin/go")
        rc = 0
        for a in args:
            if base and a not in touched(base):
                print(f"area {a}: the diff against {base} does not touch it, nothing to run")
                continue
            pk = ["./" + d for d in packages(a, areas, lanes, files)]
            env = dict(os.environ, D2_TABLES_DIR="/nonexistent")
            t0 = time.time()
            for what, cmdline in (("vet", [go, "vet"] + pk), ("test", [go, "test", "-short", "-count=1", "-p", "1"] + pk + ["./tools/areas"])):
                print("+ " + ("D2_TABLES_DIR=/nonexistent " if what == "test" else "") + " ".join(cmdline), flush=True)
                rc |= subprocess.run(cmdline, cwd=ROOT, env=env).returncode
            peak = resource.getrusage(resource.RUSAGE_CHILDREN).ru_maxrss // 1024
            print(f"area {a}: {len(pk)} packages, {time.time() - t0:.0f} s, largest process {peak} MB, {'ok' if rc == 0 else 'FAIL'}")
        return 1 if rc else 0
    else:
        print(__doc__)
        return 2
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
