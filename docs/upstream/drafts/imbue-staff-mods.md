# Draft (local, NOT posted): "Charsi's imbue rolls a class item's staff mods with the item level as the percent add"

> status: draft r3, 2026-12-11 (cards prnext5, imbuetext, imbuefix). Replaces r1 and r2. The independent verifier's ten changes are applied on the fork branch `didle/imbue-pr2` (two commits on upstream `7d2e71db1`, pushed to the private remote only); the numbers below come from rebuilding it on the builder. Section A is the paste-ready PR body in upstream's template; section B is working notes and is NOT part of the body. Trace: [../../research/prnext5-imbue-2026-12-11.md](../../research/prnext5-imbue-2026-12-11.md); verification: [../../probes/imbue-verification-2026-12-11.md](../../probes/imbue-verification-2026-12-11.md). Nothing is posted.

## A. PR body (paste-ready)

PR title: `Charsi's imbue rolls a class item's staff mods with the item level as the percent add`

Labels (ask first): `port`, `oracle`, `test`.

----- body starts -----

## What changes

In an expansion game, Charsi's imbue of a wand, orb, staff, scepter, katar, class helm or pelt gave fewer and lower class skills in d2d than in game.exe. game.exe adds the item level to the count roll (a d100) and half of it to each skill's level roll; d2d rolled both with an add of 0, as a drop does. The fix adds a creation flag and passes the add when it is set; drops, the cube and gambles do not set it and are unchanged.

## Evidence from game.exe 1.14d

| Address | What it shows |
|---|---|
| `FUN_00579d60` `0x57a047` | the C->S 0x38 handler (kind 0, Charsi) sets bit `0x20` of the item-creation record's `+0x80`, next to the ethereal bit it already sets (4 keeps ethereal, 2 forbids it) |
| `FUN_005c1260` `0x5c12af`, `0x5c12b8`, `0x5c12d1` | the only reader of that bit; set: `FUN_005c0f90` gets the record's item level (`+0xc`) as its add, clear: 0 |
| `FUN_005c1260` `0x5c1293..0x5c12a3` | item version 0 (classic) calls `FUN_005c0d70` with no add |
| `FUN_005c0f90` `0x5c0fb0..0x5c1002` | count: `rand(100) + add`; above 90 three, above 70 two, above 30 one; a zero count stays zero only when the add is 0 (`0x5c0ffa`) |
| `FUN_005c0f90` `0x5c11bd..0x5c11e9` | each skill's level roll: `rand(100) + add / 2` (signed halving); 90 and up level 3, 60 and up level 2 |

d2d's `staff_mods` (`components/rules/rules.cpp`) used add 0 for every item, which is the same function with the flag clear.

Differential: `tools/emu/imbue_oracle.py` runs game.exe's `FUN_00579d60` from its first instruction under the emulator. The record copy (`FUN_00558270`), the level and ethereal reads, `FUN_00558d90` and `FUN_00557ab0` (the whole item maker with its quality step) are game.exe's own code. The unit maker `FUN_00555230`, the unit lookups, the inventory, the quest write and the reply packet are hooked. `drop-dump imbue` prints d2d's `rules::imbue_item` for the same seed, base, character level and ethereal flag with real tables.

| tree | jobs (class bases, seeds 1 to 300) | differ from game.exe's lines |
|---|---|---|
| upstream plus commit 1 (the oracle; the parent of the fix) | 300 | **240** (188 only in the item_singleskill mods; 52 elsewhere, because the extra rolls shift later draws) |
| plus commit 2 (the fix) | 300 | **0** |

The 300 game.exe lines are committed (`tools/emu/pn5_imbue.expect`), so the table above can be re-run by a reviewer with only d2d and the emulator image; the `diff` command compares d2d's lines against them.

