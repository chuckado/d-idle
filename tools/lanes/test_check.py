#!/usr/bin/env python3
"""Tests for check.py. Run: python3 -I tools/lanes/test_check.py"""
import contextlib
import io
import os
import shutil
import subprocess
import sys
import tempfile
import unittest

sys.dont_write_bytecode = True
HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
import check  # noqa: E402

MANI = "ui/\tui\ninternal/\tbot\ncmd/\tlab\ndocs/\tcommons\nbacklog/\tboard\ngo.mod\tcore\ninternal/env/\tcore\n"


def run(*a):
    buf = io.StringIO()
    with contextlib.redirect_stdout(buf):
        rc = check.main(list(a))
    return rc, buf.getvalue()


class T(unittest.TestCase):
    def setUp(self):
        self.d = tempfile.mkdtemp()
        self.md = tempfile.mkdtemp()  # manifests live outside the throwaway repo
        self.addCleanup(shutil.rmtree, self.d)
        self.addCleanup(shutil.rmtree, self.md)
        self.m = self.mf(MANI)

    def mf(self, text, name="lanes.tsv"):
        p = os.path.join(self.md, name)
        open(p, "w").write(text)
        return p

    def g(self, *a):
        subprocess.run(("git", "-c", "user.name=t", "-c", "user.email=t@t") + a, cwd=self.d, check=True, capture_output=True)

    def repo(self, files):
        self.g("init", "-q", "-b", "main")
        for f in files:
            os.makedirs(os.path.dirname(os.path.join(self.d, f)) or self.d, exist_ok=True)
            open(os.path.join(self.d, f), "w").write("x")
        self.g("add", "-A", "--", *files)
        self.g("commit", "-qm", "base")
        self.g("update-ref", "refs/remotes/origin/main", "HEAD")

    def test_longest_prefix(self):
        rules, errs = check.load(self.m)
        self.assertEqual(errs, [])
        self.assertEqual(check.match("internal/env/x.go", rules), ("core", ""))
        self.assertEqual(check.match("internal/bot/x.go", rules), ("bot", ""))
        self.assertEqual(check.match("go.mod", rules), ("core", ""))
        self.assertEqual(check.match("stray.txt", rules), (None, ""))

    def test_unmatched_changed_file_fails_and_is_named(self):
        self.repo(["go.mod", "ui/a.dart"])
        open(os.path.join(self.d, "newtop.txt"), "w").write("x")
        rc, out = run("--root", self.d, "--manifest", self.m)
        self.assertEqual(rc, 1)
        self.assertIn("newtop.txt", out)

    def test_unmatched_tracked_file_fails(self):
        self.repo(["go.mod", "stray.txt"])
        rc, out = run("--root", self.d, "--manifest", self.m)
        self.assertEqual(rc, 1)
        self.assertIn("stray.txt", out)

    def test_clean_main_exit_0(self):
        self.repo(["go.mod", "ui/a.dart"])
        rc, out = run("--root", self.d, "--manifest", self.m)
        self.assertEqual((rc, out), (0, ""))

    def test_changed_files_print_their_lane_and_two_code_lanes_warn(self):
        self.repo(["go.mod"])
        self.g("checkout", "-qb", "b")
        for f in ("ui/a.dart", "internal/bot/b.go", "internal/env/k.go"):
            os.makedirs(os.path.dirname(os.path.join(self.d, f)), exist_ok=True)
            open(os.path.join(self.d, f), "w").write("x")
        self.g("add", "-A")
        self.g("commit", "-qm", "c")
        rc, out = run("--root", self.d, "--manifest", self.m)
        self.assertEqual(rc, 0)
        self.assertIn("lane ui      ui/a.dart", out)
        self.assertIn("WARN lanes: branch touches 2 code lanes besides core: bot, ui", out)

    def test_one_code_lane_plus_core_no_warn(self):
        rc, out = run("--manifest", self.m, "--files", "ui/a.dart", "internal/env/k.go", "docs/x.md")
        self.assertEqual(rc, 0)
        self.assertNotIn("WARN", out)

    def test_two_lanes_warn_names_both(self):
        rc, out = run("--manifest", self.m, "--files", "ui/a.dart", "internal/bot/b.go")
        self.assertEqual(rc, 0)
        self.assertIn("WARN", out)
        self.assertIn("bot, ui", out)

    def test_lane_of_and_list(self):
        self.repo(["go.mod", "ui/a.dart", "internal/x.go"])
        self.assertEqual(run("--root", self.d, "--manifest", self.m, "--lane-of", "ui/q.dart"), (0, "ui\n"))
        rc, out = run("--root", self.d, "--manifest", self.m, "--list", "ui")
        self.assertEqual((rc, out), (0, "ui/a.dart\n"))
        self.assertEqual(run("--manifest", self.m, "--lane-of", "zzz")[0], 1)

    def test_area_is_ignored_for_lane_answers(self):
        plain, with_area = self.m, self.mf(MANI + "ui/lib/panels/\tui\tpanels\n", "a.tsv")
        for p in ("ui/lib/panels/x.dart", "ui/lib/y.dart"):
            r1, _ = check.load(plain)
            r2, e = check.load(with_area)
            self.assertEqual(e, [])
            self.assertEqual(check.match(p, r1)[0], check.match(p, r2)[0])
        self.assertEqual(run("--manifest", with_area, "--lane-of", "ui/lib/panels/x.dart"), (0, "ui\tpanels\n"))

    def test_malformed_lines_fail_and_are_named(self):
        for bad in ("ui/lib/p/\tui\tPanels\n", "ui/lib/p/\tui\tmy panel\n", "ui/lib/p/\tui\tp\textra\n",
                    "ui/lib/p/\tui\t-p\n", "ui/lib/p/\n", "ui/lib/p/\tnolane\n", "ui/\tui\n"):
            rc, out = run("--manifest", self.mf(MANI + bad, "m.tsv"), "--files", "go.mod")
            self.assertEqual(rc, 1, bad)
            self.assertIn("FAIL lanes: m.tsv:", out)
            self.assertIn(bad.split("\t")[0].strip(), out)

    def test_card_label_warn(self):
        self.repo(["go.mod"])
        self.g("checkout", "-qb", "b")
        os.makedirs(os.path.join(self.d, "backlog/tasks"))
        open(os.path.join(self.d, "backlog/tasks/task-1 - x.md"), "w").write(
            "---\nid: TASK-1\nlabels:\n  - ops\n  - lane-ui\nowns:\n  - \"internal/foo/\"\n---\n")
        rc, out = run("--root", self.d, "--manifest", self.m)
        self.assertEqual(rc, 0)
        self.assertIn("WARN lanes: backlog/tasks/task-1 - x.md: label lane-ui but owns: paths are in bot", out)

    def test_real_manifest_loads_clean_and_covers_this_repo(self):
        root = os.path.abspath(os.path.join(HERE, "..", ".."))
        rules, errs = check.load(check.DEFAULT)
        self.assertEqual(errs, [])
        files = subprocess.run(["git", "ls-files"], cwd=root, capture_output=True, text=True).stdout.splitlines()
        self.assertEqual([f for f in files if check.match(f, rules)[0] is None], [])


if __name__ == "__main__":
    unittest.main()
