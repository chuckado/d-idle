#!/usr/bin/env python3
"""Dark-launch ledger check (docs/process/dark-launch.md). Stdlib only.

  python3 -I tools/darklaunch/check.py [--ledger DIR|F] [--knobs F] [--today YYYY-MM-DD]

Reads the DESIGN rows only (data/darklaunch/<knob>.json, what git says), never the flip tool's runtime state file, so
the verdict is the same on every machine. An old one-file ledger (--ledger F) still loads.

Fails when
  - data/darklaunch.json is back next to data/darklaunch/ (the old one-file ledger; move the row to its own file);
  - a file in data/darklaunch/ is not named <row name>.json, or carries a runtime field (trial_*, enabled_at, revert_*,
    criteria_met, state) or the status trial;
  - a ledger row misses a field, has an unknown status, or a bad date;
  - a knob with default 0 whose description carries the marker [dark-launch] has no ledger row;
  - a row has default_if_silent with a value other than `keep` (a dark owner row with `keep` needs no review_by: the monthly
    batch of report.py is its review);
  - a row of status dark, trial or enabled lacks a valid review_by AND a review_after (optional field: an ISO date or an
    event from docs/process/dark-launch.md; an unknown event name fails; WARN, not FAIL, once it happened; --events FILE or
    env DARKLAUNCH_EVENTS gives {event: date}) (by_design, retired and default-on rows carry none; the
    field is optional and ignored there, owner decision 2026-12-16);
  - a row of status dark or trial has a review-by date in the past (decide: enable, extend with a new date and
    reason, or retire);
  - a row with dark_since from 2026-11-28 has no flip_plan {instance doofer|questy|both, bundle, window "2h"} or a
    review_by more than 3 days after dark_since;
  - the count of dark coordinator rows exceeds data/darklaunch-cap.json "cap" and the branch grew it
    (net > 0 against the merge base; a branch may add a row when it closes or removes one);
  - a row names a knob that is not in docs/knobs.md (renamed or deleted) while its status is dark or trial.
The marker is the declared contract: new default-off features put [dark-launch] in the knob description.
Existing ones are listed in the ledger by name. This is not a heuristic over all default-0 knobs.
"""
import argparse
import json
import os
import sys
from datetime import date, datetime, timezone

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import ledger as L  # noqa: E402

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))


def new_row_problems(it):
    out = []
    fp = it.get("flip_plan")
    if not isinstance(fp, dict):
        out.append("new row needs flip_plan {instance, bundle, window}")
    else:
        if fp.get("instance") not in L.FLIP_INSTANCES:
            out.append("flip_plan.instance must be doofer, questy or both")
        if not str(fp.get("bundle", "")).strip():
            out.append("flip_plan.bundle (group name) is empty")
        if fp.get("window") != "2h":
            out.append('flip_plan.window must be "2h"')
    # A weekly review sets reviewed_on; the next date may then be up to 7 days after it.
    base, cap, what = it["dark_since"], L.MAX_REVIEW_DAYS, "dark_since"
    if it.get("reviewed_on"):
        base, cap, what = it["reviewed_on"], 7, "reviewed_on"
    if it["status"] not in L.NO_REVIEW and not L.in_owner_batch(it) and it.get("review_by") and (L.parse_date(it["review_by"]) - L.parse_date(base)).days > cap:
        out.append(f"review_by more than {cap} days after {what}")
    return out


def cap_problems(items, cap, base_items, today):
    """cap: {cap, ratchet_by}; base_items: ledger at the merge base or None."""
    n = len(L.counted(items))
    out = []
    if n > cap["cap"]:
        grew = base_items is None or n > len(L.counted(base_items))
        if grew:
            out.append(f"cap: {n} dark coordinator rows exceed the cap {cap['cap']}: close or retire one in this branch (net must be <= 0)")
    return out


def base_ledger(root=ROOT):
    """The design rows at the merge base with origin/main (per-knob files, else the old one-file ledger), or None when
    git has no answer."""
    import subprocess

    def git(*a):
        return subprocess.run(["git", "-C", root, *a], capture_output=True, text=True, check=True).stdout

    try:
        base = git("merge-base", "HEAD", "origin/main").strip()
        files = [f for f in git("ls-tree", "-r", "--name-only", base, "data/darklaunch/").splitlines() if f.endswith(".json")]
        if files:
            return [json.loads(git("show", f"{base}:{f}")) for f in files]
        return json.loads(git("show", f"{base}:data/darklaunch.json"))["items"]
    except (subprocess.CalledProcessError, OSError, ValueError, KeyError):
        return None


def layout_problems(src, legacy):
    """The directory form: per-file rules, and the old one-file ledger must stay gone."""
    if not os.path.isdir(src):
        return []
    out = L.file_problems(src)
    if os.path.exists(legacy):
        out.append("data/darklaunch.json is back: the ledger is one file per knob now, move the row to data/darklaunch/<knob>.json "
                   "(design fields only) and delete the old file")
    return out


