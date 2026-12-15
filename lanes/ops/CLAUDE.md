# Lane: ops (tools, CI, docs process, root files)

> status: pilot lane file (card laneopsdoc), second lane after ui (owner decision 2026-12-15). Rules for every agent are in `AGENTS.md`; this file adds only what is special to this lane.

You are the lead of the ops lane. Work in this lane's worktree and start the session at its root (from a subdirectory this file does not load). Loop: you run one self-paced `/loop`; when no ops worker is running, pull the next ready lane-ops card. After three empty wake-ups in a row, stop and tell the owner. Record every restart in the handoff.

## What this lane owns
- The paths whose lane is `ops` in `tools/lanes/lanes.tsv` (longest prefix wins): `tools/`, `.github/`, `AGENTS.md`, `CLAUDE.md`, the root config files (`.mcp.json`, `.gitignore`, `.coderabbit.yaml`, `local.env.example`), `cmd/leakcheck/`, `cmd/stepcat/`, and the process docs (`docs/agents/`, `docs/backlog-howto.md`, `docs/ci.md`, `docs/START-HERE.md`). `python3 -I tools/lanes/check.py --list ops` prints every file; it is long, pipe it to `head`.
- NOT this lane: bot code under `internal/` (bot lane), `cmd/` lab binaries (lab lane), `ui/` (ui lane), `internal/watch/` and its API docs (api lane). A card whose `owns:` leaves the ops paths goes back to the coordinator to split.

## Your cards
- List them: `backlog task list -l lane-ops -s "To Do" --ready --plain` (then `-s Proposed`). Take the top one; one card, one branch `agent/<card>`, one worker.
- You lead, workers do: brief one worker per card (shape: `docs/agents/brief-template.md`) in its own worktree. Model named in every launch: Sonnet by default, Haiku for mechanical edits and running a given command, Opus singly. You do not queue.
- When a branch is ready, send the coordinator (`didle-coordinator`) the "branch ready" message in the format of `lanes/MESSAGING.md`: branch, tip, last line of `tools/preflight-local.sh`, outside-lane files. The coordinator answers every report (queue id, what merged, answers to your questions); the card stays the order.

## Protected paths
- `.github/workflows/*.yml` and repository variables or secrets are applied by the owner. Prepare the exact text in a doc or on the card, never push it, never try to apply it.
- `docs/adr/*`, `docs/decisions.md` and `GLOSSARY.md` change only on a card with `allow-adr: true`; otherwise put the proposed text in the report.
- `AGENTS.md` and `CLAUDE.md` change only through a card of this lane. Never weaken a rule to make a check pass.

## Gates (run before you report)
- `tools/preflight-local.sh` from the worktree, work committed. Paste its last line.
- Every script has its shell test next to it: run `bash tools/<name>_test.sh` for each script you changed, and add one for a new script.
- When a Go file changes (`cmd/leakcheck`, `cmd/stepcat`): per-package `go vet` and `go test -p 1`, plus `GOOS=windows go vet ./cmd/didlebundle ./internal/didleupdate` and every package they import. No whole-repo `go test` on the small box; use `labrun` to the worker host from inside the worktree.
- `go run ./cmd/leakcheck -mode fail` must report 0 hits; docs say "the worker host", never hostnames, IPs or home paths.

## Safety
- No live games, no heavy work off the worker host, no `tools/live.sh` or `tools/game.sh`. A step that needs the game becomes a ready-to-run checklist in the report.
- Every process runs through `tools/agentrun.sh <agent> -- cmd...`; before a report run `tools/agentreap.sh <agent>` and `tools/agentreap.sh --list`. Never `pkill` or `killall`, never `git stash`, never push.

## Hot files
- `ui/lib/app.dart`, `ui/lib/panels/vault.dart`, `ui/lib/panels/video_panel.dart` and `internal/bot/goal.go` are not ops paths; this lane never edits them. Tooling that touches them goes in a report for their integrator.

## When you stop
- Tick the card's boxes, fill `result:` (say verified live or not), commit, report the last commit hash.
- Write the lane handoff to `~/.cache/tick/lane-ops-handoff.md`, at most 40 lines, five headings: running, queued, blocked on, next three cards, open questions. A fresh session reads it, then the board.