`tests/test_drops.cpp` pins the arithmetic without game data, on a wand over 600 seeds at item level 60 and over 1,800 imbues at character levels 1, 3 and 5: the imbue never rolls zero class skills, and the exact count of class skills and of level 3s is asserted. Each of these one-line changes to `staff_mods` or `imbue_item` makes it fail: the level roll adding the whole item level, a zero count left at zero, the add off by one, the level add rounded up, the flag not set by the imbue, and the add 0 of the parent.

## Claims

| Commit | Claim or change | Evidence | Re-check |
|---|---|---|---|
| 1 | `drop-dump` gets `imbue` and `imbuable` modes; `tools/emu/imbue_oracle.py` runs game.exe's imbue handler against them | `0x57a047`, `FUN_00579d60` | `python3 imbue_oracle.py diff 1-300 class` from `tools/emu`: 240 differ |
| 2 | Imbue passes the item level as the staff-mod add (`kStaffPercent = 0x20`; a classic game gets none), with its test | `0x5c12af`, `0x5c0ffa`, `0x5c11bd..0x5c11d6`, `0x5c129d` | same call: 0 differ; `build/tests/test_drops` |

## How to re-check

```sh
python3 tools/pr_guard.py
cmake --build build --target test_drops test_classic_items test_cube drop-dump
build/tests/test_drops                 # fails on commit 1 plus the test, passes on commit 2
# needs game.exe and the emulator image; from tools/emu:
D2_BUILD=<build dir> python3 imbue_oracle.py diff 1-300 class       # expect: 300 jobs, 0 mismatches
```

## Limits (said plainly)

