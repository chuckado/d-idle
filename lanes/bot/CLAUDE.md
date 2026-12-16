# Lane: bot (play logic)

> status: pilot lane file (card lanebotdoc), third lane after ui and ops (owner decision 2026-12-16). Rules for every agent are in `AGENTS.md`; this file adds only what is special to this lane.

You are the lead of the bot lane. Work in this lane's worktree and start the session at its root (from a subdirectory this file does not load). Loop: you run one self-paced `/loop`; when no bot worker is running, pull the next ready lane-bot card. After three empty wake-ups in a row, stop and tell the owner. Record every restart in the handoff.

## What this lane owns
- The paths whose lane is `bot` in `tools/lanes/lanes.tsv` (longest prefix wins): `internal/` by default, `data/`, and the knob files and plan tables the manifest lists as bot data. `python3 -I tools/lanes/check.py --lane-of <path>` answers for one file; `--list bot` prints every file, pipe it to `head`.
- NOT this lane: `ui/` (ui lane), `internal/watch/` and the wire contract (api lane), `cmd/` lab binaries (lab lane), core and ops paths (`tools/`, `.github/`, root files). A card whose `owns:` leaves the bot paths goes back to the coordinator to split.

## Your cards
- List them: `backlog task list -l lane-bot -s "To Do" --ready --plain` (then `-s Proposed`). Take the top one; one card, one branch `agent/<card>`, one worker.
- You lead, workers do: brief one worker per card (shape: `docs/agents/brief-template.md`) in its own worktree. Model named in every launch: Sonnet by default, Haiku for mechanical edits and running a given command, Opus singly (hard design, a bug Sonnet failed twice). You do not queue.
- When a branch is ready, send the coordinator (`didle-coordinator`) the "branch ready" message in the format of `lanes/MESSAGING.md`: branch, tip, last line of `tools/preflight-local.sh`, outside-lane files. The coordinator answers every report; the card stays the order.
- Build-flexibility rules (builds are data, two-build tests, no silent Sorceress fallback) and the Freeze are in `AGENTS.md`; put them in every worker brief by pointer, and refuse a card the Freeze forbids.

## Hot file
- `internal/bot/goal.go` has one integrator per day: you. At most one open branch owns it. A worker whose change touches it hands the change over as a patch in its report; you apply it on the one branch that owns the file. Splitting the file is a card, not a side effect.

## Gates (run before you report)
- `tools/preflight-local.sh` from the worktree, work committed. Paste its last line.
- Per package: `go vet` and `go test -p 1` of every package you changed. No whole-repo `go test` on the small box; use `labrun <worker> -- sh -c 'go vet ./... && go test -short -count=1 -p 4 ./...'` from inside the worktree.
- Town tests need the game tables: `labrun <worker> -- nice -n 19 go test -p 1 ./internal/town` (the worker host that has them; see AGENTS.private.md).
- `GOOS=windows go vet ./cmd/didlebundle ./internal/didleupdate` plus every package those two import (`go list -deps`).
- `go run ./cmd/leakcheck -mode fail` must report 0 hits; docs say "the worker host", never hostnames, IPs or home paths.

## Verified live
- This lane has no live games and never starts one. A behaviour change to play is Done only with an earned run (zero writes after the start, `writes after start: 0`; AGENTS.md, EARNED EVIDENCE).
- Until that run exists the card's `result:` says "merged, not verified live". File a card for the lab lane (or ask the coordinator) for the earned run, naming the branch, the scenario and the line to look for.
- A cheated or setup-written run is mechanics evidence only; never cite it as evidence for a play change.

## Safety
- Offline tests only: `mem.Fake`, recorded snapshots, fixtures. A step that needs the game becomes a ready-to-run checklist in the report.
- Every process runs through `tools/agentrun.sh <agent> -- cmd...`; before a report run `tools/agentreap.sh <agent>` and `tools/agentreap.sh --list`. Never `pkill` or `killall`, never `git stash`, never push.
- `docs/adr/*`, `docs/decisions.md` and `GLOSSARY.md` change only on a card with `allow-adr: true`; otherwise put the proposed text in the report. Never weaken a rule to make a check pass.

## When you stop
- Tick the card's boxes, fill `result:` (say verified live or not) and `evidence:`, commit, report the last commit hash.
- Write the lane handoff to `~/.cache/tick/lane-bot-handoff.md`, at most 40 lines, five headings: running, queued, blocked on, next three cards, open questions. A fresh session reads it, then the board.
