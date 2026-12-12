# Re-verification: the Council rounds PR candidate, r2 (2026-12-11)

> status: current (card councilverify2, docs only). Independent re-verification of the Council rounds PR candidate AFTER the councilfix changes: draft r2 `docs/upstream/drafts/council-rounds.md`, private fork branch `didle/council-rounds-pr2` tip `874a1cc0d` (two commits on upstream `953ef361b`; read only, nothing pushed or edited), expect file of 211 rows. The first verification ([council-rounds-verification-2026-12-11.md](council-rounds-verification-2026-12-11.md), PASS WITH CHANGES on r1 `1c2249909`) stands; this doc does not replace it. Method: docs/process/upstream-pr-standard.md and the Gidbinn lesson ([gidbinn-pr-verification](gidbinn-pr-verification-2026-12-10.md): no hand-attached state).

Tags: **V read** disassembly or source read here, **V run** run here, **I** inferred, **U** unverified.

Brief note: the brief named the output `council-rounds-verification-2026-12-11.md`, but that file already exists on main (card councilverify, merged) and the candidate moved on to r2 (card councilfix). This doc verifies r2 under a new name instead of overwriting the first verdict.

## Verdict: PASS WITH CHANGES (text only; the code may be posted as is)

The r2 claim holds on both sides. Run from the real entry with the record's state derived from the game's own path, the oracle gives exactly the branch's 211 expect rows. A fresh build of `874a1cc0d` gives 0 mismatches, the parent with the test gives 353, and r1 (flail round closed whether or not a flail landed) gives 9: the three `noland` rows, three deaths each. Those are the draft's numbers. The C1 change is right: game.exe's drop returns 0 exactly when its spot search finds no room, and d2d's `Loot::put` returns false on the same condition. What remains is text: the draft's mutant numbers are stale (161-row runs; fresh 211-row numbers below), and four low-rank wording and cleanliness points (section 6). No blocker, no high.

## 1. Attack (1): carry test and drop are the game's own path (V run, V read)

| Point | Evidence | Tag |
|---|---|---|
| Oracle used: `tools/emu/cf_council.py` (councilverify's derived-state rig) with `CV_JOIN=1 CV_SU=1`, modes `all`, `closed`, `noland`. The carry test `FUN_00558110` is unhooked and runs over a real inventory (cursor branch included: state `cursor-flail`). The entry is `FUN_00543a30` per leader | `data/councilverify2/oracle-*.txt` | V run (the worker host, nice 19) |
| Converted to the expect format and compared, sorted, with `tools/emu/council_rounds.expect` on `didle/council-rounds-pr2`: **211 of 211 identical**. The only textual difference was my own conversion of the `noland` second-player field, which the expect file writes as `None` | diff of the sorted files: empty after that fix | V run |
| The drop `FUN_00559a30` stays a recorded call in the oracle (answer 1, or 0 in `noland`). Read here: with the unit's drop code set (`+0xb8`, the slot writes `qf1 `/`box `), it looks the code up (`0x633680`), asks the spot search `FUN_00555da0` from the unit's position (`0x559c0c`), returns **0 when there is no spot** (`0x559c19 -> 0x559cc5 xor eax,eax`), and otherwise returns `FUN_00558d90`'s result, the made item (`0x559c96`) | `0x559a30..0x559cd7` | V read |
| d2d's `Loot::put` returns false, making nothing, when `find_landing` finds no room (`loot.hpp:106..112`; its comment cites the same `FUN_00555da0`). Same condition | fork `components/game/items/loot.hpp` | V read |
| Not modelled on either side: `FUN_00558d90` itself failing to make the item after a spot was found. Not reachable for a valid quest code by reading; not run | | U (low) |

## 2. Attack (2): the record's kind and open bytes (V run)

The record comes from the factory `FUN_00545d80` (every record of the quest table; kind read back `0x13`, `factory_open 1` in all 208 non-`noland` rows). The first join `FUN_00546270` runs, and for the closed family the game's closer `FUN_00544410` runs: all 8 closed rows end with `a0` (+0xa cleared, the record really closed) and still match. They reach the slot through the superunique force byte (`FUN_005a0180` real, monster data superunique ids 26, 27, 29). Nothing about the record is hand-set. This repeats councilverify's section 2 on the 211-row set; I did not re-derive the force-byte reading, I re-ran it.

## 3. Attack (3): co-op model (V read; d2d two players V run, three players I)

- game.exe: the callback `LAB_005bb7b0` (read here, `0x5bb7b0..0x5bb84b`) counts a player for the flail when room, level, act 2 (`FUN_006427f0`), record 0x13 present, word 0x12 bit 0 clear (`0x65c310`, by game difficulty `+0x6d`), no `qf1`, no `qf2`. It counts for the Cube when act 2 and no `box`, **including** heroes who have Khalim's Will done or hold a Flail (the `jne 0x5bb830` jumps to the Cube test). d2d's `wants_cube(act == 2, carries(box))` is the same.
- d2d: `each_in_game` (`world.hpp:407..417`) is an existing upstream helper that the party-credit code already uses (`world.hpp:442..477`). It acts as each player in `players` and `elsewhere` and passes `level_act` of the player's own `on_level` under `split_levels`. The patch adds no new walk. `KhalimQuest::kQuest` is `0x12`, the game's word. V read.
- The test puts both heroes in `players` (no `swap_to`), so `elsewhere` is not exercised by a row (same as councilverify). Three players in d2d: not run (I).

## 4. Attack (4): "landed" (V read, V run)

See section 1: game.exe's "landed" is "the spot search found room and the item was made". r2 counts `loot.put`'s true answers and sets `flail_dropped = landed > 0` (`act3.cpp:198..200`). The Cube loop ignores the result, as the game does at `0x5bbd23` (no `test eax` after the call; `+0xe = 1` is written at `0x5bbcf3`, before the loop). The `noland` rows pin the flail side: r1 fails exactly those 9 checks. **No row pins the Cube side.** Mutant M6 (the Cube round stays open when no Cube landed) gives 0 mismatches. So "the Cube result is ignored" rests on the disassembly alone (V read, not differential). Low rank (section 6, R4).

## 5. Attack (5): both sides re-run

Game side: section 1 (211 rows, V run).

d2d side: `git archive` of `874a1cc0d` on the worker host, configured Release with tests (apps configured, not built), building `test_council_rounds`, `test_temple_log`, `test_council_a1`, `test_council_s1` at nice 19. Per variant only `act3.cpp` and `quests_act3.hpp` were swapped. `D2_REQUIRE_DATA=1` with the real MPQs and the 1.14d patch installer. V run.

| Variant | mismatching death checks (211 rows, 633 checks) | draft says |
|---|---|---|
| r2 tip `874a1cc0d` | **0** (run three times: first, after the mutants, after M3) | 0 |
| parent `953ef361b` sources plus the test | **353** | 353 |
| r1 `1c2249909` sources (landed ignored) | **9** (the 3 `noland` rows x 3 deaths) | 9 |
| M1 recount only while the flail round is open | 40 | 35 (161 rows) |
| M2 `each_player`, killer's act (killer's level only) | 69 | 57 (161 rows) |
| M3 flail round closes at the first death whoever needs one | 309 | 204 (161 rows) |
| M4 every player in the game, killer's act for all | 69 | 57 (161 rows) |
| M5 Khalim's Will bit ignored | 96 | - |
| M6 Cube round also gated on a landed Cube | **0** (not pinned, section 4) | - |
| M7 a held Flail ignored (only the Will counts) | 252 | - |
| `test_temple_log`, `test_council_a1`, `test_council_s1` on the tip | pass | pass |

