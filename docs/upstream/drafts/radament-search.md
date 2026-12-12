# Draft (local, NOT posted): "Radament's search takes any undead in every difficulty and skips champions, uniques and superuniques outside Normal"

> status: draft r3, 2026-12-11 (cards prnext4, radfix3). On the private fork remote only (no branch name here): two commits on upstream `fb5e7f041`, test and oracle `1561e38da`, fix `676cc3570`, both authored under the owner's GitHub noreply identity with the trailer `Agent: Claude Code`; the follow-up is squashed into the test commit. Independent verification r2 (radverify2): PASS WITH CHANGES, applied here (superunique maker not run in the oracle, unique-maker bits `0x2d`/`0x4d`, quest-hook stubs, wording on the bit 8 writer; addendum in docs/probes). Nothing here is posted. Trace and the attack list: [../../research/prnext4-radament-search-2026-12-11.md](../../research/prnext4-radament-search-2026-12-11.md).

PR title: `Radament's search takes any undead in every difficulty and skips champions, uniques and superuniques outside Normal`

## What changes

`FUN_005f2b10` (the Greater Mummy think) sets the search block's class flag (`+0x14`) for class 0xe5 in every difficulty and its unique-test flag (`+0x18`) only while the difficulty byte is 0 (`0x5f2c4c..0x5f2c6e`). The callback `FUN_005f2a00` takes `FUN_0063e990` (any undead) when the class flag is set (`0x5f2a6e..0x5f2a7c`) and skips `FUN_005a0180(unit, 8)` (monster data `+0x16 & 8`: champion, unique, superunique) only while the unique flag is set (`0x5f2a90..0x5f2aa4`). d2d's `Act2Ai::greater_mummy` (`components/game/ai/act2.cpp:64-65`) had the two conditions swapped to one: any undead on Normal only (a low undead otherwise) and specials counted for Radament in every difficulty. So in Nightmare and Hell Radament raised and healed the unique and champion skeletons and mummies around him and ignored hUndead-only units. Two lines change, plus the comment; a test and its oracle output are added.

## Evidence

Differential (V run, the worker host): `tools/emu/radament_search.py` runs game.exe's own `FUN_005f2b10` from its first instruction in a booted game with the Sewers' third level up, real units from `FUN_00555230`, and reads the search block at `0x5f2c85`. Nothing in the search is hooked (the quest hook's three outputs are stubbed to 0, see Limits): the class flag, the unique flag and the reach are written by the game's code from the difficulty byte. 864 rows: Radament and an Unraveler x 3 difficulties x {a skeleton (low undead), a vampire (high undead only), a panther (not undead)} x {plain, champion, unique, superunique} x {full life, hurt, corpse, spent corpse} x {10 subtiles, the reach, the reach + 1}. `tests/game/test_radament_search.cpp` runs the same rows through d2d's `monster_update` and reads what the think did (raise, heal, close in, stand).

| tree | rows | rows that differ |
|---|---|---|
| upstream `fb5e7f041` plus the test (`1561e38da`) | 864 | **48** (Nightmare and Hell, Radament only; 36 with a champion, unique or superunique skeleton, 12 with an hUndead-only unit) |
| plus the fix (`676cc3570`) | 864 | **0** |
| `test_act2_search`, `test_radament_think_quest`, `test_monster_ai` after the fix | 16 rows, ok, ok | 0 |

The search draws no random number, so there is no per-seed comparison to make.

## How to re-check

```sh
python3 tools/pr_guard.py upstream/main HEAD
cmake --build build --target test_radament_search
build/tests/test_radament_search      # expect: rows 864, mismatches 0 (48 on the parent of the fix)
```

The test needs no game data. To regenerate the rows (needs game.exe and the emulator image, see `tools/emu`): `uv run python tools/emu/radament_search.py --inc > tests/radament_search_cases.inc` (about two minutes).

## Limits (said plainly)

- The candidate's monster data word `+0x16` comes from game.exe's own makers where they run in the oracle's thin level: the champion maker `FUN_005a48c0` (leaves `0xd`) and the unique maker `FUN_005a4940` (leaves `0x9` plus whatever its mod roll `FUN_005a0760` adds: `0xd`, `0x2d` and `0x4d` were seen, 13 of the 216 unique rows) are called on the candidate. The top maker `FUN_005a43e0` aborts there. The superunique maker `FUN_005a49b0` is not run: it makes its own unit of a fixed class and takes no unit argument, so the superunique rows write `0xb`. That is safe for the search: all eight successful exits of `FUN_005a49b0` call `FUN_005a4850(unit, 0x16, 1)`, which calls `FUN_005a0320`, so every superunique the game makes carries bit 8, the only bit the callback reads (`FUN_005a0180(unit, 8)`). The only writer of bit 8 that any code references is `FUN_005a0320` (callers `0x5a48f4`, `0x5a496e`, `0x5a0b61`, `0x5a487b`); the generic setter `FUN_005a01b0` is never referenced.
- Stubbed in the oracle: the three outputs of Radament's quest hook `FUN_00599420` (`FUN_00544350`, `FUN_00544300`, `FUN_005537d0`), which the think calls at `0x5f2c47` before the search, return 0. They do not write the search block, which the think fills after the call (`0x5f2c4c..0x5f2c6e`); that they leave the candidate alone was not traced, the rows are produced with them stubbed.
- The control block the AI tick hands the think is built by the oracle (target, `+0x14 = 5`, the row). The think reads only `+0x1c`, `+0x14`, `+8` and `+0x18` of it (`0x5f2b2e..0x5f2b8f`) and zeroes and fills its own search block (`0x5f2bf2..0x5f2c10`, `0x5f2c69`, `0x5f2c6e`), so it can change how often the search is reached, never what it counts (read in the disassembly).
- A frozen hurt unit (state group `0x150`) is not a row: d2d has no matching state. A minion-flagged candidate (flags `0x10`) is not a row (both sides count it).
- Live game: not verified. Two players: not run. The input is the same by construction: game.exe reads one difficulty byte per game (`game + 0x6d`, `0x5f2c4c`), and d2d gives every player in a game the first player's difficulty on join, and monsters take the game's difficulty (read, not run).

## How this could be wrong (the verifier attacks first)

1. The flag values: checked. The champion and unique makers run on the candidate in the oracle and leave bit 8 (with mod bits `0x4`, `0x20`, `0x40` on some unique rows); the superunique maker does not run, its rows write `0xb`, and every successful exit of it sets bit 8 (above); the real search then drops those units outside Normal.
2. The control block: checked in the disassembly (above); not run with a real AI tick.
3. The difficulty byte: same input by construction (above); a two-player game was not run.
4. The state of the 48 rows: counted by the harness; the 36 and 12 split is derived, and sums to the measured 48.
5. Behaviour observed through `monster_update` with certain chances (aip 100): a regression in the think's order of checks would show as a different row, not as a different search. The rows check what the think does, which includes the search.
