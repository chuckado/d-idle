#!/usr/bin/env python3
"""Numbers behind docs/research/lanes-proposal-2026-12-14.md. Read-only; standard library; needs `go` and `git` on PATH.

  python3 -I docs/research/lane-drafts/lanegraph.py [--manifest FILE] [--since 2026-11-14] [--top 25]

Reads the draft lane manifest (longest path prefix wins), then prints:
  1. files and Go lines per lane, files no rule matches
  2. the lane x lane import-edge table for the Go packages (production imports only, tests excluded)
  3. the edges that break the layering (ALLOWED below), most frequent target first
  4. fan-in of every core package from outside core
  5. commits since --since: how many touch one code lane, two, three or more (commons and board files ignored)
  6. branches merged since --since: one lane, one lane plus core, or more (the ones the split rule would cut in two)
The layering binds internal/ packages; cmd/, tools/, deploy/ and release/ mains are composition roots and are listed apart.
"""
import collections
import os
import shutil
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[3]
MOD = "d2lod-bot/"
CODE = ["ui", "api", "bot", "core", "lab", "ship", "ops"]
# lane -> lanes its internal/ packages may import
ALLOWED = {
    "core": {"core"},
    "bot": {"core", "bot"},
    "api": {"core", "bot", "api"},
    "lab": {"core", "bot", "api", "lab"},
    "ship": {"core", "ship"},
    "ops": {"core", "ops"},
    "ui": {"core", "bot", "api", "ui"},
}


def sh(*a):
    return subprocess.run(a, cwd=ROOT, capture_output=True, text=True, check=True).stdout


def load_manifest(path):
    rules = []
    for line in Path(path).read_text().splitlines():
        if not line.strip() or line.startswith("#"):
            continue
        p, lane = line.split("\t")
        rules.append((p, lane))
    rules.sort(key=lambda r: -len(r[0]))
    return rules


def lane_of(path, rules):
    for p, lane in rules:
        if path == p or (p.endswith("/") and path.startswith(p)):
            return lane
    return None


def go_packages():
    go = os.environ.get("GO") or shutil.which("go")
    if not go:
        sys.exit("lanegraph: no go on PATH (set GO=/path/to/go)")
    out = sh(go, "list", "-f", "{{.ImportPath}}|{{.Dir}}|{{join .Imports \",\"}}|{{join .GoFiles \",\"}}", "./...")
    pk = {}
    for line in out.splitlines():
        ip, d, imps, files = line.split("|")
        if not ip.startswith(MOD):
            continue
        rel = ip[len(MOD):]
        loc = 0
        for f in files.split(","):
            if f:
                with open(os.path.join(d, f), errors="ignore") as fh:
                    loc += sum(1 for _ in fh)
        pk[rel] = ({x[len(MOD):] for x in imps.split(",") if x.startswith(MOD)}, loc)
    return pk


