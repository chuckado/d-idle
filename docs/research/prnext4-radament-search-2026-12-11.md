# prnext4: Radament's search in Nightmare and Hell, game.exe 1.14d vs d2d vs our bot (2026-12-11)

> status: current, 2026-12-11 (card prnext4). Docs, one emulator oracle under `tools/emu` (prefix `rs4_`) and a LOCAL fork branch; nothing built into this repo, no game run, nothing posted. Fork branch `didle/radament-search-pr` (private remote only), tip `9a41ebc26` on upstream `db6d9cb32`, two commits authored under the owner's noreply identity with the trailer `Agent: Claude Code`. Verdict: **PR candidate, not yet verified by an independent reviewer.** Draft: [../upstream/drafts/radament-search.md](../upstream/drafts/radament-search.md). Earlier trace this builds on: [decomp63-radament-2026-12-10.md](decomp63-radament-2026-12-10.md) (its D1, D2 and D4 were proven only against a Python port; this card runs d2d's compiled code).

Tags: **V run** game.exe's own code under the emulator (or d2d's compiled test) with the counts given; **V read** disassembly or source read; **S** another doc's claim; **I** inferred; **U** unverified.

## 0. Answer

1. Candidates read first (survey [next-upstream-prs-2026-12-10.md](next-upstream-prs-2026-12-10.md), decomp63..80, the hire reader trace): Baal credit (#1041, merged), Meshif boat (#1042), Gidbinn guardian roll (#1043), Council rounds (in verification) and the Gidbinn drop (dropped) are covered. Settled here without a PR: decomp76 D3 (Baal's gold bound), Q1 below. Still open and not provable now: hire reader D1 (UI only), 74-D1/D2/D3, 67-D2/D4 (see section 5). **Chosen: decomp63 D1 and D2, Radament's search outside Normal**, because game.exe's side was already run, d2d's side is two lines, and the upstream test of the same function (`tests/game/test_act2_search.cpp`) covers Normal only.
2. Rule (V read, V run): in game.exe Radament counts any undead (`FUN_0063e990`) within aip5 + 10 in EVERY difficulty, and skips champions, uniques and superuniques (monster data `+0x16 & 8`, `FUN_005a0180(unit, 8)`) in Nightmare and Hell; on Normal he counts them. d2d counted any undead on Normal only (a lUndead otherwise) and counted specials in every difficulty. Two swapped conditions.
3. Differential (V run): game.exe's `FUN_005f2b10` from its first instruction on a real Sewers level 3 of a booted game, 864 rows; d2d's compiled `monster_update` on the same rows. **48 of 864 differ before the fix, 0 after.** The upstream test `test_act2_search` (16 rows) stays green.
4. Effect: only a Nightmare or Hell Radament standing within about 34 to 41 subtiles of a unique, champion or superunique skeleton or mummy (Sewers level 3 has 3 to 8, decomp63 section 1) or of an hUndead-only unit. d2d lets him raise and heal them (and counts them as "in reach" so he circles instead of closing in); game.exe does not. Small, visible, single player.
5. No bot change; our bot fights Radament on Normal in the campaign (B1).

## 1. Questions answered

### Q1. What does game.exe do, and does it match d2d? (V read; V run in section 3)

| Step | Where | What | Tag |
|---|---|---|---|
| Class gate | `FUN_005f2b10` `5f2c25..5f2c41` | the monster's class equals `0xe5` (229, Radament) when the MonStats table has more than 0xe5 rows | V read |
| Block setup | `5f2bee..5f2c10` | the search block at `ebp-0x40` is zeroed (+0 corpse, +4 hurt unit, +8 corpse count, +0xc in-reach count, +0x10 reach squared, +0x14 class flag, +0x18 unique-test flag) | V read |
| Radament only | `5f2c4c..5f2c6e` | `al = [game+0x6d]` (the difficulty byte); reach = `(MonStats +0x6e + difficulty*2 word, the aip5 of this difficulty) + 10`, squared, into +0x10; +0x14 := 1; **+0x18 := 1 only when `al == 0`** (`test al,al` at `5f2c5f`, `jne 5f2c71` at `5f2c6c`, `mov [ebp-0x28], ecx` at `5f2c6e`) | V read; V run (the block read at `5f2c80`, 864 rows) |
| Callback class test | `FUN_005f2a00` `5f2a6e..5f2a8e` | `[ctx+0x14] != 0` (Radament): `FUN_0063e990(unit)`, true for any undead (`+0xd` bit 8 or 4); else the low-undead mask `[unit class row + 0xd] & [0x6ce274]` | V read |
| Callback unique test | `5f2a90..5f2aa4` | `[ctx+0x18] == 0`: `FUN_005a0180(unit, 8)` (monster data `+0x16 & 8`) and skip when set; with +0x18 set the test is not made | V read |
| Reach | `5f2aaa..5f2ab2` | `FUN_005b0bd0` squared distance `<= [ctx+0x10]`, else skip | V read |
| Earlier tests | `5f2a08..5f2a62` | a monster, not itself, friendly (`FUN_00650d70`), alignment (`FUN_006259b0`) not 2, unit flag `+0xc4` bit 1, not in the state group `0x150` (`FUN_0063a770`) | V read |

d2d (upstream `db6d9cb32`, `components/game/ai/act2.cpp:62-66`): `radament && monster.difficulty == 0 ? other_type.undead : other_type.low_undead` and `!radament && boss != none && boss != minion`. So class mask and the unique test are both wrong outside Normal for Radament (D1, D2). V read d2d, V run the compiled test.

### Q2. Does the rule hold from the real entry, not the callback alone? (V run)

`tools/emu/rs4_search.py` (this repo; the fork copy `tools/emu/radament_search.py` is self-contained): the think `FUN_005f2b10` from its first instruction, `ecx` = the real game, in a real booted game with Sewers level 3 up (`drlg.boot`, `monsters.new_game`), real units from `FUN_00555230`. Nothing of the search is hooked; the three outputs of the quest hook `FUN_00599420` are recorders; the run stops at `0x5f2c85` and reads the block. The class flag, unique flag and reach are therefore written by the game's own code from the difficulty byte, not by the harness (lesson of decomp78: never hand-set what the real path sets). Output: 864 lines, `tools/emu/rs4_search.expect`.

### Q3. What are the inputs and what is stubbed, and why? (V read)

- Hand-built: the control block the AI tick hands the think (target at `+8`, `+0x14 = 5` so the roll block at `5f2b8f` is skipped, `+0x18 = 0`, `+0x1c` the MonStats row; V read of `5f2b10..5f2b8f`: the search does not read the rest). The difficulty byte `game+0x6d` is the input under test.
- Hand-set: the candidate's monster data word `+0x16`: champion `0xd`, unique `0x9`, superunique `0xb`. Source of the values: V run, the Gidbinn oracle (`tools/emu/gidbinn_pack.py`, 396 leaders made by the real boss maker `FUN_005a43e0`: flags `0x9` in 333 and `0xd` in 63, bit 8 set in every one; extra mod bits `0x20`, `0x40` appear in other rows) and `d63_spawn.py` (`FUN_005a49b0`: `0xb`). The real maker aborts in the thin level of this rig (`0x64c02c`), so the flags are the one state written by hand; the callback reads them through the real `FUN_005a0180`, which tests bit 8 only. A hit on bit 8 is the claim; the other bits cannot change the answer (V read `5a0180`).
- The candidate's life, corpse mode (`+0x10 = 12`) and the state `corpse_nodraw` are set through the game's own `FUN_00627260` and `FUN_00639db0`.
- No random draw is involved in the search, so there is no per-seed comparison to make (every row is one deterministic answer).

## 2. Deviations D1.. (d2d vs game.exe)

| # | Rule on each side | Tag | Differential |
|---|---|---|---|
| D1 | Radament in Nightmare and Hell: game.exe skips candidates with data `+0x16 & 8` (champion, unique, superunique); d2d counts them (and raises or heals them) | V run (36 rows differ before: Radament x 2 difficulties x 3 boss kinds x full, hurt, corpse x 2 distances; derived, I for the split), V read both | exists, section 3: `test_radament_search`, 0 after |
| D2 | Radament counts any undead (hUndead or lUndead) in every difficulty; d2d only on Normal, a lUndead otherwise. Differs for hUndead-only candidates in Nightmare and Hell (12 rows; none of the Sewers' normal population: decomp63 D2) | V run, V read | same |
| D3 | A candidate in the state group `0x150` (frozen, `corpse_nodraw`, shattered, ...) is dropped before the count. d2d drops spent corpses and shattered ones (`other.corpse_used || other.shatter`, upstream) and not a frozen hurt unit | V run for `corpse_nodraw` (the "spent" rows: 0 differ), U for frozen (the `Monster` struct has no matching state; the game rows were run in decomp63: 312 lines, mostly now fixed upstream) | not built for frozen: build by giving a `Monster` a frozen flag if d2d has one; not needed here |
| D4 | Think-time quest hook (`FUN_00599420`) | S decomp63 D5; upstream now has `monster.greeted` and `World::act2_update` (read, `ai.cpp:1750`) | not examined: U |
| D5 | Spawn: levels 19 / 52 / 86, life, extra mods | S decomp63 D7 | U, not touched |

## 3. Differential and its result (V run)

Game side: `tools/emu/rs4_search.py` (`.expect` 864 lines, byte-identical set to the fork copy's output, `diff <(sort ..) <(sort ..)` empty). Cases: 2 searchers (Radament, an Unraveler class 103; both rows have aip5 24, 27, 31 by difficulty, asserted) x 3 difficulties x 3 candidates (lUndead skeleton4, hUndead-only vampire1, not-undead pantherwoman1) x 4 boss kinds (none, champion, unique, superunique) x 4 states (full, hurt, corpse, spent corpse) x 3 distances (10, the reach, the reach + 1; squared distance checked equal to d*d on every row).

d2d side: `tests/game/test_radament_search.cpp` (fork branch): the same rows through `monster_update` on a `TestData` fixture (no MPQ), reading what the think did: raised a corpse (skill 228), healed (229), closed in at pace 50 (nothing in reach) or stood/circled (something in reach, nothing to do). aip is `{0, 100, 100, 0, aip5, ...}` so each chance is certain and the observable is the search result.

| tree | rows | differ |
|---|---|---|
| upstream `db6d9cb32` + the test (commit `217060d4a`) | 864 | **48** |
| + the fix (`9a41ebc26`) | 864 | **0** |
| upstream's own `test_act2_search` after the fix | 16 | 0 |

Built from a fresh worktree of the fork checkout: CMake configure (apps on, tests on), targets `test_act2_search`, `test_radament_search`, `test_radament_think_quest`, `test_monster_ai`, `mpq-cat` (all four tests exit 0 after the fix). NOT built: the full tree (a full `ninja` is about 2,000 targets; I stopped it at 83) and the `d2d` binary, so the rest of the fork's ctest was not run. The test uses no game data; the oracle needs the MPQ folder and the patch installer (emu env file).

Commands: `cmake --build build --target test_radament_search && build/tests/test_radament_search` (prints `rows 864, mismatches 0`); oracle `uv run python tools/emu/radament_search.py --inc > tests/radament_search_cases.inc` (about 2 minutes on the worker host).

## 4. Bot findings B1.. (described, not changed)

- **B1** The bot meets Radament on Normal only (`internal/task/act2.go` `radamentNodes`, `NormalAct2`; docs/act2.md row R1); on Normal there is no deviation (the `Normal` rows of the 864 all agree before the fix). No bot code depends on what a Nightmare or Hell Radament raises. If a Nightmare/Hell Act 2 leg is added, the lair's unique skeletons would be raised by d2d's Radament (before the fix) and not by game.exe: the fix removes that difference.
- **B2** (note for the planner) `docs/act2.md` quest rows quote Radament's behaviour only as "kill, book"; the rule above (in game.exe a Nightmare or Hell Radament does not support his uniques and champions, but does support vampires and other hUndead) belongs next to the lair row if a harder-difficulty lair is ever planned. Not changed.

## 5. Other candidates read and why they did not win

| Candidate | Result | Tag |
|---|---|---|
| decomp76 D3, Baal's gold bound | **No deviation.** `FUN_004bc500` (`4bc500..4bc56e`): `edx` = low, stack = high; `high <= low` returns low (`jg 4bc517` not taken), else `low + rand(high - low)` with `rand(n) = seed step, mod n` (`div` at `4bc541`, or `and (n - 1)` for a power of two). Exclusive upper bound; d2d's `store_range` is `low + seed(high - low)` and `high <= low ? low` (`vendor.hpp:64`). Equal by reading; not run (the draw is the same generator constant `0x6ac690c5` that d2d's `Rng` uses, S) | V read, S |
| hire reader D1 (confirm box when a merc is owned) | UI only: the server still replaces the merc either way; no differential harness for a confirm box exists and none is proportionate | S [merc-hire-reader-2026-12-11.md](merc-hire-reader-2026-12-11.md) |
| 74-D1 (flail round closes on a landed drop), 74-D2, 74-D3, 67-D2, 67-D4 | 74-D1 is the one remaining Council cousin and belongs to the Council PR in verification; 67-D2 is unreachable for a legal client; 67-D4 was the Meshif boat (#1042) | S survey |
| decomp63 D5 (think-time quest hook), D7 (spawn) | needs a quest/spawn harness around d2d's `World`; not built | U |
| decomp73 D1..D4 (Hellforge, Terror's End) | none proven; D4 (inactive-set hammer) is a d2d acceptance difference of a weapon swap and has no game-side run | S decomp73 |
| decomp75/77/79 | "No PR candidate", every d2d side read-only | S |

## 6. Matrix cell updates (proposed text)

`docs/research/decomp63-radament-2026-12-10.md` section 4, replace the PR line: "D1 and D2: PR candidate prnext4 (fork branch `didle/radament-search-pr`): 864 rows from game.exe's own `FUN_005f2b10`, 48 differ before, 0 after, compiled d2d. D4: the used-corpse part is fixed upstream (`corpse_used`, `shatter` tests before the count); a frozen hurt unit is not modelled (U)."

`docs/research/next-upstream-prs-2026-12-10.md` section 1: add the row "63-D1/D2 | decomp63 | Radament outside Normal: any undead, no specials | V run game + compiled d2d, 48 of 864 differ before, 0 after | `components/game/ai/act2.cpp:64-65` | 2 lines + test | none | low | PR candidate (prnext4), verification pending". Its "76-D3" row: "no deviation, equal by reading (prnext4 section 5)".

## 7. Drill recipe (docs/forkdbg.md, docs/forkcheats.md; not run)

Confirm the effect on the lab binary built from the fork branch against one from upstream `db6d9cb32` (U until run):

1. `debug goto 49` (Sewers level 3) in a Nightmare game (character created normally; `docs/forkcheats.md` verbs for the difficulty if needed), stand 20 subtiles from Radament so he thinks.
2. `debug monsters` to list the unique and champion skeletons within 41 subtiles of him; step with the lockstep clock and `debug monsters` again: with the unfixed binary a hurt unique skeleton near him gets healed (life rises without a player hit) and a dead one rises; with the fix neither happens. On Normal both binaries behave the same.
3. Expected on Hell with a vampire (class 131) near him: raise or heal in both binaries only after the fix.

## 8. Not covered, and tests I did not run

- Frozen hurt candidates (D3), minion-flag candidates (`+0x16 = 0x10`: both sides count them; not a row), two-player difficulty (d2d's `monster.difficulty` is the spawn difficulty; game.exe's byte is the game's: equal in one game), real boss makers for the flags (section Q3), the quest-hook and spawn deviations.
- The full fork build and `ctest` (section 3): only the four tests that name the Greater Mummy or Radament were built and run.

## 9. Shared-file lines

None needed beyond the generated ones (the card's `result:`).
