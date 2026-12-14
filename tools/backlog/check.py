#!/usr/bin/env python3
"""Read-only checker for backlog/tasks. Closed label scheme of 2026-11-07 (docs/backlog-howto.md, "Labels").

Rules, for every card in backlog/tasks (archived cards live elsewhere):
  - every label is in the closed set (config.yml mirrors it): component, kind, d2d area, track, tier T0..T5, gate letter G-A..G-G, modifier soak/parked
  - exactly one COMPONENT (bot d2d container watch ops docs) and exactly one KIND; at most one tier
  - at most one CODE LANE label (lane-ui lane-api lane-bot lane-core lane-lab lane-ship lane-ops: which session lane does the card,
    docs/backlog-howto.md "Code lanes"); optional, and not the planning `lane:` key below
  - a `priority` (high medium low)
  - Proposed and In Progress cards: an assignee from the runner set (Deferred and Done are exempt; the Size line is no longer required, owner decision 2026-12-03)
  - `milestone`, when set, names a file in backlog/milestones; every dependency is an existing task id
  - a card numbered MILESTONE_FROM or later needs a `milestone:` (or `no_milestone:` with a reason); older cards only WARN
    (docs/backlog-howto.md, "Milestones: one per initiative")
  - each task has an `owns` frontmatter key
  - optional planning keys (all cards, keys may be absent): `lane` one of now next later blocked waiting-owner parked; `due` a real YYYY-MM-DD date;
    `epic` a non-empty card id; a parked or waiting-owner card (not Done) carries a `lane_note` reason line
  - optional `wireframe:` key (https URL of the Artifact mockup, or `n/a`; docs/backlog-howto.md, Wireframes)
  - optional ship key (docs/process/fast-lane.md): `ship: on` needs an `evidence:` line naming the log line, scenario or
    drill a canary window can judge it by; `ship: dark` needs a `knob:` key (one name or a list) and a ledger row
    data/darklaunch/<knob>.json for each knob named
  - `branch:`, when set, is agent/<name>; several cards may share one branch (a branch group, docs/backlog-howto.md
    "One branch, many cards"); `partial: true` needs a non-empty `partial_reason:` line
  - card ids (the part of the title before the first colon) are unique; task ids (TASK-N) are unique
  - `status` is one of backlog/config.yml `statuses`; `verify:`, when set, is `live` (auto-done then sets Verify, not Done, at merge;
    docs/backlog-howto.md "Statuses"); dependencies form no cycle (a card waiting on itself never becomes READY)
  - the front matter is valid YAML (yaml_findings: an unquoted value with ': ' in it, an unclosed quote, two keys glued on one
    line); the Backlog CLI answers "Task N not found" for such a card, so it can never be closed
Exit 0 when clean, 1 when there are findings. Standard library only.
"""
import json
import os
import re
import subprocess
import sys
from datetime import date
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import status  # noqa: E402