Diff lines: `data/councilverify2/d2d-*.txt`. Each claimed sub-rule fails rows when broken, except the Cube-landed rule (M6).

## 6. Attack (6) and (7): diff, wording, single player

Single player (V run, from `d2d-before.txt`): a lone hero who needs both (`needs`, `box`, `needs>box`, open and closed) has identical rows before and after. The rows that change alone are `flail`, `will`, `khalim`, `cursor-flail` (before: a Cube at death 2; after: nothing, as in game.exe) and `flail+box` (flags only, no item either way). The draft's "What changes" says this plainly (C3 applied).

Diff: `act3.cpp` (+14/-4), `quests_act3.hpp` (+17/-7), test, expect file, one CMake line; one topic. Upstream's own `tools/pr_guard.py 953ef361b HEAD` on the tip: `0 FAIL, 0 WARN` (V run, in a temporary detached worktree of the fork checkout, removed after; no branch or ref touched). No private path, host or name in the diff or in the draft's PR body (grep). Commits authored under the owner's noreply identity with `Agent: Claude Code`. V read.

| # | Rank | Change | Why |
|---|---|---|---|
| R1 | medium | Replace the draft's four "earlier run" mutant rows with the 211-row numbers of section 5 (M1 40, M2 69, M3 309, M4 69) and add M5 96 / M7 252 if wanted | the table mixes 161-row and 211-row runs; a reviewer re-running the mutants gets other numbers |
| R2 | low | `council_died` writes a provisional `flail_dropped = flails_wanted > 0` that `act3_kill` always overwrites. Either let `council_died` leave the flag alone in the flail branch (the caller sets it from `landed`) or pass `landed` in. Same behaviour, one writer | two writers of one flag is the kind of thing review bots flag; the "provisional" comment explains it but the rules layer then lies when called alone (`test_temple_log` calls it alone) |
| R3 | low | The PR body says "V run, the worker host": say "run under the emulator and on a Linux build" (the reader does not know our host role). The test's header comment lists six states (missing `needs>box`, `cursor-flail`) and names only the constructor, maker call and attach, not the factory, first join and closer the expect file now comes from. The fix commit body: "whoever needed one or whether a flail landed" reads badly; "whether anyone needed one and whether one landed" | accuracy of public text |
| R4 | low | Say in Limits that the Cube round ignoring its drop's result is read from the code (`0x5bbd23`) and not pinned by a row (a `noland` row for a hero holding a Flail and needing a Cube, with only the Cube landing blocked, would pin it; optional) | honest V/U split |
| R5 | low | Update the draft's status line after this doc merges: "re-verification of the C1 change requested" becomes a pointer here | bookkeeping (local header only) |

## 7. Reproduce

```sh
# game side (main tree): derived-state oracle, then compare with the branch's expect file
. $D2_EMU_DIR/env.sh; export D62_EMU=$EMU PN3_TOOLS=tools/emu PYTHONPATH=tools/emu CV_JOIN=1 CV_SU=1
for m in all closed noland; do nice -n 19 $PY tools/emu/cf_council.py --exe $GAMEEXE --mode $m > $m.txt; done
# rows: cut -d' ' -f1-7 all.txt closed.txt; noland: fields 1-6; sort and diff against council_rounds.expect
# d2d side: build test_council_rounds from the branch tip; swap act3.cpp / quests_act3.hpp per variant
D2_REQUIRE_DATA=1 build/tests/test_council_rounds tools/emu/council_rounds.expect   # rows 211, mismatches 0
```

Nothing was posted upstream; the fork branch was only read. No game was run.
