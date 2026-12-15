#!/usr/bin/env python3
"""Area numbers for docs/research/areas-proposal-2026-12-14.md. Read-only; standard library; needs `go` and `git`.

An AREA is the second level under a lane: `<lane>/<name>` (bot/vault, bot/combat, api/vault ...). The area manifest is
tools/areas/areas.tsv (`<path prefix><TAB><lane>/<name>`; the longest prefix wins; a prefix may end inside a file
name, so `cmd/d2bot/vault` claims cmd/d2bot/vault*.go). The lane manifest is the lanes plan's (tools/lanes/lanes.tsv
once card lanemanifest lands, the draft under docs/research/lane-drafts/ until then).

  python3 -I tools/areas/areagraph.py map                       # one block per area: size, edges, surface, misplaced
  python3 -I tools/areas/areagraph.py cluster [--lane bot] [--kernel 12] [--weights ref|import]
  python3 -I tools/areas/areagraph.py cuts internal/bot [...]    # can this package be split? file-level coupling
  python3 -I tools/areas/areagraph.py history [--since 2026-11-14] [--area bot/vault]
  python3 -I tools/areas/areagraph.py slices [--since DATE]      # per slice: how many merged branches stay inside it
  python3 -I tools/areas/areagraph.py hotfiles [--slice vault]   # the shared files most branches edit
  python3 -I tools/areas/areagraph.py scope bot/vault            # what a session of this area reads and runs
  python3 -I tools/areas/areagraph.py roots                      # the mains: how many areas each one wires
  python3 -I tools/areas/areagraph.py movecost bot/vault [--days 7]  # dry run of a physical move: files, branches hit

Symbol references come from `go run ./tools/areas/symref` (cached per HEAD and dirty state under $TMPDIR).
The clustering is Louvain modularity written here, with no randomness: nodes are visited in sorted order, so two
runs on the same tree print the same communities.
"""
import collections
import hashlib
import math
import os
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
MOD = "d2lod-bot/"
AREAS = Path(__file__).with_name("areas.tsv")
LANES = [ROOT / "tools/lanes/lanes.tsv", ROOT / "docs/research/lane-drafts/lanes-draft.tsv"]
GO = os.environ.get("GO") or shutil.which("go") or str(Path.home() / ".local/bin/go")


def sh(*a):
    return subprocess.run(a, cwd=ROOT, capture_output=True, text=True, check=True).stdout


def load_rules(path):
    rules = []
    for line in Path(path).read_text().splitlines():
        if not line.strip() or line.startswith("#"):
            continue
        p, v = line.split("\t")[:2]
        rules.append((p, v))
    rules.sort(key=lambda r: -len(r[0]))
    return rules


def lane_of(path, rules):
    """The lanes plan's matcher: an exact file or a tree prefix ending in '/'."""
    for p, lane in rules:
        if path == p or (p.endswith("/") and path.startswith(p)):
            return lane
    return None


def area_of(path, arules, lrules):
    """Longest plain prefix; a path no area claims is `<lane>/-`."""
    for p, a in arules:
        if path.startswith(p):
            return a
    return (lane_of(path, lrules) or "?") + "/-"


