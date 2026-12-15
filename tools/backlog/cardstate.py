#!/usr/bin/env python3
"""Card-state check for one branch: are the branch's cards ready for auto-done at merge?

  python3 -I tools/backlog/cardstate.py [--repo DIR] [--branch agent/x]

The cards are every card whose `branch:` equals the branch (default: git rev-parse --abbrev-ref HEAD); several cards may
share one branch (docs/backlog-howto.md, "One branch, many cards"). For each card it wants
  - a filled `result:` line, and
  - every acceptance box ticked, or `partial: true` with a `partial_reason:` line. An unticked box that only asks for a live
    check does not count when at least one box is ticked (the auto-done live-check rule; those boxes move to docs/live-checks.md).
A card whose boxes are all ticked is also held to the closing rule of check.py (closing_findings, controls_findings) as it will be
AFTER the merge closes it: non-empty `evidence:`, `verified: live|offline|U`, and `controls:` for probe/drill/model-check/d2d-measure/gate
cards; one line per problem, same date grandfathering (judged on created_date, since the merge touches updated_date).
A branch with no card carrying its `branch:` is a problem too: auto-done cannot match it reliably.
A UI card (label ui or web, or owns under internal/watch/web/) with no `wireframe:` URL and not `wireframe: n/a` is a WARN (never a failure).
A card without a `milestone:` (and no `no_milestone:` reason) is always a WARN, never a failure (milestone_warnings).
One line per problem. WARN only and exit 0 by default; CARDSTATE_STRICT=1 prints FAIL and exits 1.
Definition of Done (backlog/config.yml `definition_of_done`, copied into each new card's DOD block): every unticked DoD item is
one WARN line, also under CARDSTATE_STRICT (it never fails the check).
Branches that are not agent/* are skipped. Called by tools/ci/check.sh and the merge preflight. Standard library only.
"""
import argparse
import os
import re
import subprocess
import sys
from datetime import date
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from check import parse, closing_findings, controls_findings  # noqa: E402

# Copy of LIVE_BOX in the ops repo's tools/auto_done.py; keep the two in step.
LIVE_BOX = re.compile(r"\b(verified live|verified on the live|live check|live drill|live run|live sandbox|live read|live lockstep|live proof|"
                      r"live panels|live test|live game|live poll|live instance|live hero|in the live|on a live|on the live|real browser|by eye)\b"
                      r"|^live\b", re.I)
EMPTY = {"", "[]", "todo", "tbd", "-", "none"}


def boxes(text, block="AC"):
    """-> [(ticked, text)] of the acceptance block (block="DOD": the Definition of Done block)."""
    m = re.search(r"<!-- %s:BEGIN -->(.*?)<!-- %s:END -->" % (block, block), text, re.S)
    if not m:
        return []
    return [(c != " ", t.strip()) for c, t in re.findall(r"^- \[([ xX])\] (?:#\d+ )?(.*)$", m.group(1), re.M)]


def cards_of(repo, branch):
    out = []
    for f in sorted((Path(repo) / "backlog" / "tasks").glob("task-*.md")):
        fm = parse(f)
        if fm and fm.get("branch") == branch:
            out.append((f, fm))
    return out


def problems(path, fm):
    tag = "%s %s" % (fm.get("id", path.name).upper(), fm.get("card") or fm.get("title", "").split(":", 1)[0])
    out = []
    if fm.get("result", "").strip().lower() in EMPTY:
        out.append("%s: result: is empty (fill it, say verified live or not)" % tag)
    bx = boxes(path.read_text())
    open_ = [(k, t) for k, (ok, t) in enumerate(bx, 1) if not ok]
    if fm.get("partial", "").lower() == "true":
        if not fm.get("partial_reason", "").strip():
            out.append("%s: partial: true needs a partial_reason: line" % tag)
        return out
    if any(ok for ok, _ in bx):
        open_ = [(k, t) for k, t in open_ if not LIVE_BOX.search(t)]
    for k, t in open_:
        out.append("%s: box #%d unticked (tick it, or set partial: true with partial_reason:): %s" % (tag, k, t[:80]))
    if not open_:
        out.extend(closing_problems(tag, fm))
    return out


