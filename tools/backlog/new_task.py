#!/usr/bin/env python3
"""Create a backlog task with our custom frontmatter keys.

`backlog task create` (1.55.3) cannot write card/owns/exclusive/contracts, and
check.py fails a task without `owns`. This wraps the CLI, inserts the keys into
the new file, then runs check.py. Stdlib only; run from the repo root.

  python3 -I tools/backlog/new_task.py "fixx: what" --card fixx --owns docs/fixx.md \
      --component bot --kind bug \
      [--owns more] [--exclusive instance:i2] [--contracts docs/contracts/x.md] \
      [-l T0|tester|d2d-skills|lane-ui|..] [-s Proposed] [--priority medium] [--assignee credit-runner] \
      (--milestone m-N|"title" | --no-milestone "reason") [--after <card>|TASK-5] [--verify live] [--lane next] [--due 2026-12-01] [--epic epic-act1] [--ac "step"]... [-d "why, then Done when"]
      [--branch agent/x]

The id is the next free number across this checkout, origin/main and every other worktree, reserved under the git common dir
(tools/backlog/taskids.py); a reserved id of an abandoned branch is skipped, never reused, so gaps are fine.

`branch:` is written from the current git branch when it is agent/*, or from --branch. A harness worktree branch
(worktree-agent-...) is not the branch that merges, so nothing is written and a note asks for --branch. Several cards
may carry the same `branch:` (one branch, many cards, docs/backlog-howto.md): auto-done sets all of them Done.

Every new card names its milestone (one per initiative, docs/backlog-howto.md "Milestones: one per initiative"):
--milestone takes an id (m-5) or a title ("Vault tabs"); without it the branch name picks one from
milestone_map.BRANCH_PREFIX, else the call stops with the list. --no-milestone REASON writes `no_milestone:` instead.

The closed label scheme (component, kind, d2d area, track, tier, modifier) is in
docs/backlog-howto.md and enforced by check.py. --component and --kind are required;
--priority defaults to medium, --assignee to credit-runner. The
description no longer carries a `Size:` line (owner decision 2026-12-03).
"""
import argparse
import re
import subprocess
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import check as scheme  # noqa: E402
import milestone_map  # noqa: E402
import taskids  # noqa: E402

HERE = Path(__file__).resolve().parent


def dq(v):
    """`v` as a double-quoted YAML scalar on one line."""
    return '"' + re.sub(r"\s*\n\s*", " ", str(v)).replace("\\", "\\\\").replace('"', '\\"') + '"'


def yaml_value(v):
    """`v` as a YAML scalar: plain when that is safe, double-quoted otherwise (': ' or ' #' inside, a leading
    indicator, quotes, a line break). An unquoted `result:` with ': ' in it made a card the CLI could not find."""
    v = str(v)
    plain = v == v.strip() and v and "\n" not in v and " #" not in v and scheme.scalar_error(v) is None and v[0] not in "\"'[{"
    return v if plain else dq(v)


# `backlog task create` runs `git log -- backlog` for every local and remote branch (config.yml check_active_branches and
# remote_operations) to find the next free id: with hundreds of branches that takes minutes, which looked like a hang.
CREATE_TIMEOUT = 240
CREATE_HANG = (f"new_task.py: `backlog task create` did not finish in {CREATE_TIMEOUT} s. Cause: the CLI scans every branch for task ids "
               "(backlog/config.yml check_active_branches, remote_operations). Prune old branches (git branch -D merged agent/*), or hand-write "
               "the card from backlog/tasks/task-1623*.md with a free id.\n")


BRANCH = re.compile(r"agent/[A-Za-z0-9._-]+")


def current_branch():
    r = subprocess.run(["git", "-C", str(HERE), "rev-parse", "--abbrev-ref", "HEAD"], capture_output=True, text=True)
    return r.stdout.strip() if r.returncode == 0 else ""