class Repo:
    def __init__(self):
        lanes = next((p for p in LANES if p.exists()), None)
        if lanes is None:
            sys.exit("areagraph: no lane manifest (looked for " + ", ".join(str(p) for p in LANES) + ")")
        self.lanes_path = lanes
        self.lrules = load_rules(lanes)
        self.arules = load_rules(AREAS) if AREAS.exists() else []
        self.files = sh("git", "ls-files").splitlines()
        out = sh(GO, "list", "-f", "{{.ImportPath}}|{{join .Imports \",\"}}|{{join .GoFiles \",\"}}|{{join .TestGoFiles \",\"}},{{join .XTestGoFiles \",\"}}", "./...")
        self.pk = {}
        self.loc = {}
        for line in out.splitlines():
            ip, imps, gofiles, tests = line.split("|")
            if not ip.startswith(MOD):
                continue
            rel = ip[len(MOD):]
            prod = [f for f in gofiles.split(",") if f]
            test = [f for f in tests.split(",") if f]
            for f in prod + test:
                with open(ROOT / rel / f, errors="ignore") as fh:
                    self.loc[rel + "/" + f] = sum(1 for _ in fh)
            self.pk[rel] = {
                "imports": {x[len(MOD):] for x in imps.split(",") if x.startswith(MOD)},
                "files": prod,
                "tests": test,
                "loc": sum(self.loc[rel + "/" + f] for f in prod),
                "tloc": sum(self.loc[rel + "/" + f] for f in test),
            }
        self.lane = {p: lane_of(p + "/x.go", self.lrules) for p in self.pk}
        self.parea = {p: area_of(p + "/", self.arules, self.lrules) for p in self.pk}
        self._refs = None

    def area(self, path):
        return area_of(path, self.arules, self.lrules)

    def file_area(self, pkg, f):
        return area_of(pkg + "/" + f, self.arules, self.lrules)

    def refs(self):
        """[(from pkg, from file, to pkg, to file, name, kind, count)] for production files."""
        if self._refs is None:
            head = sh("git", "rev-parse", "HEAD").strip()
            dirty = sh("git", "status", "--porcelain", "--", "*.go")
            key = hashlib.sha1((head + dirty + sh("git", "diff", "--", "*.go")).encode()).hexdigest()[:16]
            cache = Path(tempfile.gettempdir()) / f"areagraph-refs-{key}.tsv"
            if not cache.exists():
                cache.write_text(sh(GO, "run", "./tools/areas/symref"))
            self._refs = []
            for line in cache.read_text().splitlines():
                fp, ff, tp, tf, name, kind, n = line.split("\t")
                self._refs.append((fp, ff, tp, tf, name, kind, int(n)))
        return self._refs


# ---------------------------------------------------------------- Louvain

def louvain(nodes, w, resolution=1.0):
    """Louvain modularity, deterministic. w: {(a, b): weight}, undirected. Returns sorted communities."""
    adj = {n: collections.Counter() for n in sorted(nodes)}
    for (a, b), x in w.items():
        if a != b and a in adj and b in adj:
            adj[a][b] += x
            adj[b][a] += x
    members = {n: [n] for n in adj}
    selfw = {n: 0.0 for n in adj}
    while True:
        m2 = sum(sum(v.values()) for v in adj.values()) + 2 * sum(selfw.values())
        if m2 == 0:
            break
        deg = {n: sum(adj[n].values()) + 2 * selfw[n] for n in adj}
        com = {n: n for n in adj}
        tot = dict(deg)
        moved_any = False
        while True:
            moved = False
            for n in sorted(adj):
                c0 = com[n]
                tot[c0] -= deg[n]
                links = collections.Counter()
                for q, x in adj[n].items():
                    links[com[q]] += x
                best, bg = c0, links.get(c0, 0.0) - resolution * tot[c0] * deg[n] / m2
                for c in sorted(links):
                    g = links[c] - resolution * tot[c] * deg[n] / m2
                    if g > bg + 1e-12:
                        best, bg = c, g
                com[n] = best
                tot[best] += deg[n]
                if best != c0:
                    moved = moved_any = True
            if not moved:
                break
        if not moved_any:
            break
        nm, nself, nadj = collections.defaultdict(list), collections.Counter(), collections.defaultdict(collections.Counter)
        for n in adj:
            c = com[n]
            nm[c] += members[n]
            nself[c] += selfw[n]
            for q, x in adj[n].items():
                if com[q] == c:
                    nself[c] += x / 2
                else:
                    nadj[c][com[q]] += x
        members, selfw, adj = dict(nm), {c: nself[c] for c in nm}, {c: nadj[c] for c in nm}
    return sorted((sorted(v) for v in members.values()), key=lambda v: (-len(v), v))


def modularity(groups, w):
    com = {n: i for i, g in enumerate(groups) for n in g}
    deg, inn, m = collections.Counter(), collections.Counter(), 0.0
    for (a, b), x in w.items():
        if a in com and b in com and a != b:
            m += x
            deg[com[a]] += x
            deg[com[b]] += x
            if com[a] == com[b]:
                inn[com[a]] += x
    return sum(inn[c] / m - (deg[c] / (2 * m)) ** 2 for c in deg) if m else 0.0


