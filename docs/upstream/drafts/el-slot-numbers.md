# Draft (local, NOT posted): monster El2 and El3 take El1's numbers

> status: draft r1, 2026-12-11 (card decompnext3). Private branch `didle/el-slot-numbers` on the fork remote (base `7d2e71db1`, tip `6476a3c0f`: test and oracle `47ddaf1eb`, fix `889febb55`, scratch drivers `6476a3c0f`). Nothing posted. NOT YET VERIFIED by an independent verifier, full ctest not run on a rebuilt tree, rebase check open (see the trace). LOCAL, NOT PART OF THE UPSTREAM TREE. Evidence: [docs/probes/el-slot-numbers-2026-12-11.md](../../probes/el-slot-numbers-2026-12-11.md).

PR title: `monsters: El2 and El3 take El1's min, max and length; a chance of 0 never rolls`

## Part 1: PR body (from `## What changes` to the `Agent:` line)

## What changes

A MonStats row has three El slots (El1, El2, El3: mode, type, chance, min, max, length). When a monster starts an attack mode, game.exe's overlay (`FUN_005a4f50`) walks the three slots; for each slot of that mode with a chance above 0 (and a roll under it) it asks `FUN_006538a0` for the numbers with the mask `0x40 + slot`, and bit 6 of that mask is El1's min, max and length. So El2 and El3 keep their own mode, type and chance but carry El1's numbers. `rules::monster_stats` read each slot's own columns.

`monster_stats` now takes min, max, length (and the "does no damage" test) from El1 for every slot, and treats a chance of 0 as "never" (it read 0 as 100, which the no-damage rule used to hide).

Affected rows (game.exe's output against the old code): Big Head 1 to 10 and Bloodlord 7 (Nightmare, Hell), Will-o-the-wisp 1 to 8 (all difficulties), Claw Viper 6 to 9 and Snow Yeti 1 and 2 (all difficulties). Example: Nightmare Big Head 1, slot 2 lightning at level 36: game.exe 43 to 55, d2d 3 to 6. Normal Will-o-the-wisp 1 (Act 3 Dungeon 1, Jungle 2), spell lightning: game.exe 1 to 8, d2d 0 to 16.

## Evidence from game.exe 1.14d

| Address | What it shows |
|---|---|
| `FUN_005a4f50` `0x5a51d7..0x5a51ee` | the per-slot values `0xffffff42 - rec` and `rec + 0xfe + slot`; their sum is `0x40 + slot` |
| `FUN_005a4f50` `0x5a5252..0x5a527a` | `push ecx` (that sum) is the mask argument of `FUN_006538a0` |
| `FUN_006538a0` `0x653bbc..0x653c2f` | mask bit 0x40 writes the record words at `+0x2c`, `+0x30`, `+0x34` from El1's columns; bits 0x80 and 0x100 (`0x653c30`, `0x653ca4`) are El2 and El3 and are never asked |
| `FUN_005a4f50` `0x5a5219..0x5a521d` | the slot's chance byte is tested `jbe`: 0 skips the slot |
| `FUN_005a4f50` `0x5a5388..0x5a53eb` | jump table `0x5a5444`: the words the numbers become (poison `x 10`, length `x 2`; drains, stun) |

## Claims (a batch only)

| Commit | Claim or change | Evidence | Re-check |
|---|---|---|---|
| 1 | test and oracle: 867 rows of game.exe's overlay (committed as `tests/monster_el_rows_cases.inc`) against `monster_stats`; red on the parent (64 of 867) | `FUN_005a4f50` | `build/tests/test_monster_el_numbers` |
| 2 | fix: slots 2 and 3 take El1's numbers; chance 0 never rolls; green (867 of 867) | `0x5a51d7`, `0x653bbc`, `0x5a521d` | the same test |
| 3 | scratch drivers of the differential (not built by cmake) | | `tools/emu/dn3/` |

## How to re-check

```sh
python3 tools/pr_guard.py
D2_MPQ_DIR=<game data> D2_PATCH_INSTALLER=<1.14d patch installer> build/tests/test_monster_el_numbers
cd tools/emu && python el_rows.py game MONSTATS.txt > game.txt            # regenerates the rows from game.exe's own code
```

(`MONSTATS.txt`: the patched table from `mpq-cat`; the oracle needs the emulator environment of the other `tools/emu` scripts.)

Agent: Claude Code

## Part 2: before posting

- Rebase on the current upstream main and rerun the test; run the full ctest on a rebuilt tree (the trace has a parameterless preload pass over the 853 test binaries of the unfixed build: 0 differ; not a rebuild).
- Independent verification (d2-reviewer, own harness), the owner's go, `tools/presubmit.py`.
- Commit author identity, PR body from the upstream template (owner), no emoji.