def main(argv):
    manifest, since, top = Path(__file__).with_name("lanes-draft.tsv"), "2026-11-14", 25
    for i, a in enumerate(argv):
        if a == "--manifest":
            manifest = argv[i + 1]
        if a == "--since":
            since = argv[i + 1]
        if a == "--top":
            top = int(argv[i + 1])
    rules = load_manifest(manifest)
    files = sh("git", "ls-files").splitlines()
    by = collections.Counter()
    none = []
    for f in files:
        lane = lane_of(f, rules)
        by[lane] += 1
        if lane is None:
            none.append(f)
    pk = go_packages()
    plane = {p: lane_of(p + "/x.go", rules) for p in pk}
    pkgs, loc = collections.Counter(), collections.Counter()
    for p, (_, n) in pk.items():
        pkgs[plane[p]] += 1
        loc[plane[p]] += n
    print(f"== 1. size per lane ({len(files)} tracked files, {len(pk)} Go packages, head {sh('git', 'rev-parse', '--short', 'HEAD').strip()})")
    print(f"{'lane':8} {'files':>6} {'go pkgs':>8} {'go lines (no tests)':>20}")
    for lane in CODE + ["board", "commons"]:
        print(f"{lane:8} {by[lane]:6} {pkgs[lane]:8} {loc[lane]:20}")
    print(f"files no rule matches: {len(none)} {none[:10]}")

    def is_root(p):
        return not p.startswith("internal/") and not p.startswith("data/") and p not in ("web", "web/live")

    for title, pred in (("internal/ and embedded data packages", lambda p: not is_root(p)), ("composition roots (cmd/, tools/, deploy/, release/, apps/)", is_root)):
        edges = collections.Counter()
        for p, (imps, _) in pk.items():
            if not pred(p):
                continue
            for q in imps:
                edges[(plane[p], plane[q])] += 1
        print(f"\n== 2. import edges, importer lane (row) -> imported lane (column): {title}")
        print(f"{'':8}" + "".join(f"{c:>7}" for c in CODE))
        for r in CODE:
            print(f"{r:8}" + "".join(f"{edges[(r, c)]:7}" for c in CODE))

    bad = []
    for p, (imps, _) in pk.items():
        if is_root(p):
            continue
        for q in imps:
            if plane[q] not in ALLOWED.get(plane[p], set()):
                bad.append((plane[p], plane[q], p, q))
    print(f"\n== 3. layering violations among internal/ packages: {len(bad)} edges")
    for (a, b), n in collections.Counter((a, b) for a, b, _, _ in bad).most_common():
        print(f"  {a} -> {b}: {n}")
    for a, b, p, q in sorted(bad)[:top * 4]:
        print(f"    {a}->{b}  {p} imports {q}")

    print("\n== 4. core packages: importers outside core (internal + roots), top", top)
    fan = collections.Counter()
    fan_lanes = collections.defaultdict(collections.Counter)
    for p, (imps, _) in pk.items():
        for q in imps:
            if plane[q] == "core" and plane[p] != "core":
                fan[q] += 1
                fan_lanes[q][plane[p]] += 1
    for q, n in fan.most_common(top):
        print(f"  {q:28} {n:4}  " + " ".join(f"{k}={v}" for k, v in sorted(fan_lanes[q].items())))

    print(f"\n== 5. commits since {since} (no merges) by number of code lanes touched; commons and board files ignored")
    log = sh("git", "log", f"--since={since}", "--no-merges", "--format=@%h", "--name-only")
    spans, pairs, per = collections.Counter(), collections.Counter(), collections.Counter()
    cur = None
    commits = []
    for line in log.splitlines():
        if line.startswith("@"):
            cur = set()
            commits.append(cur)
        elif line.strip():
            lane = lane_of(line, rules)
            if lane in CODE:
                cur.add(lane)
    for s in commits:
        spans[len(s)] += 1
        for lane in s:
            per[lane] += 1
        if len(s) >= 2:
            for a in s:
                for b in s:
                    if a < b:
                        pairs[(a, b)] += 1
    tot = sum(spans.values())
    for k in sorted(spans):
        print(f"  {k} code lanes: {spans[k]:5} ({100 * spans[k] // max(tot, 1)} %)")
    print("  commits per lane: " + " ".join(f"{k}={per[k]}" for k in CODE))
    print("  lane pairs in one commit: " + ", ".join(f"{a}+{b}={n}" for (a, b), n in pairs.most_common(12)))

    print(f"\n== 6. branches merged to main since {since} (first-parent merge commits) by the code lanes their diff touches")
    merges = sh("git", "log", f"--since={since}", "--merges", "--first-parent", "--format=%H").split()
    shape, split_pairs, n_code = collections.Counter(), collections.Counter(), 0
    branch_lanes = []
    for m in merges:
        names = sh("git", "diff", "--name-only", m + "^1", m).splitlines()
        lanes = {lane_of(f, rules) for f in names} & set(CODE)
        if not lanes:
            shape["no code lane (docs, cards)"] += 1
            continue
        n_code += 1
        branch_lanes.append((m, lanes))
        rest = lanes - {"core"}
        if len(lanes) == 1:
            shape["one lane"] += 1
        elif len(rest) <= 1:
            shape["one lane plus core"] += 1
        else:
            shape["two or more lanes besides core (would be split into linked cards)"] += 1
            split_pairs["+".join(sorted(rest))] += 1
    per_lane, alone = collections.Counter(), collections.Counter()
    for m, lanes in branch_lanes:
        for lane in lanes:
            per_lane[lane] += 1
            if len(lanes - {"core"}) <= 1 and (lane != "core" or len(lanes) == 1):
                alone[lane] += 1
    print("  per lane, branches that stay inside it (core may ride along): " + ", ".join(f"{k} {alone[k]}/{per_lane[k]}" for k in CODE))
    for k, v in shape.most_common():
        print(f"  {v:5}  {k}")
    print(f"  code branches: {n_code}; combinations that would be split: " + ", ".join(f"{k}={v}" for k, v in split_pairs.most_common(10)))
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