def scc(nodes, adj):
    """Tarjan, iterative. Returns the strongly connected components."""
    index, low, on, stack, out, n = {}, {}, set(), [], [], 0
    for root in sorted(nodes):
        if root in index:
            continue
        work = [(root, iter(sorted(adj.get(root, ()))))]
        index[root] = low[root] = n
        n += 1
        stack.append(root)
        on.add(root)
        while work:
            v, it = work[-1]
            for q in it:
                if q not in index:
                    index[q] = low[q] = n
                    n += 1
                    stack.append(q)
                    on.add(q)
                    work.append((q, iter(sorted(adj.get(q, ())))))
                    break
                if q in on:
                    low[v] = min(low[v], index[q])
            else:
                work.pop()
                if work:
                    low[work[-1][0]] = min(low[work[-1][0]], low[v])
                if low[v] == index[v]:
                    comp = []
                    while True:
                        q = stack.pop()
                        on.discard(q)
                        comp.append(q)
                        if q == v:
                            break
                    out.append(sorted(comp))
    return out


def short(p):
    return p.replace("internal/", "")


def opt(argv, name, default=None):
    return argv[argv.index(name) + 1] if name in argv else default


# ---------------------------------------------------------------- commands

def cmd_cluster(r, argv):
    lane, kernel, weights = opt(argv, "--lane", "bot"), int(opt(argv, "--kernel", "12")), opt(argv, "--weights", "ref")
    pool = [p for p in r.pk if r.lane[p] == lane and (p.startswith("internal/") or p.startswith("data/"))]
    fan = collections.Counter(q for p in r.pk for q in r.pk[p]["imports"] if q in pool)
    kern = sorted(q for q in pool if fan[q] >= kernel)
    nodes = set(pool) - set(kern)
    w = collections.Counter()
    if weights == "import":
        for p in nodes:
            for q in r.pk[p]["imports"]:
                if q in nodes:
                    w[tuple(sorted((p, q)))] += 1
    else:
        raw = collections.Counter()
        for fp, _, tp, _, _, _, n in r.refs():
            if fp != tp and fp in nodes and tp in nodes:
                raw[tuple(sorted((fp, tp)))] += n
        w = {k: math.log2(1 + v) for k, v in raw.items()}
    groups = louvain(nodes, w)
    print(f"lane {lane}: {len(pool)} library packages; hubs removed (fan-in >= {kernel}): {' '.join(short(k) for k in kern) or 'none'}")
    print(f"weights={weights}; {sum(1 for g in groups if len(g) > 1)} communities, {sum(1 for g in groups if len(g) == 1)} singletons, modularity {modularity(groups, w):.3f}")
    for g in groups:
        if len(g) > 1:
            print(f"  [{len(g):2}] {sum(r.pk[p]['loc'] for p in g):6} lines  " + " ".join(short(p) for p in g))
    print("  alone: " + " ".join(short(g[0]) for g in groups if len(g) == 1))
    if r.arules:
        agree = sum(1 for g in groups for p in g if collections.Counter(r.parea[q] for q in g).most_common(1)[0][0] == r.parea[p])
        print(f"agreement with areas.tsv: {agree} of {len(nodes)} packages sit in a community whose majority area is their own")


def area_table(r):
    areas = collections.defaultdict(lambda: {"pkgs": [], "loc": 0, "tloc": 0})
    for p, d in r.pk.items():
        for f in d["files"]:
            a = r.file_area(p, f)
            areas[a]["loc"] += r.loc[p + "/" + f]
        for f in d["tests"]:
            areas[r.file_area(p, f)]["tloc"] += r.loc[p + "/" + f]
        areas[r.parea[p]]["pkgs"].append(p)
    return areas