def pick_branch(explicit, current):
    """-> (branch to write or "", note for stderr or "")."""
    if explicit:
        return explicit, ""
    if BRANCH.fullmatch(current or ""):
        return current, ""
    if (current or "").startswith("worktree-"):
        return "", f"note: {current} is a harness worktree branch, not the branch that merges; no branch: written, pass --branch agent/<name>"
    return "", f"note: current branch {current or '?'} is not agent/*; no branch: written (pass --branch agent/<name> if the card belongs to one)"


def siblings(tasks_dir, branch):
    """Ids of the cards that already carry `branch:` = branch."""
    out = []
    for f in sorted(Path(tasks_dir).glob("task-*.md")):
        fm = scheme.parse(f)
        if fm and fm.get("branch") == branch:
            out.append(fm.get("id", f.name).upper())
    return out


def resolve_after(tasks_dir, refs):
    """Card keys or TASK-N -> task ids (for --after). -> (ids, unknown refs). A card key matches the `card:` key, else the title prefix."""
    by_id, by_card = {}, {}
    for f in sorted(Path(tasks_dir).glob("task-*.md")) if refs else []:
        fm = scheme.parse(f)
        if not fm:
            continue
        tid = fm.get("id", "").upper()
        by_id[tid] = tid
        for c in (fm.get("card"), fm.get("title", "").split(":", 1)[0].strip()):
            if c:
                by_card.setdefault(c, tid)
    ids, bad = [], []
    for r in refs:
        tid = by_id.get(r.upper()) or by_card.get(r)
        if tid:
            ids.append(tid) if tid not in ids else None
        else:
            bad.append(r)
    return ids, bad


def render_keys(card, owns, exclusive, contracts, lane=None, due=None, epic=None, ship=None, evidence=None, knob=None, branch=None,
                no_milestone=None, verify=None, wireframe=None, controls=False, fixes=None):
    out = [f"card: {dq(card)}"]
    if no_milestone:
        out.append(f"no_milestone: {dq(no_milestone)}")
    if branch:
        out.append(f"branch: {branch}")
    for k, v in (("lane", lane), ("due", due), ("epic", epic), ("ship", ship), ("evidence", evidence), ("verify", verify), ("wireframe", wireframe), ("fixes", fixes)):
        if v:
            out.append(f"{k}: {yaml_value(v)}")
    out.append("verified: U")  # live|offline|U; set when the card closes (check.py needs it with result: and evidence: in Verify/Done)
    if controls:
        out.append("controls: TODO")  # skeleton: fill the 10 lines of docs/process/variable-control.md before the card closes
    for key, vals in (("owns", owns), ("exclusive", exclusive), ("contracts", contracts)):
        out.append(f"{key}: []" if not vals else f"{key}:\n" + "\n".join(f"  - {dq(v)}" for v in vals))
    if knob:
        out.append("knob:\n" + "\n".join(f"  - {dq(v)}" for v in knob))
    return "\n".join(out)


def insert_keys(text, keys):
    """Put `keys` just before the closing --- of the frontmatter."""
    m = re.match(r"(---\n.*?\n)(---\n)", text, re.S)
    if not m:
        raise ValueError("no frontmatter")
    if re.search(r"^(card|owns):", m.group(1), re.M):
        raise ValueError("custom keys already present")
    return m.group(1) + keys + "\n" + text[m.end(1):]


def unfold_title(text):
    """The CLI writes a long title as a folded `title: >-` block; check.py and
    greps want one line. Rewrite it as one single-quoted line."""
    m = re.match(r"(---\nid: [^\n]*\n)title: >-\n((?:  [^\n]*\n)+)", text)
    if not m:
        return text
    title = " ".join(x.strip() for x in m.group(2).splitlines()).replace("'", "''")
    return m.group(1) + "title: '" + title + "'\n" + text[m.end():]


def created_path(output):
    m = re.search(r"^File: (.+)$", output, re.M)
    if not m:
        raise ValueError("cannot find the created file in the CLI output")
    return Path(m.group(1).strip())


