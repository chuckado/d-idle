#!/usr/bin/env python3
"""Lane manifest check (docs/research/lanes-proposal-2026-12-14.md, card lanemanifest).

  check.py [--root .] [--manifest tools/lanes/lanes.tsv] [--base origin/main] [--files F ...]
  check.py --lane-of PATH        the lane (and area) of one path
  check.py --list LANE           every tracked path of that lane
FAIL (exit 1): a malformed manifest line, two lines with one prefix, a tracked or changed file no rule matches.
WARN (exit 0): a branch touching two code lanes besides core; a changed card whose lane-* label is not the lane of its owns: paths.
"""
import argparse
import os
import re
import subprocess
import sys

sys.dont_write_bytecode = True
LANES = ("ui", "api", "bot", "core", "lab", "ship", "ops", "board", "commons")
CODE = ("ui", "api", "bot", "lab", "ship", "ops")  # core is shared by all, so it never counts as a second lane
AREA = re.compile(r"^[a-z0-9]+(-[a-z0-9]+)*$")
DEFAULT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "lanes.tsv")


def load(path):
    """Returns (rules sorted longest first as (prefix, lane, area), errors)."""
    rules, errs, seen = [], [], {}
    with open(path) as fh:
        for n, line in enumerate(fh.read().splitlines(), 1):
            if not line.strip() or line.startswith("#"):
                continue
            f = line.split("\t")
            where = "%s:%d: %r" % (os.path.basename(path), n, line)
            if len(f) not in (2, 3) or not f[0] or any(x != x.strip() for x in f):
                errs.append(where + ": want <path>TAB<lane>[TAB<area>]")
                continue
            if f[1] not in LANES:
                errs.append(where + ": unknown lane %r" % f[1])
                continue
            if len(f) == 3 and not AREA.match(f[2]):
                errs.append(where + ": malformed area %r (lowercase letters, digits, dashes)" % f[2])
                continue
            if f[0] in seen:
                errs.append(where + ": same prefix as line %d" % seen[f[0]])
                continue
            seen[f[0]] = n
            rules.append((f[0], f[1], f[2] if len(f) == 3 else ""))
    rules.sort(key=lambda r: -len(r[0]))
    return rules, errs


def match(path, rules):
    for p, lane, area in rules:
        if path == p or (p.endswith("/") and path.startswith(p)):
            return lane, area
    return None, ""


def git(root, *a):
    return subprocess.run(("git",) + a, cwd=root, capture_output=True, text=True, check=True).stdout


def changed(root, base):
    out = set()
    try:
        mb = git(root, "merge-base", base, "HEAD").strip()
        out.update(git(root, "diff", "--name-only", mb, "HEAD").splitlines())
    except subprocess.CalledProcessError:
        pass  # no base ref (shallow clone): working tree only
    out.update(git(root, "diff", "--name-only", "HEAD").splitlines())
    out.update(git(root, "ls-files", "-o", "--exclude-standard").splitlines())
    return sorted(f for f in out if f)


def card_warn(root, f, rules):
    try:
        text = open(os.path.join(root, f)).read()
    except OSError:
        return None
    m = re.match(r"---\n(.*?)\n---", text, re.S)
    if not m:
        return None
    head = m.group(1)
    labels = re.findall(r"^\s+- lane-([a-z]+)\s*$", head, re.M)
    ob = re.search(r"^owns:\s*\n((?:\s+- .*\n?)+)", head + "\n", re.M)
    if not labels or not ob:
        return None
    owns = [re.sub(r"^\s+- ['\"]?|['\"]?\s*$", "", x) for x in ob.group(1).splitlines()]
    lanes = {match(o, rules)[0] for o in owns} & set(CODE + ("core",))
    if lanes and not set(labels) & lanes:
        return "%s: label lane-%s but owns: paths are in %s" % (f, "/".join(labels), "/".join(sorted(lanes)))
    return None


def main(argv):
    ap = argparse.ArgumentParser()
    ap.add_argument("--root", default=".")
    ap.add_argument("--manifest", default=DEFAULT)
    ap.add_argument("--base", default="origin/main")
    ap.add_argument("--lane-of")
    ap.add_argument("--list")
    ap.add_argument("--files", nargs="*", help="check these paths instead of the git diff (tests)")
    a = ap.parse_args(argv)
    rules, errs = load(a.manifest)
    for e in errs:
        print("FAIL lanes: " + e)
    if errs:
        return 1
    if a.lane_of:
        lane, area = match(a.lane_of, rules)
        if not lane:
            print("FAIL lanes: no rule matches " + a.lane_of)
            return 1
        print(lane + ("\t" + area if area else ""))
        return 0
    if a.list:
        if a.list not in LANES:
            print("FAIL lanes: unknown lane " + a.list)
            return 1
        for f in git(a.root, "ls-files").splitlines():
            if match(f, rules)[0] == a.list:
                print(f)
        return 0
    bad = 0
    for f in git(a.root, "ls-files").splitlines() if a.files is None else []:
        if match(f, rules)[0] is None:
            print("FAIL lanes: tracked file in no lane: " + f)
            bad = 1
    files = changed(a.root, a.base) if a.files is None else a.files
    used = set()
    for f in files:
        lane, _ = match(f, rules)
        if lane is None:
            if a.files is not None or not os.path.isdir(os.path.join(a.root, f)):
                print("FAIL lanes: changed file in no lane (add a line to tools/lanes/lanes.tsv): " + f)
                bad = 1
            continue
        used.add(lane)
        print("lane %-7s %s" % (lane, f))
        if lane == "board" and f.startswith("backlog/tasks/") and a.files is None:
            w = card_warn(a.root, f, rules)
            if w:
                print("WARN lanes: " + w)
    code = sorted(used & set(CODE))
    if len(code) > 1:
        print("WARN lanes: branch touches %d code lanes besides core: %s (split it, one card per lane)" % (len(code), ", ".join(code)))
    return bad


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