OPEN = {"Proposed", "To Do", "Deferred", "Dark", "In Progress", "Queued"}
ACTIVE = {"Proposed", "To Do", "In Progress", "Queued"}
CLOSED = {"Done", "Verify"}  # merged; Verify = code-complete with the live check still open (a dependency on it is satisfied)
STATUSES = ["Proposed", "To Do", "Deferred", "In Progress", "Queued", "Dark", "Verify", "Done"]  # fallback when config.yml has no list
VERIFY = {"live"}
COMPONENTS = {"bot", "d2d", "container", "watch", "ops", "docs"}
KINDS = {"feature", "bug", "probe", "oracle", "drill", "research", "chore", "readonly", "d2d-measure", "model-check", "upstream-pr", "bot-fix"}
D2D_AREAS = {"d2d-" + x for x in ("combat skills monsters items loot town vendor movement pathing levels network time data ui".split())}
TRACKS = {"fidelity", "gate", "tester", "onboarding", "metacurrency", "ladder"}
TIERS = {f"T{i}" for i in range(6)}
GATES = {f"G-{c}" for c in "ABCDEFG"}
MODIFIERS = {"soak", "parked", "dark", "by-design", "unverified-live", "merged-not-verified"}  # dark: mirrors an open dark-launch ledger row (darkcards.py)
# Code lanes (docs/backlog-howto.md "Code lanes"): which session lane does the card. A label, so the board and `backlog task list -l`
# can filter on it. Not the planning `lane:` key (LANES below), which says WHEN a card is worked.
CODE_LANES = {"lane-" + x for x in "ui api bot core lab ship ops".split()}
KNOWN = COMPONENTS | KINDS | D2D_AREAS | TRACKS | TIERS | GATES | MODIFIERS | CODE_LANES
PRIORITIES = {"high", "medium", "low"}
LANES = {"now", "next", "later", "blocked", "waiting-owner", "parked"}  # planning lanes, docs/backlog-howto.md "Planning lanes"
ASSIGNEES = {"pro-runner", "credit-runner", "live-agent", "user"}
SHIP = {"on", "dark"}  # docs/process/fast-lane.md
MILESTONE_FROM = 1252  # first card number after the milestone backfill of 2026-11-29 (TASK-1251)
VERIFIED = {"live", "offline", "U"}  # the `verified:` key of a closing card
DONE_FIELDS_FROM = "2026-12-05"  # cards in Verify/Done need result/evidence/verified only when created and updated on or after this day
CONTROLS_FROM = "2026-12-05"  # cards of a measuring kind need `controls:` only when created and updated on or after this day
CONTROL_KINDS = {"probe", "drill", "model-check", "d2d-measure"}  # plus any card with the `gate` track label (docs/process/variable-control.md)
EMPTY_EVIDENCE = {"", "u", "none", "tbd", "todo", "-", "n/a"}


def parse(path):
    """Card front matter as {key: scalar, "_lists": {key: [items]}, "_folded": [keys]}; the parsing is status.frontmatter (one parser)."""
    text = Path(path).read_text()
    if not re.match(r"---\n(.*?)\n---\n", text, re.S):
        return None
    d, _ = status.frontmatter(text)
    fm = {"_folded": d.pop("_folded")}
    fm["_lists"] = {k: v for k, v in d.items() if isinstance(v, list)}
    fm.update({k: ("" if isinstance(v, list) else v) for k, v in d.items()})
    return fm


PLAIN_BAD_START = re.compile(r"[&*!|>%@`#,\]}]|[-?:](\s|$)")
DQ = re.compile(r'"(?:[^"\\]|\\.)*"\s*(#.*)?')
SQ = re.compile(r"'(?:[^']|'')*'\s*(#.*)?")


def scalar_error(v):
    """Why `v` (one line, after `key: ` or `- `) is not a YAML scalar; None when it is."""
    v = v.strip()
    if not v:
        return None
    if v[0] == '"':
        return None if DQ.fullmatch(v) else "double-quoted value is not closed, or text follows the closing quote"
    if v[0] == "'":
        return None if SQ.fullmatch(v) else "single-quoted value is not closed, or text follows the closing quote"
    if v[0] in "[{":
        ok = re.fullmatch(r"\[[^\[\]]*\]\s*(#.*)?|\{[^{}]*\}\s*(#.*)?", v)
        return None if ok else "flow value is not closed, is nested, or text follows it"
    if PLAIN_BAD_START.match(v):
        return f"unquoted value starts with {v[0]!r}"
    if ": " in v or v.endswith(":"):
        return "unquoted value contains ': ' (quote the whole value)"
    return None


