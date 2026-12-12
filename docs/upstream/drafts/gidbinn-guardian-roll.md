# Draft (local, NOT posted): "The Gidbinn's guardian is rolled like any boss: a champion alone, else a unique with its mods and 3 to 6 fetishes"

> status: POSTED 2026-12-11 as upstream PR #1043 (head `didle/gidbinn-pack-pr2`, tip `bc8cfd599`: the test now prints mod ids; full run `rows 450, mismatches 0`). Earlier status: draft r2, 2026-12-11 (card gidgfix, on prnext2's r1 and the independent verification gidgverify, PASS WITH CHANGES). Branch `didle/gidbinn-pack-pr2` on the private fork remote only, five commits on upstream `953ef361b` (still upstream's tip on 2026-12-11; test `44dcab1b7`, oracle `6d6b26c93`, claim `ec78fcc63`, include order `c099fb929`, per-seed test `0b102ed56`), authored under the owner's GitHub noreply identity with the trailer `Agent: Claude Code`. The verifier's four required changes are in. Nothing here is posted. Trace and the attack list: [../../research/pn2-gidbinn-guardian-2026-12-10.md](../../research/pn2-gidbinn-guardian-2026-12-10.md). This is not the Gidbinn drop-trigger draft (dropped, see the decomp78 correction); it is a different mechanism.

PR title: `The Gidbinn's guardian is rolled like any boss: a champion alone, else a unique with its mods and 3 to 6 fetishes`

## What changes

The altar's timer (`FUN_005b9a30`) calls `FUN_005b9930`, which calls `FUN_005a43e0` with class 0x197 (407) and the champion flag set. That maker makes the unit, calls `FUN_005a0760` (a champion roll of MonUMod constants row 0, else 1 + difficulty unique mods) and `FUN_005a2120` with min 3 and max 6, which asks `FUN_005a0c00` for `rand(max - min + 1) + min` fetishes (none when the leader is a champion: data flag 4). d2d's `World::act3_update` made a unique with no mods (`make_boss(..., Boss::unique, {}, ...)`) and `2 + rng % 6` fetishes. The block now goes through `rules::roll_boss` and the pack rule `objgroups.cpp` already uses for room fills, and each fetish takes the leader's mods like a room fill's. One source file, 14 added and 5 removed lines, plus the test and its oracle output.

## Evidence

The rule, in one line: `FUN_005a0760` makes a champion when the unit seed's first draw `% 100 < 20` (MonUMod constants row 0), else a unique with 1 + difficulty mods; a unique's pack is `(draw & 3) + 3` fetishes (`rand(4) + 3`). The timer `FUN_005b9a30` adds only a gate (V read, `5b9a30..5b9aca`): it takes the room at the altar's spot, looks for a player in it or its neighbours, and then makes the call to `FUN_005b9930` with the room as its argument; between the gate and the call it draws no seed.

| Address | What it shows |
|---|---|
| `FUN_005b9930` `0x5b9930..0x5b9943` | `push 0x197` and the flags `1, 0, 0, 1`, `call FUN_005a43e0` |
| `FUN_005a43e0` `0x5a4400..0x5a442c` | `FUN_005a09e0` (unit), `FUN_005a0760(unit, game, 1)`, `FUN_005a2120` with `ecx = eax - 3 = 3`, `eax = 6` |
| `FUN_005a0760` `0x5a07e7..0x5a0849` | the nonzero argument rolls `rand(100)` against the table value and on a hit sets flag 4 and takes one champion mod; else the unique roll |
| `FUN_005a0c00` `0x5a0c14`, `0x5a0c44..0x5a0c55` | flag 4 returns before any member is made; else `rand(max - min + 1) + min` on the unit's seed |

Per-seed differential (V run, the worker host; tree = upstream `953ef361b` plus the branch): `tools/emu/gidbinn_pack.py` runs game.exe's own code from `FUN_005b9930` on a real level 78 (game's DRLG, every room up and populated by the game's own room pass, the altar found as the real object unit of class 252) for 150 seeds on each difficulty and prints, per seed, the game's seed just before the call and what the call made (kind, mod ids in order, pack size). The guardian's unit seed is one step of that game seed on both sides (game.exe in its unit maker chain (which function takes the step is I), d2d's `act3_update` through `fight.spawning.game.next()` with the same `Rng`, high word 666). `tests/game/test_gidbinn_pack.cpp` therefore sets the `World`'s game seed to each row's value, runs d2d's real altar click and quest clock, and compares the guardian's kind, exact mod ids in order and pack size with that row:

