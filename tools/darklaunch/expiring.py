#!/usr/bin/env python3
"""Dated gates that trip soon: python3 -I tools/darklaunch/expiring.py [--now ISO-UTC] [--hours N] [--root DIR]

check.py fails an open row once review_by < today, and the CI runner's today is UTC: a row dated D trips at D+1 00:00 UTC
(19:00 EST on D). This prints one WARN line per open dark-launch review_by and the cap ratchet_by that trips within N hours
(default 72), so nobody learns about it from a red main (docs/process/red-main-prevention-2026-12-11.md, item c). Always exit 0."""
import argparse
import json
import os
import sys
from datetime import datetime, timedelta, timezone

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
OPEN = ("dark", "trial")
EST = timezone(timedelta(hours=-5))


def gates(root):
    """(label, key, date string) for each open row's review_by and the cap's ratchet_by."""
    out = []
    d = os.path.join(root, "data", "darklaunch")
    if os.path.isdir(d):
        for fn in sorted(os.listdir(d)):
            if not fn.endswith(".json"):
                continue
            with open(os.path.join(d, fn)) as f:
                row = json.load(f)
            if row.get("status") in OPEN and row.get("review_by"):
                out.append((row.get("name", fn), "review_by", row["review_by"]))
    cap = os.path.join(root, "data", "darklaunch-cap.json")
    if os.path.exists(cap):
        with open(cap) as f:
            c = json.load(f)
        if c.get("ratchet_by"):
            out.append(("cap", "ratchet_by", c["ratchet_by"]))
    return out


def expiring(root, now, hours=72):
    """Lines for gates whose trip time (date + 1 day, 00:00 UTC) is within `hours` of now, soonest first. A gate that has
    already tripped is not listed: check.py reports it."""
    res = []
    for name, key, ds in gates(root):
        try:
            y, m, dd = map(int, ds.split("-"))
        except ValueError:
            continue
        trip = datetime(y, m, dd, tzinfo=timezone.utc) + timedelta(days=1)
        h = (trip - now).total_seconds() / 3600
        if 0 < h <= hours:
            res.append((trip, f"WARN dated-gate: {name} {key}={ds} trips in {h:.0f} h ({trip.astimezone(EST):%Y-%m-%d %H:%M} EST)"))
    return [line for _, line in sorted(res)]


def main(argv=None):
    ap = argparse.ArgumentParser()
    ap.add_argument("--now", default=None)
    ap.add_argument("--hours", type=int, default=72)
    ap.add_argument("--root", default=ROOT)
    a = ap.parse_args(argv)
    now = datetime.fromisoformat(a.now).replace(tzinfo=timezone.utc) if a.now else datetime.now(timezone.utc)
    for line in expiring(a.root, now, a.hours):
        print(line)
    return 0


if __name__ == "__main__":
    sys.exit(main())
