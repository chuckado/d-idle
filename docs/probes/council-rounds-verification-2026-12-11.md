# Verification: the Council rounds PR candidate (2026-12-11)

> status: current (card councilverify, docs only). Independent verification of prnext3 (#2887): trace `docs/research/prnext3-council-rounds-2026-12-11.md`, draft `docs/upstream/drafts/council-rounds.md` and oracle `tools/emu/pn3_council.py` on branch `agent/prnext3`, private fork branch `didle/council-rounds-pr` tip `1c2249909` (read only: nothing pushed or edited there). Method: docs/process/upstream-pr-standard.md, with the lessons of [gidbinn-pr-verification](gidbinn-pr-verification-2026-12-10.md) (FAILED: hand-attached state) and [gidbinn-guardian-verification](gidbinn-guardian-verification-2026-12-11.md).

Tags: **V read** disassembly or source read here, **V run** run here, **I** inferred, **U** unverified.

## Verdict: PASS WITH CHANGES

The claim holds. I rebuilt the oracle without any of the hand-set state the author listed: the record now comes from the game's own factory and first-join path, it is closed by the game's own closer, the carry test and the superunique test run natively, and the entry is still `FUN_00543a30`. That oracle gives **the same 161 rows** as the committed expect file (sorted md5 equal). A further 1029 three-player rows and the cursor branch match the rule the patch implements. On a fresh build of the fork, the d2d before/after/mutant numbers match the author's (section 4). Two changes are needed before posting, plus three small text fixes (section 6). The one that matters: d2d's `Loot::put` already reports "no room". The patch ignores that return value, so it sets the flail flag whether or not a flail landed. game.exe sets the flag only on a landed drop.

## 1. Attack (1): the carry test and the drop (V read, V run)

| Point | Evidence | Tag |
|---|---|---|
| `FUN_00558110` (the carry test) first checks the cursor item (`FUN_0063c1e0`, inventory +0x20). Then it walks the item list (`+0xc`, next item at item data `+0x64` via `FUN_0063dfa0`), skips items whose item data `+0x45` is 1 (`0x558194..0x55819b`), and for quest items (`Items +0x12a`, list items also need `+0x12b`) requires `game difficulty <= stat 0x164` | `0x558110..0x5581f5` | V read |
| d2d's `World::carries` (`shared.cpp:681`) has the same cursor-then-items order and the same difficulty rule. It has no `+0x45 == 1` skip; that byte's meaning is not traced (U). It is a pre-existing difference that the patch does not touch | fork `components/game/world/quests/shared.cpp:681..694` | V read; U for `+0x45` |
| I removed the rig's hook on `0x558110`, gave each player a real inventory (header `0x1020304`, items of the real item classes), and re-ran: same 161 rows. The extra state `cursor-flail` (a Flail in hand) counts exactly as a held Flail, in 64 rows, as d2d's `player.held` does | `data/councilverify/oracle-open.txt` | V run |
| The flail drop `FUN_00559a30` is called with `7`; the result is counted (`0x5bbcad..0x5bbcb1`), and `+0xd = 1` only if count > 0. The Cube drop is called with `2` and its result is **ignored** (`0x5bbd23`); `+0xe = 1` is set before any drop | `0x5bbc96..0x5bbd34` | V read |
| With the drop answering "not landed", game.exe drops `qf1` again at deaths 2 and 3 with flags `00`; with two needy players, it drops 2 each time | `cv_council.py --mode noland` | V run |

## 2. Attack (2): the record's kind and open bytes are now derived (V read, V run)

| Point | Evidence | Tag |
|---|---|---|
| The record factory `FUN_00545d80` walks the quest table at `0x731510` (0x18-byte rows; the row for `0x5bbeb0` is `{fn, act 2, 0x64, 0, kind 0x13, word 0x15}`). It writes `+0 = kind`, `+9 = 1`, `+0xa = +0xb = 0`, `+8 = act`, then calls the constructor. The constructor sets `+0xa = 1` and never writes `+9` | `0x545da5..0x545e2b`, `0x5bbeb0..0x5bbf7f` | V read |
| The only writes of `+9 = 0` in the quest engine are by the closer `FUN_00544410`, which clears `+9`, `+0xa` and `+0xb`. Its only caller is the first-join path `FUN_00546270` (`0x54631e`). That path runs once (list `+8` still 0), and closes a record when the first player's word for the record (0x15 for 0x13) has bit 0 or bit 15 set. It also sets list `+8 = 1`, which the slot's last-death call `FUN_00544720` asserts on | `0x546285..0x54633e`, `0x544410..0x544460`, `0x544720` | V read |
| A closed record has `+0xa = 0`. The death dispatcher `FUN_005439a0` calls a record's slot only if `+0xa == 1` or a force byte is set. `FUN_00543a30` sets that byte for a superunique (`FUN_005a0180`, monster data flag 2) whose SuperUniques row `+8` maps through `0x543b68` to arm 0. Rows 26, 27 and 29 (the three leaders) do; row 28 does not | `0x543ab5..0x543b0e`, `0x5439c5..0x5439e0` | V read |
| So the oracle's `open0` rows (`+9 = 0` with `+0xa = 1`, the hand-set state) reach the slot by a different route from the real game (`+0xa = 0` plus force byte), with the same outcome. Rig note: the d62 rig answers `FUN_005a0180` with 0 and pops 2 arguments for `FUN_005531c0`, which ends `ret 4`. Neither was on the death path the rows use; my rig fixed both | | V read |
| Re-run: records from the real factory (kind read back `0x13`, `+9 = 1`), the real first-join `FUN_00546270` (client packet sends recorded), the real closer for the closed family, the real superunique test with monster data `+0x16 = 2`, `+0x26 = 26/27/29`. Result: 154 open rows plus 7 closed rows, **identical** to `council_rounds.expect` (sorted md5 `85a07c8e...` on both) | `data/councilverify/oracle-open.txt`, `oracle-closed.txt` | V run |
| Without the real superunique test, the really closed record drops nothing (the slot is not called). So `force` is load-bearing for the closed rows, and the reason they match is now traced, not assumed | `CV_SU=0 --mode closed` | V run |

Inputs that remain hand-set: the players' quest words, room and level (these are the case inputs), the drop result (section 1), pool allocator, memset, state sender, quest getter, packet sends (infrastructure).

## 3. Attack (3): the multi-player model (V read, I)

- game.exe: the walk `FUN_005537d0` with `edx = 0` iterates game `+0x1120` (every player unit in the game, chained by `+0xe4`). The callback counts a player only if they have a room and a level (`0x620bb0`, `0x61a1b0`) and `FUN_006427f0(level)` returns 2 (act-start table `0x6eb2f0`). V read.
- d2d: `World::each_in_game` visits `players` and `elsewhere` (in LAN split-level mode, the players of other levels during a turn) and passes `level_act` of each player's own `on_level`. Local one-screen co-op has a single level, so everyone gets the shared level's act. That is the same set and the same act source as game.exe. V read (`world.hpp:387..417`).
- The test does not use `swap_to`. Both heroes sit in `players` and `elsewhere` stays empty; the right count comes from `each_in_game` not filtering on `here()`. Real split turns put the other-level player in `elsewhere`, which visits identically. I (read; not run through `swap_to`).
- Edge (low, not run): game.exe skips a player with no room (in transit); d2d falls back to the current level for a player with no `on_level`. Not reachable in the test; U in play.
- Three players (game side): 343 state triples x 3 level pairs (Act 3 town + Act 2 town, Act 3 town + Durance 2 (level 101), Travincal + Act 3 town) = **1029 rows, 0 mismatches** against the per-player rule the patch encodes (`rule.py.txt`). d2d was not run with three players (its test takes two). V run (game), I (d2d).

## 4. Attack (5): re-run both sides

Game side: the author's oracle as is (`pn3_run.sh`, 13 s) reproduces the committed expect file (sorted, identical). V run. My derived-state oracle: section 2.

d2d side: a fresh `git archive` of `1c2249909` on the worker host, configured Release with tests, building only `test_council_rounds`, `test_temple_log`, `test_council_a1` and `test_council_s1` at nice 19. Only `act3.cpp` and `quests_act3.hpp` were swapped per variant. `D2_REQUIRE_DATA=1` with the real data.

| Variant | Result (161 rows, 483 checks) | Author's number |
|---|---|---|
| after (tip `1c2249909`) | **0** mismatches (run twice, before and after the mutants) | 0 |
| before (parent `953ef361b` act3.cpp + quests_act3.hpp, the tip's test) | **241** | 241 |
| M1 recount only while the flail round is open (snapshot) | 35 | 35 |
| M2 `each_player` with the killer's act (killer's level only) | 57 | 57 |
| M3 flail round ends at the first death | 204 | 204 |
| M4 (mine) every player in the game, but the killer's act for all | 57 | - |
| M5 (mine) Khalim's Will bit ignored | 81 (e.g. `khalim` alone: d2d `qf1`/`box`, game nothing) | - |
| `test_temple_log`, `test_council_a1`, `test_council_s1` on the tip | pass | - |

All V run. M4 shows the per-player act matters on its own: the Act 3 town (75) and Act 2 town (40) rows catch it. Each claimed sub-rule (per-player act, whole-game walk, recount until both rounds are done, landed-gated close, Khalim bit) is pinned by rows that fail when it is broken.

## 5. Attack (7): single-player and adjacent behaviour (V run, V read)

- The common single-player case (a hero who needs both: `needs - 0 *`, plus `box`, `needs>box`) has the same rows before and after: flail at death 1, Cube at death 2 (or none held), nothing at 3. V run (the rows matched on the parent).
- Single player, changed on purpose: a hero with Khalim's Will done, or holding the Flail or the Will (`flail`, `will`, `khalim`, `flail+box` alone). The parent dropped a Cube at death 2 if they had none; the patch drops nothing at any death, as game.exe does. Small, real, and in the claim. The PR text should say plainly that this is a single-player change too (section 6, C3).
- Council death countdown and last-death credit: `council_died` still decrements and ends the record as before. `test_temple_log` passes; so do `test_council_a1` and `test_council_s1`. V run.
- `flail_dropped` / `cube_dropped` have no other readers in the tree and are not saved, so the flag staying 0 for a non-needy hero has no other effect. V read (grep).
- The credit loop still uses `each_player` and the killer's `in_act3` (D5): unchanged, out of scope, already listed in the draft.

## 6. Changes required before posting

| # | Rank | Change | Why |
|---|---|---|---|
| C1 | high | In `act3.cpp`, count the flails that landed: `int landed = 0; for (...) landed += loot.put({ .code = K::kFlailCode }, ...);` then `if (death.flail_round) temple.flail_dropped = landed > 0;` (or pass `landed` into the rules). Leave `council_died`'s line as `flails_wanted > 0` only as the provisional value, or move it. Cubes stay unchecked (game ignores the Cube drop's result, `0x5bbd23`) | `Loot::put` returns false when `find_landing` finds no room (`loot.hpp:106..112`), and game.exe keeps the flail round open on zero landed (`0x5bbcc3`, V run with `noland`). The draft's limit "always lands on both sides" is false for d2d; with C1 it becomes "modelled on both sides, not exercised by the rows" |
| C2 | medium | Drop the now-unused `Death::flail_round` and `cube_round` (or use `flail_round` for C1 as above). Replace the research doc's "recounts, while neither round is done" (section 0.2) and the fix commit's body ("120 rows", "while neither round is done") with "until both rounds are done" and 161 rows; squash or reword the five commits | Dead outputs draw review bots; the wrong phrase is the snapshot reading that the `needs>box` rows disproved (Q5) |
| C3 | medium | In the PR text, say that a lone hero who already has the Flail, the Will or Khalim's Will done now gets no Cube from the Council (game behaviour). Say the oracle's record comes from the game's own factory, first-join and closer, and that closed records reach the slot through the superunique force byte (section 2). Replace the "set by hand" limit | Honest scope; the hand-set limit is resolved |
| C4 | low | The draft's status line names the fork branch and "private fork remote". Keep it out of the PR body (it is the local header only) | public text |
| C5 | low | Say in the PR that the d2d application targets were not built (`apps/d2d/ui.cpp` fails to compile with GCC `-Werror=array-bounds` on this host, a file the diff does not touch). This means the app-level tests (`smoke_d2d`, `quests_act1..5`) did not run against the patch; the touched code is library code that the test exercises through `World::act3_kill` | V/U honesty |