def yaml_findings(fm_text):
    """Lines of a card's front matter that are not valid YAML, as (line number, key, reason). Covers the subset the
    Backlog CLI and our tools write: `key: scalar`, `key:` plus `- item` lines, block scalars (`>-`, `|`) and
    indented continuation lines. Standard library only, so it is stricter than YAML where that is cheap."""
    out, key, mode, open_q = [], None, None, None
    seen = {}
    for n, line in enumerate(fm_text.splitlines(), 2):  # line 1 of the file is the opening ---
        if open_q:  # inside a quoted scalar that spans lines
            body = line.strip()
            closed = re.fullmatch(r'(?:[^"\\]|\\.)*"\s*(#.*)?', body) if open_q == '"' else re.fullmatch(r"(?:[^']|'')*'\s*(#.*)?", body)
            if closed:
                open_q = None
            elif not line.startswith(" ") and line.strip():
                out.append((n, key, "quoted value is not closed before the next key"))
                open_q = None
            else:
                continue
            if closed:
                continue
        if not line.strip():
            continue
        km = re.match(r"^([A-Za-z_][\w-]*):(?:[ \t]+(.*))?$", line)
        if km:
            key, val = km.group(1), (km.group(2) or "").strip()
            if key in seen:  # `backlog board` and any YAML parser refuse a repeated key
                out.append((n, key, "duplicate key (first on line %d)" % seen[key]))
            seen.setdefault(key, n)
            if re.fullmatch(r"[>|][-+]?\d?", val):
                mode = "block"
                continue
            mode = "list" if not val else "scalar"
            if val[:1] in ("'", '"') and scalar_error(val):
                rest = val[1:]
                opened = not re.search(r'(?<!\\)"', rest) if val[0] == '"' else "'" not in rest.replace("''", "")
                if opened:
                    open_q = val[0]
                    continue
            err = scalar_error(val)
            if err:
                out.append((n, key, err))
            continue
        if key is None:
            out.append((n, None, "not a 'key: value' line"))
            continue
        if mode == "block" and line.startswith(" "):
            continue
        li = re.match(r"^\s*- (.*)$", line)
        if li and mode == "list":
            err = scalar_error(li.group(1))
            if err:
                out.append((n, key, "list item: " + err))
            continue
        if mode == "scalar" and line.startswith(" "):  # plain scalar continued on the next line
            if ": " in line or line.rstrip().endswith(":"):
                out.append((n, key, "continuation line contains ': '"))
            continue
        out.append((n, key, "not a 'key: value' line, a list item or a continuation"))
    if open_q:
        out.append((n, key, "quoted value is never closed"))
    return out


def front_matter(path):
    m = re.match(r"---\n(.*?)\n---\n", Path(path).read_text(), re.S)
    return m.group(1) if m else None


def closing_findings(fname, card, fm):
    """A card in Verify/Done needs `result:` (the commands run), `evidence:` and `verified: live|offline|U`. Grandfathered: only cards
    whose `updated_date` AND `created_date` are DONE_FIELDS_FROM or later are held to it: a card made earlier is grandfathered even
    though the merge step touches its updated_date (a card with a missing date counts as old)."""
    if fm.get("status") not in CLOSED or min(str(fm.get(k, ""))[:10] or "0" for k in ("updated_date", "created_date")) < DONE_FIELDS_FROM:
        return []
    out = []
    for k in ("result", "evidence"):
        if str(fm.get(k, "")).strip().lower() in EMPTY_EVIDENCE:
            out.append(f"{fname}: {card} ({fm.get('status')}) has an empty {k}: (the commands run / the log line, scenario or drill)")
    v = fm.get("verified", "").strip()
    if v not in VERIFIED:
        out.append(f"{fname}: {card} ({fm.get('status')}) needs verified: live|offline|U, has {v!r}")
    return out


def controls_findings(fname, card, fm, labels):
    """A probe, drill, model-check, d2d-measure or gate card in Verify/Done needs a filled `controls:` (the variable-control checklist,
    docs/process/variable-control.md). Grandfathered exactly like the closing fields: both dates must be CONTROLS_FROM or later."""
    if fm.get("status") not in CLOSED or not (labels & (CONTROL_KINDS | {"gate"})):
        return []
    if min(str(fm.get(k, ""))[:10] or "0" for k in ("updated_date", "created_date")) < CONTROLS_FROM:
        return []
    if str(fm.get("controls", "")).strip().lower() in EMPTY_EVIDENCE:
        return [f"{fname}: {card} ({fm.get('status')}) has an empty controls: (the 10-line variable-control checklist, docs/process/variable-control.md)"]
    return []


def lane_findings(fname, card, fm):
    out = []
    lane = fm.get("lane")
    if "lane" in fm and lane not in LANES:
        out.append(f"{fname}: {card} has lane {lane!r}, allowed: {' '.join(sorted(LANES))}")
    due = fm.get("due")
    if "due" in fm:
        try:
            if not re.fullmatch(r"\d{4}-\d{2}-\d{2}", due or ""):
                raise ValueError
            date.fromisoformat(due)
        except ValueError:
            out.append(f"{fname}: {card} has due {due!r}, needs a real YYYY-MM-DD date")
    if "epic" in fm and not fm["epic"].strip():
        out.append(f"{fname}: {card} has an empty epic key")
    if lane in ("parked", "waiting-owner") and fm.get("status") not in CLOSED and not fm.get("lane_note", "").strip():
        out.append(f"{fname}: {card} is in lane {lane} and needs a lane_note reason line")
    return out


