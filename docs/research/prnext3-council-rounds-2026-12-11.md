# prnext3: the Council's flail and cube rounds, game.exe vs d2d (2026-12-11)

> status: current (card prnext3, docs plus `tools/emu/pn3_*`; a local branch `didle/council-rounds-pr` on the private fork, never pushed to GitHub). PR candidate: yes, proven with a differential (before 241 mismatching death checks of 483, after 0); the independent verifier has NOT run yet. Draft: [council-rounds.md](../upstream/drafts/council-rounds.md). Builds on [decomp74](decomp74-act3-orb-2026-12-10.md) (Q5, D1) and [decomp74-recheck](decomp74-recheck-2026-12-10.md); applies the lessons of [decomp78-correction](decomp78-correction-2026-12-10.md) (attachment and state from the game's own path).

Tags: **V read** disassembly read (`tools/emu/dc22_dis.py`), **V run** game.exe 1.14d's own code run in the emulator (or d2d's own code run in a test) and compared with an oracle, **D** MPQ data, **I** inferred, **U** unverified.

## 0. Answer

1. Pick: decomp74 D1 (the flail round) widened by a second finding from the same function. The other candidates died or are not provable (section 6).
2. game.exe's Council death slot `FUN_005bbc00` recounts, until both rounds are done, who needs a Flail and who needs a Cube over EVERY player in the game, each by the act of their OWN level (`0x5bb7b0`: act index 2); the flail round drops that many and is done only if at least one drop landed; the next death recounts again (the recount is skipped only when both rounds are done), drops that Cube count and is done (V read, V run).
3. d2d (`act3_kill`, `BlackenedTempleQuest::council_died`, base `953ef361b`) counted only players on the killer's level (`each_player`) and took the killer's act for all of them, and closed the flail round at the first Council death whether or not a flail dropped (V read, V run).
4. Differential (V run both sides, 161 cases x 3 deaths = 483 checks): game side `tools/emu/pn3_council.py` from the real constructor, maker call and attach (no hand-bound record); d2d side `tests/game/test_council_rounds.cpp` on the fork branch through `World::act3_kill`. Before the fix: 241 of 483 checks differ; after: 0.
5. Reachable in play: a hero in the Act 3 town (or any Act 3 level) while the killer fights the Council (co-op, 2 flails in game, 1 in d2d), and a hero whose Khalim's Will quest is already done (or holding a Flail or Will) killing the Council again: game drops nothing at any death (the flail round never closes, the Cube round never starts); d2d drops a Cube at the second death. Small effect, real fidelity difference.
6. Not claimed: placement of the drops, record 0x10's counter (D4), the last-death credit for heroes on other levels (D5).

## 1. Questions

