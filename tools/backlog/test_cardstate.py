import contextlib
import io
import os
import shutil
import sys
import tempfile
import unittest
from pathlib import Path
from unittest import mock

sys.path.insert(0, str(Path(__file__).resolve().parent))
import cardstate  # noqa: E402


def card(n, branch="agent/x", result="done, not verified live", boxes=("[x] a",), extra=""):
    res = f"result: {result}\n" if result is not None else ""
    ac = "".join(f"- {b[:3]} #{k} {b[4:]}\n" for k, b in enumerate(boxes, 1))
    return (f"---\nid: TASK-{n}\ntitle: 'c{n}: x'\nstatus: In Progress\ncard: \"c{n}\"\nbranch: {branch}\n{res}{extra}---\n\n"
            f"## Acceptance Criteria\n<!-- AC:BEGIN -->\n{ac}<!-- AC:END -->\n")


class T(unittest.TestCase):
    def repo(self, *cards):
        d = tempfile.mkdtemp()
        self.addCleanup(shutil.rmtree, d)
        os.makedirs(os.path.join(d, "backlog", "tasks"))
        for i, c in enumerate(cards, 1):
            Path(d, "backlog", "tasks", f"task-{i} - c.md").write_text(c)
        return d

    def test_clean_group(self):
        d = self.repo(card(1), card(2, boxes=("[x] a", "[ ] live drill on i2")), card(3, branch="agent/other", result=None))
        self.assertEqual(cardstate.run(d, "agent/x"), ([], 2))

    def test_dod_items_warn_only(self):
        dod = "\n## Definition of Done\n<!-- DOD:BEGIN -->\n- [x] #1 tests run\n- [ ] #2 docs updated\n<!-- DOD:END -->\n"
        d = self.repo(card(1) + dod, card(2))
        self.assertEqual(cardstate.run(d, "agent/x"), ([], 2))
        self.assertEqual(cardstate.dod(d, "agent/x"), ["TASK-1 c1: DoD #2 unticked: docs updated"])
        out = io.StringIO()
        with mock.patch.dict(os.environ, {"CARDSTATE_STRICT": "1"}), contextlib.redirect_stdout(out):
            rc = cardstate.main(["--repo", d, "--branch", "agent/x"])
        self.assertEqual(rc, 0)  # DoD never fails, also under strict
        self.assertIn("WARN cardstate: TASK-1 c1: DoD #2 unticked: docs updated", out.getvalue())

    def test_wireframe_warnings(self):
        ui = card(1, extra="owns:\n  - internal/watch/web/\n")
        lab = card(2, extra="labels:\n  - ui\n")
        ok = card(3, extra="owns:\n  - internal/watch/web/\nwireframe: https://claude.ai/artifact/x\n")
        na = card(4, extra="owns:\n  - internal/watch/web/\nwireframe: n/a\n")
        back = card(5, extra="owns:\n  - internal/x/\n")
        d = self.repo(ui, lab, ok, na, back)
        w = [x for f, fm in cardstate.cards_of(d, "agent/x") for x in cardstate.wireframe_warnings(f, fm)]
        self.assertEqual(len(w), 2)
        self.assertIn("TASK-1", w[0])
        self.assertIn("TASK-2", w[1])
        self.assertEqual(cardstate.run(d, "agent/x")[0], [])  # never a failure

    def test_missing_result_and_open_box(self):
        lines, n = cardstate.run(self.repo(card(1, result="''", boxes=("[x] a", "[ ] write the doc"))), "agent/x")
        self.assertEqual(n, 1)
        self.assertEqual(len(lines), 2)
        self.assertIn("result: is empty", lines[0])
        self.assertIn("box #2 unticked", lines[1])

    def test_live_box_alone_counts(self):
        lines, _ = cardstate.run(self.repo(card(1, boxes=("[ ] live drill on i2",))), "agent/x")
        self.assertEqual(len(lines), 1)

    def test_partial(self):
        ok = card(1, boxes=("[ ] a",), extra="partial: true\npartial_reason: needs the fork\n")
        bad = card(2, boxes=("[ ] a",), extra="partial: true\n")
        lines, _ = cardstate.run(self.repo(ok, bad), "agent/x")
        self.assertEqual(len(lines), 1)
        self.assertIn("TASK-2", lines[0])
        self.assertIn("partial_reason", lines[0])

    def test_no_card(self):
        lines, n = cardstate.run(self.repo(card(1)), "agent/none")
        self.assertEqual(n, 0)
        self.assertIn("no card carries branch: agent/none", lines[0])

    def test_main_warn_vs_strict(self):
        d = self.repo(card(1, result=None))
        for env, code, word in (({}, 0, "WARN"), ({"CARDSTATE_STRICT": "1"}, 1, "FAIL")):
            out = io.StringIO()
            with mock.patch.dict(os.environ, env, clear=False), contextlib.redirect_stdout(out):
                if not env:
                    os.environ.pop("CARDSTATE_STRICT", None)
                self.assertEqual(cardstate.main(["--repo", d, "--branch", "agent/x"]), code)
            self.assertTrue(out.getvalue().startswith(word + " cardstate: TASK-1"), out.getvalue())
        out = io.StringIO()
        with contextlib.redirect_stdout(out):
            self.assertEqual(cardstate.main(["--repo", d, "--branch", "main"]), 0)
        self.assertIn("skipped", out.getvalue())


    def test_missing_milestone_warns_only(self):
        d = self.repo(card(1), card(2, extra="milestone: m-5\n"), card(3, extra='no_milestone: "scratch"\n'))
        self.assertEqual(cardstate.milestone_warnings(d, "agent/x")[0][:7], "TASK-1:")
        self.assertEqual(len(cardstate.milestone_warnings(d, "agent/x")), 1)
        out = io.StringIO()
        with contextlib.redirect_stdout(out), mock.patch.dict(os.environ, {"CARDSTATE_STRICT": "1"}):
            rc = cardstate.main(["--repo", d, "--branch", "agent/x"])
        self.assertEqual(rc, 0)
        self.assertIn("WARN cardstate: TASK-1: no milestone", out.getvalue())

    OK = "evidence: go test ./x passed\nverified: offline\n"

    def closing(self, extra, **kw):
        return cardstate.run(self.repo(card(1, extra=extra, **kw)), "agent/x")[0]

    def test_closing_missing_evidence(self):
        got = self.closing("created_date: '2026-12-15T10:00:00Z'\nverified: offline\n")
        self.assertEqual(len(got), 1)
        self.assertIn("empty evidence:", got[0])

    def test_closing_bad_verified(self):
        got = self.closing("created_date: '2026-12-15T10:00:00Z'\nevidence: ran it\nverified: yes\n")
        self.assertEqual(len(got), 1)
        self.assertIn("needs verified: live|offline|U", got[0])

    def test_closing_empty_controls(self):
        got = self.closing("created_date: '2026-12-15T10:00:00Z'\n" + self.OK + "labels:\n  - probe\n")
        self.assertEqual(len(got), 1)
        self.assertIn("empty controls:", got[0])
        self.assertEqual(self.closing("created_date: '2026-12-15T10:00:00Z'\n" + self.OK + "controls: checklist done\nlabels:\n  - probe\n"), [])

    def test_closing_grandfathered_and_valid(self):
        self.assertEqual(self.closing("created_date: '2026-11-01T10:00:00Z'\n"), [])
        self.assertEqual(self.closing("created_date: '2026-12-15T10:00:00Z'\n" + self.OK), [])

    def test_closing_not_checked_while_boxes_open_and_strict(self):
        self.assertEqual(self.closing("created_date: '2026-12-15T10:00:00Z'\n", boxes=("[ ] a",))[0][:7], "TASK-1 ")
        d = self.repo(card(1, extra="created_date: '2026-12-15T10:00:00Z'\n"))
        out = io.StringIO()
        with mock.patch.dict(os.environ, {"CARDSTATE_STRICT": "1"}), contextlib.redirect_stdout(out):
            rc = cardstate.main(["--repo", d, "--branch", "agent/x"])
        self.assertEqual(rc, 1)
        self.assertIn("FAIL cardstate: TASK-1 c1: at auto-done (Done) has an empty evidence:", out.getvalue())


if __name__ == "__main__":
    unittest.main()