def ledger_names(ledger_dir):
    """Knob names that have a design row (data/darklaunch/<knob>.json); empty when the directory is missing."""
    d = Path(ledger_dir)
    return {f.name[:-5] for f in d.glob("*.json")} if d.is_dir() else set()


def ship_findings(fname, card, fm, rows):
    if "ship" not in fm:
        return []
    ship = fm.get("ship", "")
    if ship not in SHIP:
        return [f"{fname}: {card} has ship {ship!r}, allowed: on dark (docs/process/fast-lane.md)"]
    if ship == "on":
        if fm.get("evidence", "").strip().lower() in EMPTY_EVIDENCE:
            return [f"{fname}: {card} ships on and needs an evidence: line naming the log line, scenario or drill the canary judges it by"]
        return []
    knobs = fm["_lists"].get("knob") or ([fm["knob"]] if fm.get("knob", "").strip() else [])
    if not knobs:
        return [f"{fname}: {card} ships dark and needs a knob: key naming its default-0 knob(s)"]
    return [f"{fname}: {card} ships dark but knob {k} has no ledger row data/darklaunch/{k}.json" for k in knobs if k not in rows]


BRANCH = re.compile(r"agent/[A-Za-z0-9._-]+")


def branch_findings(fname, card, fm):
    out = []
    b = fm.get("branch", "")
    if b and not BRANCH.fullmatch(b):
        out.append(f"{fname}: {card} branch {b!r} is not agent/<name>")
    if fm.get("partial", "").lower() == "true" and not fm.get("partial_reason", "").strip():
        out.append(f"{fname}: {card} has partial: true but no partial_reason: line")
    return out


def task_number(tid):
    m = re.search(r"(\d+)", tid or "")
    return int(m.group(1)) if m else 0


def config_statuses(tasks_dir):
    """The `statuses:` list of backlog/config.yml next to tasks_dir; STATUSES when the file or the key is missing."""
    f = Path(tasks_dir).parent / "config.yml"
    m = re.search(r"^statuses:\s*\[(.*)\]\s*$", f.read_text(), re.M) if f.is_file() else None
    return [x.strip().strip("\"'") for x in m.group(1).split(",") if x.strip()] if m else list(STATUSES)


def dep_cycles(graph):
    """Cycles of a {id: [dependency ids]} graph, each once, as a list of ids starting at its smallest id."""
    out, seen, state = [], set(), {}

    def visit(n, path):
        state[n] = 1
        path.append(n)
        for d in graph.get(n, []):
            if state.get(d) == 1:
                cyc = path[path.index(d):]
                k = cyc.index(min(cyc))
                cyc = cyc[k:] + cyc[:k]
                if tuple(cyc) not in seen:
                    seen.add(tuple(cyc))
                    out.append(cyc)
            elif d in graph and not state.get(d):
                visit(d, path)
        path.pop()
        state[n] = 2

    for n in sorted(graph):
        if not state.get(n):
            visit(n, [])
    return out