def cmd_map(r, argv):
    only = opt(argv, "--area")
    areas = area_table(r)
    out, inn = collections.defaultdict(collections.Counter), collections.defaultdict(collections.Counter)
    surf = collections.defaultdict(lambda: collections.defaultdict(set))  # area -> pkg -> names used from other areas
    pout, pin = collections.defaultdict(collections.Counter), collections.defaultdict(collections.Counter)
    for fp, ff, tp, tf, name, kind, n in r.refs():
        a, b = r.file_area(fp, ff), r.file_area(tp, tf)
        if fp != tp:
            pout[fp][b] += n
            pin[tp][a] += n
        if a == b:
            if fp != tp:
                out[a][a] += n
            continue
        out[a][b] += n
        inn[b][a] += n
        if kind in ("func", "type", "var", "const"):
            surf[b][tp].add(name)
    edges = collections.defaultdict(collections.Counter)
    for p, d in r.pk.items():
        for q in d["imports"]:
            edges[r.parea[p]][r.parea[q]] += 1
    print(f"head {sh('git', 'rev-parse', '--short', 'HEAD').strip()}; lane manifest {r.lanes_path.relative_to(ROOT)}; {len(r.pk)} Go packages")
    print(f"{'area':16} {'pkgs':>4} {'lines':>7} {'test lines':>10} {'imports out':>11} {'imported by':>11} {'names others use':>16}")
    for a in sorted(areas):
        d = areas[a]
        eo = sum(n for b, n in edges[a].items() if b != a)
        ei = sum(edges[b][a] for b in edges if b != a)
        print(f"{a:16} {len(d['pkgs']):4} {d['loc']:7} {d['tloc']:10} {eo:11} {ei:11} {sum(len(v) for v in surf[a].values()):16}")
    for a in sorted(areas):
        if only and a != only:
            continue
        if a.endswith("/-") and not only:
            continue
        d = areas[a]
        print(f"\n== {a}: {len(d['pkgs'])} packages, {d['loc']} lines, {d['tloc']} test lines")
        print("  packages: " + " ".join(f"{short(p)}:{r.pk[p]['loc']}" for p in sorted(d["pkgs"], key=lambda p: -r.pk[p]["loc"])))
        print("  uses (references to other areas): " + " ".join(f"{b}:{n}" for b, n in out[a].most_common(9) if b != a))
        print("  used by: " + " ".join(f"{b}:{n}" for b, n in inn[a].most_common(9)))
        print(f"  inside: {out[a][a]} references between its own packages")
        top = sorted(surf[a].items(), key=lambda kv: -len(kv[1]))[:8]
        print("  surface (package: exported names other areas use): " + " ".join(f"{short(p)}:{len(v)}" for p, v in top))
        bad = []
        for p in d["pkgs"]:
            tot = pout[p] + pin[p]
            lane_tot = collections.Counter({b: n for b, n in tot.items() if b.split("/")[0] == a.split("/")[0] and (b == a or b not in HUBS)})
            if lane_tot and lane_tot.most_common(1)[0][0] != a and lane_tot.most_common(1)[0][1] > 2 * lane_tot[a]:
                bad.append(f"{short(p)} (own {lane_tot[a]}, {lane_tot.most_common(1)[0][0]} {lane_tot.most_common(1)[0][1]})")
        print("  leans elsewhere (twice the references to another area of its lane, the hub not counted): " + ("; ".join(bad) or "none"))


def cmd_cuts(r, argv):
    for pkg in [a for a in argv if not a.startswith("--")]:
        d = r.pk[pkg]
        files = d["files"]
        loc = {f: r.loc[pkg + "/" + f] for f in files}
        adj, soft = collections.defaultdict(set), collections.defaultdict(set)
        w, kinds, names = collections.Counter(), collections.Counter(), collections.Counter()
        for fp, ff, tp, tf, name, kind, n in r.refs():
            if fp == pkg and tp == pkg:
                adj[ff].add(tf)
                if kind not in ("field", "method"):
                    soft[ff].add(tf)
                w[tuple(sorted((ff, tf)))] += n
                kinds[kind] += n
                names[(name.split(".")[0] if kind == "method" else name, kind)] += n
        total = sum(loc.values())
        big = max(scc(files, adj), key=len)
        big2 = max(scc(files, soft), key=len)
        print(f"== {pkg}: {len(files)} files, {total} lines, {sum(kinds.values())} references between its files " + " ".join(f"{k}={v}" for k, v in kinds.most_common()))
        print(f"  largest cycle of files: {len(big)} files, {sum(loc[f] for f in big)} lines ({100 * sum(loc[f] for f in big) // max(total, 1)} % of the package)")
        print(f"  the same, counting only funcs, types, vars and consts (no field or method access): {len(big2)} files, {sum(loc[f] for f in big2)} lines ({100 * sum(loc[f] for f in big2) // max(total, 1)} %)")
        outside = sorted(set(files) - set(big))
        print(f"  files outside the cycle ({len(outside)}, {sum(loc[f] for f in outside)} lines): " + " ".join(outside[:40]))
        hub = collections.Counter()
        for (name, kind), n in names.items():
            if kind in ("type", "method"):
                hub[name] += n
        print("  most referenced types (type uses plus method calls from other files): " + " ".join(f"{k}:{v}" for k, v in hub.most_common(6)))
        groups = louvain(files, {k: math.log2(1 + v) for k, v in w.items()})
        com = {f: i for i, g in enumerate(groups) for f in g}
        cross = collections.Counter()
        dirs = collections.defaultdict(collections.Counter)
        for fp, ff, tp, tf, name, kind, n in r.refs():
            if fp == pkg and tp == pkg and com[ff] != com[tf]:
                cross[com[ff]] += n
                cross[com[tf]] += n
                dirs[com[ff]][com[tf]] += n
        allrefs = sum(w.values())
        print(f"  file communities (Louvain): {len([g for g in groups if len(g) > 1])}; {sum(cross.values()) // 2} of {allrefs} references cross a community line ({100 * (sum(cross.values()) // 2) // max(allrefs, 1)} %)")
        for i, g in enumerate(groups):
            if len(g) < 2:
                continue
            o = sum(dirs[i].values())
            b = sum(dirs[j][i] for j in dirs)
            print(f"    [{len(g):3} files {sum(loc[f] for f in g):6} lines] uses the rest {o:5}, used by the rest {b:5}: " + " ".join(g[:12]) + (" ..." if len(g) > 12 else ""))