def problems(items, knobs, today):
    out = []
    names = set()
    for i, it in enumerate(items):
        n = it.get("name", f"#{i}")
        # review_by is optional (and ignored) on by_design, retired and default-on rows (owner decision 2026-12-16)
        nodate = it.get("status") in L.NO_REVIEW or L.in_owner_batch(it)  # the monthly batch is the review of an owner row
        if "default_if_silent" in it and it["default_if_silent"] not in L.SILENT_VALUES:
            out.append(f"{n}: default_if_silent {it['default_if_silent']!r} is not one of {', '.join(L.SILENT_VALUES)}")
            continue
        after = not nodate and bool(str(it.get("review_after", "")).strip())  # review_by OR review_after
        miss = [f for f in L.FIELDS if not ((nodate or after) and f == "review_by") and not str(it.get(f, "")).strip()]
        if miss:
            out.append(f"{n}: missing field(s) {','.join(miss)}")
            continue
        names.add(n)
        if it["status"] not in L.STATUSES:
            out.append(f"{n}: unknown status {it['status']!r}")
        if L.review_after_state(it, today) == "bad":
            out.append(f"{n}: review_after {it['review_after']!r} is neither an ISO date nor a known event ({', '.join(L.EVENTS)})")
        try:
            due = None
            if not nodate and str(it.get("review_by", "")).strip():
                due = L.parse_date(it["review_by"])
            L.parse_date(it["dark_since"])
        except ValueError:
            out.append(f"{n}: bad date")
            continue
        if L.parse_date(it["dark_since"]) >= L.parse_date(L.NEW_FROM) and it["status"] != "by_design":
            out.extend(f"{n}: {m}" for m in new_row_problems(it))
        if it["status"] in L.OPEN:
            if due is not None and due < today:
                out.append(f"{n}: review-by {it['review_by']} is past ({it['status']}): enable, extend with a new date and reason, or retire")
            if n not in knobs:
                out.append(f"{n}: not a knob in docs/knobs.md (renamed or deleted?): retire the row")
    for k, (default, row) in knobs.items():
        if L.MARKER in row and default in ("0", "0.0") and k not in names:
            out.append(f"{k}: default 0 with {L.MARKER} but no row file data/darklaunch/{k}.json")
    return out


def review_notes(items, today, events=None):
    """(due, waiting): names of open rows whose review_after has happened, or has not yet."""
    due, wait = [], []
    for it in items:
        if it.get("status") in L.OPEN and not L.in_owner_batch(it):
            st = L.review_after_state(it, today, events)
            if st:
                (due if st == "due" else wait).append(it["name"])
    return due, wait


def utc_today():
    # CI runs in UTC; the local date made preflight say clean while CI tripped at 00:00 UTC.
    return datetime.now(timezone.utc).date()


def main(argv=None):
    ap = argparse.ArgumentParser()
    ap.add_argument("--ledger", default=L.default_source(ROOT), help="per-knob directory, or an old one-file ledger")
    ap.add_argument("--knobs", default=os.path.join(ROOT, "docs", "knobs.md"))
    ap.add_argument("--cap", default=os.path.join(ROOT, "data", "darklaunch-cap.json"))
    ap.add_argument("--base-ledger", default=None, help="ledger JSON of the merge base (default: git merge-base with origin/main)")
    ap.add_argument("--today", default=None)
    ap.add_argument("--events", default=os.environ.get("DARKLAUNCH_EVENTS"), help="JSON map {event: YYYY-MM-DD} of review events that happened")
    a = ap.parse_args(argv)
    today = L.parse_date(a.today) if a.today else utc_today()
    ps = layout_problems(a.ledger, os.path.join(os.path.dirname(os.path.abspath(a.ledger)), "darklaunch.json"))
    items = L.load_ledger(a.ledger)
    ps += problems(items, L.knob_rows(a.knobs), today)
    base = L.load_ledger(a.base_ledger) if a.base_ledger else base_ledger()
    cap = L.load_cap(a.cap)
    ps += cap_problems(items, cap, base, today)
    if L.parse_date(cap["ratchet_by"]) < today:
        print(f"WARN darklaunch: cap ratchet is due ({cap['ratchet_by']}): lower the cap by one and move ratchet_by 7 days")
    due, wait = review_notes(items, today, L.load_events(a.events))
    for n in due:
        print(f"WARN darklaunch: {n}: review_after happened, judge it now (flip, extend or retire)")
    if wait:
        print(f"darklaunch: waiting on review_after: {', '.join(wait)}")
    for p in ps:
        print("FAIL darklaunch:", p)
    if not ps:
        print("darklaunch ok")
    return 1 if ps else 0


if __name__ == "__main__":
    sys.exit(main())
