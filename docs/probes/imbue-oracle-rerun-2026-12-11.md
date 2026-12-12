# Imbue oracle rerun on the d2-decomp container (2026-12-11)

> status: result, card imbueoracle. Tags: V run (run today, output compared), U not run. Closes residual risk R1 of [imbue-verification-2026-12-11](imbue-verification-2026-12-11.md) for the game side. Nothing pushed or posted.

## Result (V run)

`imbue_oracle.py game 1-300 class` from the private fork branch `didle/imbue-pr2` (tip 62f46e63c, oracle from 18f539fa5, base 7d2e71db1) was run on the shared `d2-decomp` container, running game.exe 1.14d's own FUN_00579d60 under Unicorn. Output: 300 lines, `cmp` against the committed `tools/emu/pn5_imbue.expect`: IDENTICAL byte for byte, exit 0.

So the committed expect lines are what the real game code produces; the 240 of 300 (parent) and 0 (tip) claims rest on lines a fresh game.exe run reproduces. The d2d side (`diff`, parent versus tip) was not rerun here: it needs `drop-dump` builds of both commits, left to the worker host or builder.

## Cost on the container

| Item | Value |
|---|---|
| Wall time | 47.9 s (real), user 15.9 s, sys 18.2 s |
| Priority | `nice -n 19`, one job, ttl 1500 s |
| Load before / after (1 min) | 1.54 / 2.18 (resident agent idle at the start; 8 cpu / 12 GB cap) |
| Memory | about 7 GB available before and after, no change visible |
| Own files | `/data/imbueoracle/` only (clone of the fork branch, expect copy, `g300.txt`, `g300.err`, the emulator `.cache`); nothing else touched |

## What the container needed (all present)

- Fork branch cloned over the container's existing private-remote deploy access (no credential copied).
- `D2_MPQ_DIR=/data/work/gamedata` (its `bin/game.exe` sha256 631066c1..., the same as docs/emu-image.md; `/game` has no `bin/` dir, so it does not work for emu.py), `D2_PATCH_INSTALLER=/data/assets/LODPatch_114d.exe`, `D2_BUILD=/data/build/main` (only for the `mpq-cat` binary, read only), `/opt/emu/bin/python`.
- Command, from the clone's `tools/emu`: `nice -n 19 /opt/emu/bin/python imbue_oracle.py game 1-300 class > g300.txt; cmp g300.txt pn5_imbue.expect`.

## What else could run there

- Game-side only runs: `game 1-1050 class` (about 3 minutes by scale, U), the Council oracle `council_rounds.py` (211 rows, needs the PR #1051 branch) and its registry-row follow-up (the harness change and the byte-identical check need no d2d build).
- `diff` steps and `elig` need `drop-dump` for the parent and tip: build them in the container (gcc 15, cmake, ccache; `-j` at most 6, one job) or on the builder, then `D2_BUILD=<build>`. U: not tried today.