def merged_branches(since):
    key = hashlib.sha1((sh("git", "rev-parse", "origin/main") + since).encode()).hexdigest()[:16]
    cache = Path(tempfile.gettempdir()) / f"areagraph-merges-{key}.txt"
    if not cache.exists():
        buf = []
        for m in sh("git", "log", f"--since={since}", "--merges", "--first-parent", "--format=%H", "origin/main").split():
            buf.append("@" + m)
            buf += sh("git", "diff", "--name-only", m + "^1", m).splitlines()
        cache.write_text("\n".join(buf) + "\n")
    out, cur = [], None
    for line in cache.read_text().splitlines():
        if line.startswith("@"):
            cur = (line[1:], [])
            out.append(cur)
        elif line:
            cur[1].append(line)
    return out


# The composition hub wires every area, so "leans elsewhere" does not count references to or from it.
HUBS = {"bot/loop"}
CODE_LANES = {"ui", "api", "bot", "core", "lab", "ship", "ops"}


def cmd_history(r, argv):
    since, only = opt(argv, "--since", "2026-11-14"), opt(argv, "--area")
    branches = merged_branches(since)
    per, alone, alone_lane, with_ = collections.Counter(), collections.Counter(), collections.Counter(), collections.defaultdict(collections.Counter)
    sizes = collections.defaultdict(list)
    for _, names in branches:
        touched = collections.Counter()
        for f in names:
            if lane_of(f, r.lrules) in CODE_LANES and (f.endswith(".go") or f.startswith("ui/") or "/testdata/" in f or f.endswith(".json") or f.endswith(".tsv")):
                touched[r.area(f)] += 1
        for a in touched:
            per[a] += 1
            others = set(touched) - {a}
            sizes[a].append(len(others))
            if not others:
                alone[a] += 1
            name = a.split("/")[1]
            if all(b.split("/")[1] == name or b.split("/")[0] == "core" for b in others):
                alone_lane[a] += 1
            for b in others:
                with_[a][b] += 1
    print(f"branches merged to origin/main since {since}: {len(branches)}. Per area: branches that touch it, that touch no other area,")
    print("that touch only areas of the same name in other lanes (the vertical slice) or core; then the areas it most often travels with.")
    print(f"{'area':16} {'touch':>5} {'alone':>5} {'slice':>5}  travels with")
    for a in sorted(per, key=lambda a: -per[a]):
        if only and a != only:
            continue
        print(f"{a:16} {per[a]:5} {alone[a]:5} {alone_lane[a]:5}  " + " ".join(f"{b}:{n}" for b, n in with_[a].most_common(6)))


def is_source(f, lrules):
    return lane_of(f, lrules) in CODE_LANES and (f.endswith(".go") or f.startswith("ui/"))