def closing_problems(tag, fm):
    """What check.py would reject once auto-done sets the card Done (evidence, verified, controls); result: has its own line above."""
    after = dict(fm, status="Done", updated_date=date.today().isoformat())
    labels = set(fm.get("_lists", {}).get("labels", []))
    found = closing_findings(tag, "at auto-done", after) + controls_findings(tag, "at auto-done", after, labels)
    return [f for f in found if " empty result:" not in f]


def milestone_warnings(repo, branch):
    out = []
    for f, fm in cards_of(repo, branch):
        if not fm.get("milestone") and not fm.get("no_milestone", "").strip():
            out.append("%s: no milestone: (backlog task edit N -m m-K; one milestone per initiative)" % fm.get("id", f.name).upper())
    return out


UI_LABELS = {"ui", "web"}
UI_PATH = "internal/watch/web/"


def wireframe_warnings(path, fm):
    """WARN when a UI card (label ui/web, or owns under internal/watch/web/) has no wireframe: URL and is not wireframe: n/a."""
    lists = fm.get("_lists", {})
    ui = bool(UI_LABELS & set(lists.get("labels", []))) or any(o.startswith(UI_PATH) for o in lists.get("owns", []))
    if not ui or fm.get("wireframe", "").strip():
        return []
    tag = "%s %s" % (fm.get("id", path.name).upper(), fm.get("card") or fm.get("title", "").split(":", 1)[0])
    return ["%s: UI card without wireframe: (add the mockup URL, or wireframe: n/a for copy-only or backend-only; docs/backlog-howto.md, Wireframes)" % tag]


def dod_warnings(path, fm):
    """One line per unticked Definition of Done item of the card (warn-only)."""
    tag = "%s %s" % (fm.get("id", path.name).upper(), fm.get("card") or fm.get("title", "").split(":", 1)[0])
    return ["%s: DoD #%d unticked: %s" % (tag, k, t[:80]) for k, (ok, t) in enumerate(boxes(path.read_text(), "DOD"), 1) if not ok]


def run(repo, branch):
    """-> (problem lines, number of cards)."""
    cards = cards_of(repo, branch)
    if not cards:
        return ["no card carries branch: %s (add the key to your card; new_task.py writes it)" % branch], 0
    return [p for f, fm in cards for p in problems(f, fm)], len(cards)


def dod(repo, branch):
    return [w for f, fm in cards_of(repo, branch) for w in dod_warnings(f, fm)]


def main(argv=None):
    ap = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    ap.add_argument("--repo", default=".")
    ap.add_argument("--branch", default="")
    a = ap.parse_args(argv)
    branch = a.branch
    if not branch:
        r = subprocess.run(["git", "-C", a.repo, "rev-parse", "--abbrev-ref", "HEAD"], capture_output=True, text=True)
        branch = r.stdout.strip()
    if not branch.startswith("agent/"):
        print("cardstate: %s is not an agent/* branch, skipped" % (branch or "?"))
        return 0
    strict = os.environ.get("CARDSTATE_STRICT") == "1"
    lines, n = run(a.repo, branch)
    for ln in lines:
        print(("FAIL" if strict else "WARN") + " cardstate: " + ln)
    wfw = [w for f, fm in cards_of(a.repo, branch) for w in wireframe_warnings(f, fm)]
    for ln in milestone_warnings(a.repo, branch) + dod(a.repo, branch) + wfw:
        print("WARN cardstate: " + ln)
    if not lines:
        print("cardstate ok (%s, %d card(s))" % (branch, n))
    return 1 if strict and lines else 0


if __name__ == "__main__":
    sys.exit(main())
