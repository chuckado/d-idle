#!/usr/bin/env python3
"""python3 -I tools/backlog/test_verify_sweep.py"""
import io
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import verify_budget  # noqa: E402
import verify_sweep  # noqa: E402

CARD = """---
id: TASK-{n}
title: '{card}: t'
status: {status}
labels:
{labels}
{extra}owns:
{owns}
---

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 {ac}
<!-- AC:END -->
"""


def make(repo, n, card, status="Verify", labels=("bot",), extra="", owns=("internal/x",), ac="it works"):
    d = Path(repo) / "backlog" / "tasks"
    d.mkdir(parents=True, exist_ok=True)
    (d / f"task-{n} - {card}.md").write_text(CARD.format(
        n=n, card=card, status=status, labels="\n".join(f"  - {x}" for x in labels), extra=extra,
        owns="\n".join(f'  - "{o}"' for o in owns), ac=ac))


def run(repo, *a):
    buf = io.StringIO()
    rc = verify_sweep.main(["--repo", repo, *a], out=buf)
    return rc, buf.getvalue()


class Sweep(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.repo = self.tmp.name
        make(self.repo, 1, "livev", extra="verified: live\n")
        make(self.repo, 2, "resv", extra='result: "ok, verified live in sandbox i2"\n')
        make(self.repo, 3, "negv", extra='result: "offline tests only; not verified live"\n')
        make(self.repo, 4, "flag", extra="verify: live\n")
        make(self.repo, 5, "acl", ac="the hero does X in a sandbox run")
        make(self.repo, 6, "doc", labels=("research",), owns=("docs/research/a.md",))
        make(self.repo, 7, "docs2", owns=("docs/a.md", "backlog/x"))
        make(self.repo, 8, "done", status="Done")
        make(self.repo, 9, "inl", extra="")
        tools = Path(self.repo) / "tools" / "backlog"
        tools.mkdir(parents=True)
        (tools / "check.py").write_text('# unverified-live merged-not-verified')

    def tearDown(self):
        self.tmp.cleanup()

    def classes(self):
        return {fm["card"] if "card" in fm else fm["title"].split(":")[0]: verify_sweep.classify(fm, t)
                for _, fm, t in verify_sweep.verify_cards(self.repo)}

    def test_classes(self):
        self.assertEqual(self.classes(), {"livev": "b", "resv": "b", "negv": "d", "flag": "a", "acl": "a", "doc": "c", "docs2": "c", "inl": "d"})

    def test_dry_run_writes_nothing(self):
        before = {p: p.read_text() for p in Path(self.repo).rglob("task-*.md")}
        rc, out = run(self.repo)
        self.assertEqual(rc, 0)
        self.assertIn("Verify cards: 8", out)
        self.assertEqual(before, {p: p.read_text() for p in Path(self.repo).rglob("task-*.md")})

    def test_apply_labels_only_a_and_d_and_is_idempotent(self):
        rc, _ = run(self.repo, "--apply")
        self.assertEqual(rc, 0)
        t = {p.name.split(" - ")[1][:-3]: p.read_text() for p in Path(self.repo).rglob("task-*.md")}
        self.assertIn("  - merged-not-verified\n", t["negv"])
        self.assertIn("  - unverified-live\n", t["flag"])
        self.assertIn("status: Verify", t["negv"])
        for k in ("livev", "resv", "doc", "docs2", "done"):
            self.assertNotIn("Verify sweep", t[k])
        run(self.repo, "--apply")
        t2 = {p.name.split(" - ")[1][:-3]: p.read_text() for p in Path(self.repo).rglob("task-*.md")}
        self.assertEqual(t, t2)
        self.assertEqual(t2["negv"].count("merged-not-verified"), 2)  # label + note

    def test_apply_refused_without_known_labels(self):
        (Path(self.repo) / "tools" / "backlog" / "check.py").write_text("# nothing")
        self.assertEqual(run(self.repo, "--apply")[0], 2)

    def test_add_label_forms(self):
        self.assertEqual(verify_sweep.add_label("---\nlabels: []\nx: 1\n---\nb", "q"), "---\nlabels:\n  - q\nx: 1\n---\nb")
        self.assertEqual(verify_sweep.add_label("---\nlabels: [a, b]\nx: 1\n---\nb", "q"), "---\nlabels:\n  - a\n  - b\n  - q\nx: 1\n---\nb")
        self.assertEqual(verify_sweep.add_label("---\nid: 1\n---\nb", "q"), "---\nid: 1\nlabels:\n  - q\n---\nb")
        self.assertIsNone(verify_sweep.add_label("---\nlabels:\n  - q\n---\nb", "q"))


def git(repo, *a):
    subprocess.run(["git", "-C", repo, "-c", "user.name=t", "-c", "user.email=t@t", *a], check=True, capture_output=True)


class Budget(unittest.TestCase):
    def test_growth_on_code_branch(self):
        with tempfile.TemporaryDirectory() as repo:
            git(repo, "init", "-q", "-b", "main")
            make(repo, 1, "a", status="Done")
            git(repo, "add", "."), git(repo, "commit", "-qm", "base")
            git(repo, "branch", "base")
            make(repo, 1, "a", status="Verify")
            git(repo, "add", "."), git(repo, "commit", "-qm", "grow")
            git(repo, "checkout", "-q", "-b", "agent/x")
            buf = io.StringIO()
            args = ["--repo", repo, "--ref", "main", "--base", "main"]
            self.assertEqual(verify_budget.main(args, out=buf), 0)  # docs-only branch (no diff)
            (Path(repo) / "a.go").write_text("package a\n")
            git(repo, "add", "."), git(repo, "commit", "-qm", "code")
            buf = io.StringIO()
            self.assertEqual(verify_budget.main(args, out=buf), 1)
            self.assertIn("1 entered", buf.getvalue())
            self.assertIn("1 cards in Verify", buf.getvalue())


if __name__ == "__main__":
    unittest.main()
