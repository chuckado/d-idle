# Lane: bot (play logic)

> status: DRAFT of `lanes/bot/CLAUDE.md` (placeholder card lane3-bot; starts only after lanes 1 and 2 have their go records). Rules for every agent are in `AGENTS.md`. First revision of the lane layout (owner, 2026-12-14), not permanent.

## What this lane owns
- `tools/lanes/check.py --list bot`: `internal/bot`, combat, nav, town, boss, quests and the quest board, leveler, loot, merc, vault, the other play packages, `cmd/d2bot`, the knob files `internal/env/tuning*.go` (not `tuning_watch.go`), the plan and build tables under `internal/plandata` and `data/`.
- It may import core. It does not import the api lane (`internal/watch`, `internal/api`, `internal/status`): three old edges do, they are on the allow list of `tools/lanes/imports_test.go` and the list only shrinks.

## Evidence travels with the change
- Scenario rows (`tools/provingground/scenarios/`), verdicts (`data/stepgrounds/`), seeds, dark-launch rows (`data/darklaunch/`) and the per-change note under `docs/process/` are commons: add them in the same card as the change they prove. That is not leaving your lane.
- The Proving Ground runner and the lab tools themselves are the lab path class: a change there is its own card.

## Showing something to the player
- You expose data (an exported function or a field the wire files hand over); the api lane puts it on the wire; the ui lane draws it. Three cards with dependencies, each green on its own. Do not edit `internal/watch/` in a bot card.

## Core rides along, the kernel does not
- A core file may be in your card when `owns:` names it and the change adds or fixes without changing an exported name.
- Changing an exported name of a kernel package (the list is in `tools/lanes/`) is a `lane-core` card with the `exclusive:` resource of the kernel, one in flight at a time.

## Builds are data, hot file
- The build-flexibility rules of `AGENTS.md` apply to every card here (no skill ids or class checks in Go; two builds in every new test).
- `internal/bot/goal.go` is a hot file: one integrator branch per day (owner decision 2026-12-14).

## Gates
- Per package, without game tables as CI runs them: `D2_TABLES_DIR=/nonexistent go test -short -count=1 -p 1 ./internal/<pkg>`, then once with the tables if the package has table tests. `go vet` per package. `tools/preflight-local.sh`.
