# Path class: core (reading and driving the game, the shared kernel)

> status: DRAFT of `lanes/core/CLAUDE.md` (placeholder card lane3-bot, decision lanedec-03). Core has no standing session: this file is loaded by a session that works a `lane-core` card. First revision of the lane layout (owner, 2026-12-14), not permanent.

## What it is
- `tools/lanes/check.py --list core`: `internal/mem`, `d2`, `d2map`, `input`, `data`, `gclock`, `paths`, `buildinfo`, `saves`, `cheat`, `launch`, the d2d protocol packages (`d2dctl`, `d2dsrc`, `d2dinput`), `quest`, `goals`, `event`, `telemetry`, `store`, the knob registry mechanism in `internal/env` (not the `tuning_*.go` files).
- Everything imports it; it imports nothing outside itself. `tools/lanes/imports_test.go` fails a core package that imports another lane.

## The kernel list
- Kernel = core packages imported by ten or more packages outside core (today `data`, `d2`, `env`, `input`, `d2dctl`, `goals`, `d2map`, `launch`, `mem`, `buildinfo`, `d2dinput`, `d2dsrc`, `cheat`, `quest`; the list is generated, see `tools/lanes/`).
- A kernel card changes exported names. It holds the kernel's `exclusive:` resource; one such card is in flight at a time.

## How to change the kernel without breaking main
1. Add the new name next to the old one (one card; nothing else changes; main is green).
2. Move the callers, lane by lane (one card per lane; each is green alone).
3. Delete the old name when `go vet ./...` on the worker host shows no caller (one card).
Never a card that renames and moves callers in one step across lanes.

## Facts and memory rules
- Every offset, struct layout or behaviour is tagged VERIFIED LIVE (say how) or UNVERIFIED (`AGENTS.md`); read `docs/d2-1.14d-memory.md` first.
- Memory writes only through `internal/cheat` and only for the purposes ADR 0014 allows.

## Gates
- Whole repo, on the worker host only: `go vet ./...` and the short tests, once with `D2_TABLES_DIR=/nonexistent` (as CI) and once with the tables (as the queue). Per package on a small box.
- `tools/preflight-local.sh`.