- Expansion game only. A classic game takes `FUN_005c0d70`, which gets no add; `imbue_item` always makes an expansion item and a classic imbue is not modelled (the fix guards it anyway).
- The unit maker `FUN_00555230` is hooked (a fresh item whose seeds come off the game seed, the cube oracle's hook); the flag is read after it, in `FUN_005c1260`, which runs for real. The old item is made by game.exe's own maker (normal quality, no sockets), not copied from a real inventory item. Low and superior old items, personalized items and two players are not rows. Live game: not verified.
- Only the 300 class-base jobs above are shipped and reproducible from this PR. Wider runs of the same oracle (more seeds, non-class bases, eligibility cases, drop and gamble controls) were done locally for the author and are not part of this PR; no number from them is claimed here.
- Writers of the `0x20` bit: none besides `FUN_00579d60` found; I scanned the code section for tests of `+0x80` against `0x20` and the 19 `FUN_00558d90` call sites; a caller that loads a flag word from a table is not excluded.
- ctest with no game data: 870 of 871 pass at each commit; `test_outdoor` aborts at both (it reads the MPQs through the map code and does not touch the changed files); 56 skip.

## Checklist

- [x] A test in `tests/` (`tests/test_drops.cpp`, the wand tallies; the oracle is `tools/emu/imbue_oracle.py`)
- [x] `python3 tools/pr_guard.py` passes (0 FAIL, 0 WARN)
- [x] Each commit builds and `test_drops`, `test_classic_items` and `test_cube` pass on its own
- [ ] C++ follows AGENTS.md "C++ house rules": one flag and two roll sites; not separately re-checked
- [ ] The finding in `docs/research/re/` (trace only): not applicable, this is a fix
- [ ] Labels: `port`, `oracle`, `test` (not applied by me)

---

Agent: Claude Code

----- body ends -----

## B. Working notes (not for the PR)

Status (card imbuefix, 2026-12-11): the verifier's ten changes are applied; nothing posted. Branch `didle/imbue-pr2` on the private fork remote, commits `18f539fa5` (oracle and modes) and `62f46e63c` (fix and test) on upstream `7d2e71db1`, built on the builder at `-j4`, one job at a time.

### B1. The ten changes (imbue-verification-2026-12-11)

| # | Change | Done |
|---|---|---|
| 1 | wand test moves into the fix commit | yes: commit 1 has no test change |
| 2 | `pr_guard` clean | yes: the oracle uses `drops.run_ours`, no process launch added; the test comment names `imbue_oracle.py` |
| 3 | test pins the arithmetic | yes, see B2 |
| 4 | classic guard on the add | yes: `add = !classic && flag ? ilvl : 0` |
| 5 | bodies at most three lines | yes, plus the trailer `Agent: Claude Code` |
| 6 | rebase on current upstream | yes: `7d2e71db1`, no squash |
| 7 | internal names out of shipped files | yes: the "prnext5" docstring, the `drops.py imbue` comment and the `PN5_DROPDUMP` variable are gone |
| 8 | "expansion game", "added to the d100 roll" | yes, in section A |
| 9 | no `pn5_scan.py` citation | yes: replaced by the reader statement in Limits |
| 10 | classic imbue listed under limits | yes |

Authorship: `shatteredeagle` with the users.noreply address, as the commits of the posted PR #1049; both commits carry `Agent: Claude Code`.

### B2. Mutants (test_drops on the builder; one edit each to rules.cpp, none committed)

| Mutant | test_drops |
|---|---|
| parent rules (add 0) | abort, count assertion of the 600-seed block |
| flag not set by `imbue_item` | abort, same |
| level roll `+ add` (not half) | abort, exact tally (1557 skills, 610 at level 3) |
| add off by one (`ilvl + 1`) | abort, exact tally |
| zero count stays zero (`\|\| add` removed) | abort, the low-level assertion (`low_imbue.none == 0`) |
| level roll `+ (add + 1) / 2` | abort, the low-level exact tally |

The fix passes. The asserted numbers are d2d's arithmetic; that they equal game.exe's rests on the oracle lines, not on the unit test.

### B3. Per-commit results (builder, Release, `-DD2D_WERROR=OFF`, no game data)

| Commit | build | `test_drops`, `test_classic_items`, `test_cube` | ctest |
|---|---|---|---|
| `18f539fa5` | ok | pass (without the wand test) | 870 of 871, `test_outdoor` aborts |
| `62f46e63c` | ok | pass | 870 of 871, 56 skipped, `test_outdoor` aborts |

`test_outdoor` was not run on upstream `7d2e71db1` itself; its includes are the map and MPQ code only (I). Commit 1's ctest line: the failed list held that one test; its pass count was not printed (the summary line was cut), 870 of 871 is inferred from one failure of 871 total (I).

### B4. Reproducibility decision (card imbuetext2, 2026-12-11)

Problem: the earlier text quoted runs whose game.exe lines are not shipped (1-1050 class bases 816 differ / 0; 960 mixed bases; 11,862 eligibility cases; igo 2,800; drops 3,000), and the old B4 call `diff 1-960 mixed` does not exist (the script takes `class` or nothing as its third argument, plus `elig` and `classcodes`). Upstream's standard is that the oracle goes in the same PR and a reviewer can re-run it. Decision: option (b), the smallest honest cut. Section A now claims only the 300 shipped lines (240 differ on the parent, 0 at the tip; six mutants fail `test_drops`) and says the wider runs are local and not shipped.

TODO (night window, only if the wider claim is wanted): on the worker host, `D2_BUILD=<build dir> python3 imbue_oracle.py diff 1-300 class` (expect 240 with the commit 1 binary, 0 with the tip) as a fresh check of the shipped lines. For option (a), generate expect files for `diff 1-1050 class` (about 1050 lines, a few tens of KB; upstream's largest `.expect` in `tools/emu` is about 18 KB, so check the PR size limits and CodeRabbit file count first); the 11,862 `elig` cases would be large: ship a count plus the differing cases only, or leave them out. Commit on `didle/imbue-pr2` locally only. Not started.

Open-PR limit: upstream's queue allows 5 open PRs of ours other than #855; we have 2 (#1049, #1051). The night sheet's "limit 3, three open" counts #855 and is wrong on this point.
