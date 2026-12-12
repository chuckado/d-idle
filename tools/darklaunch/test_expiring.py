#!/usr/bin/env python3
"""Tests for expiring.py. Run: python3 -I tools/darklaunch/test_expiring.py"""
import json
import os
import sys
import tempfile
import unittest
from datetime import datetime, timezone

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import expiring as E  # noqa: E402


def tree(rows, ratchet=None):
    d = tempfile.mkdtemp()
    os.makedirs(os.path.join(d, "data", "darklaunch"))
    for r in rows:
        with open(os.path.join(d, "data", "darklaunch", r["name"] + ".json"), "w") as f:
            json.dump(r, f)
    if ratchet:
        with open(os.path.join(d, "data", "darklaunch-cap.json"), "w") as f:
            json.dump({"cap": 5, "ratchet_by": ratchet}, f)
    return d


NOW = datetime(2026, 12, 12, 2, 32, tzinfo=timezone.utc)  # 21:32 EST on 12-11


class Expiring(unittest.TestCase):
    def test_trips_at_utc_midnight_after_the_date(self):
        # 2026-12-12 trips at 2026-12-13 00:00 UTC = 21.5 h away = 19:00 EST on 12-12
        d = tree([{"name": "a.b", "status": "dark", "review_by": "2026-12-12"}])
        self.assertEqual(E.expiring(d, NOW), ["WARN dated-gate: a.b review_by=2026-12-12 trips in 21 h (2026-12-12 19:00 EST)"])

    def test_outside_window_closed_rows_and_tripped_are_silent(self):
        d = tree([
            {"name": "far", "status": "dark", "review_by": "2026-12-20"},
            {"name": "done", "status": "enabled", "review_by": "2026-12-12"},
            {"name": "gone", "status": "dark", "review_by": "2026-12-10"},
        ])
        self.assertEqual(E.expiring(d, NOW), [])

    def test_cap_ratchet_and_order(self):
        d = tree([{"name": "late", "status": "trial", "review_by": "2026-12-14"}], ratchet="2026-12-12")
        out = E.expiring(d, NOW)
        self.assertEqual(len(out), 2)
        self.assertIn("cap ratchet_by=2026-12-12", out[0])
        self.assertIn("late review_by=2026-12-14", out[1])

    def test_exit_zero_even_with_hits(self):
        d = tree([{"name": "a.b", "status": "dark", "review_by": "2026-12-12"}])
        self.assertEqual(E.main(["--root", d, "--now", "2026-12-12T02:32:00"]), 0)


if __name__ == "__main__":
    unittest.main()
