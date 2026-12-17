#!/usr/bin/env python3
"""Tests: python3 -I tools/darklaunch/test_check.py"""
import io
import json
import os
import shutil
import sys
import tempfile
import unittest
from datetime import datetime, timedelta, timezone
from unittest import mock
from datetime import date

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import check  # noqa: E402
import report  # noqa: E402
import ledger as L  # noqa: E402
import migrate  # noqa: E402

GOLDEN = os.path.join(os.path.dirname(os.path.abspath(__file__)), "testdata", "legacy-2026-11-28.json")

TODAY = date(2026, 12, 1)


def item(**kw):
    d = dict(name="a.b", built_by="x (1)", dark_since="2026-11-01", why_off="w", enable_criteria="c",
             owner="coordinator", review_by="2026-12-15", status="dark", criteria_met="U")
    d.update(kw)
    return d


KNOBS = {"a.b": ("0", "| a.b | 0 | x [dark-launch] |"), "c.d": ("0", "| c.d | 0 | plain |")}


class T(unittest.TestCase):
    def test_ok(self):
        self.assertEqual(check.problems([item()], KNOBS, TODAY), [])

    def test_marked_knob_without_row_fails(self):
        ps = check.problems([], KNOBS, TODAY)
        self.assertEqual(len(ps), 1)
        self.assertIn("a.b", ps[0])

    def test_unmarked_default_zero_is_not_flagged(self):
        self.assertEqual(check.problems([item()], KNOBS, TODAY), [])

    def test_stale_row_fails(self):
        ps = check.problems([item(review_by="2026-11-30")], KNOBS, TODAY)
        self.assertTrue(any("past" in p for p in ps))

    def test_stale_row_with_status_change_passes(self):
        self.assertEqual(check.problems([item(review_by="2026-11-30", status="retired")], KNOBS, TODAY), [])

    def test_missing_field_and_bad_status(self):
        self.assertTrue(check.problems([item(enable_criteria="")], KNOBS, TODAY))
        self.assertTrue(any("status" in p for p in check.problems([item(status="x")], KNOBS, TODAY)))

    def test_row_for_vanished_knob_fails(self):
        self.assertTrue(check.problems([item(name="z.z")], KNOBS, TODAY))

    def test_new_row_needs_flip_plan(self):
        ps = check.problems([item(dark_since="2026-11-29", review_by="2026-12-01")], KNOBS, TODAY)
        self.assertTrue(any("flip_plan" in p for p in ps))

    def test_new_row_with_plan_passes_and_bad_window_fails(self):
        fp = dict(instance="both", bundle="g1", window="2h")
        new = dict(dark_since="2026-11-29", review_by="2026-12-01", flip_plan=fp)
        self.assertEqual(check.problems([item(**new)], KNOBS, TODAY), [])
        new["flip_plan"] = dict(fp, window="24h")
        self.assertTrue(any("window" in p for p in check.problems([item(**new)], KNOBS, TODAY)))
        new["flip_plan"] = dict(fp, instance="x")
        self.assertTrue(any("instance" in p for p in check.problems([item(**new)], KNOBS, TODAY)))

    def test_extended_row_counts_from_reviewed_on(self):
        fp = {"instance": "both", "bundle": "x", "window": "2h"}
        row = dict(dark_since="2026-12-08", review_by="2026-12-12", flip_plan=fp)
        self.assertTrue(any("3 days" in p for p in check.problems([item(**row)], KNOBS, TODAY)))
        row.update(review_by="2026-12-18", reviewed_on="2026-12-11")
        self.assertEqual(check.problems([item(**row)], KNOBS, TODAY), [])
        row["review_by"] = "2026-12-19"
        self.assertTrue(any("7 days" in p for p in check.problems([item(**row)], KNOBS, TODAY)))

    def test_new_row_review_by_too_far(self):
        fp = dict(instance="doofer", bundle="g1", window="2h")
        ps = check.problems([item(dark_since="2026-11-29", review_by="2026-12-10", flip_plan=fp)], KNOBS, TODAY)
        self.assertTrue(any("3 days" in p for p in ps))

    def test_old_row_is_grandfathered(self):
        self.assertEqual(check.problems([item(dark_since="2026-11-27", review_by="2026-12-10")], KNOBS, TODAY), [])

    def test_cap_exceeded_fails_when_branch_grew(self):
        cap = {"cap": 1, "ratchet_by": "2026-12-04"}
        two = [item(name="a.b"), item(name="c.d")]
        self.assertTrue(check.cap_problems(two, cap, [item(name="a.b")], TODAY))
        self.assertTrue(check.cap_problems(two, cap, None, TODAY))

    def test_cap_exceeded_but_net_zero_passes(self):
        cap = {"cap": 1, "ratchet_by": "2026-12-04"}
        two = [item(name="a.b"), item(name="c.d")]
        self.assertEqual(check.cap_problems(two, cap, two, TODAY), [])
        self.assertEqual(check.cap_problems([item()], cap, [item()], TODAY), [])

    def test_by_design_not_counted_and_never_overdue(self):
        bd = item(status="by_design", review_by="2026-01-01")
        self.assertEqual(check.problems([bd], KNOBS, TODAY), [])
        self.assertEqual(len(L.counted([bd, item(name="c.d"), item(name="e.f", owner="owner")])), 1)
        self.assertEqual(check.cap_problems([bd, bd, bd], {"cap": 0, "ratchet_by": "2026-12-04"}, None, TODAY), [])

    def test_no_review_statuses_accept_review_by_or_none(self):
        for st in L.NO_REVIEW:
            with_old = item(status=st, review_by="2026-01-01")
            without = item(status=st)
            del without["review_by"]
            blank = item(status=st, review_by="")
            junk = item(status=st, review_by="not-a-date")
            for row in (with_old, without, blank, junk):
                self.assertEqual(check.problems([row], KNOBS, TODAY), [], st)
        # new-style row of a closed status: no 3-day rule on review_by either
        fp = {"instance": "both", "bundle": "g", "window": "2h"}
        far = item(status="retired", dark_since="2026-11-29", review_by="2026-12-30", flip_plan=fp)
        self.assertEqual(check.problems([far], KNOBS, TODAY), [])

    def test_dark_row_still_needs_valid_review_by(self):
        gone = item()
        del gone["review_by"]
        self.assertTrue(any("review_by" in p for p in check.problems([gone], KNOBS, TODAY)))
        self.assertTrue(any("bad date" in p for p in check.problems([item(review_by="nope")], KNOBS, TODAY)))
        self.assertTrue(any("past" in p for p in check.problems([item(review_by="2026-11-30")], KNOBS, TODAY)))
        en = item(status="enabled")
        del en["review_by"]
        self.assertTrue(any("review_by" in p for p in check.problems([en], KNOBS, TODAY)))

    def test_report_shows_no_date_for_closed_rows(self):
        rows = report.rows([item(status="retired", review_by="2026-01-01"), dict(item(status="by_design", name="c.d"), review_by="")],
                           TODAY, True)
        self.assertEqual({r[5] for r in rows}, {"-"})

    def test_real_cap_file_matches_ledger(self):
        items = L.load_ledger(L.DESIGN_DIR)
        cap = L.load_cap(os.path.join(check.ROOT, "data", "darklaunch-cap.json"))
        self.assertLessEqual(len(L.counted(items)), cap["cap"])

    def test_real_ledger_and_knobs_parse(self):
        items = L.load_ledger(L.DESIGN_DIR)
        self.assertGreater(len(items), 20)
        self.assertEqual(check.problems(items, L.knob_rows(os.path.join(check.ROOT, "docs", "knobs.md")), date(2026, 11, 25)), [])
        self.assertEqual(check.layout_problems(L.DESIGN_DIR, L.LEGACY), [])


