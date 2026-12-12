# prnext: Meshif's boat lands the hero at the wrong spot of Lut Gholein (2026-12-10)

> status: current (card 52500, docs plus the private fork branch `didle/meshif-arrival-pr`, pushed to the private remote the same day; nothing posted, nothing pushed to GitHub). The Meshif landing is a PR candidate by the owner's standard (differential from the real entry, mismatches before 8 of 24, after 0); the independent verification (probe `docs/probes/meshif-pr-verification-2026-12-10.md` on branch agent/meshverify) passed with three changes, applied in the update section at the end (card meshfix, task 53102: real act-change arm in the oracle, 48 rows, fork commits re-authored as `57163836d` and `183fa8313`); lines below that name `9d05d5a75`, `3cbed021d`, 8 of 24 or the same-act arm are the r1 state. Picked from [next-upstream-prs-2026-12-10.md](next-upstream-prs-2026-12-10.md) row 67-D4 (decomp67 D4); the other rows were skipped for the reasons in section 1.

Tags: V read (disassembly), V run (game.exe's own code in the emulator, or d2d's own code run), I inferred, U unverified.

## 0. Answer

Meshif's boat (Act 3 Kurast Docks back to Lut Gholein) asks game.exe for spawn index 5 of level 40; d2d lands the hero on the start of group 0 (index 0), Warriv's caravan landing. In Lut Gholein index 0 is the south gate (tile 30,40) and index 5 is the harbour (tile 41,11), so the hero arrives about 30 tiles from where the game puts him. On 8 seeds the real entry gives (208,58) subtiles from the level origin in game.exe and (153,203) in d2d; with a 3-line fix in `commands.cpp` all 24 rows (8 seeds x 3 hop NPCs) are equal. Verdict: PR candidate, awaiting the independent verifier. Draft: [../upstream/drafts/meshif-boat-landing.md](../upstream/drafts/meshif-boat-landing.md).

## 1. Why this one (candidates skipped)

