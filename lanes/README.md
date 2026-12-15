# Lane files

One file per lane, `lanes/<lane>/CLAUDE.md`, 80 lines at most (`lanes/check-size.sh`). Lane names and paths are in `tools/lanes/lanes.tsv`; plan in `docs/research/lanes-proposal-2026-12-14.md`.

## What goes in a lane file
- What is special to the lane: which paths it owns (a pointer to the manifest, never a copy), its gates and tools, boundaries with other lanes, hot files, how its lead works.
- Nothing that is already in `AGENTS.md`. Rules for every agent stay there; a rule copied here drifts.

## How it loads
- `tools/ops.sh link --lane <lane>` (run in the lane's worktree) adds `@lanes/<lane>/CLAUDE.md` to the gitignored `CLAUDE.local.md`. The import is relative to that file, so start the session at the worktree root.
- `ui/CLAUDE.md` is one line importing the ui file, so a session that opens a file under `ui/` gets the same rules.
- Check: `/memory` in the session lists `lanes/<lane>/CLAUDE.md`.

## Size check
`lanes/check-size.sh` fails when a lane file has more than 80 lines. Run it by hand; it is not part of `tools/ci/check.sh`.
