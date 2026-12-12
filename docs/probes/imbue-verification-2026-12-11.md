# Charsi imbue staff-mod PR: independent verification (2026-12-11)

> status: current, 2026-12-11 (card imbueverify2, Opus reviewer; docs only, no game, nothing pushed or posted). Subject: fork branch `didle/imbue-diff`, commits `fd30f89a5` (oracle, drop-dump modes, test) and `35c6cbe61` (fix) on upstream `db6d9cb32`. Trace: [prnext5](../research/prnext5-imbue-2026-12-11.md); draft: [imbue-staff-mods](../upstream/drafts/imbue-staff-mods.md) (PR text is owned by card imbuetext; this doc lists changes only).

Tags: **V run** re-run by this verifier; **V read** read in disassembly or source by this verifier; **S** opinion; **U** not checked.

## Verdict: PASS WITH CHANGES

The deviation is real and the fix's arithmetic matches game.exe instruction for instruction (V read). Rebuilt from scratch, the parent differs from the committed game lines and the fix does not (V run). But the shipped unit test does not pin the fix (both mutants pass it), the first commit does not stand alone, `pr_guard.py` fails three times, and the commit bodies break upstream's three-line rule. Changes 1 to 6 are needed before the owner is asked; 7 to 10 are polish.

## Where each step ran

