import contextlib
import io
import shutil
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import check  # noqa: E402


def task(n, card, status="In Progress", labels=("bot", "feature"), owns=True, prio="medium", asg="credit-runner", size=True, extra=""):
    lab = "labels:\n" + "".join(f"  - {x}\n" for x in labels) if labels else "labels: []\n"
    a = f"assignee:\n  - {asg}\n" if asg else "assignee: []\n"
    pr = f"priority: {prio}\n" if prio else ""
    d = "<!-- SECTION:DESCRIPTION:BEGIN -->\n" + ("Size: M\n\n" if size else "") + "why\n<!-- SECTION:DESCRIPTION:END -->\n"
    return (f"---\nid: TASK-{n}\ntitle: \"{card}: x\"\nstatus: {status}\n{a}{lab}{pr}{extra}"
            + ("owns:\n  - a/b\n" if owns else "") + "---\n" + d)


class T(unittest.TestCase):
    def run_dir(self, tasks):
        with tempfile.TemporaryDirectory() as d:
            for i, t in enumerate(tasks, 1):
                (Path(d) / f"task-{i} - x.md").write_text(t)
            return check.check(d)

    def test_clean(self):
        self.assertEqual(self.run_dir([task(1, "a"), task(2, "b", "Deferred", ("ops", "chore", "parked"), asg="", size=False)]), [])

    def test_research_consumer_warning(self):
        old = task(1, "a", labels=("docs", "research"), extra="created_date: '2026-11-01T00:00:00Z'\n")
        new = task(2, "b", labels=("docs", "research"), extra="created_date: '2026-11-12T00:00:00Z'\n")
        ok = new.replace("why", "Consumer: TASK-9").replace("TASK-2", "TASK-3").replace('"b:', '"c:')
        with tempfile.TemporaryDirectory() as d:
            for i, t in enumerate([old, new, ok], 1):
                (Path(d) / f"task-{i} - x.md").write_text(t)
            w = check.warnings(d)
        self.assertEqual(len(w), 1)
        self.assertIn("task-2", w[0])

    def test_closing_fields_since_2026_12_04(self):
        old = task(1, "a", "Done", extra="created_date: '2026-12-03 01:00'\nupdated_date: '2026-12-06 23:00'\n")
        self.assertEqual(self.run_dir([old]), [])
        new = task(1, "a", "Done", extra="created_date: '2026-12-05 00:00'\nupdated_date: '2026-12-05 01:00'\n")
        got = self.run_dir([new])
        self.assertEqual(len(got), 3, got)
        ok = task(1, "a", "Verify", extra="created_date: '2026-12-05 00:00'\nupdated_date: '2026-12-06 01:00'\nresult: pytest ran\nevidence: drill x\nverified: offline\n")
        self.assertEqual(self.run_dir([ok]), [])
        bad = ok.replace("verified: offline", "verified: maybe")
        self.assertTrue(any("needs verified" in x for x in self.run_dir([bad])))
        self.assertEqual(self.run_dir([task(1, "a", "In Progress", extra="updated_date: '2026-12-05 01:00'\n")]), [])

    def test_controls_for_measuring_cards(self):
        dates = "created_date: '2026-12-05 00:00'\nupdated_date: '2026-12-06 01:00'\nresult: ran\nevidence: row x\nverified: offline\n"
        probe = ("bot", "probe")
        bad = task(1, "a", "Verify", labels=probe, extra=dates + "controls: TODO\n")
        self.assertTrue(any("empty controls" in x for x in self.run_dir([bad])))
        self.assertTrue(any("empty controls" in x for x in self.run_dir([task(1, "a", "Done", labels=("bot", "feature", "gate"), extra=dates)])))
        self.assertEqual(self.run_dir([task(1, "a", "Verify", labels=probe, extra=dates + "controls: free, docs-only probe\n")]), [])
        # other kinds, open cards and grandfathered cards are not held to it
        self.assertEqual(self.run_dir([task(1, "a", "Verify", extra=dates)]), [])
        self.assertEqual(self.run_dir([task(1, "a", "In Progress", labels=probe, extra=dates)]), [])
        old = dates.replace("created_date: '2026-12-05", "created_date: '2026-12-04")
        self.assertEqual(self.run_dir([task(1, "a", "Verify", labels=probe, extra=old)]), [])

    def test_lane_due_epic(self):
        ok = task(1, "a", extra="lane: next\ndue: 2026-12-01\nepic: epic-act1\n")
        self.assertEqual(self.run_dir([ok]), [])
        self.assertTrue(any("has lane 'soon'" in x for x in self.run_dir([task(1, "a", extra="lane: soon\n")])))
        for bad in ("2026-13-01", "2026-1-5", "tomorrow"):
            self.assertTrue(any("needs a real YYYY-MM-DD" in x for x in self.run_dir([task(1, "a", extra=f"due: {bad}\n")])), bad)
        self.assertTrue(any("empty epic" in x for x in self.run_dir([task(1, "a", extra="epic: \n")])))

    def run_ship(self, extra, rows=()):
        with tempfile.TemporaryDirectory() as d:
            t, led = Path(d) / "tasks", Path(d) / "darklaunch"
            t.mkdir()
            led.mkdir()
            for r in rows:
                (led / f"{r}.json").write_text("{}")
            (t / "task-1 - x.md").write_text(task(1, "a", extra=extra))
            return check.check(str(t), str(led))

    def test_ship_key(self):
        self.assertEqual(self.run_ship(""), [])  # the key is optional
        self.assertEqual(self.run_ship("ship: on\nevidence: \"scenario cain, log line town.plan stage=3\"\n"), [])
        self.assertTrue(any("ship 'soon'" in x for x in self.run_ship("ship: soon\n")))
        for ev in ("", "evidence: U\n", "evidence: TBD\n"):
            self.assertTrue(any("needs an evidence: line" in x for x in self.run_ship("ship: on\n" + ev)), ev)

    def test_fixes_key(self):
        self.assertEqual(self.run_ship("fixes: main-red\n"), [])
        self.assertTrue(any("fixes 'other'" in x for x in self.run_ship("fixes: other\n")))

    def test_ship_dark_needs_knob_and_row(self):
        self.assertTrue(any("needs a knob: key" in x for x in self.run_ship("ship: dark\n")))
        self.assertTrue(any("bot.x has no ledger row" in x for x in self.run_ship("ship: dark\nknob: bot.x\n")))
        self.assertEqual(self.run_ship("ship: dark\nknob: bot.x\n", rows=["bot.x"]), [])
        out = self.run_ship("ship: dark\nknob:\n  - bot.x\n  - town.y\n", rows=["bot.x"])
        self.assertEqual(len(out), 1)
        self.assertIn("town.y", out[0])

    def test_parked_needs_note_and_to_do_is_a_status(self):
        self.assertTrue(any("lane_note" in x for x in self.run_dir([task(1, "a", extra="lane: parked\n")])))
        self.assertTrue(any("lane_note" in x for x in self.run_dir([task(1, "a", extra="lane: waiting-owner\n")])))
        self.assertEqual(self.run_dir([task(1, "a", extra="lane: parked\nlane_note: why\n")]), [])
        self.assertEqual(self.run_dir([task(1, "a", "Done", extra="lane: parked\n")]), [])
        self.assertEqual(self.run_dir([task(1, "a", "To Do")]), [])
        self.assertTrue(any("no assignee" in x for x in self.run_dir([task(1, "a", "To Do", asg="")])))

    def test_duplicate_task_id(self):
        out = self.run_dir([task(5, "a"), task(5, "b")])
        self.assertEqual(len(out), 1)
        self.assertIn("task id TASK-5", out[0])

    def test_no_cap(self):
        self.assertEqual(self.run_dir([task(i, f"c{i}") for i in range(1, 16)]), [])

    def test_component_and_kind(self):
        self.assertTrue(any("exactly one component" in x for x in self.run_dir([task(1, "a", labels=("feature",))])))
        self.assertTrue(any("exactly one component" in x for x in self.run_dir([task(1, "a", labels=("bot", "ops", "feature"))])))
        self.assertTrue(any("exactly one kind" in x for x in self.run_dir([task(1, "a", labels=("bot",))])))
        self.assertTrue(any("exactly one kind" in x for x in self.run_dir([task(1, "a", labels=("bot", "bug", "drill"))])))

    def test_unknown_and_legacy_labels(self):
        for old in ("bot-defect", "upstream", "drills", "tooling", "decisions", "TASK30"):
            out = self.run_dir([task(1, "a", labels=("bot", "bug", old))])
            self.assertTrue(any("unknown label" in x for x in out), old)

    def test_tiers_tracks_modifiers_ok(self):
        self.assertEqual(self.run_dir([task(1, "a", labels=("watch", "feature", "T0", "ladder", "soak"))]), [])
        self.assertTrue(any("more than one tier" in x for x in self.run_dir([task(1, "a", labels=("bot", "feature", "T0", "T1"))])))

    def test_code_lane_labels(self):
        # a code lane label is optional, in the closed set, and at most one per card (docs/backlog-howto.md "Code lanes")
        self.assertEqual(self.run_dir([task(1, "a", labels=("bot", "feature", "lane-bot")), task(2, "b", labels=("watch", "feature", "lane-ui"))]), [])
        out = self.run_dir([task(1, "a", labels=("bot", "feature", "lane-ui", "lane-api"))])
        self.assertTrue(any("more than one code lane" in x and "lane-api lane-ui" in x for x in out), out)
        self.assertTrue(any("unknown label 'lane-backend'" in x for x in self.run_dir([task(1, "a", labels=("bot", "feature", "lane-backend"))])))
        # the planning `lane:` key is a different thing and still takes its own values only
        self.assertTrue(any("has lane 'ui'" in x for x in self.run_dir([task(1, "a", extra="lane: ui\n")])))
        self.assertEqual(self.run_dir([task(1, "a", labels=("bot", "feature", "lane-bot"), extra="lane: next\n")]), [])

    def test_config_yml_lists_the_closed_label_set(self):
        cfg = Path(__file__).resolve().parents[2] / "backlog" / "config.yml"
        m = check.re.search(r"^labels:\s*\[(.*)\]\s*$", cfg.read_text(), check.re.M)
        self.assertEqual({x.strip().strip("\"'") for x in m.group(1).split(",")}, check.KNOWN)

    def test_d2d_area_scope(self):
        # no longer enforced (owner decision 2026-12-03): the label stays valid on any card
        self.assertEqual(self.run_dir([task(1, "a", labels=("bot", "bug", "d2d-items"))]), [])
        self.assertEqual(self.run_dir([task(1, "a", labels=("d2d", "probe", "d2d-items"))]), [])
        self.assertEqual(self.run_dir([task(1, "a", labels=("bot", "probe", "fidelity", "d2d-items"))]), [])

    def test_priority_assignee_size(self):
        self.assertTrue(any("priority" in x for x in self.run_dir([task(1, "a", prio="")])))
        self.assertTrue(any("no assignee" in x for x in self.run_dir([task(1, "a", asg="")])))
        self.assertTrue(any("unknown assignee" in x for x in self.run_dir([task(1, "a", asg="bob")])))
        # the Size line is optional (owner decision 2026-12-03)
        self.assertEqual(self.run_dir([task(1, "a", size=False)]), [])
        self.assertEqual(self.run_dir([task(1, "a", "Proposed", size=False)]), [])

    def test_done_and_deferred_exempt_from_assignee_and_size(self):
        self.assertEqual(self.run_dir([task(1, "a", "Done", asg="", size=False), task(2, "b", "Deferred", asg="", size=False)]), [])

    def test_done_still_needs_component_kind_priority(self):
        out = self.run_dir([task(1, "a", "Done", labels=(), prio="")])
        self.assertEqual(len(out), 3)

    def test_dependencies_and_milestone(self):
        out = self.run_dir([task(1, "a", extra="dependencies:\n  - TASK-9\n")])
        self.assertTrue(any("TASK-9, which is not a task" in x for x in out))
        with tempfile.TemporaryDirectory() as d:
            (Path(d) / "tasks").mkdir()
            (Path(d) / "milestones").mkdir()
            (Path(d) / "milestones/m-0 - x.md").write_text("---\nid: m-0\n---\n")
            (Path(d) / "tasks/task-1 - x.md").write_text(task(1, "a", extra="milestone: m-0\n"))
            (Path(d) / "tasks/task-2 - x.md").write_text(task(2, "b", extra="milestone: m-7\n"))
            out = check.check(Path(d) / "tasks")
            self.assertEqual(len(out), 1)
            self.assertIn("milestone 'm-7'", out[0])

    def test_folded_title(self):
        folded = task(1, "a").replace('title: "a: x"', "title: >-\n  a: x")
        # the Backlog.md CLI folds long titles when it edits a file; the checker reads them like one-line titles
        self.assertEqual([], [x for x in self.run_dir([folded]) if "folded block" in x])
        two = task(1, "a").replace('title: "a: x"', "title: >-\n  a: x\n  more words")
        self.assertEqual([], [x for x in self.run_dir([two]) if "card id" in x or "folded" in x])

    def test_owns_and_dup(self):
        out = self.run_dir([task(1, "a", owns=False), task(2, "a")])
        self.assertTrue(any("no owns" in x for x in out))
        self.assertTrue(any("already used" in x for x in out))

    def test_invalid_yaml_front_matter_is_named(self):
        # the two real defects (TASK-185: unquoted result with ': '; TASK-597: two keys glued on one line)
        colon = task(185, "a", extra="result: built offline. Missing: alerts row\n")
        glued = task(597, "b").replace("  - a/b\n", '  - "a/b"exclusive: []\n')
        out = self.run_dir([colon, glued, task(3, "c", extra='result: "ok. Missing: nothing"\n')])
        self.assertEqual(len(out), 2, out)
        self.assertIn("TASK-185 front matter is not valid YAML at line", out[0])
        self.assertIn("key result", out[0])
        self.assertIn("TASK-597 front matter is not valid YAML", out[1])

    def test_yaml_findings_shapes(self):
        ok = ("id: TASK-1\ntitle: >-\n  a: x\n  more: words\nallow-adr: true\nlabels:\n  - bot\n  - 'it''s'\n"
              "owns: [\"a\", b]\nresult: \"a \\\"q\\\": b\"\nnote: 'x: y'\nempty:\ndeps: []\nlong: \"first\n  second: line\"\nplain: one\n  two")
        self.assertEqual(check.yaml_findings(ok), [])
        for bad in ("result: a: b", "result: ends:", 'result: "open', "result: 'a'b", "result: \"a\" b", "x: []y: []",
                    "labels:\n  - \"a\"b: c", "x: *star", "junk line", "result: \"open\nnext: 1"):
            self.assertTrue(check.yaml_findings(bad), bad)

    def test_duplicate_front_matter_key(self):
        self.assertTrue(check.yaml_findings('id: TASK-1\nresult: "a"\nowns: []\nresult: "b"'))
        f = self.run_dir([task(1, "a", extra='result: "x"\nresult: "y"\n')])
        self.assertEqual(len(f), 1)
        self.assertIn("duplicate key", f[0])
        self.assertEqual(self.run_dir([task(1, "a", extra='result: "x"\n')]), [])

    def test_shared_branch_group_and_partial(self):
        b = "branch: agent/x\n"
        self.assertEqual(self.run_dir([task(1, "a", extra=b), task(2, "b", extra=b)]), [])
        f = self.run_dir([task(1, "a", extra="branch: worktree-agent-x\n")])
        self.assertEqual(len(f), 1)
        self.assertIn("not agent/<name>", f[0])
        f = self.run_dir([task(1, "a", extra="partial: true\n"), task(2, "b", extra="partial: true\npartial_reason: live box left\n")])
        self.assertEqual(len(f), 1)
        self.assertIn("task-1", f[0])
        self.assertIn("partial_reason", f[0])

    def test_new_cards_need_a_milestone(self):
        n = check.MILESTONE_FROM
        with tempfile.TemporaryDirectory() as d:
            p = Path(d)
            (p / f"task-{n} - x.md").write_text(task(n, "new"))
            (p / f"task-{n + 1} - x.md").write_text(task(n + 1, "newok", extra='no_milestone: "scratch"\n'))
            (p / "task-5 - x.md").write_text(task(5, "old"))
            f = check.check(d)
            self.assertEqual(len(f), 1, f)
            self.assertIn("new has no milestone", f[0])
            w = check.milestone_warnings(d, ledger_dir=p / "none")
            self.assertEqual(len(w), 1, w)
            self.assertIn("task-5", w[0])

    def test_labels_dark_and_by_design_are_modifiers(self):
        self.assertEqual(self.run_dir([task(1, "a", labels=("bot", "feature", "dark", "by-design"))]), [])

    def test_open_ledger_row_without_mirror_card_warns(self):
        with tempfile.TemporaryDirectory() as d:
            p = Path(d)
            (p / "tasks").mkdir()
            (p / "led").mkdir()
            (p / "tasks" / "task-1 - x.md").write_text(task(1, "dark-bot.a", extra="milestone: m-1\nmirror: darklaunch\ncard: dark-bot.a\n"))
            for name, st in (("bot.a", "enabled"), ("bot.b", "dark"), ("bot.c", "retired")):
                (p / "led" / f"{name}.json").write_text('{"name": "%s", "status": "%s"}' % (name, st))
            w = check.milestone_warnings(p / "tasks", ledger_dir=p / "led")
            self.assertEqual(len(w), 1, w)
            self.assertIn("bot.b", w[0])

    def test_wireframe_key(self):
        ok = [task(1, "a"), task(2, "b", extra="wireframe: https://claude.ai/artifact/x\n"), task(3, "c", extra="wireframe: n/a\n")]
        self.assertEqual(self.run_dir(ok), [])
        f = self.run_dir([task(1, "a", extra="wireframe: http://x\n")])
        self.assertEqual(len(f), 1)
        self.assertIn("wireframe", f[0])

    def test_statuses_queued_verify_and_verify_key(self):
        ok = [task(1, "a", "Queued"), task(2, "b", "Verify", asg="", size=False, extra="verify: live\n"),
              task(3, "c", "Dark", asg="", size=False)]
        self.assertEqual(self.run_dir(ok), [])
        f = self.run_dir([task(1, "a", "Bogus"), task(2, "b", extra="verify: yes\n")])
        self.assertEqual(len(f), 2, f)
        self.assertIn("status 'Bogus'", f[0])
        self.assertIn("Queued, Dark, Verify, Done", f[0])
        self.assertIn("verify 'yes'", f[1])
        # a Queued card still needs an assignee like In Progress
        self.assertEqual(len(self.run_dir([task(1, "a", "Queued", asg="")])), 1)
        with tempfile.TemporaryDirectory() as d:
            (Path(d) / "tasks").mkdir()
            (Path(d) / "config.yml").write_text('statuses: ["Proposed", "Done"]\n')
            (Path(d) / "tasks/task-1 - x.md").write_text(task(1, "a", "Queued"))
            self.assertIn("allowed: Proposed, Done", check.check(Path(d) / "tasks")[0])

    def test_dependency_cycles(self):
        dep = lambda *ids: "dependencies:\n" + "".join(f"  - TASK-{i}\n" for i in ids)
        f = self.run_dir([task(1, "a", extra=dep(2)), task(2, "b", extra=dep(3)), task(3, "c", extra=dep(1)), task(4, "d", extra=dep(1))])
        self.assertEqual(f, ["dependency cycle: TASK-1 -> TASK-2 -> TASK-3 -> TASK-1 (remove one dependency)"])
        self.assertEqual(self.run_dir([task(1, "a", extra=dep(1))]), ["dependency cycle: TASK-1 -> TASK-1 (remove one dependency)"])
        self.assertEqual(self.run_dir([task(1, "a", extra=dep(2, 3)), task(2, "b", extra=dep(3)), task(3, "c")]), [])
        self.assertEqual(check.dep_cycles({"A": ["B"], "B": ["A"], "C": ["A"]}), [["A", "B"]])