def cmd_slices(r, argv):
    """Per slice name (bot/vault + api/vault + ui/vault ... count as one): how many merged branches stay inside it."""
    since = opt(argv, "--since", "2026-11-14")
    rows = collections.defaultdict(lambda: [0, 0, 0, 0, 0, []])
    lane_n = lane_in = 0
    for _, names in merged_branches(since):
        fs = [f for f in names if is_source(f, r.lrules)]
        by = collections.Counter(r.area(f).split("/")[1] for f in fs)
        for name, mine in by.items():
            if name == "-":
                continue
            row = rows[name]
            row[0] += 1
            row[1] += mine == len(fs)
            row[2] += len(fs) - mine <= 2
            row[3] += mine
            row[4] += len(fs)
            row[5].append(len(fs))
        if any(lane_of(f, r.lrules) == "bot" for f in fs):
            lane_n += 1
            lane_in += all(lane_of(f, r.lrules) in ("bot", "core") for f in fs)
    print(f"branches merged since {since}, Go and Dart files only")
    print(f"{'slice':8} {'touch':>5} {'fully inside':>13} {'<=2 files out':>14} {'files inside':>13} {'median files':>12}")
    for name, (n, full, near, mine, tot, sizes) in sorted(rows.items(), key=lambda kv: -kv[1][0]):
        print(f"{name:8} {n:5} {full:6} ({100 * full // n:2} %) {near:7} ({100 * near // n:2} %) {100 * mine // max(tot, 1):11} % {sorted(sizes)[len(sizes) // 2]:12}")
    print(f"for comparison, the bot lane: {lane_in} of {lane_n} branches stay inside bot plus core ({100 * lane_in // max(lane_n, 1)} %)")


def cmd_hotfiles(r, argv):
    """The production Go files most merged branches edit, and for one slice the files outside it its branches edit."""
    since, only, top = opt(argv, "--since", "2026-11-14"), opt(argv, "--slice"), int(opt(argv, "--top", "20"))
    touch, outside, n = collections.Counter(), collections.Counter(), 0
    for _, names in merged_branches(since):
        fs = [f for f in names if f.endswith(".go") and not f.endswith("_test.go")]
        for f in fs:
            touch[f] += 1
        if only and any(r.area(f).split("/")[1] == only for f in names if is_source(f, r.lrules)):
            n += 1
            for f in fs:
                if r.area(f).split("/")[1] != only:
                    outside[f] += 1
    print(f"production Go files by merged branches since {since}:")
    for f, k in touch.most_common(top):
        print(f"  {k:4}  {r.area(f):11} {f}")
    if only:
        print(f"files outside the slice {only} that its {n} branches edited:")
        for f, k in outside.most_common(top):
            print(f"  {k:4}  {r.area(f):11} {f}")


def inflight(days):
    """Unmerged local branches with a commit in the last `days` days: {branch: files changed since its merge base}."""
    out = {}
    for line in sh("git", "for-each-ref", "--no-merged", "origin/main", "--format=%(refname:short)|%(committerdate:unix)", "refs/heads/").splitlines():
        name, ts = line.rsplit("|", 1)
        now = int(sh("git", "log", "-1", "--format=%ct", "origin/main").strip())
        if now - int(ts) > days * 86400:
            continue
        try:
            base = sh("git", "merge-base", "origin/main", name).strip()
        except subprocess.CalledProcessError:
            continue
        out[name] = sh("git", "diff", "--name-only", base, name).splitlines()
    return out


def cmd_movecost(r, argv):
    """What a physical move of an area's packages into one directory would touch (a dry run; nothing is written)."""
    days = int(opt(argv, "--days", "7"))
    flying = inflight(days)
    for a in [x for x in argv if "/" in x and not x.startswith("--")]:
        pkgs = sorted(p for p in r.pk if r.parea[p] == a and p.startswith("internal/"))
        moved = [f for f in r.files if any(f.startswith(p + "/") for p in pkgs)]
        rewrite = set()
        for f in r.files:
            if not f.endswith(".go") or f in moved:
                continue
            try:
                text = (ROOT / f).read_text(errors="ignore")
            except OSError:
                continue
            if any(f'"{MOD}{p}"' in text for p in pkgs):
                rewrite.add(f)
        inside = [f for f in moved if f.endswith(".go") and any(f'"{MOD}{p}"' in (ROOT / f).read_text(errors="ignore") for p in pkgs)]
        nongo = sum(1 for f in r.files if not f.endswith(".go") and f not in moved and any((p + "/") in (ROOT / f).read_text(errors="ignore") for p in pkgs) and (f.endswith(".md") or f.endswith(".sh") or f.endswith(".py") or f.endswith(".yml") or f == "docs/OWNERS") and not f.startswith("backlog/"))
        hit_moved = {b: [f for f in fs if any(f.startswith(p + "/") for p in pkgs)] for b, fs in flying.items()}
        hit_rewrite = {b: [f for f in fs if f in rewrite] for b, fs in flying.items()}
        added = 0
        for b, fs in hit_moved.items():
            if fs:
                base = sh("git", "merge-base", "origin/main", b).strip()
                added += sum(1 for line in sh("git", "diff", "--name-status", "--diff-filter=A", base, b).splitlines() if any(line.split("\t")[-1].startswith(p + "/") for p in pkgs))
        print(f"== {a}: moving {len(pkgs)} packages ({len(moved)} tracked files)")
        print(f"  Go files outside the area whose import lines change: {len(rewrite)}; files inside that import a sibling: {len(inside)}")
        print(f"  docs, scripts and workflow files that name one of the paths (cards not counted): {nongo}")
        print(f"  unmerged branches active in the last {days} days: {len(flying)}; that edit a moved file: {sum(1 for v in hit_moved.values() if v)}; that edit a file whose imports change: {sum(1 for v in hit_rewrite.values() if v)}; either: {sum(1 for b in flying if hit_moved[b] or hit_rewrite[b])}")
        print(f"  files those branches ADD inside the moved directories (git cannot carry these along; the build breaks until each is moved by hand): {added}")
        cards = sum(1 for f in r.files if f.startswith("backlog/tasks/") and any(("internal/" + p.split("/", 1)[1]) in (ROOT / f).read_text(errors="ignore") for p in pkgs))
        print(f"  cards whose text or owns: names one of the paths: {cards}")


