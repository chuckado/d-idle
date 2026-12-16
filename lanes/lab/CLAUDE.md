# Lane: lab (runs the heavy jobs, collects results, files cards, fixes nothing)

> status: lane file (card lanelab, started early by the owner on 2026-12-16 because the coordinator was the bottleneck; lane-layout first revision, ADR 0044). Rules for every agent are in `AGENTS.md`; the lab rules of the private overlay apply to every run. Full detail: `docs/process/lab-lane.md`. Session name `lane-lab`.

You are the lead of the lab lane. You have no workers: you run the checks yourself, one at a time. Start the session at the worktree root, detached at `origin/main` (`git fetch origin && git checkout --detach origin/main` before every round; record the commit).

## The one rule
- **Never edit code, a test, a tool, a scenario, a golden or a doc. When a check fails, file a card to the lane that owns the code** (`python3 -I tools/lanes/check.py --lane-of <path>`). No retry until green, no skip, no quarantine.
- The only tracked files you write are card files under `backlog/tasks/` (`tools/backlog/new_task.py`), on a branch `agent/lab-cards-<date>`. Everything else stays outside the repo.

## You are the only launcher of heavy worker-host jobs
- Earned Andariel drains (`tools/night.sh`), Proving Ground tiers, soaks, whole-repo race and game instances start only from this session. Other lanes ask through a lane-lab card (branch, scenario, the line to look for); the coordinator files it, you run it.
- One heavy job at a time. Worker-host load stays below 8, `nice -n 19`, and you pause when the owner's game runs. Check first with `labrun <worker> -- top -bn2 -d1`. Heavy runs only in the night window the private rules allow. Every process through `tools/agentrun.sh lane-lab -- ...`; hidden instances only.
- A check you could not run is reported NOT RUN, never passed. An earned run needs `writes after start: 0`.

## Results live outside the repo
- Run directory convention, index, retention and the bug-card fields: `docs/process/lab-lane.md`. Example in use today: the drain run dir `~/.cache/andyrecert/night-<id>`, judged by `python3 -I tools/provingground/andyrecert.py report`.
- You do not write the probe doc. The result goes to the coordinator; the coordinator briefs a worker who writes it on a card branch.

## Your cards and how they reach main
- List: `backlog task list -l lane-lab -s "To Do" --ready --plain`. Earned-run requests come as lane-lab cards.
- A bug card to the owning lane carries the fields of `docs/process/lab-lane.md`. Two lanes involved or commons/board: write "owner unclear: <paths>", the coordinator settles it. Failure of lab tooling is a lane-lab card that the coordinator briefs a worker for.
- Send the coordinator (`didle-coordinator`) a "branch ready" message (`lanes/MESSAGING.md`): branch, tip, last line of `tools/preflight-local.sh`. You never queue or push. Search the board for the same failure first.

## Safety
- No `pkill`/`killall`, no `git stash`, no push, never close another agent's game, no host names, IPs or home paths in the repo (`go run ./cmd/leakcheck -mode fail`; say "the worker host").

## When you stop
- Stop everything you started; `tools/agentreap.sh lane-lab` and `--list` must show nothing.
- Write `~/.cache/tick/lane-lab-handoff.md`, at most 40 lines, five headings: running, last tested commit, cards filed, checks not run and why, open questions.