def check(tasks_dir, ledger_dir=None):
    findings, seen, ids = [], {}, {}
    rows = ledger_names(ledger_dir if ledger_dir is not None else Path(tasks_dir).resolve().parents[1] / "data" / "darklaunch")
    files = sorted(Path(tasks_dir).glob("task-*.md"))
    if not files:
        return [f"{tasks_dir}: no task files"]
    ms_dir = Path(tasks_dir).parent / "milestones"
    milestones = {re.match(r"(m-\d+)", f.name).group(1) for f in ms_dir.glob("m-*.md")} if ms_dir.is_dir() else None
    parsed = [(f, parse(f)) for f in files]
    known_ids = {fm.get("id", "").upper() for _, fm in parsed if fm}
    statuses = config_statuses(tasks_dir)
    for f, fm in parsed:
        if fm is None:
            findings.append(f"{f.name}: no frontmatter")
            continue
        tid = fm.get("id", "").upper()
        for n, key, why in yaml_findings(front_matter(f) or ""):
            findings.append(f"{f.name}: {tid or 'task'} front matter is not valid YAML at line {n}" + (f" (key {key})" if key else "") + f": {why}")
        if tid and tid in ids:
            findings.append(f"{f.name}: task id {tid} already used by {ids[tid]}")
        ids[tid] = f.name
        labels = set(fm["_lists"].get("labels", []))
        card = fm.get("title", "").split(":", 1)[0].strip()
        if card in seen:
            findings.append(f"{f.name}: card id {card!r} already used by {seen[card]}")
        seen[card] = f.name
        if "owns" not in fm and "owns" not in fm["_lists"]:
            findings.append(f"{f.name}: no owns key")
        for x in sorted(labels - KNOWN):
            findings.append(f"{f.name}: {card} has unknown label {x!r}")
        comp = sorted(labels & COMPONENTS)
        if len(comp) != 1:
            findings.append(f"{f.name}: {card} needs exactly one component ({' '.join(sorted(COMPONENTS))}), has {comp or 'none'}")
        kind = sorted(labels & KINDS)
        if len(kind) != 1:
            findings.append(f"{f.name}: {card} needs exactly one kind ({' '.join(sorted(KINDS))}), has {kind or 'none'}")
        if len(labels & TIERS) > 1:
            findings.append(f"{f.name}: {card} has more than one tier label")
        if len(labels & CODE_LANES) > 1:
            findings.append(f"{f.name}: {card} has more than one code lane label ({' '.join(sorted(labels & CODE_LANES))}): one lane does a card, split it")
        if fm.get("priority") not in PRIORITIES:
            findings.append(f"{f.name}: {card} needs priority high|medium|low, has {fm.get('priority')!r}")
        asg = fm["_lists"].get("assignee", [])
        for x in asg:
            if x not in ASSIGNEES:
                findings.append(f"{f.name}: {card} has unknown assignee {x!r} ({' '.join(sorted(ASSIGNEES))})")
        if fm.get("status") in ACTIVE:
            if not asg:
                findings.append(f"{f.name}: {card} ({fm.get('status')}) has no assignee")
        if fm.get("status") not in statuses:
            findings.append(f"{f.name}: {card} has status {fm.get('status')!r}, allowed: {', '.join(statuses)}")
        findings += closing_findings(f.name, card, fm)
        findings += controls_findings(f.name, card, fm, labels)
        if "verify" in fm and fm["verify"] not in VERIFY:
            findings.append(f"{f.name}: {card} has verify {fm['verify']!r}, allowed: live")
        wf = fm.get("wireframe")  # optional; a UI card without one is only a cardstate WARN
        if wf is not None and wf != "n/a" and not wf.startswith("https://"):
            findings.append(f"{f.name}: {card} has wireframe {wf!r}, allowed: an https URL or n/a")
        findings += lane_findings(f.name, card, fm)
        findings += ship_findings(f.name, card, fm, rows)
        if "fixes" in fm and fm["fixes"] != "main-red":
            findings.append(f"{f.name}: {card} has fixes {fm['fixes']!r}, the only allowed value is main-red (merge queue --fix-red lane)")
        findings += branch_findings(f.name, card, fm)
        ms = fm.get("milestone")
        if ms and milestones is not None and ms not in milestones:
            findings.append(f"{f.name}: {card} milestone {ms!r} has no file in backlog/milestones")
        if not ms and not fm.get("no_milestone", "").strip() and task_number(tid) >= MILESTONE_FROM:
            findings.append(f"{f.name}: {card} has no milestone: (new_task.py --milestone m-N, or --no-milestone REASON)")
        for d in fm["_lists"].get("dependencies", []):
            if d.upper() not in known_ids:
                findings.append(f"{f.name}: {card} depends on {d}, which is not a task")
    graph = {fm.get("id", "").upper(): [d.upper() for d in fm["_lists"].get("dependencies", [])] for _, fm in parsed if fm}
    for cyc in dep_cycles(graph):
        findings.append(f"dependency cycle: {' -> '.join(cyc + cyc[:1])} (remove one dependency)")
    return findings


RESEARCH_SINCE = "2026-11-11"  # the rule is new: older research tasks are not warned about