def design(**kw):
    d = item()
    del d["criteria_met"]
    d.update(kw)
    return d


class SplitTest(unittest.TestCase):
    """One design file per knob in git, runtime state outside (card led1)."""

    def setUp(self):
        self.t = tempfile.TemporaryDirectory()
        self.addCleanup(self.t.cleanup)
        self.dir = os.path.join(self.t.name, "data", "darklaunch")
        self.legacy = os.path.join(self.t.name, "data", "darklaunch.json")
        self.state = os.path.join(self.t.name, "cache", "ledger", "ledger-state.json")
        os.makedirs(os.path.dirname(self.legacy))

    def golden(self):
        shutil.copy(GOLDEN, self.legacy)
        return migrate.split(self.legacy, self.dir, self.state)

    def test_golden_split_merges_back_to_the_old_content(self):
        self.assertEqual(self.golden(), 43)
        self.assertFalse(os.path.exists(self.legacy))  # the split removes the old file
        self.assertEqual(migrate.diff(GOLDEN, self.dir, self.state), [])
        want = {it["name"]: it for it in json.load(open(GOLDEN))["items"]}
        self.assertEqual({it["name"]: it for it in L.rows(self.dir, self.state)}, want)
        self.assertEqual(L.file_problems(self.dir), [])
        self.assertEqual(sorted(os.listdir(self.dir)), sorted(n + ".json" for n in want))

    def test_golden_without_state_differs_only_in_runtime_fields(self):
        self.golden()
        probs = migrate.diff(GOLDEN, self.dir, "")
        self.assertTrue(probs)  # must fail: git alone is not the old content
        for p in probs:
            key = p.split(":")[0].split(".")[-1]
            self.assertTrue(L.is_runtime(key) or key == "status", p)
        trial = {it["name"] for it in json.load(open(GOLDEN))["items"] if it["status"] == "trial"}
        self.assertEqual({it["name"] for it in L.rows(self.dir) if it["name"] in trial and it["status"] == "dark"}, trial)

    def test_cap_count_is_the_same_before_and_after_the_split(self):
        before = {it["name"] for it in L.counted(json.load(open(GOLDEN))["items"])}
        self.golden()
        self.assertEqual({it["name"] for it in L.counted(L.load_ledger(self.dir))}, before)  # git only, no state file
        self.assertEqual({it["name"] for it in L.counted(L.rows(self.dir, self.state))}, before)

    def test_repo_old_file_is_gone_and_every_golden_row_has_its_file(self):
        self.assertFalse(os.path.exists(L.LEGACY), "data/darklaunch.json must stay deleted")
        have = set(os.listdir(L.DESIGN_DIR))
        missing = [it["name"] for it in json.load(open(GOLDEN))["items"] if it["name"] + ".json" not in have]
        self.assertEqual(missing, [], "rows stay as history, never delete a knob file")
        self.assertEqual(L.file_problems(L.DESIGN_DIR), [])

    def test_old_file_back_next_to_the_directory_fails(self):
        L.write_row(self.dir, design())
        self.assertEqual(check.layout_problems(self.dir, self.legacy), [])
        with open(self.legacy, "w") as f:
            json.dump({"items": [item(name="c.d")]}, f)
        ps = check.layout_problems(self.dir, self.legacy)
        self.assertTrue(any("is back" in p for p in ps))
        knobs = os.path.join(self.t.name, "knobs.md")
        with open(knobs, "w") as f:
            f.write("| a.b | 0 | x [dark-launch] |\n")
        cap = os.path.join(self.t.name, "cap.json")
        with open(cap, "w") as f:
            json.dump({"cap": 5, "ratchet_by": "2026-12-04"}, f)
        argv = ["--ledger", self.dir, "--knobs", knobs, "--cap", cap, "--base-ledger", self.dir, "--today", "2026-11-28"]
        self.assertEqual(check.main(argv), 1)
        os.remove(self.legacy)
        self.assertEqual(check.main(argv), 0)

    def test_runtime_field_trial_status_and_wrong_file_name_fail(self):
        L.write_row(self.dir, design())
        self.assertEqual(L.file_problems(self.dir), [])
        for bad, word in ((dict(trial_started="t"), "runtime"), (dict(criteria_met="U"), "runtime"), (dict(enabled_at="t"), "runtime"),
                          (dict(revert_reason="r"), "runtime"), (dict(status="trial"), "trial")):
            L.write_row(self.dir, design(**bad))
            self.assertTrue(any(word in p for p in L.file_problems(self.dir)), bad)
        L.write_row(self.dir, design())
        os.rename(L.knob_path(self.dir, "a.b"), L.knob_path(self.dir, "a-b"))
        self.assertTrue(any("file name" in p for p in L.file_problems(self.dir)))
        os.remove(L.knob_path(self.dir, "a-b"))
        open(os.path.join(self.dir, "notes.txt"), "w").close()
        self.assertTrue(any("only <knob>.json" in p for p in L.file_problems(self.dir)))

    def test_status_is_derived_from_design_and_state(self):
        m = lambda st, state: L.merge_row(design(status=st), {"state": state} if state else None)["status"]  # noqa: E731
        self.assertEqual([m("dark", None), m("dark", "trial"), m("dark", "enabled"), m("enabled", "dark"), m("enabled", "trial")],
                         ["dark", "trial", "enabled", "dark", "trial"])
        for st in ("retired", "default-on", "by_design"):  # a stale window never moves a closed design word
            self.assertEqual(m(st, "trial"), st)
        self.assertEqual(L.merge_row(design(), None)["criteria_met"], "U")

    def test_set_status_writes_one_file_and_refuses_runtime_words(self):
        L.write_row(self.dir, design())
        L.write_row(self.dir, design(name="c.d"))
        other = open(L.knob_path(self.dir, "c.d"), "rb").read()
        L.set_status(self.dir, "enabled", ["a.b"])
        self.assertEqual({it["name"]: it["status"] for it in L.load_ledger(self.dir)}, {"a.b": "enabled", "c.d": "dark"})
        self.assertEqual(open(L.knob_path(self.dir, "c.d"), "rb").read(), other)
        for bad in ("trial", "nonsense"):
            with self.assertRaises(ValueError):
                L.set_status(self.dir, bad, ["a.b"])
        with self.assertRaises(ValueError):
            L.set_status(self.dir, "retired", ["no.such"])
        self.assertIn("ledger.py status enabled a.b c.d && git add data/darklaunch/a.b.json data/darklaunch/c.d.json", L.status_line("enabled", ["a.b", "c.d"]))

    def test_state_import_replaces_named_rows_and_keeps_the_rest(self):
        L.save_state(self.state, {"version": 1, "rows": {"x.y": {"state": "trial"}, "a.b": {"state": "trial", "trial_why": "old"}}})
        migrate.import_state([item(status="enabled", enabled_at="t")], self.state)
        rows = L.load_state(self.state)["rows"]
        self.assertEqual(rows["a.b"], {"state": "enabled", "enabled_at": "t", "criteria_met": "U"})
        self.assertEqual(rows["x.y"], {"state": "trial"})

    def test_broken_state_file_is_an_error_not_an_empty_state(self):
        os.makedirs(os.path.dirname(self.state))
        with open(self.state, "w") as f:
            f.write("[]")
        with self.assertRaises(ValueError):
            L.load_state(self.state)
        self.assertEqual(L.load_state(self.state + ".absent")["rows"], {})


