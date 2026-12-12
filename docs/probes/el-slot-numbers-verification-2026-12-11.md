# El slot numbers PR candidate: independent verification (elverify, 2026-12-11)

> status: result, card elverify (Opus, singly). Verifies `docs/probes/el-slot-numbers-2026-12-11.md` (branch agent/decompnext3 a44219248, not yet on main) and the private fork branch `didle/el-slot-numbers` (tip 6476a3c0f, base upstream 7d2e71db1). Tags: **V read** disassembly read by me today (capstone over the container's game.exe), **V run** run by me today and compared, **I** inferred, **U** not checked. Nothing pushed to GitHub, nothing posted. No game, no worker host; heavy steps on the shared d2-decomp container, own dir `/data/elverify/` only, nice 19.

## Verdict: PASS WITH CHANGES

The code claim holds. game.exe gives every El slot El1's min, max and length, and a chance of 0 never rolls (V read and V run). The fix does exactly that, and the differential reproduces from a fresh run with a new seed. Two gaps:

1. The committed test does not cover the chance-0 half (D2). A mutant that reads 0 as 100 again passes it.
2. The third commit (scratch drivers) fails `pr_guard` four times.

Both are fixed on a new private branch, `didle/el-slot-numbers-r2` (faf7bc149, pushed to the fork's private remote; the candidate is untouched). The commit identity, the message lengths and the PR body are left to the owner (section 5).

## 1. The game code, read again (V read)

Disassembly of `FUN_005a4f50` 0x5a5180..0x5a5443 and `FUN_006538a0` 0x6538a0..0x653d20 (`/data/elverify/disx.py`, capstone, game.exe sha as in docs/emu-image.md):

- **What an El slot is.** It is one of the three El columns of the MonStats record (`[0x744304]+0xa78`, 0x1a8 bytes a row). The mode bytes sit at `rec + 0xfe + slot`, the type bytes probably at `rec + 0x101 + slot` (I, not read) and the chance bytes at `rec + 0x104 + [ebp-0xc] + 3 × slot` (`[ebp-0xc]` is the difficulty: I). Min, max and length are words at `+0x10e / +0x120 / +0x132` (El1), `+0x114 / +0x126 / +0x138` (El2) and `+0x11a / +0x12c / +0x13e` (El3), each `+ 2 × difficulty`. The loop at 0x5a5200..0x5a5437 walks slot 0..2: `ebx = rec + 0xfe + slot`, and the chance pointer moves by 3 a slot (0x5a5428).
- **The mask.** 0x5a51d7 stores `0xffffff42 - rec` and 0x5a51e6 stores `rec + 0xfe`. At 0x5a525c, `ecx = (0xffffff42 - rec) + (rec + 0xfe + slot) = 0x40 + slot` (mod 2^32). The push order shows it is the fifth argument of `FUN_006538a0`. `FUN_00625480` (stdcall, `ret 0xc`) takes only the unit, 0xc and 0. `FUN_006538a0` returns with `ret 0x18`, so it takes six arguments: class (from `FUN_00451f60`, unit +4), two context values, level, mask and record buffer.
- **The groups.** In `FUN_006538a0`, `test [ebp+0x18], 0x40` at 0x653bbc writes El1's columns into buffer `+0x2c / +0x30 / +0x34`. The 0x80 test (0x653c30) does the same for El2 and the 0x100 test (0x653ca4) for El3. Mask 0x41 and 0x42 also set bits 0x01 and 0x02, but those groups write buffer `+0 / +4 / +8` (columns 0xb0, 0xb6, 0xbc), and the overlay never reads them back. After the call, the overlay reads `[ebp-0x48] / [ebp-0x44] / [ebp-0x40]` = buffer `+0x2c / +0x30 / +0x34`. **So every slot gets El1's numbers, with its own mode, type and chance.** The El2 and El3 groups are never asked for by the overlay. Whether some other caller asks for them was not checked: 14 call sites of `FUN_006538a0` exist (U).
- **Chance 0.** 0x5a5219: `mov al, [chance]; test al, al; jbe skip`, so a chance of 0 skips the slot. A chance of 100 or more (`jae` at 0x5a5228) lands without a draw. Below 100, it lands when `FUN_0045c390(seed, 100) < chance`. d2d's swing gate (`ai.cpp` near line 428: `pct > 0 && (pct > 99 || seed(100) < pct)`) has the same draw pattern, so the seed stays in step with the fix.
- **Side finding (V read, outside this PR).** For a noRatio row (`[edi+0xc] & [0x6ce270]`), the 0x40 group writes El1's min and max to buffer `+0x24 / +0x28`, not `+0x2c / +0x30`. The overlay therefore stores length but no min or max. In 1.14d the only noRatio row with an El is `firegolem` (A1 fire 5..10). That is the real cause of the trace's "Fire Golem: no stats" row (section 3 there). The trace's explanation ("a pet class at level 0") is I and probably wrong. The gameplay effect on a summoned golem is U.

Upstream docs: `docs/research/re/monsters.md` line 31 says "El1..3 MinD / MaxD as DM % the same way". That is true of `FUN_006538a0`'s groups and misleading for the overlay. No upstream doc or test states the old per-slot behaviour as intended.

**Every d2d user of the changed function and data (V read, `git grep` at 6476a3c0f).** `monster_stats` is called from `ai.cpp:3580` and `:3754` (spawns), `fight/summons.cpp:364`, `fight/missiles.cpp:580` (an NPC's shot), `apps/d2d/panels/char_tooltips.cpp:51` (to-hit panel: armor class and level only) and the scratch driver. `.elements[]` readers:
- `ai.cpp:428`: the roll; pct 0 can no longer reach it.
- `units.hpp:173`: `swing_stats`.
- `monsters.cpp:150`: `swing_max_damage`.
- `combat.cpp:1537` and `:1555`: the blow; `pct < 100 && rng(100) >= pct`, unchanged for pct 100.
- `pets.cpp:333`: the golem blast reads `diff[0].elements[0]` directly, which is El1 anyway.
- The `elements[0] = {...}` writers in `ai.cpp` and `deaths.cpp` set pct 100 and are unaffected.

No caller depended on "0 means 100" except through the loader line the fix changes. Tests that index `elements[1]` or `elements[2]` (`test_game`, `test_s1_strike`, `test_monsters`, `test_combat`, `test_pvp`) are covered by the ctest pass (section 4).

## 2. Differential from scratch (V run)

- **Fresh overlay run, new seed.** `el_rows.py game` with `G(seed=11)` (the candidate uses 3), one fresh game per difficulty, 996 lines in about 2 minutes (`/data/elverify/g11.txt`). Every one of the 867 committed test rows equals my run: same level and same stat words, 0 differ, 0 missing.
- **Table-only check, no d2d code** (`/data/elverify/el_indep.py`: MonStats and MonLvl `L-DM` from the container's MPQs). For each game line, it predicts the words under four hypotheses. Same counts on the candidate's game file and on mine:

| hypothesis | rows equal (of 963 comparable) |
|---|---:|
| each slot its own numbers, chance 0 = always | 899 |
| each slot its own numbers, chance 0 = never | 899 |
| El1's numbers, chance 0 = always | 953 |
| **El1's numbers, chance 0 = never** | **963** |

There are 0 counter-examples. 64 rows need El1's numbers (the trace's 64). 10 rows need the chance-0 rule: Big Head 1 to 10, Normal, slot 2, where game.exe wrote nothing. Skipped: 9 multi-slot chance rows and the rand and frze rows.
- **El3 has no data reach.** 1.14d's MonStats has no row with a typed El3 in A1, A2, SC or S1, so El3 rests on the read alone. That is why the "slot index off by one" mutant cannot fail (section 3).
- **Drain records (MA18, not part of the PR).** A new case set: 14 life ranges × 4 mana × 3 stamina × seeds 9001..9015, plus seeds 20001..20100 of all three (2,605 cases; `/data/elverify/ch_cases.txt`). game.exe's `FUN_0057dbf0` record (`+0x38 / +0x3c / +0x40`) equals `monster_blow` on 2,605 of 2,605. The seed afterwards differs on every case, the trace's D4 (one extra gate draw), unchanged.

## 3. Mutations (V run, `test_monster_el_numbers`, rebuilt per mutant; `/data/elverify/mut.sh`)

| build | result |
|---|---|
| candidate tip | ok 867 |
| parent of the fix (47ddaf1eb's monsters.cpp) | FAIL 64 of 867 |
| M1 slot index off by one (`elements[element == 0 ? 0 : element - 1]`) | **ok 867 (survives: no typed El3 row exists, see 2)** |
| M2 chance 0 read as 100 again | **ok 867 (survives: the test has no chance-0 row)** |
| M3 El1's numbers for slot 1 only (`elements[element]`, chance rule kept) | FAIL 64 of 867 |
| restored | ok 867 |

M2 surviving is a real gap: the commit claims D2, and nothing in the test checks it. The .inc is built by `equal_rows`, which drops game rows that have no d2d line. After the fix, a chance-0 slot is exactly such a row. On r2 (section 6), the 10 Big Head rows are in the test, and M2 fails 10 of 877 there (section 4). M1 cannot be killed by data: say in the PR that El3 rests on the read.

## 4. Rebase, ctest, pr_guard

- **Rebase.** Upstream main today is still 7d2e71db1 (`git ls-remote upstream`), the branch's base, so the rebase is a no-op (V run). No open upstream PR touches `monsters.cpp`, the test or `tools/emu/el_rows.py` (all open PRs' file lists scanned).
- **pr_guard.**
  - Candidate tip 6476a3c0f: `pr_guard: 4 FAIL, 0 WARN against 7d2e71db1`, all in commit 3 (`tools/emu/dn3/*.cpp` cite `tools/emu/dn3_*.py`, which are not in the tree; include order).
  - 889febb55 (without commit 3): 0 FAIL, 0 WARN.
  - r2 faf7bc149: 0 FAIL, 0 WARN.

  No process-launch line, so no maintainer label is needed (V run).
- **ctest** (V run, `ctest -j2` at nice 19, `D2_MPQ_DIR` and `D2_PATCH_INSTALLER` set, 689 s): **872 tests: 858 passed, 0 failed, 14 skipped.** The 14 skipped are the 13 oracle-mode tests (no emu venv) and `test_exe_tables`, the same set as the healer verification. `test_monster_el_numbers` passed.
- **How the ctest tree was built (caveat for the PR's checklist line).** The shared libraries were rebuilt from the candidate tip: `librules_shared` (with `monsters.cpp`), `libgame_shared` and their dependents, through `ninja tests/test_monster_el_numbers`. The new test was compiled and linked at the tip. The other test executables were linked earlier from the healer tree (base 7d2e71db1 plus a one-line `rules.cpp` change, with identical headers) and load the rebuilt libraries through their RUNPATH. The 18 app tests ran the healer tree's `apps/d2d/d2d` (statically linked, without this fix). This is stronger than the trace's `LD_PRELOAD` pass, but not a clean full rebuild. For the checklist, the owner should rerun `cmake --build` plus `ctest` on a clean tree or say "libraries rebuilt, app not".
- **r2 mutation re-run** (V run, same harness, 877 rows). r2 tip: ok 877. Parent of the fix: FAIL 64 of 877 (the old code types a blank-numbers slot as no damage, so the 10 chance-0 rows pass before the fix too). M2 (chance 0 as 100): **FAIL 10 of 877**. M3: FAIL 64 of 877. Restored: ok 877.

## 5. Commit hygiene against upstream AGENTS.md sections 5 and 6 (V read)

| # | rule | candidate | severity | action |
|---|---|---|---|---|
| H1 | the commit author is the owner (PRs #1049, #1051 and #1055: `shatteredeagle <26069301+shatteredeagle@users.noreply.github.com>`) | all three authored `Claude <noreply@anthropic.com>` | high | owner: rewrite the author on push (r2 keeps the candidate's identity) |
| H2 | at most three lines of body | 889febb55 has five body lines (the affected-class list) | medium | owner: cut to three (the class list belongs in the PR body) |
| H3 | the oracle ships in the PR | `tools/emu/el_rows.py` yes, but its docstring calls a driver (`test_el_rows`) that is not committed, so `compare` and `inc` cannot be re-run from the PR | high | r2 2d064ae1a: `check` mode re-checks every .inc row from a fresh game run with no d2d driver; the docstring says what needs a dump |
| H4 | no scratch, pr_guard clean | commit 3 is scratch (not built), cites the private d.idle repo ("docs/probes of the d.idle repo"), and fails pr_guard four times | high | drop commit 3 (r2 does) |
| H5 | a code change carries its test | the D2 half of 889febb55 has none (M2 survives) | high | r2 ffe6150b3 adds the 10 chance-0 rows (red before the fix stays 64 of 877; this commit is what kills M2. Owner: may fold it into 47ddaf1eb when rewriting the author) |
| H6 | the finding in `docs/research/re/` (template checklist, trace) | `monsters.md:31` still says "El1..3 ... the same way" | medium | r2 faf7bc149 amends it |
| H7 | one claim or one code change per commit | D1 and D2 share 889febb55 | low | keep: D1 alone would make chance-0 slots fire El1's numbers, so they are one change. Say so in the body |
| H8 | PR body from `.github/pull_request_template.md` with the checklist and ctest counts | the draft has What changes, Evidence, Claims and How to re-check, but no Checklist section and no ctest line | medium | owner: add the Checklist with the section 4 counts; labels `port`, `oracle`, `test` after asking |

## 6. Changes (private branch `didle/el-slot-numbers-r2`, pushed to the fork's private remote; candidate untouched)

- 47ddaf1eb and 889febb55: the candidate's commits, unchanged. 6476a3c0f is dropped.
- ffe6150b3: `test: El rows whose chance is 0 never roll (Big Head 1 to 10, Normal)`. Adds 10 .inc rows (`-`, nothing written) and makes `equal_rows` keep rows that have no d2d line where the game wrote nothing on one call.
- 2d064ae1a: `emu: el_rows.py check compares a fresh game run with the test rows`. `python el_rows.py check game.txt ../../tests/monster_el_rows_cases.inc` gives `877 of 877 rows equal` on my seed-11 run (V run).
- faf7bc149: `docs: monsters.md, every El slot takes El1's numbers`.

## 7. What the PR body may claim (only what a reviewer can re-run from the PR)

Its re-check commands: `python3 tools/pr_guard.py`; `build/tests/test_monster_el_numbers` with `D2_MPQ_DIR`; `python el_rows.py game MONSTATS.txt > game.txt && python el_rows.py check game.txt ../../tests/monster_el_rows_cases.inc`.

The body may say:
- The cited addresses and what they show.
- "game.exe's overlay, run under tools/emu on every MonStats class with a typed El row, gives the 877 committed rows". The test is red on 64 of 877 before (r2) and green after, and a revert of the chance rule alone fails 10.
- The affected classes and the two examples.
- "El3 is never typed in 1.14d's MonStats; it follows the same mask (read, not run)".
- ctest counts only from a run on a clean rebuilt tree (section 4 gives 858 / 0 / 14 with the caveat).

It must not claim:
- The drain-record result (2,940 or 2,605 cases): that is not in the PR.
- "853 test binaries same exit codes": that was a preload pass.
- "64 of 867 rows fail before" as a count of all game rows: the .inc holds only rows that the fixed d2d matches. It excludes 7 rows that still differ (Fire Golem noRatio, Nightmare Andariel clamp, frze), the rand slots and the multi-slot chance rows. Say so in one line.
- Anything about the bot or MA18.

## 8. Cost and cleanup

- **Where.** Own dir `/data/elverify/`. A copy of the healer verification's tree is at `hvv/` (paths rewritten to an equal-length prefix). Its ninja command hashes no longer match, so an incremental build was a full rebuild. At -j2 and box load 3 to 6, that was estimated at over 100 minutes, so it was stopped.
- **Times.** Test target build about 6 minutes. Mutation passes about 2 minutes each. Oracle about 2 minutes. Drain chain seconds. ctest 689 s.
- **Cleanup.** Load stayed under about 6 (other residents included). Nothing outside `/data/elverify/` was written; the healer tree was only read and copied. No process of mine is left running (checked with `pgrep` at the end).