| Row | Decision |
|---|---|
| Baal credit (#1041), Fire Hit (#1034), Gidbinn 78-D1 | already posted or dropped (brief) |
| 78-D2 Gidbinn pack size | Gidbinn, excluded by the brief |
| 76-D3 Baal gold bound | same quest block as #1041, d2d side not run, not a new topic |
| 74-D1 Council flail round | the oracle (`d74_orb.py`) hand-binds record 0x13 on every unit; decomp78-correction names it "needs recheck"; the rule needs a bind via `FUN_005b1cf0` first. Not tried |
| 67-D2 range box | unreachable for a legal client; the decomp itself says "not a PR" |
| 66-D1, 68-D1, 72-D1, 69-D5 | no d2d-side runner or no effect shown |
| **67-D4 Meshif A3 landing** | game side already V run in decomp67, d2d side one line, the d2d spawn list is one of the two things the differential needs and it exists: chosen |

## 2. Questions

### Q1. What does game.exe ask for when Meshif A3's travel packet arrives? (V read, V run)

- V read, `FUN_00579d60` (0x57a743..0x57a756): `cmp eax, 0x108 / jne` then `push 5 / push 0x28 / jmp 0x57a7d2`, which is `call FUN_0054b830` with the level (stack arg 0) 0x28 = 40 and the spawn index (stack arg 1) 5. The Warriv A1 arm (0x57a672..0x57a67a) pushes `0 / 0x28`; the Warriv A2 arm (0x57a6c5) pushes `5 / 1`.
- V read, `FUN_0054b830` (0x54b83c..0x54b8f8): the level's act is compared with the unit's current level's act; different acts (Kurast Docks, act 3, to Lut Gholein, act 2) go to `FUN_0053aec0` with the index as its second stack argument (0x54b901..0x54b90b).
- V read, `FUN_0053aec0`: same act: `FUN_0061b060(act struct, level, index, &a, &b, size)` at 0x53af7d, then `FUN_00554ea0` with the two outputs; a different act: `FUN_00537340` + `FUN_0053acc0`, which calls `FUN_0061b060` with the same index (0x53ad84..0x53ad87).
- V run: `tools/emu/pn_meshif.py 264 40 <seeds>` runs the real dispatcher `FUN_0054d750` with the 13-byte 0x38 packet; a passive code hook on the first instruction of `FUN_0054b830`, `FUN_0053aec0` and `FUN_0061b060` prints their stack arguments: `(40, 5)`, `(40, 5)`, `(act, 40, 5)` for class 264 on seeds 1, 2, 3, 5 (7, 11, 23, 82 in the committed expect file). Controls: class 155 gives index 0 and class 175 gives (1, 5), as decomp67.

### Q2. Which tile is index 5 in Lut Gholein, and what is index 0? (V run, D-adjacent)

`tools/emu/pn_spawns.py 40 <seeds>` brings every room of game.exe's DRLG level 40 up (`FUN_0061b730`) and prints the spawn list (inline from level +0x2c, 12-byte `{x, y, index}`, count +0x1d8; the filling code at 0x667d09 maps DS1 special 30 + n to index n and 31 + n to 5 + n, V read, matching `docs/research/re/town-start.md` of the fork). Seeds 1, 2, 3 print the same five entries: index 10 (33,9), 11 (35,10), **5 (41,11)**, 11 (32,13), **0 (30,40)** (tiles from the level origin). One entry per group, so `FUN_0066ac40`'s random pick among a group has nothing to pick (V run, 3 seeds; the preset is fixed, so I expect all seeds equal: I).

### Q3. Where does the hero end up in game.exe, from the real entry? (V run)

`FUN_0061b060` runs natively on the DRLG level (spawn tile to subtile `*5+3`, then `FUN_0064e7b0` size 2, mask 0x1c09 on the real room collision), and `FUN_00554ea0`'s arguments are recorded: Meshif A3 (class 264): (208, 58) subtiles from the level origin on all 8 seeds, which is tile (41,11) + 3 subtiles. Warriv A1 (155): (153, 203) = tile (30,40). Warriv A2 (175, level 1): the camp's index 5, (63,93) or (153,68) by seed (the camp has two variants). `docs/research/data/pn-act-hop-expect.txt` holds the 24 rows.

### Q4. What does d2d do? (V read, V run)

- V read, `components/game/world/commands.cpp` (before the fix, in the fork's `didle/meshif-arrival-pr` parent = upstream `953ef361b`): the `kMeshifAct3` arm called `arrive(lut, lut->start.first, lut->start.second, ...)`. `Level::start` is the first spawn special of group 0..4 (`gamedata.cpp:1645..1651`), i.e. Warriv's landing. The Warriv A2 arm four lines below already uses `camp.spawn_at[5]`, falling back to `camp.start`.
- V run: `test_act_hop_landing` (fork, `tests/game/`) runs the real `World::deal(cmd::Caravan{npc})` from the level's real NPC (Kurast Docks' Meshif for class 264, Lut Gholein's Warriv for 175, the camp's Warriv for 155) on a `World` built from the real MPQs and the 1.14d patch for each seed, and prints the hero's subtile. Before the fix: `class 264 seed N: game.exe 208,58  d2d arrived 153,203  DIFFERS` for all 8 seeds, classes 155 and 175 equal on all 16, `mismatches 8 of 24`. After the fix (fork commit `3cbed021d`): `mismatches 0 of 24`.

## 3. Deviation list

| id | rule in game.exe | rule in d2d | tag | differential |
|---|---|---|---|---|
| D1 | Meshif A3: spawn index 5 of Lut Gholein (the harbour tile 41,11) | index 0's spot (south gate, tile 30,40) | V read (0x57a743..0x57a756), V run (8 seeds, 24 rows) | yes, built: `tools/emu/pn_meshif.py` (tools/emu of the fork: `act_hop_landing.py`) and `test_act_hop_landing` |
| D2 (lead) | `FUN_00579d60` class 0x208 (520) asks level 0x67 (103) index 5; class 0x16f (367) asks level 0x6d (109) index 0 | not read in d2d | V read of the two pushes (0x57a7ce, 0x57a780); d2d side U | would extend the same oracle: `pn_meshif.py 520 103 ..` and `367 109 ..`; whether d2d implements those two hops (act 4 to 5) is not looked at |

## 4. Bot findings

None. The bot's act-hop leg does not choose the landing; it clicks the NPC row and the game decides. A bot that walks after landing in Lut Gholein from the boat starts 30 tiles north of where it would start after the caravan; a bot navigation that assumed the south-gate start for the return trip would be wrong for both game.exe and fixed d2d (U: I did not search `internal/` for such an assumption; a grep for "Meshif" and the landing spot is the first step for whoever picks it up).

## 5. PR candidate

Yes: branch `didle/meshif-arrival-pr` on the private fork remote, parent upstream `953ef361b`, two commits: oracle and test `9d05d5a75`, claim `3cbed021d`. Draft: `docs/upstream/drafts/meshif-boat-landing.md`. Not posted; the independent verification must come first.

## 6. How this could be wrong (what the verifier attacks first)

1. **Stubs in the oracle** (all listed in `pn_meshif.py`'s header): the player's room and level (`FUN_00620bb0`, `FUN_0061a1b0`, level fixed to Kurast Docks), the player-data lookup `FUN_005531c0` (a block whose +0x1ac byte is the destination's act), so `FUN_0053aec0` takes the same-act arm; the act-change arm `FUN_0053acc0` is **not run**, only read (`0x53ad84..0x53ad87` pushes `[ebp+0xc]`, the same index, before `FUN_0061b060`). If a reader finds that the act-change arm changes the index or the level before calling `FUN_0061b060`, D1 falls. Attack: run that arm with a real second act.
2. **Hand-set state.** The quest words are all 0xff (Meshif A3 has no gate, V run in decomp67, so no state is needed); the oracle's world has no hero in a real Act 3 level, only a fake unit with a path; the d2d test sets `AndyQuest` bit 0 for the Warriv A1 control only. The landing does not read any of it (V read), but the verifier should rerun Meshif with random words.
3. **What "lands" means.** The oracle compares the arguments of `FUN_00554ea0` (the free subtile from `FUN_0061b060`); d2d's player position after `arrive`'s two `nearest_free` calls. Equal on all rows because (208,58) and (153,203) are free subtiles in both; a landing on a blocked subtile would add the nearest-free question (the warp-arrival PR's subject), not tested here.
4. **Level built the same way?** game.exe's level is DRLG with every room up, unpopulated; d2d's is its generated Lut Gholein for the same seed. The spawn entries are the same on 3 seeds in game.exe (Q2) and the d2d result equals them on 8 (U for other seeds).
5. **Is Meshif's class really 264 in Kurast Docks?** V read: the `cmp eax, 0x108` arm and d2d's `kMeshifAct3 = 264` and the NPC found by `hc_idx` in the real Kurast Docks level (the test fails if absent).
6. **Not run:** the live game (U), a two-player party (the landing is the mover's own), difficulty (no use in the path).

## 7. Drill recipe (lab only, not run here)

1. `debug act 3`, take Meshif's "sail west" in Kurast Docks (`menu` row 0xd39) and `dump player`: expect tile about (41,11) of Lut Gholein (the harbour), not (30,40). Compare with Warriv's caravan from the camp: expect about (30,40).
2. `debug presets` of level 40 to see the index 5 entry.

## 8. Matrix and doc cells (proposed text)

- `docs/research/decomp67-act-hop-2026-12-10.md` row D4: "V run (prnext): d2d landed at index 0's spot; fixed in the private fork `didle/meshif-arrival-pr` 3cbed021d, PR candidate pending verification (docs/research/pn-meshif-boat-landing-2026-12-10.md)."
- `docs/research/next-upstream-prs-2026-12-10.md` row 67-D4: verdict "PR candidate drafted (pn-meshif...)".

## 9. Run log

- `tools/emu/run-on-worker.sh pn_spawns.py 40 1 2 3` (6 s each run): Q2.
- `tools/emu/run-on-worker.sh pn_meshif.py 264 40 1 2 3 5`, `175 1 ...`, `155 40 ...` then the 8-seed expect file (about 1 min per class).
- Fork: `build-meshifarr.sh` (a Release clang build on the worker host), `test_act_hop_landing docs/research/data/pn-act-hop-expect.txt`: before `mismatches 8 of 24`, after `0 of 24`; `test_quest_log_sends_act2`, `test_quest_item_event`, `test_golden_bird_log` still pass; `tools/pr_guard.py upstream/main HEAD`: 0 FAIL, 0 WARN.

## Glossary proposal (not edited)

"Spawn index": the number 0..13 a travel call passes to `FUN_0061b060`; DS1 specials 30 + n give n, 31 + n give 5 + n, 32 gives 10, 33 gives 11; 0 means any of 0..4, 5 any of 5..9.


## Update r2 (card meshfix, task 53102): the verifier's required changes

- **Oracle arm (V run).** F1 of the verification was right: with the player standing in Kurast Docks (act index 2) the hop to act index 1 takes the act-change arm (`FUN_0053aec0` to `FUN_0053acc0`), not the same-act arm r1 forced. The fork's `tools/emu/act_hop_landing.py` is now the reviewer's `mv_actarm.py` shape: `FUN_005531c0` and `FUN_006221a0` run natively, the client block's `+0x1ac` is the source level's act, the unit's room link `FUN_00650be0` is recorded and its second call is the landing; usage `CLASS SRCLEVEL DESTLEVEL SEEDS` (`264 75 40`, `175 40 1`, `155 1 40`). Same script in this repo as `tools/emu/mf_act_hop_landing.py`. It reproduced the 24 committed rows byte for byte (diff empty) and adds the 8 seeds 4, 9, 13, 42, 100, 777, 31337, 65535: 48 rows, [data/mf-act-hop-expect48.txt](data/mf-act-hop-expect48.txt). Meshif lands at (208,58) on all 16 seeds; Warriv Act 1 (153,203) on all 16; Warriv Act 2 gives (63,93), (153,68) and the camp variant (133,123) on two seeds.
- **d2d differential (V run, fork build `build-meshifarr`, Release clang, run on the worker host).** Tree = upstream `953ef361b` plus the oracle and test (`57163836d`): `mismatches 16 of 48`, all 16 are class 264 (`game.exe 208,58  d2d arrived 153,203`), 32 Warriv rows equal. After the fix (`183fa8313`, commands.cpp rebuilt): `mismatches 0 of 48`, exit 0. This matches the reviewer's own run (16 of 48, then 0 of 48).
- **Identity.** Both commits were re-authored under the owner's GitHub noreply identity (the same as the posted Baal credit PR's commits on `didle/baal-credit-pr`) with the trailer `Agent: Claude Code` and no Co-Authored-By; the branch was force-updated on the private remote only. The commit messages now say 16 seeds and 48 rows, and the fix message states that upstream's comment `FUN_0054b830(0x28, 0)` was wrong (the call pushes 5).
- **Test skip.** `test_act_hop_landing` still prints `SKIP` and exits 0 without the data (the usual convention), but with `D2_REQUIRE_DATA=1` the same cases print `FAIL` and exit 1 (V run: HOME unset to a missing path gives rc 1). The draft's recipe names `D2_MPQ_DIR`, `D2_PATCH_INSTALLER` and `D2_REQUIRE_DATA`, and says SKIP is not a pass.
- **Still U.** A populated Lut Gholein (an NPC on the harbour tile), the live game, two players. The draft says so.
- Matrix/queue effect: the D4 lead of decomp67 changes from "pending verification" to "verified PASS WITH CHANGES, changes applied, re-verify pending".
