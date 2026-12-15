#!/usr/bin/env python3 -I
"""Offline tests for sharedgen.py in a scratch git repo (never the real one): python3 -I tools/sharedgen/test_sharedgen.py"""
import glob
import os
import shutil
import subprocess
import sys
import tempfile
import unittest

HERE = os.path.dirname(os.path.abspath(__file__))
REPO = os.path.dirname(os.path.dirname(HERE))
GEN = os.path.join(HERE, "sharedgen.py")
TASK = """---
id: TASK-%d
title: %s
status: %s
assignee:
  - credit-runner
card: "%s"
owns:
  - "%s"
branch: "%s"
result: "%s"
---

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 a
- [%s] #2 b
<!-- AC:END -->
"""


def git(root, *a):
    return subprocess.run(["git", "-c", "user.name=t", "-c", "user.email=t@t"] + list(a), cwd=root, capture_output=True, text=True, check=True).stdout


def write(root, rel, text):
    p = os.path.join(root, rel)
    os.makedirs(os.path.dirname(p), exist_ok=True)
    open(p, "w").write(text)


class T(unittest.TestCase):
    def setUp(self):
        self.d = tempfile.mkdtemp(prefix="sgtest-")
        r = self.d
        git(r, "init", "-q", "-b", "main")
        for rel in ("tools/sharedgen/sharedgen.py", "tools/backlog/status.py", "tools/cleanup/build_index.py"):
            os.makedirs(os.path.join(r, os.path.dirname(rel)), exist_ok=True)
            shutil.copy(os.path.join(REPO, rel), os.path.join(r, rel))
        shutil.copytree(os.path.join(REPO, "tools/backlog"), os.path.join(r, "tools/backlog"), dirs_exist_ok=True,
                        ignore=shutil.ignore_patterns("__pycache__", "*_test.py", "test_*"))  # status.py imports its siblings
        write(r, "docs/BACKLOG.md", "# Backlog\n\n## 2. Open\n- old line\n\n## 3. Needs the user\nx\n")
        write(r, "CHANGELOG.md", "# Changelog\n\n## Unreleased / known issues\n- old\n\n## 2026-11-01\n- older\n")
        write(r, "docs/OWNERS", "internal/**  main  -\n\nold/path  a  b\n")
        write(r, "docs/plan/STATUS.md", "# Where\n")
        write(r, "docs/a.md", "# Doc A\n")
        write(r, "backlog/tasks/task-7 - foo.md", TASK % (7, "'foo: do the thing'", "In Progress", "foo", "internal/foo/**", "agent/foo", "Offline only.", " "))
        write(r, "backlog/tasks/task-8 - bar.md", TASK % (8, ">-\n  bar: a folded title", "Proposed", "", "docs/bar.md", "", "", "x"))
        git(r, "add", "-A")
        git(r, "commit", "-q", "-m", "init")
        git(r, "checkout", "-q", "-b", "agent/foo")
        write(r, "docs/foo.md", "# foo\n")
        git(r, "add", "-A")
        git(r, "commit", "-q", "-m", "foo work")
        git(r, "checkout", "-q", "main")
        git(r, "commit", "-q", "--allow-empty", "-m", "main moves")
        git(r, "merge", "-q", "--no-ff", "agent/foo", "-m", "Merge agent/foo: the summary")

    def tearDown(self):
        shutil.rmtree(self.d, ignore_errors=True)

    def gen(self, *a):
        r = subprocess.run([sys.executable, "-I", os.path.join(self.d, "tools/sharedgen/sharedgen.py")] + list(a) + ["--repo", self.d], capture_output=True, text=True)
        return r

    def read(self, rel):
        with open(os.path.join(self.d, rel)) as f:
            return f.read()

    def test_apply_generates_and_is_idempotent(self):
        r = self.gen("apply", "--branch", "agent/foo", "--summary", "the summary")
        self.assertEqual(r.returncode, 0, r.stderr)
        b, c = self.read("docs/BACKLOG.md"), self.read("CHANGELOG.md")
        self.assertIn("- foo: do the thing (TASK-7, merged ", b)
        self.assertIn("acceptance 1 of 2", b)
        self.assertLess(b.index("TASK-7"), b.index("## 3."))
        self.assertLess(c.index("- the summary"), c.index("- old"))
        self.assertIn("<!--sg:agent/foo-->", c)
        snap = {k: self.read(k) for k in ("docs/BACKLOG.md", "CHANGELOG.md", "docs/OWNERS", "docs/plan/STATUS.md", "docs/INDEX.md")}
        r2 = self.gen("apply", "--branch", "agent/foo", "--summary", "the summary")
        self.assertIn("changed nothing", r2.stdout)
        self.assertEqual(snap, {k: self.read(k) for k in snap})

    def test_owners_block_and_legacy_kept(self):
        self.gen("apply", "--branch", "agent/foo", "--summary", "s")
        o = self.read("docs/OWNERS")
        self.assertIn("old/path  a  b", o)
        self.assertIn("internal/foo/**  credit-runner  foo", o)
        self.assertIn("docs/bar.md  credit-runner  bar", o)  # folded title: card from the title prefix
        self.assertEqual(o.count("BEGIN GENERATED OWNERS"), 1)

    def test_legacy_lines_win_and_index_lines_are_dropped(self):
        write(self.d, "ml.txt", "BACKLOG: legacy backlog text\nCHANGELOG: legacy change\nINDEX: docs/zzz.md - nope\n")
        r = self.gen("apply", "--branch", "agent/foo", "--summary", "s", "--lines-file", os.path.join(self.d, "ml.txt"))
        self.assertEqual(r.returncode, 0, r.stderr)
        self.assertIn("- legacy backlog text <!--sg:agent/foo-->", self.read("docs/BACKLOG.md"))
        self.assertIn("legacy change", self.read("CHANGELOG.md"))
        self.assertNotIn("zzz.md", self.read("docs/INDEX.md"))
        self.assertNotIn("TASK-7", self.read("docs/BACKLOG.md"))

    def test_bad_legacy_lines_fail(self):
        write(self.d, "ml.txt", "nonsense line\n")
        self.assertNotEqual(self.gen("apply", "--branch", "agent/foo", "--lines-file", os.path.join(self.d, "ml.txt")).returncode, 0)

    def test_no_task_still_generates(self):
        r = self.gen("apply", "--branch", "agent/nosuch", "--summary", "something merged")
        self.assertEqual(r.returncode, 0, r.stderr)
        self.assertIn("- agent/nosuch: something merged (merged ", self.read("docs/BACKLOG.md"))

    def test_regen_stable_and_dry_run(self):
        self.gen("regen")
        a = {k: self.read(k) for k in ("docs/OWNERS", "docs/plan/STATUS.md", "docs/INDEX.md")}
        self.gen("regen")
        self.assertEqual(a, {k: self.read(k) for k in a})
        git(self.d, "add", "-A")
        git(self.d, "commit", "-q", "-m", "gen")
        r = self.gen("dry-run", "--ref", "HEAD", "--last", "5")
        self.assertEqual(r.returncode, 0, r.stderr)
        self.assertIn("agent/foo", r.stdout)
        self.assertIn("byte-identical", r.stdout)
        self.assertIn("regen twice: byte-stable", r.stdout)
        self.assertEqual(git(self.d, "status", "--porcelain").strip(), "")  # read-only
        self.assertNotIn("sharedgen-dry", git(self.d, "worktree", "list"))

    # ---- backlogprune ----
    def seed_backlog(self):
        ls = ["- %s: x (TASK-%d, merged %s) <!--sg:agent/%s-->" % (n, i, d, n) for i, (n, d) in enumerate(
            [("a", "2026-10-30"), ("b", "2026-11-02"), ("c", "2026-12-05"), ("d", "2026-12-10"), ("e", "2026-12-15")])]
        ls.insert(2, "- hand line without a marker merged 2026-10-01")
        ls.insert(3, "- marker but no date <!--sg:agent/nodate-->")
        write(self.d, "docs/BACKLOG.md", "# Backlog\n\n## 2. Open\n" + "\n".join(ls) + "\n\n## 3. Needs the user\nx\n")

    def prune(self, *extra):
        return self.gen("prune", "--today", "2026-12-15", "--threshold", "10", *extra)

    def test_prune_moves_old_lines_by_month_and_is_idempotent(self):
        self.seed_backlog()
        r = self.prune()
        self.assertEqual(r.returncode, 0, r.stderr)
        b = self.read("docs/BACKLOG.md")
        for n in "ab":
            self.assertNotIn("sg:agent/%s-->" % n, b)
        for keep in ("agent/c-->", "agent/d-->", "agent/e-->", "agent/nodate-->", "hand line"):
            self.assertIn(keep, b)
        self.assertIn("## 3. Needs the user", b)
        self.assertIn("sg:agent/a-->", self.read("docs/archive/BACKLOG-merged-2026-10.md"))
        nov = self.read("docs/archive/BACKLOG-merged-2026-11.md")
        self.assertIn("sg:agent/b-->", nov)
        self.assertNotIn("sg:agent/a-->", nov)
        snap = {k: self.read(k) for k in ("docs/BACKLOG.md", "docs/archive/BACKLOG-merged-2026-10.md", "docs/archive/BACKLOG-merged-2026-11.md")}
        r2 = self.prune()
        self.assertIn("moved 0 lines", r2.stdout)
        self.assertEqual(snap, {k: self.read(k) for k in snap})

    def test_prune_splits_a_month_into_capped_parts(self):
        import importlib.util
        spec = importlib.util.spec_from_file_location("sg", os.path.join(self.d, "tools/sharedgen/sharedgen.py"))
        sg = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(sg)
        ls = ["- n%d: %s (merged 2026-11-%02d) <!--sg:agent/n%d-->" % (i, "x" * 200, 1 + i % 28, i) for i in range(60)]
        write(self.d, "docs/BACKLOG.md", "# B\n\n## 2. Open\n" + "\n".join(ls) + "\n\n## 3. Needs the user\n")
        mv = sg.prune_backlog(self.d, "2026-12-15", threshold=10, days=14, archive_cap=3000)
        self.assertEqual(sum(map(len, mv.values())), 60)
        ad = os.path.join(self.d, "docs/archive")
        names = sorted(os.listdir(ad))
        self.assertGreater(len(names), 3)
        self.assertIn("BACKLOG-merged-2026-11.md", names)
        self.assertIn("BACKLOG-merged-2026-11-02.md", names)
        for n in names:
            self.assertLessEqual(os.path.getsize(os.path.join(ad, n)), 3000, n)
        snap = {n: self.read("docs/archive/" + n) for n in names}
        write(self.d, "docs/BACKLOG.md", "# B\n\n## 2. Open\n" + "\n".join(ls) + "\n")  # crash replay: lines back in BACKLOG
        sg.prune_backlog(self.d, "2026-12-15", threshold=10, days=14, archive_cap=3000)
        self.assertEqual(snap, {n: self.read("docs/archive/" + n) for n in sorted(os.listdir(ad))})
        # a new old line appends to the last part, full parts untouched
        write(self.d, "docs/BACKLOG.md", "# B\n- z: y (merged 2026-11-30) <!--sg:agent/z-->\n")
        sg.prune_backlog(self.d, "2026-12-15", threshold=10, days=14, archive_cap=3000)
        after = {n: self.read("docs/archive/" + n) for n in sorted(os.listdir(ad))}
        last = sorted(n for n in snap if n != "BACKLOG-merged-2026-11.md")[-1]
        self.assertEqual([n for n in snap if snap[n] != after[n]], [last])  # only the last part grew
        self.assertTrue(any("sg:agent/z-->" in t for t in after.values()))
        # add_lines still sees markers in parts
        self.assertTrue(any("sg:agent/n59-->" in t for t in after.values()))

    def test_prune_below_threshold_and_dry_run_touch_nothing(self):
        self.seed_backlog()
        before = self.read("docs/BACKLOG.md")
        r = self.gen("prune", "--today", "2026-12-15", "--threshold", "1000000")
        self.assertIn("moved 0 lines", r.stdout)
        r = self.prune("--dry-run")
        self.assertIn("would move 2 lines", r.stdout)
        self.assertEqual(before, self.read("docs/BACKLOG.md"))
        self.assertFalse(os.path.exists(os.path.join(self.d, "docs/archive")))

    def test_prune_rerun_after_crash_between_archive_and_backlog_does_not_duplicate(self):
        self.seed_backlog()
        before = self.read("docs/BACKLOG.md")
        self.prune()
        arch = self.read("docs/archive/BACKLOG-merged-2026-10.md")
        write(self.d, "docs/BACKLOG.md", before)  # simulate: archive replaced, BACKLOG write lost
        self.prune()
        self.assertEqual(arch, self.read("docs/archive/BACKLOG-merged-2026-10.md"))
        self.assertNotIn("sg:agent/a-->", self.read("docs/BACKLOG.md"))

    def test_add_lines_skips_a_marker_found_in_an_archive(self):
        self.seed_backlog()
        self.prune()
        before = self.read("docs/BACKLOG.md")
        r = self.gen("apply", "--branch", "agent/a", "--summary", "again")
        self.assertEqual(r.returncode, 0, r.stderr)
        self.assertEqual(before, self.read("docs/BACKLOG.md"))
        self.assertNotIn("again", self.read("docs/BACKLOG.md"))

    def test_apply_prunes_in_the_merge_step(self):
        self.seed_backlog()
        r = self.gen("apply", "--branch", "agent/foo", "--summary", "s", "--date", "2026-12-15")
        self.assertEqual(r.returncode, 0, r.stderr)
        self.assertIn("sg:agent/foo-->", self.read("docs/BACKLOG.md"))
        self.assertTrue(os.path.exists(os.path.join(self.d, "docs/archive/BACKLOG-merged-2026-10.md")) is False)  # default threshold: no prune

    def test_prune_stages_archives_so_git_add_u_commits_them(self):
        self.seed_backlog()
        git(self.d, "add", "-A")
        git(self.d, "commit", "-q", "-m", "seed")
        before = len(self.read("docs/BACKLOG.md"))
        self.prune()
        git(self.d, "add", "-u")  # what merge.sh does
        git(self.d, "commit", "-q", "-m", "shared")
        names = git(self.d, "show", "--name-only", "--format=", "HEAD").split()
        self.assertIn("docs/archive/BACKLOG-merged-2026-10.md", names)
        self.assertIn("docs/archive/BACKLOG-merged-2026-11.md", names)
        self.assertIn("docs/BACKLOG.md", names)
        self.assertLess(len(self.read("docs/BACKLOG.md")), before)
        self.assertEqual(git(self.d, "status", "--porcelain"), "")

    def test_prune_with_failing_git_add_leaves_backlog_untouched(self):
        self.seed_backlog()
        git(self.d, "add", "-A")
        git(self.d, "commit", "-q", "-m", "seed")
        before = self.read("docs/BACKLOG.md")
        write(self.d, ".git/index.lock", "")  # git add now fails
        r = self.prune()
        self.assertEqual(r.returncode, 0, r.stderr)
        self.assertIn("prune skipped", r.stdout)
        self.assertEqual(before, self.read("docs/BACKLOG.md"))
        self.assertFalse([n for n in os.listdir(os.path.join(self.d, "docs/archive")) if n.endswith(".sgtmp")])

    def test_prune_outside_a_git_repo_leaves_backlog_untouched(self):
        self.seed_backlog()
        before = self.read("docs/BACKLOG.md")
        shutil.rmtree(os.path.join(self.d, ".git"))
        r = self.prune()
        self.assertIn("prune skipped", r.stdout)
        self.assertEqual(before, self.read("docs/BACKLOG.md"))

    def test_prune_error_leaves_files_untouched(self):
        self.seed_backlog()
        before = self.read("docs/BACKLOG.md")
        write(self.d, "docs/archive/BACKLOG-merged-2026-11.md", "old archive\n")
        os.makedirs(os.path.join(self.d, "docs/archive/BACKLOG-merged-2026-10.md.sgtmp"))  # tmp path is a directory: write fails
        r = self.prune()
        self.assertEqual(r.returncode, 0, r.stderr)
        self.assertIn("prune skipped", r.stdout)
        self.assertEqual(before, self.read("docs/BACKLOG.md"))
        self.assertEqual("old archive\n", self.read("docs/archive/BACKLOG-merged-2026-11.md"))
        self.assertEqual(sorted(os.listdir(os.path.join(self.d, "docs/archive"))),
                         ["BACKLOG-merged-2026-10.md.sgtmp", "BACKLOG-merged-2026-11.md"])  # no stray temp files
        bad = self.gen("prune", "--today", "not-a-date", "--threshold", "10")
        self.assertEqual(bad.returncode, 0, bad.stderr)
        self.assertIn("prune skipped", bad.stdout)

    # ---- changelogprune ----
    def load_sg(self):
        import importlib.util
        spec = importlib.util.spec_from_file_location("sg", os.path.join(self.d, "tools/sharedgen/sharedgen.py"))
        m = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(m)
        return m

    def seed_changelog(self):
        names = [("a", "2026-10-30"), ("b", "2026-11-02"), ("c", "2026-12-05"), ("d", "2026-12-10"), ("e", "2026-12-15")]
        bl = ["- %s: x (TASK-%d, merged %s) <!--sg:agent/%s-->" % (n, i, d, n) for i, (n, d) in enumerate(names)]
        write(self.d, "docs/BACKLOG.md", "# Backlog\n\n## 2. Open\n" + "\n".join(bl) + "\n\n## 3. Needs the user\nx\n")
        cl = ["- change %s <!--sg:agent/%s-->" % (n, n) for n, _ in reversed(names)]
        cl.insert(1, "- no backlog date <!--sg:agent/nodate-->")
        cl.insert(2, "- hand line, no marker")
        write(self.d, "CHANGELOG.md", "# Changelog\n\nintro\n\n## Unreleased / known issues\n" + "\n".join(cl) + "\n\n## 2026-11-01\n- older <!--sg:agent/hand-->\n")

    def cprune(self, *extra):
        return self.gen("prune", "--kind", "CHANGELOG", "--today", "2026-12-15", "--threshold", "10", *extra)

    def test_changelog_prune_moves_old_lines_by_backlog_date_and_is_idempotent(self):
        self.seed_changelog()
        r = self.cprune()
        self.assertEqual(r.returncode, 0, r.stderr)
        c = self.read("CHANGELOG.md")
        for n in "cde":
            self.assertIn("sg:agent/%s-->" % n, c)
        for n in "ab":
            self.assertNotIn("sg:agent/%s-->" % n, c)
        self.assertIn("sg:agent/nodate-->", c)  # no date: stays
        self.assertIn("- hand line, no marker", c)
        self.assertIn("intro", c)
        self.assertIn("sg:agent/hand-->", c)  # release section untouched
        self.assertIn("sg:agent/a-->", self.read("docs/archive/CHANGELOG-merged-2026-10.md"))
        self.assertIn("sg:agent/b-->", self.read("docs/archive/CHANGELOG-merged-2026-11.md"))
        self.assertIn("by tools/sharedgen/sharedgen.py (changelogprune)", self.read("docs/archive/CHANGELOG-merged-2026-11.md"))
        snap = {k: self.read(k) for k in ("CHANGELOG.md", "docs/archive/CHANGELOG-merged-2026-10.md", "docs/archive/CHANGELOG-merged-2026-11.md")}
        r2 = self.cprune()
        self.assertIn("moved 0 lines", r2.stdout)
        self.assertEqual(snap, {k: self.read(k) for k in snap})

    def test_changelog_prune_uses_dates_of_backlog_archives(self):
        self.seed_changelog()
        self.gen("prune", "--kind", "BACKLOG", "--today", "2026-12-15", "--threshold", "10")  # BACKLOG lines a, b move to archives
        self.assertNotIn("sg:agent/a-->", self.read("docs/BACKLOG.md"))
        self.cprune()
        self.assertNotIn("sg:agent/a-->", self.read("CHANGELOG.md"))

    def test_changelog_prune_splits_a_month_into_capped_parts(self):
        self.seed_changelog()
        sg = self.load_sg()
        before = self.read("CHANGELOG.md")
        mv = sg.prune_file(self.d, "CHANGELOG", "2026-12-15", threshold=10, days=14, archive_cap=300)
        self.assertEqual(sum(map(len, mv.values())), 2)
        parts = sorted(os.listdir(os.path.join(self.d, "docs/archive")))
        self.assertEqual(parts, ["CHANGELOG-merged-2026-10.md", "CHANGELOG-merged-2026-11.md"])
        write(self.d, "CHANGELOG.md", before)
        sg.prune_file(self.d, "CHANGELOG", "2026-12-15", threshold=10, days=14, archive_cap=1)
        self.assertEqual(self.read("docs/archive/CHANGELOG-merged-2026-10.md").count("sg:agent/a"), 1)  # no duplicate on rerun

    def test_add_lines_skips_a_marker_found_in_a_changelog_archive(self):
        self.seed_changelog()
        self.cprune()
        before = self.read("CHANGELOG.md")
        r = self.gen("apply", "--branch", "agent/a", "--summary", "again")
        self.assertEqual(r.returncode, 0, r.stderr)
        self.assertEqual(before, self.read("CHANGELOG.md"))

    def test_apply_rehearsal_through_the_merge_step_sequence(self):
        self.seed_changelog()
        git(self.d, "add", "-A")
        git(self.d, "commit", "-q", "-m", "seed")
        env = dict(os.environ, SHAREDGEN_PRUNE_BYTES="10")
        r = subprocess.run([sys.executable, "-I", os.path.join(self.d, "tools/sharedgen/sharedgen.py"), "apply", "--branch", "agent/new",
                            "--summary", "s", "--date", "2026-12-15", "--repo", self.d], capture_output=True, text=True, env=env)
        self.assertEqual(r.returncode, 0, r.stderr)
        git(self.d, "add", "-u")
        git(self.d, "commit", "-q", "-m", "preflight shared files")
        names = git(self.d, "show", "--name-only", "--format=", "HEAD").split()
        self.assertIn("docs/archive/CHANGELOG-merged-2026-10.md", names)
        self.assertIn("docs/archive/CHANGELOG-merged-2026-11.md", names)
        self.assertIn("sg:agent/new-->", self.read("CHANGELOG.md"))
        self.assertNotIn("archive", git(self.d, "status", "--porcelain"))  # INDEX.md etc. are other generators' untracked output

    def test_changelog_prune_below_threshold_touches_nothing(self):
        self.seed_changelog()
        before = self.read("CHANGELOG.md")
        r = self.gen("prune", "--kind", "CHANGELOG", "--today", "2026-12-15")  # default 400000
        self.assertIn("moved 0 lines", r.stdout)
        self.assertEqual(before, self.read("CHANGELOG.md"))
        self.assertFalse(os.path.exists(os.path.join(self.d, "docs/archive")))

    def test_changelog_prune_stages_archives_so_git_add_u_commits_them(self):
        self.seed_changelog()
        git(self.d, "add", "-A")
        git(self.d, "commit", "-q", "-m", "seed")
        before = len(self.read("CHANGELOG.md"))
        self.cprune()
        git(self.d, "add", "-u")  # what merge.sh does
        git(self.d, "commit", "-q", "-m", "shared")
        names = git(self.d, "show", "--name-only", "--format=", "HEAD").split()
        self.assertIn("docs/archive/CHANGELOG-merged-2026-10.md", names)
        self.assertIn("docs/archive/CHANGELOG-merged-2026-11.md", names)
        self.assertIn("CHANGELOG.md", names)
        self.assertLess(len(self.read("CHANGELOG.md")), before)
        self.assertEqual(git(self.d, "status", "--porcelain"), "")

    def test_changelog_prune_with_failing_git_add_leaves_changelog_untouched(self):
        self.seed_changelog()
        git(self.d, "add", "-A")
        git(self.d, "commit", "-q", "-m", "seed")
        before = self.read("CHANGELOG.md")
        write(self.d, ".git/index.lock", "")
        r = self.cprune()
        self.assertEqual(r.returncode, 0, r.stderr)
        self.assertIn("prune skipped", r.stdout)
        self.assertEqual(before, self.read("CHANGELOG.md"))
        self.assertFalse([n for n in os.listdir(os.path.join(self.d, "docs/archive")) if n.endswith(".sgtmp")])

    def test_changelog_prune_error_leaves_files_untouched(self):
        self.seed_changelog()
        before = self.read("CHANGELOG.md")
        bad = self.gen("prune", "--kind", "CHANGELOG", "--today", "not-a-date", "--threshold", "10")
        self.assertEqual(bad.returncode, 0, bad.stderr)
        self.assertIn("prune skipped", bad.stdout)
        self.assertEqual(before, self.read("CHANGELOG.md"))

    def test_changelog_prune_of_the_real_files_keeps_every_marker(self):
        sg = self.load_sg()
        for rel in ("CHANGELOG.md", "docs/BACKLOG.md"):
            shutil.copy(os.path.join(REPO, rel), os.path.join(self.d, rel))
        for f in glob.glob(os.path.join(REPO, "docs/archive/BACKLOG-merged-*.md")):
            os.makedirs(os.path.join(self.d, "docs/archive"), exist_ok=True)
            shutil.copy(f, os.path.join(self.d, "docs/archive"))
        git(self.d, "add", "-A")
        git(self.d, "commit", "-q", "-m", "real")
        markers = sg.MARK_RE.findall(self.read("CHANGELOG.md"))
        self.assertGreater(len(markers), 100)
        size = len(self.read("CHANGELOG.md").encode())
        self.cprune()
        found = self.read("CHANGELOG.md") + "".join(open(f).read() for f in glob.glob(os.path.join(self.d, "docs/archive/CHANGELOG-merged-*.md")))
        self.assertEqual([m for m in markers if "<!--sg:%s-->" % m not in found], [])
        self.assertLess(len(self.read("CHANGELOG.md").encode()), size)
        for f in glob.glob(os.path.join(self.d, "docs/archive/CHANGELOG-merged-*.md")):
            self.assertLess(os.path.getsize(f), 262144, f)
        snap = self.read("CHANGELOG.md")
        self.assertIn("moved 0 lines", self.cprune().stdout)
        self.assertEqual(snap, self.read("CHANGELOG.md"))


if __name__ == "__main__":
    unittest.main()
