# Lab lane: what it runs, where results go, the bug card

> status: card lanelab, 2026-12-16. Lane file: `lanes/lab/CLAUDE.md` (the rules); this page holds the conventions. First revision of the lane layout (ADR 0044). Not verified live: docs only.

## What the lead runs, against `origin/main` only
1. Each round (main has a new code head, at most one per hour): the short tests the way CI runs them, without game tables (`D2_TABLES_DIR=/nonexistent PAR=2 tools/ci/test.sh` on the worker host) and again with them. Passing in one mode and failing in the other is a finding.
2. Once a day: `tools/ci/check.sh`, `go run ./cmd/d2scenario smoke`, `python3 -I ui/tools/wirecheck.py`, `python3 -I tools/lanes/check.py`.
3. In the night window only: earned runs (Andariel drains through `tools/night.sh`, Proving Ground tiers, soaks, whole-repo race), game instances. Capacity check first; one heavy job at a time, load below 8, nice 19, paused while the owner plays.

The lead is the only session that launches these. Requests arrive as lane-lab cards; the lead never decides what to test beyond the cards and the rounds above.

## Result directory convention (outside the repo)
- Per run: `~/.cache/d2lab/<YYYY-MM-DD>/<check>-<main commit, 9 hex>/` with `RUN.txt` (command, commit, start and end, exit code, table mode), the raw log, `verdict.txt` (one line: PASS, FAIL or NOT RUN, and why).
- Index `~/.cache/d2lab/index.tsv`: date, check, commit, verdict, card id if filed. A fresh session reads its last 50 lines first.
- Keep 14 days of directories, then delete them and keep the index line.
- Earned-run families keep their own directory and judge, and the index points to them. Today's example: the recert drain writes `~/.cache/andyrecert/night-<id>` and `python3 -I tools/provingground/andyrecert.py report` counts the kills.
- Nothing from there is committed. A card quotes at most 20 log lines and names the directory. The probe doc of an earned run is written through a card branch by a worker the coordinator briefs, from the lead's result.

## Bug card fields
Title `<card>: <what fails>`, kind `bug`, one `lane-<owner>` label, `--branch agent/<card>` (the owner lane's, never the lab's). Body:
1. Check, exact command, main commit, table mode, seed or scenario id.
2. Expected and got, one line each; first failing log lines (20 at most).
3. Result directory and index line.
4. Frequency: failed N of M runs on that commit; the last passing commit.
5. Suspected file or package and the lane printed by `python3 -I tools/lanes/check.py --lane-of <path>`; never a proposed fix.
6. Acceptance: the same command passes on main in both table modes.

## Picking the lane
`--lane-of` on the failing test's file, or the first panic frame inside the repo. Core: label `lane-core` and name the lane whose change exposed it. Two lanes, commons or board: owner unclear, coordinator settles. Lab tooling failure: `lane-lab` card, a worker fixes.

## Cards reach main
Card files only on `agent/lab-cards-<date>`; `tools/preflight-local.sh`; the lead tells the coordinator branch and last line; the coordinator queues.