| 450 rows (150 seeds x 3 difficulties) | rows that differ |
|---|---|
| parent plus the test | **all**: 432 of 432 rows run before a 500 s cap (a unique with no mods and a pack of 2 to 7 every time); the independent verifier's own run of the same comparison: 450 of 450 differ |
| claim (tip `0b102ed56`, rebased on upstream `953ef361b`, `D2_REQUIRE_DATA=1`) | **0** of 450 (`rows 450, mismatches 0`) |

## How to re-check

The test needs the game data. Without `D2_MPQ_DIR` and `D2_PATCH_INSTALLER` it prints `SKIP` and exits 0, which tested nothing; with `D2_REQUIRE_DATA=1` the same case fails.

```sh
python3 tools/pr_guard.py upstream/main HEAD
cmake --build build --target test_gidbinn_pack
export D2_MPQ_DIR=<directory with d2data.mpq> D2_PATCH_INSTALLER=<the 1.14d patch installer> D2_REQUIRE_DATA=1
build/tests/test_gidbinn_pack tools/emu/gidbinn_pack.expect 150   # expect: rows 450, mismatches 0
```

`tools/emu/gidbinn_pack.expect` is the oracle's committed output (450 lines: `game SEED DIFF KIND MODIDS PACK GLO GHI`). To regenerate it (needs game.exe and the emulator image, see `tools/emu`):

```sh
for d in 0 1 2; do python3 tools/emu/gidbinn_pack.py 1 150 $d; done > /tmp/game.txt
python3 tools/emu/gidbinn_pack_expect.py /tmp/game.txt > /tmp/expect.txt
```

## Limits (said plainly)

- The comparison is seed by seed: each row's game seed is set into d2d's world before the guardian is made, and kind, exact mod ids and pack size must match. What it does not cover: the fetishes' own stats, and placement (the fix keeps d2d's fixed offsets round the altar; game.exe uses radius 3 round the leader with a free-spot search), which is not this PR's topic.
- The altar click and the timer's player-in-room test are not part of this PR's differential (the hero is put on the altar's cell; `operate` is called directly).
- The oracle brings every room of level 78 up before the call; a real click has only the rooms near the player up.
- The 26 percent champion rate in the oracle's rows (117 of 450) is the sampling of the emulator's unit seeds, not the rule: the rule applied to the recorded unit seeds (champion if the first draw `% 100 < 20`, pack `(draw & 3) + 3`) gives exactly those 117 champions and the recorded pack sizes, and random seeds through the same three draws give 20.1 percent. The rule is the claim, not the rate.
- Fetish stats under the leader's mods are not compared; the mod inits run through `make_boss` as for a room fill's minions.
- Live game: not verified. Two players: not run.

## How this could be wrong (the verifier attacks first)

1. Hand-set state in the d2d test: the hero's position is assigned, the altar index is found by `operate_fn`, the fight rng is seeded by the test and the game seed is set per row to the oracle's. The reviewer should drive a real click (`cmd::Interact`) with the hero walking in.
2. ANSWERED by reading (`5b9a94..5b9ac2`): the timer adds a player gate and draws no seed. The oracle's entry: it calls `FUN_005b9930` itself with the room of the altar's spot. The record data it passes is a zeroed block (`5b9930` only writes it).
3. The level for the oracle: all rooms up and populated. With fewer rooms up, placement can fail and the pack can be smaller than rolled (not seen in 333 unique runs).
4. d2d's `own` seed: it takes the leader's seed after the look and the life roll (`own.next()`), as `objgroups.cpp made()` does; ANSWERED: in 450 of 450 oracle rows the unit seed is one step of the game seed advanced by exactly 3 draws (look, variant, life) before the roll, with no MonProp or MonEquip draw for class 407, and the per-seed test passes (identical mod ids would fail otherwise).
5. Champion mod ids: ANSWERED: compared id by id, per seed (450 of 450).

If upstream asks why `lone_pack` (`objgroups.cpp`) is not called directly: the quest places the guardian at the altar, not at a room spot.