def warnings(tasks_dir):
    """WARN lines (never failures): a research task created since RESEARCH_SINCE must name its consumer
    card ('Consumer: <card or TASK-n>' in the description), docs/process/coordinator-efficiency.md."""
    out = []
    for f in sorted(Path(tasks_dir).glob("task-*.md")):
        fm = parse(f)
        if not fm or "research" not in fm["_lists"].get("labels", []):
            continue
        if str(fm.get("created_date", ""))[:10] < RESEARCH_SINCE:
            continue
        if not re.search(r"(?i)consumer:?\s*\S", f.read_text()):
            out.append(f"{f.name}: research task has no named consumer card (add 'Consumer: <card>' to the description, or make the result a section of an existing doc)")
    return out


def milestone_warnings(tasks_dir, ledger_dir=None):
    """WARN lines: an older card without a milestone, and an open dark-launch ledger row without its Dark ledger mirror card
    (tools/backlog/darkcards.py sync creates it)."""
    out, mirrors = [], set()
    for f in sorted(Path(tasks_dir).glob("task-*.md")):
        fm = parse(f)
        if not fm:
            continue
        if fm.get("mirror") == "darklaunch":
            mirrors.add(fm.get("card", ""))
        if not fm.get("milestone") and not fm.get("no_milestone", "").strip() and task_number(fm.get("id")) < MILESTONE_FROM:
            out.append(f"{f.name}: no milestone: (python3 -I tools/backlog/milestone_fill.py --write picks one from the keyword map)")
    d = Path(ledger_dir) if ledger_dir else Path(tasks_dir).resolve().parents[1] / "data" / "darklaunch"
    for k in sorted(ledger_names(d)):
        try:
            st = json.loads((d / (k + ".json")).read_text()).get("status")
        except ValueError:
            continue
        if st in ("dark", "trial", "enabled", "by_design") and "dark-" + k not in mirrors:
            out.append(f"ledger row {k} ({st}) has no Dark ledger card: run python3 -I tools/backlog/darkcards.py sync")
    return out


def changed_cards(base, repo):
    """Basenames of the cards this branch changes against `base` (git diff from the merge base to HEAD, plus the working
    tree); None when git cannot tell, which keeps every finding a FAIL."""
    def git(*a):
        r = subprocess.run(["git", "-C", str(repo), *a], capture_output=True, text=True)
        return r.stdout if r.returncode == 0 else None
    mb = git("merge-base", base, "HEAD")
    names = git("diff", "--name-only", mb.strip(), "--", "backlog/tasks") if mb else None
    if names is None:
        return None
    dirty = git("diff", "--name-only", "HEAD", "--", "backlog/tasks") or ""
    return {Path(n).name for n in (names + dirty).split("\n") if n}


def split_findings(findings, touched):
    """(fail, warn): a finding that names a card file this branch did not change is a WARN for this branch (main's own CI
    runs without a base and still fails on it); anything else, such as a duplicate id or a cycle, stays a FAIL."""
    if touched is None:
        return list(findings), []
    fail, warn = [], []
    for x in findings:
        m = re.match(r"(task-[^:]*?\.md):", x)
        (warn if m and m.group(1) not in touched else fail).append(x)
    return fail, warn


def main(argv):
    """Usage: check.py [TASKS_DIR] [--base REF]; --base (or $CHECK_BASE) judges only the cards the branch changes since REF."""
    args = list(argv[1:])
    if "--ids-across-worktrees" in args:  # optional hygiene check, not run by CI (no sibling worktrees there)
        import taskids
        return taskids.main(["--ids-across-worktrees"])
    base = os.environ.get("CHECK_BASE", "")
    if "--base" in args:
        i = args.index("--base")
        base = args[i + 1] if i + 1 < len(args) else ""
        del args[i:i + 2]
    d = args[0] if args else str(Path(__file__).resolve().parents[2] / "backlog/tasks")
    findings = check(d)
    touched = changed_cards(base, Path(d).resolve().parents[1]) if base else None
    findings, unchanged = split_findings(findings, touched)
    for x in warnings(d) + milestone_warnings(d):
        print("WARN", x)
    for x in unchanged:
        print("WARN (card not changed by this branch; main's CI still fails on it)", x)
    for x in findings:
        print("FAIL", x)
    print(f"backlog check: {len(findings)} finding(s)" + (f", {len(unchanged)} on unchanged cards (warned)" if unchanged else ""))
    return 1 if findings else 0


if __name__ == "__main__":
    sys.exit(main(sys.argv))
