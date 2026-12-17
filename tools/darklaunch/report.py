#!/usr/bin/env python3
"""One-screen dark-launch table: python3 -I tools/darklaunch/report.py [--ledger DIR|F] [--state F] [--today D] [--all]

Merged view: the design rows in git plus the runtime state of the flip tool's state file (trial, enabled, reverted).
`--state ""` shows git only. Read-only."""
import argparse
import os
import sys
from datetime import date, datetime, timezone

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import check as C  # noqa: E402
import expiring as X  # noqa: E402
import ledger as L  # noqa: E402

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))


def next_month(today):
    return date(today.year + (today.month == 12), today.month % 12 + 1, 1)


def batch_lines(items, today, monthly=False):
    """The owner rows with default_if_silent, as ONE batch: the full list on the first 7 days of a month or with
    --monthly, else a single line. Never part of the overdue or due lists."""
    b = sorted((it for it in items if L.in_owner_batch(it)), key=lambda it: it["name"])
    if not b:
        return []
    if not (monthly or today.day <= 7):
        return [f"{len(b)} owner rows in the monthly batch (next: {next_month(today).isoformat()})"]
    out = [f"monthly owner batch ({len(b)} row(s)):"]
    for it in b:
        rec = "keep dark, ask owner at the monthly batch" if it["default_if_silent"] == "keep" else it["default_if_silent"]
        out.append(f"  {it['name']}: dark since {it['dark_since']}; enable when: {it['enable_criteria']}")
        out.append(f"    recommendation: {rec}")
    return out


def rows(items, today, show_all=False):
    out = []
    for it in items:
        if L.in_owner_batch(it):
            continue
        if it["status"] not in L.OPEN and not show_all:
            continue
        age = (today - L.parse_date(it["dark_since"])).days
        if it["status"] in L.NO_REVIEW or not it.get("review_by"):
            due = "-"
        else:
            left = (L.parse_date(it["review_by"]) - today).days
            due = it["review_by"] + (" OVERDUE" if left < 0 else f" ({left}d)")
        out.append((age, it["name"], it["status"], it["criteria_met"], it["owner"], due))
    return sorted(out, reverse=True)


def main(argv=None):
    ap = argparse.ArgumentParser()
    ap.add_argument("--ledger", default=L.default_source(ROOT))
    ap.add_argument("--state", default=L.default_state(), help='runtime state file of the flip tool ("" = git only)')
    ap.add_argument("--today", default=None)
    ap.add_argument("--events", default=os.environ.get("DARKLAUNCH_EVENTS"), help="JSON map {event: YYYY-MM-DD} of review events")
    ap.add_argument("--all", action="store_true")
    ap.add_argument("--monthly", action="store_true", help="print the owner batch now, not only in the first 7 days of a month")
    a = ap.parse_args(argv)
    today = L.parse_date(a.today) if a.today else C.utc_today()
    items = L.rows(a.ledger, a.state or None)
    rs = rows(items, today, a.all)
    print(f"{'age(d)':>6}  {'name':<28} {'status':<7} {'met':<4} {'owner':<12} due")
    for age, n, st, met, ow, due in rs:
        print(f"{age:>6}  {n:<28} {st:<7} {met:<4} {ow:<12} {due}")
    for line in batch_lines(items, today, a.monthly):
        print(line)
    bd = [it["name"] for it in items if it["status"] == "by_design"]
    lag = [it["name"] for it, d in zip(items, L.load_design(a.ledger)) if it["status"] == "enabled" and d["status"] != "enabled"]
    print(f"{len(rs)} item(s), {sum(1 for r in rs if 'OVERDUE' in r[5])} overdue")
    jn, jw = C.review_notes(items, today, L.load_events(a.events))
    print(f"judgeable now (review_after happened): {', '.join(jn) or 'none'}")
    if jw:
        print(f"waiting on review_after: {', '.join(jw)}")
    print(f"by design (not counted): {', '.join(bd) or 'none'}")
    if lag:
        print(f"closed clean but still dark in git ({len(lag)}): {L.status_line('enabled', lag)}")
    soon = X.expiring(ROOT, datetime.now(timezone.utc))
    print(f"dated gates in 72 h: {len(soon)}" + "".join("\n  " + line for line in soon))
    print(f"runtime state: {a.state if a.state and os.path.exists(a.state) else 'none (git only)'}")


if __name__ == "__main__":
    main()