class UTCToday(unittest.TestCase):
    def test_today_is_the_utc_date(self):
        # 00:30 UTC on 12-12 is still 12-11 at UTC-5; the gate must use the UTC date.
        fixed = datetime(2026, 12, 12, 0, 30, tzinfo=timezone.utc)

        class Clock(datetime):
            @classmethod
            def now(cls, tz=None):
                return fixed.astimezone(tz) if tz else fixed.astimezone(timezone(timedelta(hours=-5))).replace(tzinfo=None)

        with mock.patch.object(check, "datetime", Clock):
            self.assertEqual(check.utc_today().isoformat(), "2026-12-12")


class ReviewAfter(unittest.TestCase):
    def noby(self, **kw):
        r = item(**kw)
        del r["review_by"]
        return r

    def test_only_review_after_passes_neither_fails(self):
        self.assertEqual(check.problems([self.noby(review_after="2026-12-30")], KNOBS, TODAY), [])
        self.assertEqual(check.problems([self.noby(review_after="earned-night")], KNOBS, TODAY), [])
        self.assertTrue(any("review_by" in p for p in check.problems([self.noby()], KNOBS, TODAY)))

    def test_iso_past_is_due_future_waits(self):
        past, fut = self.noby(review_after="2026-11-30"), self.noby(review_after="2026-12-30")
        self.assertEqual(L.review_after_state(past, TODAY), "due")
        self.assertEqual(L.review_after_state(fut, TODAY), "waiting")
        self.assertEqual(check.review_notes([past], TODAY), (["a.b"], []))
        self.assertEqual(check.review_notes([fut], TODAY), ([], ["a.b"]))

    def test_event_due_only_with_events_file(self):
        it = self.noby(review_after="earned-night")
        self.assertEqual(L.review_after_state(it, TODAY), "waiting")
        self.assertEqual(L.review_after_state(it, TODAY, {}), "waiting")
        self.assertEqual(L.review_after_state(it, TODAY, {"earned-night": date(2026, 11, 30)}), "due")
        self.assertEqual(L.review_after_state(it, TODAY, {"earned-night": date(2026, 12, 2)}), "waiting")
        d = tempfile.mkdtemp()
        f = os.path.join(d, "ev.json")
        with open(f, "w") as fh:
            json.dump({"earned-night": "2026-11-30"}, fh)
        self.assertEqual(L.load_events(f), {"earned-night": date(2026, 11, 30)})
        self.assertEqual(L.load_events(os.path.join(d, "none.json")), {})
        shutil.rmtree(d, ignore_errors=True)

    def test_unknown_event_and_junk_fail(self):
        for v in ("no-such-event", "2026-13-99"):
            self.assertTrue(any("review_after" in p for p in check.problems([self.noby(review_after=v)], KNOBS, TODAY)), v)

    def test_closed_rows_ignore_review_after(self):
        self.assertEqual(check.review_notes([item(status="retired", review_after="2026-01-01")], TODAY), ([], []))

    def test_report_lists_judgeable_rows(self):
        d = tempfile.mkdtemp()
        os.makedirs(os.path.join(d, "dl"))
        for name, ra in (("a.b", "earned-night"), ("c.d", "2026-12-30")):
            with open(os.path.join(d, "dl", name + ".json"), "w") as f:
                json.dump(dict(self.noby(name=name, review_after=ra)), f)
        ev = os.path.join(d, "ev.json")
        with open(ev, "w") as f:
            json.dump({"earned-night": "2026-11-30"}, f)
        out = io.StringIO()
        with mock.patch("sys.stdout", out):
            report.main(["--ledger", os.path.join(d, "dl"), "--state", "", "--today", "2026-12-01", "--events", ev])
        shutil.rmtree(d, ignore_errors=True)
        self.assertIn("judgeable now (review_after happened): a.b", out.getvalue())
        self.assertIn("waiting on review_after: c.d", out.getvalue())


