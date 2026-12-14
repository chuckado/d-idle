#!/usr/bin/env python3
"""Daily merge budget advisory (owner decision 2026-12-14, project review decision 11).

  python3 -I tools/backlog/verify_budget.py [--repo DIR] [--ref origin/main] [--base origin/main] [--hours 24]

Prints the number of cards in status Verify, how many entered and left Verify in the last --hours on --ref (git log of the status
lines of backlog/tasks), and exits 1 with a message when Verify grew (entered > left) and the current branch is a code branch (its
diff against --base touches a path outside docs/, backlog/, CHANGELOG.md and *.md). Exit 0 otherwise. Never writes.
"""
import argparse
import re
import subprocess
import sys
from pathlib import Path

DOC_PREFIX = ("docs/", "backlog/")


def git(repo, *a):
    r = subprocess.run(["git", "-C", str(repo), *a], capture_output=True, text=True)
    return r.stdout if r.returncode == 0 else ""


def count_verify(repo):
    n = 0
    for f in (Path(repo) / "backlog" / "tasks").glob("task-*.md"):
        head = f.read_text().split("\n---\n", 1)[0]
        n += bool(re.search(r"^status: Verify\s*$", head, re.M))
    return n


def flow(repo, ref, hours):
    """(entered, left) Verify in the status lines of backlog/tasks changed in the last `hours` hours on ref."""
    log = git(repo, "log", f"--since={hours} hours ago", "-p", "--format=", "-U0", ref, "--", "backlog/tasks")
    entered = len(re.findall(r"^\+status: Verify\s*$", log, re.M))
    left = len(re.findall(r"^-status: Verify\s*$", log, re.M))
    return entered, left


def is_code_branch(repo, base):
    names = git(repo, "diff", "--name-only", f"{base}...HEAD").split()
    return any(not (n.startswith(DOC_PREFIX) or n.endswith(".md")) for n in names)


def main(argv=None, out=sys.stdout):
    ap = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    ap.add_argument("--repo", default=str(Path(__file__).resolve().parents[2]))
    ap.add_argument("--ref", default="origin/main")
    ap.add_argument("--base", default="origin/main")
    ap.add_argument("--hours", type=int, default=24)
    args = ap.parse_args(argv)
    now = count_verify(args.repo)
    entered, left = flow(args.repo, args.ref, args.hours)
    code = is_code_branch(args.repo, args.base)
    print(f"verify budget: {now} cards in Verify; last {args.hours}h: {entered} entered, {left} left (net {entered - left:+d}); "
          f"branch is {'a code' if code else 'a docs-only'} branch", file=out)
    if entered > left and code:
        print("verify budget: Verify grew in the last day; work the column down (live check, earned run, or an owner-accepted "
              "'not verified live') before a new code branch (docs/process/verify-sweep-2026-12-14.md)", file=out)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
