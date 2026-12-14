#!/usr/bin/env python3
"""Classify the cards in status Verify (owner decision 2026-12-14, decision 11 of the project review). Dry run unless --apply.

  python3 -I tools/backlog/verify_sweep.py [--repo DIR] [--samples N] [--list CLASS] [--apply]

Classes, first match wins:
  b  verified-live   `verified: live` or `verified: Earned|Verified`, or a `result:` that says verified live (not "not verified"):
                     left in Verify as a candidate for Done (listed, never closed here)
  a  unverified-live `verify: live`, or an acceptance criterion that names a live check (live, sandbox, in-game, canary, soak):
                     --apply adds the label `unverified-live`
  c  docs-only       a research/docs card (label research, or every owns: path under docs/ or backlog/): only listed, proposed Done
  d  merged-not-verified   everything else: --apply adds the label `merged-not-verified`
--apply only adds a label and appends one note line to classes a and d; status, result and the rest of the card stay as they are, and
nothing is committed. Re-running it is a no-op. Standard library only.
"""
import argparse
import re
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from check import parse  # noqa: E402

LABEL = {"a": "unverified-live", "d": "merged-not-verified"}
NOTE = {
    "a": "Verify sweep 2026-12-14: merged, live check still open (label unverified-live).",
    "d": "Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.",
}
LIVE_WORDS = re.compile(r"\b(live|sandbox|in-game|canary|soak)\b", re.I)
NEG = re.compile(r"\b(not|never|un|no)[ -]*verified( live)?\b|\bnot (yet )?(checked|run|proven) live\b|\bunverified\b", re.I)
POS = re.compile(r"\bverified live\b|\bverified in (a )?(sandbox|game)\b|\bearned\b", re.I)


def ac_texts(text):
    m = re.search(r"<!-- AC:BEGIN -->(.*?)<!-- AC:END -->", text, re.S)
    return re.findall(r"^- \[[ xX]\] #\d+ (.*)$", m.group(1), re.M) if m else []


def classify(fm, text):
    verified = fm.get("verified", "").strip().lower()
    result = fm.get("result", "")
    if verified in ("live", "earned", "verified") or (verified.startswith("live") and not NEG.search(verified)):
        return "b"
    if POS.search(result) and not NEG.search(result):
        return "b"
    labels = set(fm["_lists"].get("labels", []))
    if fm.get("verify", "").strip() == "live" or any(LIVE_WORDS.search(a) for a in ac_texts(text)):
        return "a"
    owns = fm["_lists"].get("owns", [])
    if "research" in labels or (owns and all(o.startswith(("docs/", "backlog/")) for o in owns)):
        return "c"
    return "d"


def verify_cards(repo):
    out = []
    for f in sorted((Path(repo) / "backlog" / "tasks").glob("task-*.md")):
        fm = parse(f)
        if fm is None or fm.get("status") != "Verify":
            continue
        out.append((f, fm, f.read_text()))
    return out


def add_label(text, label):
    """Insert `label` into the labels: front matter list (block, inline or empty). Returns the new text, or None when present."""
    head, sep, rest = text.partition("\n---\n")
    if re.search(rf"^[ \t]+- {re.escape(label)}[ \t]*$", head, re.M):
        return None
    m = re.search(r"^labels:[ \t]*(\[.*\])?[ \t]*$", head, re.M)
    if m is None:
        head += f"\nlabels:\n  - {label}"
    elif m.group(1) is not None:
        items = [x.strip() for x in m.group(1).strip("[]").split(",") if x.strip()]
        if label in items:
            return None
        head = head[:m.start()] + "labels:\n" + "".join(f"  - {x}\n" for x in items + [label]).rstrip("\n") + head[m.end():]
    else:
        end = m.end()
        while True:  # skip the existing "  - x" lines
            nxt = re.match(r"\n[ \t]+- .*", head[end:])
            if not nxt:
                break
            end += nxt.end()
        head = head[:end] + f"\n  - {label}" + head[end:]
    return head + sep + rest


def apply(path, cls):
    text = path.read_text()
    new = add_label(text, LABEL[cls])
    if new is None:
        return False
    path.write_text(new.rstrip("\n") + "\n\n" + NOTE[cls] + "\n")
    return True


def known_labels(repo):
    src = (Path(repo) / "tools" / "backlog" / "check.py").read_text()
    return all(l in src for l in LABEL.values())


def main(argv=None, out=sys.stdout):
    ap = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    ap.add_argument("--repo", default=str(Path(__file__).resolve().parents[2]))
    ap.add_argument("--samples", type=int, default=10)
    ap.add_argument("--list", choices="abcd", help="print every card of this class")
    ap.add_argument("--apply", action="store_true", help="add the label and note to classes a and d")
    args = ap.parse_args(argv)
    groups = {k: [] for k in "abcd"}
    for f, fm, text in verify_cards(args.repo):
        groups[classify(fm, text)].append((f, fm))
    names = {"b": "verified live (candidates for Done)", "a": "unverified-live", "c": "docs/research only (propose Done)", "d": "merged-not-verified"}
    total = sum(len(v) for v in groups.values())
    print(f"Verify cards: {total}", file=out)
    for k in "abcd":
        print(f"  {k}  {len(groups[k]):4d}  {names[k]}", file=out)
        for f, fm in groups[k] if args.list == k else groups[k][: args.samples]:
            print(f"       {fm.get('id', '')} {fm.get('card', '')}", file=out)
    if not args.apply:
        print("dry run: nothing written (--apply adds labels to classes a and d)", file=out)
        return 0
    if not known_labels(args.repo):
        print("refusing --apply: tools/backlog/check.py does not know the labels yet (it would fail every labelled card)", file=sys.stderr)
        return 2
    n = sum(apply(f, k) for k in "ad" for f, _ in groups[k])
    print(f"applied: {n} cards labelled; review with git diff, nothing committed", file=out)
    return 0


if __name__ == "__main__":
    sys.exit(main())