| Step | Host | Load rule |
|---|---|---|
| Disassembly reads and the `+0x80` bit scans (capstone over the emulator image's game.exe) | the worker host, nice 19, seconds | light |
| Build of parent, fix and two mutants; `test_drops`, `test_classic_items`, `test_cube` per variant | the builder container (labrun main lane, `nice 19 ionice -c3 ninja -j4`, one job, 805 s) | heavy work moved off the worker host |
| `drop-dump imbue` of each variant over 300 jobs, compared with the committed game lines | the worker host, nice 19, about a second each (needs the MPQ stack, which only the worker host has) | light |
| Fresh oracle rerun of game.exe's handler | **not run**: a game of the owner's was running on the worker host the whole time (owner load rule) | see residual risk R1 |
| `pr_guard.py`, `git merge-tree` against upstream | the worker host, seconds | light |

## (1) The oracle: entry, state, stubs (V read)

- Entry: `e.call(0x579d60, 0, 0x55, 0x1234, ecx=game, edx=player)`, the handler's first instruction (V read `imbue_oracle.py`).
- State: the old item is made by game.exe's own maker (`FUN_00552df0`, `FUN_00552e90`, `FUN_00628220`, `FUN_00557ab0`) off a seed, not hand-built; hand-set are only the inputs (game seed, character level through the stat store, NPC class 0x9a, the expansion unit flag `+0xc8 0x2000000`, identified `0x10` and ethereal `0x400000` on data `+0x18`). Each is an input the real path would also supply; none touches the staff-mod path. Acceptable (S).
- Per-seed comparison: line for line, every field plus the three seeds after (V read; V run on 300 lines below).
- Stubs: the ten world hooks write no item content (V read the hook bodies). The unit maker `FUN_00555230` is hooked; my scan (below) finds no reader of bit `0x20` in it, so the hook cannot hide a second effect of the flag.

## (2) Disassembly (V read, game.exe 1.14d of the emulator image)

| Address | What it shows |
|---|---|
| `0x57a029` | `FUN_00558270` fills the record at `ebp-0xec`; `+0x80` is `ebp-0x6c` |
| `0x57a02f..0x57a04a` | `eax = FUN_0062a8d0(item) ? 4 : 2; eax |= 0x20; [ebp-0x6c] |= eax` |
| `0x57a0a4..0x57a0c5` | quality `+0x30 = 6`; level `FUN_00558200`, `+4` when above 5, into `+0xc` (`ebp-0xe0`) |
| `0x5c128c` | `FUN_005c1260` keeps `record+0xc` (the ilvl) |
| `0x5c1293..0x5c12a3` | item version (`FUN_0062a670`) 0: `FUN_005c0d70(item, ilvl, class)`, **no add argument** |
| `0x5c12af..0x5c12c2` | bit `0x20` set: `FUN_005c0f90(item, ilvl, class, add = record+0xc)`; clear: add 0 (`0x5c12d1`) |
| `0x5c0fb0..0x5c1002` | count: `r = rand%100 + add`; `>90` 3, `>70` 2, `>30` 1; else 0 only when `add == 0` (`0x5c0ffa test eax,eax; je` the exit), otherwise 1 |
| `0x5c117d..0x5c1197` | version 100+ and low quality (`FUN_00627e70 == 1`): level roll skipped, level 1 |
| `0x5c11bd..0x5c11e9` | level: `add` → `cdq; sub eax,edx; sar eax,1` (signed halving, truncation toward zero, as C `add / 2`), plus `rand%100`; `>=90` 3, `>=60` 2, else 1 |

The fix (`35c6cbe61`, `rules.cpp` `staff_mods`) is exactly this: `roll = percent() + add`, `count = roll > 90 ? 3 : roll > 70 ? 2 : roll > 30 || add ? 1 : 0`, `level_roll = percent() + add / 2` (V read both). "Percent add" is the game's own parameter, but it is an addend to a d100 roll, not a percentage; there is no rounding beyond the signed halving.

The fix's `add` is `item.ilvl`; the game's is `record+0xc`. They are the same value on this path (the ilvl the maker writes is the record's; the 300-line run below includes character levels to 99, ilvl 103, with 0 differences) (V run).

Readers of bit `0x20` at `+0x80` (my own scans of the whole code section, `test byte [reg+0x80], 0x20` and `mov reg, [x+0x80]` followed by a `0x20` / `shr 5` test): `0x5c12af` only, plus `0x55713a` which masks `0x40` and ORs in `0x20` (the drop quality constant the trace already names), plus two hits at `0x68d1xx`/`0x68d4xx` outside the item code (runtime library format flags) (V run, linear sweep: S that it caught every form).

Upstream decision: the upstream code says "A drop's percent add is 0" and `drops.md` documents only the drop path; no doc or decision makes imbue's add 0 on purpose (V read `git grep` at `db6d9cb32`). D2d's add 0 is a gap, not a simplification.

## (3) Rebuild and differential (V run)

Built on the builder container from `git archive fd30f89a5` with only `rules.cpp` and `item_gen.hpp` swapped per variant (the two files `35c6cbe61` changes; `git diff --stat` V run). Job lines regenerated by my own copy of the oracle's `jobs()` (seed `s*0x9E3779B1`, base `CLASS_CODES[s % 107]`, clvl, ethereal); jobs 1 to 300 match the first column of the committed `tools/emu/pn5_imbue.expect` (game.exe's lines for jobs 1 to 300).

| Variant | `rules.cpp` change | `test_drops` | `drop-dump imbue` vs 300 game lines | differ outside stat 107 |
|---|---|---|---|---|
| parent `fd30f89a5` | none (add 0) | **abort**, `test_drops.cpp:390` `dropped_none > 120 && imbued_none == 0` | **240** differ | 52 |
| fix `35c6cbe61` | as committed | pass (imbue none 0, skills 1557, top 610) | **0** | 0 |
| M1 | level roll `+ add` instead of `+ add / 2` | **pass** (top 1055) | 138 | 0 |
| M2 | drop `\|\| add` (zero count stays zero) | **pass** (identical output to fix) | 37 | 6 |

`test_classic_items` and `test_cube` pass on all four. The parent's 240/300 is the same rate as the author's 816/1050 (0.80 vs 0.78).

So: the oracle differential pins the fix and kills both mutants; **the unit test that ships in upstream's ctest kills neither** (change 3).

Controls not re-run here (960 mixed bases, 11,862 eligibility cases, `drops.py igo` 2,800, `drops.py` 3,000): they need the emulator, i.e. a fresh oracle run (R1). They are the author's (S). The fix cannot change them by construction except through `kStaffPercent`, which only `imbue_item` sets (V read: `git grep kStaffPercent` on the branch).

## (4) Coverage

- Classes: ItemTypes rows with a StaffMods value are scep (pal), wand, head (nec), staf, orb (sor), phlm (bar), pelt (dru), cloa and h2h2 (ass) (V read, ItemTypes.txt from the MPQ stack). Amazon has none. The 107 class bases cover all six classes that can roll staff mods.
- Expansion only (item version 101); a classic game takes `FUN_005c0d70` with no add (V read) and is not a row. Normal-quality old items only; one player; difficulty as the oracle's fake game (the staff-mod path reads no difficulty: V read `FUN_005c0f90`).
- The claim as worded ("an imbued class item") is narrow enough, provided the PR says "expansion" (change 8).

## (5) Upstream base and rules

- Upstream `main` is `fb5e7f041`, **80 commits** ahead of `db6d9cb32`; `git merge-tree` with `35c6cbe61`: clean; none of the 80 touches `rules.cpp`, `item_gen.hpp`, `test_drops.cpp`, `drop-dump.cpp` or `drops.py` (V run).
- Fork remote has `didle/imbue-diff` at `35c6cbe61` (V run `git ls-remote`).
- `python3 tools/pr_guard.py db6d9cb32 35c6cbe61`: **3 FAIL** (V run): `tests/test_drops.cpp:356` names `tools/emu/pn5_imbue.py`, not in the tree; `imbue_oracle.py:21` and `:152`, a process launch (`subprocess`) without `security-reviewed`.
- Upstream AGENTS.md section 5: "one claim or one code change per commit: a code change's commit carries its test"; "each commit stands alone, so a reviewer can drop one and merge the rest". Commit 1 carries the wand assert that only the fix makes pass: dropping commit 2 leaves ctest red (V run, the parent abort above).
- Section 6: "at most three lines of body": `fd30f89a5` has 6, `35c6cbe61` has 5 (plus the trailer) (V read).
- Oracle ships in the PR as `tools/emu/imbue_oracle.py`: yes. Rebase, not squash: two commits, fine.

## Change list

1. **(high)** Move the wand block of `tests/test_drops.cpp` from `fd30f89a5` into the fix commit, so each commit stands alone (commit 1: oracle and drop-dump modes only, ctest green; commit 2: fix plus its test).
2. **(high)** Make `pr_guard.py` pass: in the test comment name `tools/emu/imbue_oracle.py`, not `pn5_imbue.py`; in the oracle replace its own `subprocess.run` and the `PN5_DROPDUMP` variable with upstream's `drops.run_ours(["imbue"], stdin)` (and `["imbuable"]`), which already launches drop-dump from the tree, so no new process launch is added. If a before/after binary switch is still wanted, say in the PR body to rebuild instead.
3. **(high)** Pin the arithmetic in the unit test: both mutants pass today. Add (a) the exact top count (`imbued_top == 610` on the existing 600 seeds kills M1, which gives 1055) and (b) a low-level case where `rand + ilvl <= 30` happens (for example clvl 1 to 5 over the same seeds: assert `imbued_none == 0` there and that a drop of the same ilvl has some none), which kills M2. Cite that the numbers equal game.exe's on those seeds only through the oracle (the 300 committed lines include such jobs).
4. **(medium)** Guard the classic branch: `staff_mods` computes `count` with the add before `if (classic)`, but game.exe's version-0 `FUN_005c0d70` gets no add (`0x5c129d..0x5c12a3`). Unreachable today (`imbue_item` passes `classic = false`), but write `const int add = !classic && (record_flags & kStaffPercent) ? item.ilvl : 0;` so a later classic imbue does not inherit a wrong count.
5. **(medium)** Commit bodies at most three lines (upstream section 6): move the detail to the PR body's Claims table.
6. **(medium)** Rebase onto current upstream `main` (`fb5e7f041`; clean) before asking for review, and re-run `test_drops` there.
7. **(low)** Remove internal names from shipped files: the oracle docstring starts "prnext5:"; `drop-dump.cpp`'s imbue comment says "the same line `drops.py imbue` prints" (it is `imbue_oracle.py`).
8. **(low)** PR text: say "expansion game" in the claim (classic imbue is not covered and takes another function); call the add "added to the d100 roll" (and half of it to the level roll) rather than a percent.
9. **(low)** PR text: the draft cites `tools/emu/pn5_scan.py`, which is not in the PR (pr_guard would not flag a PR body, but a reviewer cannot re-run it); either ship it or replace it with the reader statement of section (2) (one reader of the bit, `0x5c12af`).
10. **(low)** Classic imbue (version 0) is not modelled in `imbue_item` at all (always `classic = false`): pre-existing, out of scope; list it under limits.

## Residual risk

- **R1** The game side of my differential is the committed `pn5_imbue.expect` (300 lines) written by the author's oracle run, not a fresh run of mine (blocked by the owner's game on the worker host). Mitigation: the disassembly read alone gives the same rule, and the parent/fix split on those lines (240 vs 0, with 52 lines differing outside stat 107 that only the seed shift explains) is hard to fake. Before posting, one fresh `imbue_oracle.py diff 1-1050 class` in a quiet window closes it.
- **R2** Live game: not verified (no drill).