| Q | Question | Answer | Where | Tag |
|---|---|---|---|---|
| Q1 | What runs when a Council leader dies? | The monster-died event `FUN_00543a30` walks the dying unit's record list (+0x74) and calls each record's +0xc0 slot; record 0x13's slot is `FUN_005bbc00` | `0x543a30`, `0x5bbc00` | V read, V run |
| Q2 | Which units carry record 0x13? | The three leaders (superuniques 26, 27, 29) and the orb monster; the company and class 347 never | decomp74-recheck Q2..Q4 (the real attach, 9 runs); this card re-ran the attach `FUN_005436b0` kind 0x13 on three leaders (V run) | S, V run |
| Q3 | In what order does the slot decide? | (1) the dying unit is class 366: flag 0x20000, return. (2) `cmp [esi+0xd],cl / je 5bbc5c; cmp [esi+0xe],cl / jne 5bbc72`: unless both flags are set, `+0x3c = +0x40 = 0` and the walk `FUN_005537d0` runs the callback `0x5bb7b0` over all players. (3) `+0xd == 0`: the unit's drop code is `qf1 `, `FUN_00559a30` is called `+0x3c` times at the unit's spot, and `+0xd = 1` only `if (landed > 0)` (`0x5bbcc3..0x5bbcc9`); record 0x10's data `+0x1c += landed`, `+0x27 = 1`. (4) else `+0xe == 0`: `+0xe = 1`, code `box `, `+0x40` drops. (5) then, if the record is open (+9) and `+0x34 > 0`, the countdown | `0x5bbc00..0x5bbe0e` | V read, V run (the rows below) |
| Q4 | Who is counted by the callback? | Per player: the player's room and level exist, `FUN_006427f0(level)` is 2 (Act 3: any Act 3 level, town included), then record 0x13 exists and the player's word 0x12 bit 0 (Khalim's Will done, via `0x65c310`) is clear, and the player carries neither `qf1` nor `qf2` (`0x558110`) for the flail count (+0x3c); no `box` for the Cube count (+0x40) | `0x5bb7b0..0x5bb847` | V read, V run |
| Q5 | Is the Cube count taken once? | No. The recount (step 2) is skipped only when BOTH flags are set (`0x5bbc52..0x5bbc57`: flail flag clear goes to the recount; else cube flag set skips it), so it runs again at the second death; a Cube picked up between the two deaths is not dropped for. (I first read it as a snapshot; the `needs>box` rows corrected that: death 2 drops `box x0` when the hero took a Cube.) | `0x5bbc52..0x5bbc64` | V read, V run |
| Q6 | What happens when nobody needs a flail at the first death? | `+0x3c = 0`, no drop, `+0xd` stays 0: the next death's recount and flail branch run again; the Cube round is never reached | `0x5bbcc3` | V run (K = flail, will, khalim, no second player: no drops at three deaths, flags 00) |
| Q7 | What does d2d do? | `act3_kill`, `each_player` (players on the killer's level) with `in_act3` of the killer's level for all of them; `council_died` set `flail_dropped` at the first counted death, `cube_dropped` at the next, whatever the needs | `components/game/world/quests/act3.cpp:182`, `components/rules/quests/quests_act3.hpp:711` (base `953ef361b`) | V read, V run |

The record's own data +0x34 (members left) is not part of this claim: the oracle gets it from the game's FUN_005bb550 (3 when open; the record in a closed state never counts, as in the closed rows), d2d from `council_made_one`.

## 2. The game-side oracle (V run, `tools/emu/pn3_council.py`)

What is run natively (not set by hand, per the decomp78 correction): the record constructor `FUN_005bbeb0`; the Council-made call `FUN_005bb550` once per leader (sets +0x34, +0x30 list); the attach `FUN_005436b0` kind 0x13 on each leader (the call the superunique maker makes at `0x5a4641`); the death event `FUN_00543a30`; the slot; the per-player walk `FUN_005537d0` and callback `0x5bb7b0`; the record lookup `FUN_00543640`.

What is an input, justified:

| What | Why it is allowed |
|---|---|
| record kind id at +0 and the open byte +9 | written by the record factory and the quest engine's activation (not run); the open byte is varied (1 / 0) and only gates the countdown |
| the players' quest word 0x12 bit 0, carried items (hook on `0x558110`), room and level (hooks `0x620bb0`, `0x61a1b0`) | these ARE the case inputs; the rows vary them |
| the drop `0x559a30` records the call and answers "landed" | the claim is the count and the round flags, not the item generation; the game's own "no drop landed" path is not exercised (U) |
| pool allocator `0x40b430`, CRT memset `0x681ef0`, state sender `0x544300`, quest getter `0x544760` | infrastructure; the first two have no quest meaning |
| leaders made by the rig with class ids only | which units carry the record is decomp74-recheck's V run; here they get it through the real attach |

Cases (161): killer in Travincal (83) in one of seven states (needs; has qf1; has qf2; word 0x12 bit 0; has the Cube; has qf1 and the Cube; needs, then takes a Cube between the first and second death), alone with the record open or closed (14), or with a second player in one of those seven states on level 83, 75 (Act 3 town) or 40 (Act 2 town), record open (147); each ran three leader deaths. Output per death: drop code, copies, then the two flags. `tools/emu/pn3_run.sh`, about 20 s; two runs give the same sorted output (md5 equal, V run). Output kept in `tools/emu/council_rounds.expect` (via `tools/emu/pn3_expect.py`).

Findings in the rows (V run):

| Row family | game.exe |
|---|---|
| K needs, alone | death 1: qf1 x1 (flail done); death 2: box x1 (cube done); death 3: nothing |
| K has qf1 (or qf2, or word 0x12 bit 0), alone | NOTHING at all three deaths, flags stay 00 |
| K needs + S needs on 83 or 75 | qf1 x2, box x2 |
| K needs + S needs on 40 (Act 2) | qf1 x1, box x1 (S is not counted) |
| K needs + S has qf1 (83 or 75) | qf1 x1, box x2 (flail count 1, Cube count 2) |
| K has qf1 + S needs on 83 or 75 | qf1 x1, box x2 |
| K has qf1 + S has the Cube only (83 or 75) | qf1 x1 (for S), box x1 (for K) |

## 3. The d2d side (V run, fork branch `didle/council-rounds-pr`)

`tests/game/test_council_rounds.cpp` (fork commit `38ebaf64f` is the test alone on the unmodified base): real data (`D2_MPQ_DIR`, `D2_PATCH_INSTALLER`), a `World` per case with the killer on a Travincal level and an optional second player on level 83, 75 or 40 (`split_levels`, `on_level`); the three leaders (`kill.super` 26, 27, 29) die through the world's own kill hook `World::act3_kill`, and the test counts the `qf1` and `box` items on the ground and reads `temple.flail_dropped`, `temple.cube_dropped` after each death. Normal difficulty (the game's `FUN_00558110` is hooked in the oracle, and d2d's `carries` has its own difficulty rule for quest items, see `shared.cpp:681`).

| Run | Result |
|---|---|
| Before (the final test and rows on the unmodified base `953ef361b`) | `rows 161, mismatches 241` |
| After (branch tip `1c2249909`, pushed to the private remote only) | `rows 161, mismatches 0` |
| Mutant M1: recount only while the flail round is open (a snapshot) | 35 (the `needs>box` rows) |
| Mutant M2: players on the killer's level only | 57 |
| Mutant M3: flail round closes at the first death whoever needs one | 204 |

Data: [data/prnext3-before.txt](data/prnext3-before.txt), [data/prnext3-after.txt](data/prnext3-after.txt). The cases that matched before: alone and needing both (K needs, S none), a second player on level 83 with the same needs, a second player on level 40 (not counted on either side).

Mutants: the table above (V run). Regression: `ctest` of the whole fork build (865 tests, `D2_REQUIRE_DATA=1`): every library and rules test that was built passes; not run: the d2d application targets and `quests_act1..5`, `smoke_d2d` and the other app tests (`apps/d2d/ui.cpp` fails to compile under this host's GCC with `-Werror=array-bounds`, a file the diff does not touch), `test_d2s` (same build stop), and `test_mpq` aborts (a file the diff does not touch; cause not looked at: U).

## 4. Deviations

| id | game.exe | d2d (base `953ef361b`) | tag | differential |
|---|---|---|---|---|
| D1 | the flail round ends only if a flail dropped; with no needy player the flail branch repeats at every death and the Cube round never starts | `flail_dropped` at the first counted death regardless | V run both | yes, in the 161 rows, fixed in the branch |
| D2 | needs are counted over every player in the game by their OWN level's act (town and any Act 3 level count) | `each_player`: players on the killer's level only, and the killer's act for all | V run both | yes, fixed in the branch |
| D3 | the Cube need is recounted at the second death too (the recount stops only when both rounds are done) | base: also fresh at the second death (equal); my first fix took it once (wrong, caught by the `needs>box` rows) | V run both | yes, in the 161 rows |
| D4 | after the flail round, record 0x10's data `+0x1c += landed`, `+0x27 = 1` (`0x5bbcd0..0x5bbce7`) | not modelled; what reads those fields is not traced | V read; effect U | no |
| D5 | the last death's per-player share (`FUN_005bae20` through the same walk) runs for every player in the game and gives bit 14 to those not credited by the kill | `each_player`: players on the killer's level only (same shape as the Baal credit, PR #1041) | V read both; not run | buildable: same oracle, last-death callbacks (the rig logs `lastdeath_cb`), compare bits per player; not built here |
| D6 | the drop is `FUN_00559a30` at the dying unit's spot, `landed` counted | `loot.put` at the kill spot, always counted as landed | I | no |

## 5. Bot findings (described, not changed)

| B | Finding | File:line (read from decomp74-recheck, S; not re-read here) |
|---|---|---|
| B1 | The bot's Council step expects the Flail at the first leader's death. True for a hero who needs one; for a hero with Khalim's Will already done or holding a Flail or Will, game.exe drops nothing at any death (Q6), and a lost Cube is never given back by the Council | `internal/task/act3.go:175..187` (`councilNodes`), `internal/boss/act3.go` comment "the Flail drops at the first death" |
| B2 | A two-hero game: the second hero standing in the Act 3 town at the kill gets a Flail on the ground too in game.exe (and now in d2d with the branch); the bot only reads items near it | no code change implied |

## 6. Candidates that did not become the pick

| Candidate | Verdict |
|---|---|
| hirereader D1 (confirm box when a merc is owned) | Real by reading (`0x4b3660` calls FUN_004b3610 then FUN_004b2f50 with mode 5, V read), but the box's text, buttons and cancel path are not traced (U), d2d's list release is client UI with no test seam, and no differential at the real entry can count mismatches without building a box. Not provable cheaply; left as a decomposition lead. |
| hirereader D2, D3 | no gameplay effect / a drill, no deviation shown |
| decomp76 D3 (Baal's gold bound) | d2d's `store_range(low, high)` is `low + rand(high - low)` (`vendor.hpp:64`), the same inclusive-low, exclusive-high form the vendor port uses and which the comment "1500..2999" states; I did not run `FUN_004bc500`, so U, but nothing suggests a deviation. No candidate. |
| decomp74 D1 as the survey stated it | proven and widened here (this card) |
| 74-D2 (item on the cursor), 74-D3, 67-D2, 72-D2, 76-D2 | no visible effect or unreachable by a legal client (survey section 2); untouched |
| Gidbinn, Baal credit, Meshif boat | already posted (#1041, #1042, #1043) or dropped |

## 7. Mutants and how this could be wrong

How this could be wrong, for the independent reviewer:

- The oracle's `FUN_00558110` and the drop are hooks. If the real "carries" test has a difficulty or cursor rule that changes which players are counted, the rows do not show it; d2d's `carries` has such a rule (quest items by difficulty) and the test runs Normal to avoid it.
- The record constructor, `FUN_005bb550` and the attach are run, but the kind id at +0 and the open byte are set by hand (the factory and the quest activation are not run): a different activation order could change which rows are `open0`.
- Both sides see "Council deaths" only as three leader deaths; the orb monster (class 366) and a fourth death are not in the d2d test (the oracle's fourth death never reaches the slot).
- The multi-player rows rest on d2d's `split_levels` (`on_level`) modelling where each hero stands; a world where the hero is in the town while the killer is in Travincal is the case, but the lab has not shown that two real players can stand there.
- "Landed" is always true on both sides: a drop that fails to find a spot would keep the game's flail round open; not exercised.
- The d2d recount uses `each_in_game`, which acts as each player; if `act_as` has side effects on the quest bits read through `quests()`, the Khalim bit read per player is per actor, as the existing credit code does.

## 8. Drill recipe (nothing run here; fork verbs: docs/forkdbg.md, lab binary: docs/d2d-fork.md, docs/forkcheats.md)

| What | How | Expected |
|---|---|---|
| Needy hero, alone | `debug goto 83`, `debug mon list`, `debug mon set <leader id> life 1`, kill it, `dump items` on the ground; kill the next leader | death 1: one `qf1`; death 2: one `box` (a hero without a Cube) |
| Khalim done | give the hero the quest bit (a character that finished Khalim's Will in Normal), then the same | no drop at any of the three deaths (after the fix); before: a `box` at death 2 |
| Second hero in town | two lab clients, one in Kurast Docks (level 75, town), one at Travincal | two `qf1` on the ground at death 1 |

## 9. Matrix-cell proposals

- `docs/act3.md` row High Council: "the Flail round counts every player in Act 3 by their own level and ends only when a Flail dropped; the Cube round drops the Cubes counted at that recount and ends; a hero who has the Will done or holds a Flail or Will gets nothing (V run, prnext3)".
- decomp74 D1 tag: "V run both sides (prnext3)".

## 10. Shared-file lines for the merger

BACKLOG: prnext3: Council flail and cube rounds, game.exe vs d2d (local PR candidate, 241 of 483 checks differ before, 0 after)
INDEX: docs/research/prnext3-council-rounds-2026-12-11.md | the Council's flail/cube rounds, trace and differential
CHANGELOG: Research: the Council's flail and cube rounds counted per player by their own level in game.exe; d2d deviation proven with a differential (local branch, not posted).

## Update 2026-12-11 (card councilfix): reviewer changes applied

> The independent verifier ([../probes/council-rounds-verification-2026-12-11.md](../probes/council-rounds-verification-2026-12-11.md)) passed this with changes. Applied in the fork branch and in [the draft](../upstream/drafts/council-rounds.md): C1 landed flails close the flail round, C2 dead `Death` fields dropped and the "neither round" wording above corrected, C3-C5 in the draft. Fork branch `didle/council-rounds-pr2`.
