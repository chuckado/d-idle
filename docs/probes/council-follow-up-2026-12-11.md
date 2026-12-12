# Council rounds PR #1051: struct-registry follow-up (2026-12-11)

> status: result, card councilfollow. Answers the CodeRabbit nitpick on upstream PR 1051 (bare offsets in `tools/emu/council_rounds.py`). Tags: V run (run today, output compared), V read (read in the 1.14d disassembly), I inferred, U unverified.

## What changed (fork branch `didle/council-rounds-pr5`, one new commit on `cd7a4cef3`)

- `docs/research/re/structs.tsv`: 24 new rows (new structs `quest_state`, `quest_record`, `council_data`, `inventory`; new fields on `game`, `player_data`, `item_data`, `unit`, `monster_data`). Pure additions, `test_structs.py` passes (4 tests).
- `tools/emu/council_rounds.py`: every registered field goes through `e.view(...)`. The evidence (disassembly addresses) is a block in the script's docstring; the rows cite its lines.
- Two offsets stay bare, with a comment each (no evidence, none invented): `unit +8` (the harness copies the unit id there; no read traced, U) and `quest_record +0xa` (printed as `aN`; the quest docs call both +9 and +0xa "open", U which byte means what). The setup comment about "+0x4c of the player data" was stale: nothing writes it, the callback `LAB_005bb7b0` reads only `+0x10 + difficulty*4`, so no row.

## Evidence (V read, game.exe 1.14d)

| Field | Where |
|---|---|
| game +0x10f4 quest state (+0 head, +8 started, +0xc buffer) | `FUN_00543640` 0x543642; docs quests.md:173, :597 |
| game +0x1120 player buckets; unit +0xe4 next player | `FUN_005537d0` 0x55380e, 0x55387d |
| quest record +0 kind, +0xf4 next, +0x18 data | `FUN_00543640` 0x543670, 0x543674; `FUN_005bbc00` 0x5bbc27 |
| council data +0xd, +0xe (round done), +0x3c, +0x40 (wanted) | `FUN_005bbc00` 0x5bbc52, 0x5bbcc9, 0x5bbced; `LAB_005bb7b0` 0x5bb82c, 0x5bb842 |
| player data +0x10 (+0x14, +0x18 by stride: I) | `LAB_005bb7b0` 0x5bb7f6 |
| inventory magic +0, first item +0xc, cursor +0x20 | `FUN_0063c1e0` 0x63c1f0/0x63c1f8, `FUN_0063b2c0` 0x63b2d8 |
| item data +0x64 next item | `FUN_0063dfa0` 0x63dfbe..0x63dfc3 |
| unit +0xb8 drop code (monster) | `FUN_005bbc00` 0x5bbc7b, 0x5bbcfa |
| monster data +0x26 superunique id | `FUN_005a01e0` 0x5a01f5, called at 0x543acc |

## Equivalence (V run, the shared d2-decomp container, nice 19, own files only)

Setup: `D2_MPQ_DIR=/data/work/gamedata D2_PATCH_INSTALLER=... D2_BUILD=/data/build/main`, `/opt/emu/bin/python council_rounds.py --expect`, from a copy of the branch under `/data/councilfollow/`.

| Run | Rows | Result |
|---|---|---|
| Baseline, old harness (tip `cd7a4cef3`) | 211 | same set as the committed expect file; the committed file is ordered by a locale `sort`, so a byte `cmp` against it needs the same sort (set diff 0 lines) |
| New harness `--expect` | 211 | `cmp` IDENTICAL to the baseline output, byte for byte |
| `--mode all / closed / noland`, old vs new (unsorted, with the extra fields) | | the three md5 sums are identical |

Each oracle run took 12 to 45 s; load stayed under 2.

## d2d side (the builder)

Tip `c0b6cfefd` (V run, the builder; the C++ is unchanged by the commit, the existing Release build of the branch was used): `test_council_rounds` with `D2_REQUIRE_DATA=1`: **rows 211, mismatches 0**. `tools/pr_guard.py upstream/main HEAD`: **0 FAIL, 0 WARN**.

## Pushed and posted

Normal fast-forward `cd7a4cef3..c0b6cfefd` of `didle/council-rounds-pr5` on the public fork remote (the branch had not moved), same commit on the private remote, then one plain PR comment that the follow-up landed (no mention of the maintainer). The commit body is two lines plus `Agent: Claude Code`, owner noreply identity.