class ReportToday(unittest.TestCase):
    def test_report_uses_the_utc_date_without_today(self):
        # Same rule as check.py: without --today the age is counted from the UTC date (12-12), not the local one.
        d = tempfile.mkdtemp()
        os.makedirs(os.path.join(d, "data", "darklaunch"))
        with open(os.path.join(d, "data", "darklaunch", "a.b.json"), "w") as f:
            json.dump(item(dark_since="2026-12-01", review_by="2026-12-20"), f)
        out = io.StringIO()
        with mock.patch.object(check, "utc_today", return_value=date(2026, 12, 12)) as ut, \
                mock.patch("sys.stdout", out):
            report.main(["--ledger", os.path.join(d, "data", "darklaunch"), "--state", ""])
        shutil.rmtree(d, ignore_errors=True)
        ut.assert_called_once_with()
        self.assertRegex(out.getvalue(), r"\n\s+11  a\.b ")


class OwnerBatch(unittest.TestCase):
    def orow(self, **kw):
        r = item(owner="owner", **{"default_if_silent": "keep", **kw})
        r.pop("review_by", None)
        return r

    def run_report(self, rows_, today, *extra):
        d = tempfile.mkdtemp()
        os.makedirs(os.path.join(d, "dl"))
        for r in rows_:
            with open(os.path.join(d, "dl", r["name"] + ".json"), "w") as f:
                json.dump(r, f)
        out = io.StringIO()
        with mock.patch("sys.stdout", out):
            report.main(["--ledger", os.path.join(d, "dl"), "--state", "", "--today", today, *extra])
        shutil.rmtree(d, ignore_errors=True)
        return out.getvalue()

    def test_keep_is_accepted_and_needs_no_review_by(self):
        self.assertEqual(check.problems([self.orow()], KNOBS, TODAY), [])
        with_old = self.orow(review_by="2026-01-01")
        self.assertEqual(check.problems([with_old], KNOBS, TODAY), [])

    def test_unknown_value_fails(self):
        ps = check.problems([self.orow(default_if_silent="enable")], KNOBS, TODAY)
        self.assertTrue(any("default_if_silent" in p for p in ps))
        ps = check.problems([item(default_if_silent="enable")], KNOBS, TODAY)
        self.assertTrue(any("default_if_silent" in p for p in ps))

    def test_other_dark_rows_unchanged(self):
        gone = item(owner="owner")
        del gone["review_by"]
        self.assertTrue(any("review_by" in p for p in check.problems([gone], KNOBS, TODAY)))
        coord = item(default_if_silent="keep")
        del coord["review_by"]
        self.assertTrue(any("review_by" in p for p in check.problems([coord], KNOBS, TODAY)))

    def test_excluded_from_overdue_and_lists(self):
        r = self.orow(review_after="2026-01-01")
        self.assertEqual(report.rows([r, item(name="c.d", review_by="2026-11-01")], TODAY), [r2 for r2 in report.rows([item(name="c.d", review_by="2026-11-01")], TODAY)])
        self.assertEqual(check.review_notes([r], TODAY), ([], []))
        out = self.run_report([self.orow(review_by="2026-01-01")], "2026-12-20")
        self.assertIn("0 item(s), 0 overdue", out)

    def test_batch_printed_in_first_week_and_with_monthly(self):
        for today, extra in (("2026-12-03", ()), ("2026-12-20", ("--monthly",))):
            out = self.run_report([self.orow()], today, *extra)
            self.assertIn("monthly owner batch (1 row(s))", out)
            self.assertIn("recommendation: keep dark, ask owner at the monthly batch", out)
            self.assertIn("a.b", out)

    def test_one_line_otherwise(self):
        out = self.run_report([self.orow()], "2026-12-20")
        self.assertIn("1 owner rows in the monthly batch (next: 2027-01-01)", out)
        self.assertNotIn("recommendation", out)
        out = self.run_report([self.orow()], "2026-11-20")
        self.assertIn("(next: 2026-12-01)", out)

    def test_real_owner_dark_rows_carry_keep(self):
        for it in L.load_design(L.DESIGN_DIR):
            if it["owner"] == "owner" and it["status"] == "dark":
                self.assertEqual(it.get("default_if_silent"), "keep", it["name"])


if __name__ == "__main__":
    unittest.main()