def renumber(path, n):
    """Give the card the allocated id n (id line and file name); -> the new path."""
    m = taskids.NAME.match(path.name)
    text = path.read_text()
    if not m or int(m.group(1)) == n:
        return path
    text = re.sub(r"^id: TASK-\d+", f"id: TASK-{n}", text, count=1, flags=re.M)
    new = path.with_name(f"task-{n} - {m.group(2)}.md")
    if new.exists():
        raise ValueError(f"{new} exists")
    path.write_text(text)
    path.rename(new)
    return new


def resolve_milestone(want, branch, ms_dir):
    """-> (milestone id, "") or (None, error). want: an id or a title (any case); None: the branch map's default."""
    names = milestone_map.load_milestones(ms_dir)
    if want:
        for mid, title in names.items():
            if want.lower() in (mid.lower(), title.lower()):
                return mid, ""
        return None, f"unknown milestone {want!r}; known: " + ", ".join(f"{i} {t}" for i, t in names.items())
    title = milestone_map.for_branch(branch)
    for mid, t in names.items():
        if title and t == title:
            return mid, ""
    return None, ("--milestone m-N (or a title) is required, or --no-milestone REASON; known: "
                  + ", ".join(f"{i} {t}" for i, t in names.items()))


def main(argv, run=subprocess.run, git_branch=current_branch, tasks_dir=HERE.parents[1] / "backlog" / "tasks", milestones_dir=None, alloc=taskids.allocate):
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("title")
    ap.add_argument("--card", required=True)
    ap.add_argument("--owns", action="append", required=True)
    ap.add_argument("--exclusive", action="append", default=[])
    ap.add_argument("--contracts", action="append", default=[])
    ap.add_argument("--component", required=True, choices=sorted(scheme.COMPONENTS))
    ap.add_argument("--kind", required=True, choices=sorted(scheme.KINDS))
    ap.add_argument("-l", "--label", action="append", default=[], help="extra labels: d2d-* area, track, tier, soak, parked, code lane (lane-ui, lane-api, ..: docs/backlog-howto.md, Code lanes)")
    ap.add_argument("-s", "--status", default="Proposed")
    ap.add_argument("--priority", default="medium", choices=sorted(scheme.PRIORITIES))
    ap.add_argument("--assignee", default="credit-runner", choices=sorted(scheme.ASSIGNEES))
    ap.add_argument("--size", default="M", choices=["S", "M", "L"], help=argparse.SUPPRESS)  # accepted and ignored: no Size line since 2026-12-03
    ms = ap.add_mutually_exclusive_group()
    ms.add_argument("--milestone", help="id (m-5) or title; default from the branch name (milestone_map.BRANCH_PREFIX)")
    ms.add_argument("--no-milestone", metavar="REASON", help="no milestone fits: say why (written as no_milestone:)")
    ap.add_argument("--dep", "--depends", "--after", action="append", default=[],
                    help="native dependencies: card keys or TASK-N that must be Done or Verify first (board.py lists the card as blocked until then)")
    ap.add_argument("--verify", choices=sorted(scheme.VERIFY), help="live: merged work goes to Verify (not Done) until someone checks it live")
    ap.add_argument("--wireframe", help="https URL of the published Artifact mockup (UI cards; docs/backlog-howto.md, Wireframes) or n/a")
    ap.add_argument("--lane", default="next", choices=sorted(scheme.LANES), help="planning lane (default next)")
    ap.add_argument("--due", help="YYYY-MM-DD")
    ap.add_argument("--epic", help="parent epic card id")
    ap.add_argument("--ship", choices=sorted(scheme.SHIP), help="on (default path, needs --evidence) or dark (needs --knob and its ledger row); docs/process/fast-lane.md")
    ap.add_argument("--evidence", help="ship on: the log line, scenario or drill the canary window judges the change by")
    ap.add_argument("--knob", action="append", default=[], help="ship dark: the default-0 knob(s) with a row in data/darklaunch/")
    ap.add_argument("--fixes", choices=["main-red"], help="only on a card whose branch fixes a red main: the merge queue --fix-red lane requires it")
    ap.add_argument("--branch", help="agent/<name> the card merges with (default: the current git branch when it is agent/*)")
    ap.add_argument("--ac", action="append", default=[])
    ap.add_argument("-d", "--description")
    a = ap.parse_args(argv)
    extra = [x for x in a.label if x not in scheme.KNOWN]
    if extra:
        ap.error(f"unknown label(s) {extra}; the closed set is in docs/backlog-howto.md (component and kind have their own flags)")
    if set(a.label) & (scheme.COMPONENTS | scheme.KINDS):
        ap.error("component and kind go in --component and --kind, not -l")
    if a.lane in ("parked", "waiting-owner"):
        ap.error(f"lane {a.lane} needs a lane_note: create the card with lane next, then add the lane and lane_note lines by hand")
    if a.wireframe and a.wireframe != "n/a" and not a.wireframe.startswith("https://"):
        ap.error("--wireframe takes an https URL or n/a")
    if a.ship == "on" and not a.evidence:
        ap.error("--ship on needs --evidence (the log line, scenario or drill the canary judges it by)")
    if a.ship == "dark" and not a.knob:
        ap.error("--ship dark needs --knob")
    if a.branch and not BRANCH.fullmatch(a.branch):
        ap.error(f"--branch must look like agent/<name>, not {a.branch!r}")
    deps, unknown = resolve_after(tasks_dir, a.dep)
    if unknown:
        ap.error(f"--after/--dep {unknown}: no card key or task id like that in {tasks_dir}")
    branch, note = pick_branch(a.branch, "" if a.branch else git_branch())
    if note:
        sys.stderr.write(note + "\n")
    milestone = None
    if not a.no_milestone:
        milestone, err = resolve_milestone(a.milestone, branch, milestones_dir or Path(tasks_dir).parent / "milestones")
        if err:
            ap.error(err)
    shared = siblings(tasks_dir, branch) if branch else []
    if shared:
        sys.stderr.write(f"note: {branch} already carries {', '.join(shared)}; this card joins that branch group (all are set Done at merge)\n")
    # The CLI numbers from its own checkout; take a reserved id that is free in every worktree and origin/main instead.
    new_id = alloc(Path(tasks_dir).resolve().parents[1])
    cmd = ["backlog", "task", "create", a.title, "-s", a.status, "--plain", "-a", a.assignee]
    for x in [a.component, a.kind] + a.label:
        cmd += ["-l", x]
    for x in deps:
        cmd += ["--dep", x]
    if milestone:
        cmd += ["--milestone", milestone]
    for x in a.ac:
        cmd += ["--ac", x]
    cmd += ["--priority", a.priority]
    cmd += ["-d", a.description or "Why: TODO. Done when: TODO."]
    try:
        r = run(cmd, capture_output=True, text=True, timeout=CREATE_TIMEOUT)
    except subprocess.TimeoutExpired:
        sys.stderr.write(CREATE_HANG)
        return 1
    if r.returncode != 0:
        sys.stderr.write(r.stdout + r.stderr)
        return 1
    path = created_path(r.stdout)
    if new_id:
        path = renumber(path, new_id)
    path.write_text(unfold_title(insert_keys(path.read_text(), render_keys(a.card, a.owns, a.exclusive, a.contracts, a.lane, a.due, a.epic, a.ship, a.evidence, a.knob, branch,
                                                                       a.no_milestone, a.verify, a.wireframe, fixes=a.fixes,
                                                                       controls=bool(({a.kind} | set(a.label)) & (scheme.CONTROL_KINDS | {"gate"}))))))
    bad = scheme.yaml_findings(scheme.front_matter(path) or "")
    if bad:
        sys.stderr.write(f"{path}: front matter is not valid YAML: {bad}\n")
        return 1
    print(path)
    return run([sys.executable, "-I", str(HERE / "check.py")]).returncode


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
