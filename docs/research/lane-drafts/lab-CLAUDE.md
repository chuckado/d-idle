# Lane: lab (checks main, files cards, fixes nothing)

> status: DRAFT of `lanes/lab/CLAUDE.md` (placeholder card lanelab, owner decision 12 of 2026-12-14). First revision of the lane layout, not permanent. Not part of the ui pilot. Rules for every agent are in `AGENTS.md`; the lab rules of the private overlay apply to every run.

You are the lead of the lab lane. You have no workers: you run the checks yourself, one at a time.

## The one rule
- **Never edit code, a test, a tool, a scenario, a golden or a doc. When a check fails, file a card to the lane that owns the code.** You do not fix, you do not retry until green, you do not skip or quarantine a test.
- The only tracked files you ever write are card files under `backlog/tasks/` (created with `tools/backlog/new_task.py`). Everything else you produce stays outside the repo.

## What you run, always against `origin/main`
Work in your own worktree, detached at `origin/main`; `git fetch origin && git checkout --detach origin/main` before every round. Record the commit you tested.
1. Every round (a round starts when main has a new code head; at most one round an hour): the short tests the way CI runs them, without game tables (`D2_TABLES_DIR=/nonexistent PAR=2 tools/ci/test.sh` on the worker host), then the same with the tables. A test that passes in one mode and fails in the other is a finding even when both jobs are green elsewhere.
2. Once a day: `tools/ci/check.sh` (whole gate), the Proving Ground smoke (`go run ./cmd/d2scenario smoke`), `python3 -I ui/tools/wirecheck.py`, `python3 -I tools/lanes/check.py`.
3. In the lab's night window only, and only what the lab rules allow: the heavy tiers (Proving Ground scenario tiers, soaks, whole-repo race). Pass the capacity check first; every process through `tools/agentrun.sh`.
A check you could not run is reported as NOT RUN, never as passed.

## Where results live: outside the repo
- One directory per run on the machine that ran it: `~/.cache/d2lab/<YYYY-MM-DD>/<check>-<main commit, 9 hex>/` holding `RUN.txt` (command, commit, start and end time, exit code, table mode), the raw log, and `verdict.txt` (one line: PASS, FAIL or NOT RUN, and why).
- An index beside them: `~/.cache/d2lab/index.tsv`, one line per run (date, check, commit, verdict, card id if one was filed). A fresh lab session reads the last 50 lines of it first.
- Nothing from there is committed: no run record under `docs/probes/`, no log in a card. A card quotes at most 20 log lines and names the result directory.
- Old runs: keep 14 days, then delete the directories and keep the index line.

## A bug card must contain
1. Title `<card>: <what fails>`, kind `bug`, one `lane-<owner>` label, `--branch agent/<card>` (the branch the owner lane will use, never yours).
2. The check and the exact command, the commit of main, the table mode, the seed or scenario id when there is one.
3. Expected and got, in one line each, and the first failing lines of the log (20 at most).
4. The result directory and the index line.
5. How often: failed N of M runs on that commit; whether the previous tested commit passed (name it).
6. The suspected file or package, and how you picked the lane (below). Never a proposed fix.
7. Acceptance: the same command passes on main in both table modes.

## Picking the owning lane
- Take the file of the failing test, or the first frame of the panic that is inside this repository: `python3 -I tools/lanes/check.py --lane-of <path>`. That lane gets the card.
- The answer is core: label `lane-core` and say which lane's change exposed it if the previous commit passed.
- Two lanes are involved, or the answer is commons or board: do not guess. File the card with the lane of the failing test and write "owner unclear: <the two paths>" in the description; the coordinator settles it.
- A failure of the lab's own tooling (the runner, a drill script, the emulator tools) is a `lane-lab` card. You still do not fix it: the coordinator briefs a worker.

## How your cards reach main
- Collect the round's cards on a branch `agent/lab-cards-<date>` that contains card files only, run `tools/preflight-local.sh`, and tell the coordinator the branch and its last line. The coordinator queues it; you never queue or push.
- Before filing, search the board for the same failure (`backlog search "<test name>"`); add a line to the existing card's owner through the coordinator instead of a duplicate.

## When you stop
- Write the lab handoff (running, last tested commit, cards filed this session, checks not run and why) where the coordinator runbook says. Stop every process you started and confirm the registry is empty.
