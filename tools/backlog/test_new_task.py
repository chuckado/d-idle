import contextlib
import io
import sys
import tempfile
import unittest
from pathlib import Path
from types import SimpleNamespace

sys.path.insert(0, str(Path(__file__).resolve().parent))
import new_task  # noqa: E402

FM = "---\nid: TASK-9\ntitle: x\nstatus: Proposed\nordinal: 9000\n---\n\nbody\n"


class T(unittest.TestCase):
    def test_render(self):
        k = new_task.render_keys("c", ["a/b"], [], ["docs/contracts/x.md"])
        self.assertEqual(k, 'card: "c"\nverified: U\nowns:\n  - "a/b"\nexclusive: []\ncontracts:\n  - "docs/contracts/x.md"')

    def test_controls_skeleton(self):
        self.assertIn("\ncontrols: TODO\n", new_task.render_keys("c", ["a"], [], [], controls=True) + "\n")
        self.assertNotIn("controls", new_task.render_keys("c", ["a"], [], []))

    def test_values_with_colon_space_are_quoted(self):
        k = new_task.render_keys('c "x"', ["a: b"], [], [], epic="epic: one", due="2026-12-01")
        self.assertIn('card: "c \\"x\\""', k)
        self.assertIn('epic: "epic: one"', k)
        self.assertIn("due: 2026-12-01", k)
        self.assertIn('  - "a: b"', k)
        self.assertEqual(new_task.scheme.yaml_findings(k), [])
        for v, want in (("plain words", "plain words"), ("a: b", '"a: b"'), ("x #y", '"x #y"'), ("*x", '"*x"'), ("a\nb", '"a b"'), ("", '""')):
            self.assertEqual(new_task.yaml_value(v), want)
            self.assertEqual(new_task.scheme.yaml_findings("result: " + new_task.yaml_value(v)), [])

    def test_render_fixes_key(self):
        self.assertIn("fixes: main-red\n", new_task.render_keys("c", ["a"], [], [], fixes="main-red") + "\n")
        self.assertNotIn("fixes", new_task.render_keys("c", ["a"], [], []))

    def test_render_ship_keys(self):
        k = new_task.render_keys("c", ["a/b"], [], [], ship="on", evidence="scenario cain: green")
        self.assertIn("ship: on", k)
        self.assertIn('evidence: "scenario cain: green"', k)
        self.assertEqual(new_task.scheme.yaml_findings(k), [])
        k = new_task.render_keys("c", ["a/b"], [], [], ship="dark", knob=["bot.x"])
        self.assertIn('knob:\n  - "bot.x"', k)
        self.assertEqual(new_task.scheme.yaml_findings(k), [])

    def test_render_wireframe(self):
        self.assertIn("wireframe: https://claude.ai/artifact/x\n", new_task.render_keys("c", ["a/"], [], [], wireframe="https://claude.ai/artifact/x"))
        self.assertNotIn("wireframe", new_task.render_keys("c", ["a/"], [], []))
        with self.assertRaises(SystemExit):
            new_task.main(["t", "--card", "c", "--owns", "a", "--component", "bot", "--kind", "bug", "--wireframe", "http://x"])

    def test_ship_flags_refused_without_their_partner(self):
        for extra in (["--ship", "on"], ["--ship", "dark"]):
            with self.assertRaises(SystemExit):
                new_task.main(["t: x", "--card", "t", "--owns", "a", "--component", "ops", "--kind", "chore"] + extra,
                              run=lambda *a, **k: self.fail("CLI must not run"))

    def test_insert_keeps_body_and_order(self):
        out = new_task.insert_keys(FM, 'card: "c"')
        self.assertEqual(out, FM.replace("ordinal: 9000\n", 'ordinal: 9000\ncard: "c"\n'))

    def test_insert_twice_refused(self):
        with self.assertRaises(ValueError):
            new_task.insert_keys(new_task.insert_keys(FM, 'card: "c"'), 'card: "d"')

    def test_unfold_title(self):
        src = "---\nid: TASK-3\ntitle: >-\n  card: a long\n  title it's\nstatus: Proposed\n---\nbody\n"
        out = new_task.unfold_title(src)
        self.assertIn("title: 'card: a long title it''s'\nstatus: Proposed", out)
        self.assertEqual(new_task.unfold_title(out), out)

    def test_created_path(self):
        self.assertEqual(new_task.created_path("File: /a/b c.md\n\nTask"), Path("/a/b c.md"))
        with self.assertRaises(ValueError):
            new_task.created_path("nothing")

    def test_main_with_fake_cli(self):
        with tempfile.TemporaryDirectory() as d:
            f = Path(d) / "task-9 - x.md"
            f.write_text(FM)
            calls = []

            def run(cmd, **kw):
                calls.append(cmd)
                return SimpleNamespace(returncode=0, stdout=f"File: {f}\n", stderr="")
            ms = Path(d) / "ms"
            ms.mkdir()
            (ms / "m-5 - vault-tabs.md").write_text("---\nid: m-5\ntitle: \"Vault tabs\"\n---\n")
            rc = new_task.main(["t", "--card", "c", "--owns", "a", "--component", "bot", "--kind", "bug", "-l", "T0", "--ac", "s",
                                "--milestone", "vault TABS"], run=run, git_branch=lambda: "agent/c", tasks_dir=d, milestones_dir=ms)
            self.assertEqual(rc, 0)
            self.assertEqual(calls[0][calls[0].index("--milestone") + 1], "m-5")
            self.assertIn("--ac", calls[0])
            self.assertIn("medium", calls[0])
            self.assertIn("credit-runner", calls[0])
            self.assertEqual([calls[0][i + 1] for i, x in enumerate(calls[0]) if x == "-l"], ["bot", "bug", "T0"])
            self.assertNotIn("Size:", calls[0][calls[0].index("-d") + 1])
            self.assertIn('owns:\n  - "a"', f.read_text())
            self.assertIn('card: "c"\nbranch: agent/c\n', f.read_text())

    def test_pick_branch(self):
        self.assertEqual(new_task.pick_branch("agent/x", "agent/y"), ("agent/x", ""))
        self.assertEqual(new_task.pick_branch(None, "agent/y"), ("agent/y", ""))
        b, note = new_task.pick_branch(None, "worktree-agent-a80")
        self.assertEqual(b, "")
        self.assertIn("--branch", note)
        self.assertEqual(new_task.pick_branch(None, "main")[0], "")

    def test_bad_branch_refused(self):
        with self.assertRaises(SystemExit):
            new_task.main(["t", "--card", "c", "--owns", "a", "--component", "bot", "--kind", "bug", "--branch", "worktree-x"],
                          run=lambda *a, **k: self.fail("CLI must not run"))

    def test_shared_branch_reported(self):
        with tempfile.TemporaryDirectory() as d:
            (Path(d) / "task-1 - a.md").write_text("---\nid: TASK-1\ntitle: a\nbranch: agent/c\n---\n")
            self.assertEqual(new_task.siblings(d, "agent/c"), ["TASK-1"])
            self.assertEqual(new_task.siblings(d, "agent/z"), [])
            f = Path(d) / "task-9 - x.md"
            f.write_text(FM)
            err = io.StringIO()
            with contextlib.redirect_stderr(err):
                new_task.main(["t", "--card", "c2", "--owns", "a", "--component", "bot", "--kind", "bug", "--branch", "agent/c",
                               "--no-milestone", "scratch card of a test"],
                              run=lambda *a, **k: SimpleNamespace(returncode=0, stdout=f"File: {f}\n", stderr=""), tasks_dir=d)
            self.assertIn("TASK-1", err.getvalue())
            self.assertIn("branch: agent/c\n", f.read_text())
            self.assertIn('no_milestone: "scratch card of a test"', f.read_text())

    def test_milestone_required_or_from_branch(self):
        with tempfile.TemporaryDirectory() as d:
            ms = Path(d)
            (ms / "m-5 - vault-tabs.md").write_text("---\nid: m-5\ntitle: Vault tabs\n---\n")
            (ms / "m-10 - tooling.md").write_text("---\nid: m-10\ntitle: Backlog and merge tooling\n---\n")
            self.assertEqual(new_task.resolve_milestone("m-10", "", ms), ("m-10", ""))
            self.assertEqual(new_task.resolve_milestone(None, "agent/tabshop", ms), ("m-5", ""))
            self.assertEqual(new_task.resolve_milestone(None, "agent/boardfix3", ms), ("m-10", ""))
            mid, err = new_task.resolve_milestone(None, "agent/whatever", ms)
            self.assertIsNone(mid)
            self.assertIn("--no-milestone", err)
            self.assertIn("unknown milestone", new_task.resolve_milestone("m-99", "", ms)[1])
            with self.assertRaises(SystemExit):
                new_task.main(["t", "--card", "c", "--owns", "a", "--component", "bot", "--kind", "bug", "--branch", "agent/whatever"],
                              run=lambda *a, **k: self.fail("CLI must not run"), tasks_dir=d, milestones_dir=ms)

    def test_after_resolves_card_keys_and_verify_key(self):
        with tempfile.TemporaryDirectory() as d:
            (Path(d) / "task-1 - a.md").write_text("---\nid: TASK-1\ntitle: 'alpha: x'\n---\n")
            (Path(d) / "task-2 - b.md").write_text("---\nid: TASK-2\ntitle: 'b: x'\ncard: beta\n---\n")
            self.assertEqual(new_task.resolve_after(d, ["alpha", "beta", "task-2", "TASK-1"]), (["TASK-1", "TASK-2"], []))
            self.assertEqual(new_task.resolve_after(d, ["nope"]), ([], ["nope"]))
            f = Path(d) / "task-9 - x.md"
            f.write_text(FM)
            calls = []

            def run(cmd, **kw):
                calls.append(cmd)
                return SimpleNamespace(returncode=0, stdout=f"File: {f}\n", stderr="")
            new_task.main(["t", "--card", "c", "--owns", "a", "--component", "bot", "--kind", "bug", "--after", "alpha", "--dep", "TASK-2",
                           "--verify", "live", "--no-milestone", "test", "--branch", "agent/c"], run=run, tasks_dir=d)
            self.assertEqual([calls[0][i + 1] for i, x in enumerate(calls[0]) if x == "--dep"], ["TASK-1", "TASK-2"])
            self.assertIn("verify: live\n", f.read_text())
            with self.assertRaises(SystemExit), contextlib.redirect_stderr(io.StringIO()):
                new_task.main(["t", "--card", "c", "--owns", "a", "--component", "bot", "--kind", "bug", "--after", "nope"],
                              run=lambda *a, **k: self.fail("CLI must not run"), tasks_dir=d)

    def test_renumber_to_allocated_id(self):
        with tempfile.TemporaryDirectory() as d:
            f = Path(d) / "task-9 - x.md"
            f.write_text(FM)
            g = new_task.renumber(f, 25001)
            self.assertEqual(g.name, "task-25001 - x.md")
            self.assertIn("id: TASK-25001\n", g.read_text())
            self.assertFalse(f.exists())

    def test_owns_required(self):
        with self.assertRaises(SystemExit):
            new_task.main(["t", "--card", "c", "--component", "bot", "--kind", "bug"])

    def test_old_invocation_refused(self):
        with self.assertRaises(SystemExit):
            new_task.main(["t", "--card", "c", "--owns", "a", "-l", "G-C"])

    def test_old_labels_refused(self):
        for bad in ("bot-defect", "tooling", "drills"):
            with self.assertRaises(SystemExit):
                new_task.main(["t", "--card", "c", "--owns", "a", "--component", "bot", "--kind", "bug", "-l", bad])
        with self.assertRaises(SystemExit):
            new_task.main(["t", "--card", "c", "--owns", "a", "--component", "bot", "--kind", "bug", "-l", "ops"])


if __name__ == "__main__":
    unittest.main()
