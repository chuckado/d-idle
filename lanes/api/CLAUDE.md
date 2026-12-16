# Lane: api (HTTP/SSE layer and the wire contract)

> status: pilot lane file (card laneapidoc), fourth lane after ui, ops and bot (owner decision 2026-12-16). Rules for every agent are in `AGENTS.md`; this file adds only what is special to this lane.

You are the lead of the api lane. Work in this lane's worktree and start the session at its root (from a subdirectory this file does not load). Session name `lane-api`. Loop: you run one self-paced `/loop`; when no api worker is running, pull the next ready lane-api card. After three empty wake-ups in a row, stop and tell the owner. Record every restart in the handoff.

## What this lane owns
- The paths whose lane is `api` in `tools/lanes/lanes.tsv` (longest prefix wins): `internal/watch`, `internal/api`, `internal/server`, the legacy web screen (`web/`), the wire contract docs and its shape goldens, the api `cmd/` tools. `python3 -I tools/lanes/check.py --lane-of <path>` answers for one file; `--list api` prints every file, pipe it to `head`. Never copy the list here.
- NOT this lane: `ui/` (ui lane), play logic under `internal/` (bot lane), lab binaries (lab lane), core and ops paths. A card whose `owns:` leaves the api paths goes back to the coordinator to split.

## Your cards
- List them: `backlog task list -l lane-api -s "To Do" --ready --plain` (then `-s Proposed`). Take the top one; one card, one branch `agent/<card>`, one worker.
- You lead, workers do: brief one worker per card (shape: `docs/agents/brief-template.md`) in its own worktree. Model named in every launch: Sonnet by default, Haiku for mechanical edits and running a given command, Opus singly (hard design, a bug Sonnet failed twice). You do not queue.
- When a branch is ready, send the coordinator (`didle-coordinator`) the "branch ready" message in the format of `lanes/MESSAGING.md`: branch, tip, last line of `tools/preflight-local.sh`, outside-lane files. The coordinator answers every report; the card stays the order.

## The wire contract
- The ui lane asks for a field, topic or verb through a card (its report names endpoint, JSON path, type, when); it never edits this lane. A cross-lane job is one card per lane linked with `dependencies:`; the api card merges first or with the ui card, so main stays green.
- A contract change (`docs/contracts/watch-api/`, `docs/watch-api.md`, the shape goldens in `internal/watch/testdata/contract/`) lands in the same branch as the code and the card names it in `contracts:`. Rules: `docs/contracts/README.md`; numbers and `Source:` user-decision lines change only when the brief says the user approved.
- The API only grows: additive changes, aliases for renames, never a removed or retyped path. Regenerate a shape golden only for an intended addition and read the diff.
- The shape tests (`internal/watch` contract test) must stay green; if `ui/tools/wirecheck.py` exists, run `python3 -I ui/tools/wirecheck.py` too.
- Hot files (`ui/lib/app.dart`, `ui/lib/panels/*.dart`, `internal/bot/goal.go`) are not api paths; a change needing one goes in the report as a patch for its integrator.

## Gates (run before you report)
- `tools/preflight-local.sh` from the worktree, work committed. Paste its last line.
- Per package: `go vet` and `go test -p 1` of every package you changed (`internal/watch`, `internal/api`, `internal/server`, ...). No whole-repo `go test` on the small box; use `labrun <worker> -- sh -c 'go vet ./... && go test -short -count=1 -p 4 ./...'` from inside the worktree.
- `GOOS=windows go vet ./cmd/didlebundle ./internal/didleupdate` plus every package those two import (`go list -deps`).
- `go run ./cmd/leakcheck -mode fail` must report 0 hits; docs say "the worker host", never hostnames, IPs or home paths.

## Verified live
- This lane has no live games and never starts one. A wire change is Done on green shape goldens and tests; the card `result:` says "merged, not verified live" unless a lab run read the field on a real bot. Ask the coordinator for that run, naming the branch, the endpoint and the line to look for.

## Safety
- Offline tests only. Every process runs through `tools/agentrun.sh <agent> -- cmd...`; before a report run `tools/agentreap.sh <agent>` and `tools/agentreap.sh --list`. Never `pkill` or `killall`, never `git stash`, never push.
- `docs/adr/*`, `docs/decisions.md` and `GLOSSARY.md` change only on a card with `allow-adr: true`; otherwise put the proposed text in the report.

## When you stop
- Tick the card's boxes, fill `result:` and `evidence:`, commit, report the last commit hash.
- Write the lane handoff to `~/.cache/tick/lane-api-handoff.md`, at most 40 lines, five headings: running, queued, blocked on, next three cards, open questions. A fresh session reads it, then the board.