## 7. Minimal, one topic, review-proof

- Diff: `act3.cpp` (+12/-4), `quests_act3.hpp` (+17/-7), test, expect file, one CMake line. One topic (the two rounds' counting and closing). V read.
- No private paths, hostnames or names in the diff, the test or the expect file (grep). Commits are authored with the owner's noreply identity, trailer `Agent: Claude Code`. V read.
- Reproduction: the test needs the MPQ data; without it the test skips, and with `D2_REQUIRE_DATA=1` it fails, as the draft says. The oracle script is not in the PR tree, so a reviewer cannot regenerate the expect file without our rig (state it; it is the same arrangement as the earlier PRs).

## 8. Reproduce

```sh
# game side (agent/prnext3 tree): the author's oracle
tools/emu/pn3_run.sh > out.txt; python3 tools/emu/pn3_expect.py out.txt | sort | md5sum
# game side, derived state (this doc's script)
PN3_TOOLS=tools/emu CV_JOIN=1 CV_SU=1 $PY docs/probes/data/councilverify/cv_council.py.txt --exe $GAMEEXE --mode all|closed|noland|three
python3 docs/probes/data/councilverify/rule.py.txt three.txt     # rows 1029 mismatch 0
# d2d side: build test_council_rounds, swap act3.cpp / quests_act3.hpp per variant, run with D2_REQUIRE_DATA=1
```

Nothing was posted upstream. No game was run.
