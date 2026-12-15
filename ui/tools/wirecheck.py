#!/usr/bin/env python3
"""Wire check: every JSON path of a recorded client reply (ui/test/fixtures/*_real.json)
must be promised by the server's shape golden (internal/watch/testdata/contract/*.shape).

Usage: python3 -I ui/tools/wirecheck.py [--fixtures DIR] [--goldens DIR] [--known FILE] [--write-known]
Path syntax is the server's (contract_test.go jsonShape): `.a.b:type`, arrays `.a[]:type`.
A fixture is checked against the UNION of its golden files (the class variants differ only
in optional fields). A golden entry `.p:null` also covers `.p` with any type: the goldens are
recorded from an idle rig, the fixtures from a live bot. A fixture with no golden is UNPINNED
(WARN, exit 0). Exit 1 on a path the golden does not list.
Known gaps: the goldens are a floor, the live fixtures are richer, so 'ui/tools/wirecheck_known.txt'
(`fixture path` per line, written by --write-known) ratchets what is not pinned yet: a path listed
there is a WARN count, a new one fails, a listed one that became pinned is a stale WARN. Stdlib only."""
import glob, json, os, sys

HERE = os.path.dirname(os.path.abspath(__file__))
FIX = os.path.join(HERE, "..", "test", "fixtures")
GOLD = os.path.join(HERE, "..", "..", "internal", "watch", "testdata", "contract")
KNOWN = os.path.join(HERE, "wirecheck_known.txt")

CLASSES = ("paladin", "sorceress")
VAULT = ("vault-tabs-on", "vault-tabs-off", "vault-item-tabs-on", "vault-item-tabs-off")


def both(n):
    return tuple("%s-%s" % (n, c) for c in CLASSES)


# fixture stem (without .json) -> golden names (without .shape); explicit on purpose.
# None of these needs a golden to exist: a missing one is reported UNPINNED.
MAP = {
    "alerts_real": ("app-alerts",),
    "characters_real": ("app-characters",),
    "codex_real": both("app-codex"),
    "commands_real": both("app-commands"),
    "config_real": both("config"),
    "glance_real": both("app-glance"),
    "hero_real": both("hero"),
    "history_real": ("app-history",),
    "journal_real": both("app-journal"),
    "loadout_real": both("app-loadout"),
    "points_real": both("app-points"),
    "quests_real": both("app-quests"),
    "uptime_real": both("app-uptime"),
    "vault_real": VAULT,
}


def shape(v):
    out = set()

    def walk(p, v):
        if isinstance(v, dict):
            out.add(p + ":object")
            for k, e in v.items():
                walk(p + "." + k, e)
        elif isinstance(v, list):
            out.add(p + ":array")
            for e in v:
                walk(p + "[]", e)
        elif isinstance(v, bool):
            out.add(p + ":bool")
        elif isinstance(v, (int, float)):
            out.add(p + ":number")
        elif isinstance(v, str):
            out.add(p + ":string")
        elif v is None:
            out.add(p + ":null")

    walk("", v)
    return out


def check(fixdir=FIX, golddir=GOLD, mapping=MAP):
    """Returns (pinned, unpinned, problems); a problem is (fixture, path, golden names)."""
    pinned, unpinned, problems = [], [], []
    for f in sorted(glob.glob(os.path.join(fixdir, "*_real.json"))):
        stem = os.path.basename(f)[:-5]
        files = [os.path.join(golddir, g + ".shape") for g in mapping.get(stem, ())]
        files = [g for g in files if os.path.isfile(g)]
        if not files:
            unpinned.append(stem)
            continue
        have = set()
        for g in files:
            with open(g) as h:
                # one entry per line: a JSON key may hold a space (the Go reader splits the same way)
                have.update(l for l in h.read().splitlines() if l)
        with open(f) as h:
            got = shape(json.load(h))
        names = ",".join(os.path.basename(g) for g in files)
        nullable = {x[:-5] for x in have if x.endswith(":null")}
        for p in sorted(got - have):
            if p.rsplit(":", 1)[0] in nullable:
                continue
            problems.append((os.path.basename(f), p, names))
        pinned.append(stem)
    return pinned, unpinned, problems


def load_known(path):
    try:
        with open(path) as h:
            return {tuple(l.split(None, 1)) for l in h.read().splitlines() if l.strip() and not l.startswith("#")}
    except OSError:
        return set()


def main(argv):
    fixdir, golddir, known_file, write = FIX, GOLD, KNOWN, False
    a = argv[1:]
    while a:
        if a[0] == "--fixtures" and len(a) > 1:
            fixdir, a = a[1], a[2:]
        elif a[0] == "--goldens" and len(a) > 1:
            golddir, a = a[1], a[2:]
        elif a[0] == "--known" and len(a) > 1:
            known_file, a = a[1], a[2:]
        elif a[0] == "--write-known":
            write, a = True, a[1:]
        else:
            print(__doc__)
            return 2
    pinned, unpinned, problems = check(fixdir, golddir)
    if write:
        with open(known_file, "w") as h:
            h.write("# fixture path: not yet pinned by a shape golden (ui/tools/wirecheck.py --write-known)\n")
            for fx, p, _ in sorted({(f, p, "") for f, p, _ in problems}):
                h.write("%s %s\n" % (fx, p))
        print("wirecheck: wrote %d known gaps to %s" % (len(problems), known_file))
        return 0
    known = load_known(known_file)
    seen = {(fx, p) for fx, p, _ in problems}
    new = [x for x in problems if (x[0], x[1]) not in known]
    for fx, p, g in new:
        print("wirecheck: FAIL %s: path %s is not in golden %s" % (fx, p, g))
    for fx, p in sorted(known - seen):
        print("wirecheck: WARN stale known gap %s %s (pinned now; drop it)" % (fx, p))
    for u in unpinned:
        print("wirecheck: WARN UNPINNED %s (no golden)" % u)
    print("wirecheck: %d pinned, %d UNPINNED, %d known gaps, %d bad paths"
          % (len(pinned), len(unpinned), len(seen & known), len(new)))
    return 1 if new else 0


if __name__ == "__main__":
    sys.exit(main(sys.argv))
