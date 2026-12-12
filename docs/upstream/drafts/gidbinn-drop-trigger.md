# Draft (local, NOT posted): "The Gidbinn drops from the first flagged death, not only the guardian (FUN_005b9980)"

> status: DROPPED 2026-12-10: do not post. "Runs for every monster that dies" is false (only class-407 units carry record 0x11; upstream d2d already matches) and the patch lets a second Gidbinn drop. See [decomp78-correction-2026-12-10.md](../../research/decomp78-correction-2026-12-10.md).

> status: r1, ready for the independent verifier (2026-12-10). Branch `didle/gidbinn-pr` on the private fork remote, ONE commit (`282ba4aef`) on upstream main `953ef361b`. Method: decomp78 (docs/research/decomp78-gidbinn-2026-12-10.md, game.exe side, V run) and the card gidpr (d2d side, V run; the game side re-run this session, output identical to the recorded file). Nothing here is posted.

PR title: `The Gidbinn drops from the first flagged death, not only the guardian`

## What changes

`BladeQuest::killed` took the dying unit's id and dropped the Gidbinn only when it was the guardian's. game.exe's record for Khalim's Will (a3q3) has its death slot `FUN_005b9980` run for **every monster that dies** (the death event `FUN_00543a30` walks the dying unit's quest records and calls the slot). With the guardians made and the record open, the first dying unit that is flagged unique, champion or bit 8 (flags word `+0x16`, mask `0xe`) or whose MonStats row has the boss bit (`+0xc & 0x40`, `FUN_0063e9f0`) drops `g33` at its own spot, whatever its id; then the slot clears. A pack minion (flag `0x10` only), a plain monster and a ghostly-only monster do not. So a champion or unique that dies near the altar before the leader takes the drop in game.exe; d2d kept it for the leader.

The change: `Fight::Kill` gets a `flagged` field (a Boss kind other than none or minion, or MonStats' boss column: the same test `ai.cpp` already uses for "special"), `Fight::killed` fills it, and `BladeQuest::killed(bool flagged)` replaces the id test. The drop spot (the dying unit's own), the quest bits and the pickup path are untouched. The pack size, its placement and the timer are not in this PR.

## Evidence from game.exe 1.14d

| Address | What it shows |
|---|---|
| `FUN_00543a30` | monster-died event: walks the unit's quest records, calls slot `+0xc0` (V run: the oracle starts here) |
| `FUN_005b9980` | record 0x11's death slot: needs record open and pack made; drops if the unit's flags `+0x16 & 0xe` or `FUN_0063e9f0` says boss; writes `g33` to the dying unit (`mov [ecx+0xb8], 0x20333367` at `5b99de`), calls `FUN_00559a30` once, clears the slot |
| `FUN_0063e9f0` | MonStats `+0xc & 0x40` (mask word at `0x6ce280`) |
| `FUN_005b8b20` | after the drop, quest word 0x13 bits 2 and 4 for every player |

## Differential (V run: game.exe's own code under the emulator vs the d2d test)

Game side: `tools/emu/d78_gid.py kill` (decomp78): 10 unit kinds x record open x pack made = 40 cases, entry `FUN_00543a30`; recorded in `docs/research/data/decomp78-kill.txt`; re-run in the card gidpr, byte-identical. Rows that drop (open and made): leader (flags 0x02), champion (0x04), bit 8 alone (0x08), boss-class unit with no flag (class 156), unique elsewhere (0x02), champion minion (0x14). Rows that never drop: leader with flags 0, pack minion (0x10), plain (0), ghostly only (0x40).

d2d side: `tests/game/test_gidbinn_drop.cpp` makes each kind a `Monster` in a `World`, kills it through `Fight::killed` and passes the Kill's flag to `BladeQuest::killed`, for record open x pack made (36 rows; the leader with flags 0 and bit 8 alone have no d2d unit and are left out).

| | rows that differ from game.exe |
|---|---|
| before the fix (upstream `953ef361b`, the old `killed(id)` called with the leader's id as guardian) | 5 of 36 (champion, boss class, unique elsewhere, superunique elsewhere, champion minion; all with record open and pack made: d2d 0, game 1) |
| after the fix | 0 of 36 |

## Reproduce

```
# game side (needs the emulator environment and game.exe; the recorded output is committed)
tools/emu/d78_gid.py --exe GAMEEXE kill        # 40 rows, compare docs/research/data/decomp78-kill.txt
# d2d side
git checkout didle/gidbinn-pr                  # one commit on upstream main
cmake --build build --target test_gidbinn_drop && build/tests/test_gidbinn_drop
# before: build the test on upstream main with `world.blade.killed(world.fight.kills.back().id)` in place of `.flagged`
```

Other tests run after the change: `test_gidbinn_altar`, `test_quest_log_sends_act3`, `test_ormus_stand`, `test_quest_bounds` pass; `test_quest_clock_world` and `test_game` skip (exit 77, no game data on the box).

## Not in this PR (found on the way; no d2d-side run)

- **Pack size.** game.exe makes 3 to 6 minions (`FUN_005a0c00(0, 3, 6)`, 400 seeds: 100 each); d2d `2 + rng % 6` is 2 to 7 (`act3.cpp`, party line). decomp78 D2; a one-line change, left for its own PR.
- **Placement.** Game: free spot of the altar's room, minions in rings of radius 3; d2d: altar +1,+1. No oracle (needs the room cell map).
- The oracle's drop call `FUN_00559a30` is a recorded stub (no item generation): "drops" is "the call is made with code `g33`". The d2d test stops at `BladeQuest::killed`: it does not run `Loot::put` (needs game data).

## Risk

Medium-low. Changes which kill hands out one quest item. Single player and the usual case (the leader dies first, it is a unique) behave as before; the difference shows only when a flagged unit dies before the leader. `Boss::minion` stays excluded, so the leader's own pack never takes the drop.
