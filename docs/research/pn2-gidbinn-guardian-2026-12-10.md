# pn2: the Gidbinn guardian and its pack, made from FUN_005b9930 (2026-12-10)

> status: current (card prnext2, docs plus a local fork branch; nothing posted, nothing pushed to GitHub). Replaces the pack-size row 78-D2 of [next-upstream-prs-2026-12-10.md](next-upstream-prs-2026-12-10.md) and widens it: the pack size is one part of how `FUN_005a43e0` makes the guardian. Corrections to decomp78 stand ([decomp78-correction](decomp78-correction-2026-12-10.md)); this doc touches only what the guardian IS when the altar's timer makes it.

Tags: **V read** disassembly read, **V run** game.exe's own code run in the emulator or d2d's own code run in a test, **D** data table, **I** inferred, **U** unverified.

## 0. Answer

1. The survey's best remaining candidate was 78-D2 (d2d draws `2 + rng % 6` fetishes, game 3 to 6). Run from the real entry it is not alone: the guardian goes through the same maker as every boss of a room fill, so game.exe makes it a **champion with one champion mod and no pack** about a quarter of the time (117 of 450 seeds), else a **unique with 1 + difficulty unique mods and 3 to 6 fetishes**. d2d makes it a unique with NO mods and 2 to 7 fetishes, always (V run both sides).
2. PR candidate: yes. One mechanism (the maker), one file (`act3.cpp`, about 14 lines), one test with an oracle. Differential: before 315 mismatches of 300 d2d runs plus 15 outcome rows, after 0 (section 5; the before run used the test at `6d6b26c93`, the after run the tip, the two differ only in include order). Verifier (Opus, own harness) not yet run; the draft lists what it must attack first.
3. Update 2026-12-11 (card gidgfix, after the independent verification): the claim is now seed by seed, 450 of 450 rows identical on the tip (parent: all rows differ); see [the draft](../upstream/drafts/gidbinn-guardian-roll.md). Not claimed: (r1 listed seed-by-seed identity here, section 6 D4; it is now proven), the altar click and the player-in-room gate (an earlier oracle's work, decomp78 `timer`), placement of the pack (decomp78 D3).

## 1. Questions

| Q | Question | Answer | Where | Tag |
|---|---|---|---|---|
| Q1 | What makes the pack? | The altar's timer `FUN_005b9a30` calls `FUN_005b9930(ecx = game, edx = the room at the altar's spot)`, which pushes `0x197` (class 407) and the flags `1, 0, 0, 1` and calls `FUN_005a43e0` | `5b9a30` (call at `5b9ac2`), `5b9930` (`5b9938 push 0x197`, `5b9943 call 5a43e0`) | V read |
| Q2 | What does `FUN_005a43e0` do with them? | `FUN_005a09e0` makes the unit (free spot by `FUN_0054dc40` when the position is 0, 0; unit by `FUN_005b2f20`), then `FUN_005a0760(unit, game, [ebp+0x10] = 1)`, then `FUN_005a2120(unit, game, 1)` with `ecx = 3`, `eax = 6` (`lea ecx, [eax-3]`) | `5a43e0` `5a4400`, `5a4419`, `5a4421..5a442c` | V read |
| Q3 | What is the 1 given to `FUN_005a0760`? | The champion flag. With it nonzero the function rolls `rand(100)` against MonUMod constants row 0 (`[tables+0xc50]+0x1c`, 20 in the tables booted) and on a hit sets unit data flag 4 (champion), picks one champion mod (`FUN_005a0500`, `FUN_005a02e0`) and returns; else it falls to the unique roll (1 + difficulty mods, 8 at most). The entry hook read the argument: 1 on every one of the 450 runs | `5a07e7` (`cmp [ebp+0xc], 0`), `5a07f0..5a0830`, `5a083e or word [eax+0x16], 4` | V read, V run (argument) |
| Q4 | What does a champion get for a pack? | None: `FUN_005a0c00` returns at once when data flag 4 is set (`5a0c14 test byte [eax+0x16], 4 / jne 5a0cd6`). 0 fetishes on all 117 champion runs | `5a0c00` | V read, V run |
| Q5 | How many fetishes does a unique get? | `rand(max - min + 1) + min` on the leader's own seed (`FUN_0045c3e0` through `ecx = unit+0x20`), min 3, max 6, class `FUN_005a0bb0` (MonStats minion1, class 143). 3, 4, 5, 6 only, 333 runs | `5a0c44..5a0c55` | V read, V run |
| Q6 | How many mods? | Champion 1 (kind mod 36 or 37 in the runs); unique 1 on Normal, 2 on Nightmare, 3 on Hell (`1 + difficulty`) | `5a0760` unique arm | V run (450 rows) |
| Q7 | What does d2d do today? | `act3.cpp:299-310` at base `953ef361b`: `make_boss(..., Boss::unique, {}, ...)` (no roll, no mods), `party = 2 + int(fight.rng.next() % 6)`, minions made with stats and tagged `Boss::minion` without the leader's mods | `components/game/world/quests/act3.cpp` | V read, V run |
| Q8 | Does d2d have the rule already? | Yes, for room fills: `rules::roll_boss` (the port of `FUN_005a0760`, `uniques.cpp:36`) and `objgroups.cpp:795..812` (`own(4) + 3`, champion returns without a pack, name seed after the minions). The quest path never calls it | `uniques.cpp:36`, `objgroups.cpp` | V read |

## 2. The oracle (V run)

`tools/emu/pn2_gidpack.py` (lab copy of the fork's `tools/emu/gidbinn_pack.py`): game.exe 1.14d under the emulator on upstream's rig (`monsters.new_game`, `act_of`, DRLG level 78 of a real seed, every room brought up with `FUN_0061b730`, then the game's own room pass `FUN_0052d0f0` for every room, so the level holds its normal monsters and objects). It finds the real altar (the object unit of class 252 the room pass placed; asserts exactly one), reads its spot, gets the room with `FUN_00619da0(act, x, y)` as the timer does, and calls `FUN_005b9930(ecx = game, edx = room)` natively. Everything below it runs unstubbed: `FUN_005a43e0`, `FUN_005a09e0`, `FUN_0054dc40`, `FUN_005b2f20`, `FUN_005a0760`, `FUN_005a2120`, `FUN_005a0c00` and the minion maker. It then lists the units the call made (before and after unit lists of the act) and the leader's flags word and mod bytes.

Stubs and hand-set state, each justified from the real path:

| What | Why it is allowed |
|---|---|
| the record data block `esi` of `FUN_005b9930` is 0x80 zero bytes | `5b9930` only writes it (`+4`, `+3`, `+2`, `+0x24`); V read of its 20 instructions |
| the altar's use and timer (`FUN_005b9b40`, `FUN_005b9a30`) are not run | not part of the claim; decomp78 `timer` (32 cases) covers the gates, with its own hand-state caveat. The entry used is the call the timer makes |
| no player is in the level | `FUN_005b9930` and below never read a player (V read); the placement search reads the room, not players |
| game seed: `monsters.new_game(seed)` with seeds 1..150 per difficulty | upstream's rig; seeds are consecutive so the draws are correlated (section 6, W3) |
| one code hook on `FUN_005a0760` entry that READS the unit seed and the stack argument | records only, writes nothing; the cache of the block is dropped so it fires |

Output: [data/pn2-gidpack-game.txt](data/pn2-gidpack-game.txt) (450 lines). Summary of those lines:

| difficulty | champion (1 mod, 0 fetishes) | unique, mods | unique fetishes 3 / 4 / 5 / 6 |
|---|---|---|---|
| Normal (150 seeds) | 36 | 1 | 28 / 20 / 30 / 36 |
| Nightmare | 40 | 2 | 28 / 24 / 28 / 30 |
| Hell | 41 | 3 | 22 / 32 / 25 / 30 |

117 champions of 450 = 26 percent against a table chance of 20: the rate is the sampling of the emulator's unit seeds, not the rule (W3); the claim is the rule and the per-seed identity.

## 3. d2d side (V run)

`tests/game/test_gidbinn_pack.cpp` on the fork branch: real data (`D2_MPQ_DIR`, `D2_PATCH_INSTALLER`), a `World` per run with the hero in Act 3, the level's altar made as its room comes up (`fight.rooms_up` at the altar's spot, the same call the world makes on arrival), the click through `World::operate`, then the real quest clock (`World::tick`) until the guardian is made. Outcome = (kind, mods, minions whose `leader` is the guardian). Per difficulty, 100 runs with a different `fight.rng` and `fight.spawning.game`. A d2d outcome that game.exe never showed counts one mismatch, a game outcome d2d never showed counts one, a run that made no pack counts one.

Output: [data/pn2-gidpack-d2d-before.txt](data/pn2-gidpack-d2d-before.txt), [data/pn2-gidpack-d2d-after.txt](data/pn2-gidpack-d2d-after.txt).

## 4. Deviations

| id | game.exe | d2d (`953ef361b`) | tag | differential |
|---|---|---|---|---|
| D1 | guardian goes through the champion roll (about 20 percent by the table) | never a champion | V run both | yes, the test above |
| D2 | unique mods rolled: 1 + difficulty | none (`{}`) | V run both | yes |
| D3 | pack 3 to 6 (`rand(4) + 3`), none for a champion | 2 to 7, always | V run both | yes |
| D4 | the pack and mods draw from the leader's own seed after its look and life roll | the quest's `fight.rng` | V read | per-seed differential 450 of 450 rows (gidgfix, V run) |
| D5 | fetishes take the leader's mods' inits (`FUN_0058f380`) | stats without them | V read (`5a2160`), not run on d2d | covered by the same code path in objgroups; a fetish's stats are not compared |

## 5. PR candidate (local only)

Fork branch `didle/gidbinn-pack-pr` on the private fork (commits authored under the owner's noreply identity, trailer `Agent: Claude Code`, no Co-Authored-By). Counts, `nice -n 19`, the same expect file, 100 runs per difficulty:

| tree | mismatches |
|---|---|
| upstream `953ef361b` plus the test | **315** (300 d2d runs with 0 mods, 15 game outcomes d2d never made) |
| plus the fix (tip `c099fb929`) | **0** |

Draft: [../upstream/drafts/gidbinn-guardian-roll.md](../upstream/drafts/gidbinn-guardian-roll.md). Verification by an independent Opus reviewer is pending and required before anything is posted.

## 6. How this could be wrong (the verifier attacks first)

- W1 The d2d side stops at the guardian's data: kind, mod ids count, minions. Stats of the minions (D5) are not compared.
- W2 Hand-set on the d2d side: the hero is put on the altar's cell by assigning player.x/y (not walked); `operate` is called directly, not through the 0x44 packet; both rngs are seeded by the test; the level's altar is learnt in a prep world and re-made per world by `rooms_up`.
- W3 Seeds 1..150 are consecutive; the champion rate is 26 percent, not 20. The rate is the sampling of the emulator's unit seeds, not the rule: the rule (first draw % 100 < 20, pack (draw & 3) + 3) applied to the recorded unit seeds gives exactly the 117 champions; the claim is the rule and the per-seed identity.
- W4 The oracle's level is one real level 78 per game seed with all rooms up before the call; a real game has only the rooms near the player up when the altar is clicked. Placement can fail more often with fewer neighbours (U); the pack count is 3 to 6 in all 333 unique runs.
- W5 Arrays: `own.next()` models the life roll before the boss roll and skips the gear walk (`monster_gear` on `own`, as `objgroups.cpp made()` does for types with MonEquip rows); whether fetish11 has such rows is U.
- W6 d2d's champion arm gives `kind == champion` with `roll_boss`'s name seed; game flag 4 gives the same mod kinds in the oracle (36, 37 seen) but the d2d champion's mod ids are not compared id by id.
- W7 The earlier oracle for the same function (decomp78 `kill`) failed verification for hand-attached state; here nothing is attached by hand on the game side, but the reviewer should still run `FUN_005b9930` from `FUN_005b9a30`'s call site with a real altar object and a player to see the same set.

## 7. Bot findings

- B1 `internal/task/act3.go:310-313` (`bladeNodes`: one `a2fetch` to the altar, a hand-in to Hratli): no kill step (decomp78 B1). New: the opponent is a champion alone or a unique with 1 to 3 mods and 3 to 6 fetishes, so a build that skips by default (`data/questboard/act3.json`) stays right, and a future kill step must handle both shapes and Hell mods. Described, not changed.
- B2 `docs/act3.md:36` says "dropper/flow U": the dropper is the class-407 guardian (decomp78 correction), a champion or a unique; see section 8.

## 8. Matrix cell proposals

`docs/act3.md` row "Blade of the Old Religion (19)", last column: replace `dropper/flow U; skippable` with `dropper: the class-407 guardian at the altar's timer, 26 percent champion alone, else unique with 1 + difficulty mods and 3 to 6 fetishes (pn2, V run game); skippable`.

## 9. Drill recipe (fork verbs, not run here)

Lab binary: build `didle/gidbinn-pack-pr`, use `docs/forkdbg.md` and `docs/forkcheats.md` verbs: `debug goto 78`, stand at the altar, click it, step 20 ticks with the lockstep clock, `debug monsters` (docs/forkdbg.md). Expect on Normal: one unit of class 407 and either 0 other units with a champion mod or 3 to 6 of class 143; on Hell 3 mods. Repeat on fresh games (new map seed each) 20 times to see both shapes; an unfixed binary shows only the 2 to 7 mod-less shape.

## 10. Pointers

Oracle: `tools/emu/pn2_gidpack.py`, `tools/emu/pn2_expect.py`. Data: `docs/research/data/pn2-gidpack-*.txt`. Fork: branch `didle/gidbinn-pack-pr` (private).