class BaseTest(unittest.TestCase):
    """--base: a bad card on the base is a WARN for a branch that does not change it, a FAIL when the branch changes it."""

    def git(self, d, *a):
        subprocess.run(["git", "-C", d, "-c", "user.name=t", "-c", "user.email=t@t", *a], check=True, capture_output=True)

    def repo(self):
        d = tempfile.mkdtemp()
        self.addCleanup(shutil.rmtree, d)
        (Path(d) / "backlog/tasks").mkdir(parents=True)
        bad = task(1, "bad", "Done", extra="created_date: '2026-12-05 00:00'\nupdated_date: '2026-12-05 01:00'\n")
        (Path(d) / "backlog/tasks/task-1 - bad.md").write_text(bad)
        self.git(d, "init", "-q", "-b", "main")
        self.git(d, "add", "-A")
        self.git(d, "commit", "-qm", "base")
        self.git(d, "checkout", "-qb", "agent/x")
        return d

    def run_main(self, d, *extra):
        out = io.StringIO()
        with contextlib.redirect_stdout(out):
            rc = check.main(["check.py", str(Path(d) / "backlog/tasks"), *extra])
        return rc, out.getvalue()

    def test_bad_card_on_base_only_warns(self):
        d = self.repo()
        (Path(d) / "backlog/tasks/task-2 - ok.md").write_text(task(2, "ok"))
        self.git(d, "add", "-A")
        self.git(d, "commit", "-qm", "branch")
        self.assertEqual(self.run_main(d)[0], 1)  # main's own CI: no base, still fails
        rc, out = self.run_main(d, "--base", "main")
        self.assertEqual(rc, 0, out)
        self.assertIn("WARN (card not changed", out)

    def test_bad_card_changed_in_branch_fails(self):
        d = self.repo()
        p = Path(d) / "backlog/tasks/task-1 - bad.md"
        p.write_text(p.read_text() + "\nmore\n")
        self.git(d, "add", "-A")
        self.git(d, "commit", "-qm", "touch")
        rc, out = self.run_main(d, "--base", "main")
        self.assertEqual(rc, 1, out)
        self.assertIn("FAIL task-1", out)

    def test_no_git_base_keeps_everything_a_fail(self):
        d = self.repo()
        self.assertEqual(self.run_main(d, "--base", "nosuchref")[0], 1)


if __name__ == "__main__":
    unittest.main()