def cmd_scope(r, argv):
    for a in [x for x in argv if not x.startswith("--")]:
        lane = a.split("/")[0]
        mine = [f for f in r.files if r.area(f) == a]
        lanef = [f for f in r.files if lane_of(f, r.lrules) == lane]

        def lines(fs):
            n = 0
            for f in fs:
                if f.endswith(".go"):
                    try:
                        with open(ROOT / f, errors="ignore") as fh:
                            n += sum(1 for _ in fh)
                    except OSError:
                        pass
            return n

        go_mine = [f for f in mine if f.endswith(".go")]
        go_lane = [f for f in lanef if f.endswith(".go")]
        pkgs = sorted(p for p in r.pk if r.parea[p] == a)
        deps = set()
        todo = list(pkgs)
        while todo:
            p = todo.pop()
            for q in r.pk[p]["imports"]:
                if q not in deps:
                    deps.add(q)
                    todo.append(q)
        deps -= set(pkgs)
        print(f"== {a}")
        print(f"  files in the area: {len(mine)} tracked ({len(go_mine)} Go, {lines(go_mine)} lines with tests; {lines([f for f in go_mine if not f.endswith('_test.go')])} without)")
        print(f"  files in the whole {lane} lane: {len(lanef)} tracked ({len(go_lane)} Go, {lines(go_lane)} lines with tests; {lines([f for f in go_lane if not f.endswith('_test.go')])} without)")
        print(f"  packages ({len(pkgs)}): " + " ".join(pkgs))
        by = collections.Counter(r.parea[q] for q in deps)
        print(f"  packages it compiles against outside itself ({len(deps)}): " + " ".join(f"{k}:{v}" for k, v in by.most_common()))
        print("  test command: go test -short -count=1 -p 1 " + " ".join("./" + p for p in pkgs if r.pk[p]["tests"]))


def cmd_roots(r, argv):
    rows = []
    for p, d in r.pk.items():
        if p.startswith("internal/") or p.startswith("data/"):
            continue
        areas = collections.Counter(r.parea[q] for q in d["imports"])
        rows.append((len(d["imports"]), p, d["loc"], areas))
    rows.sort(reverse=True)
    print(f"{'main or tool':28} {'lines':>6} {'imports':>7} {'areas':>5}  largest")
    for n, p, loc, areas in rows[:int(opt(argv, "--top", "25"))]:
        print(f"{p:28} {loc:6} {n:7} {len(areas):5}  " + " ".join(f"{a}:{k}" for a, k in areas.most_common(6)))


def main(argv):
    cmds = {"map": cmd_map, "cluster": cmd_cluster, "cuts": cmd_cuts, "history": cmd_history, "scope": cmd_scope, "roots": cmd_roots, "movecost": cmd_movecost, "slices": cmd_slices, "hotfiles": cmd_hotfiles}
    if not argv or argv[0] not in cmds:
        print(__doc__)
        return 2
    cmds[argv[0]](Repo(), argv[1:])
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
