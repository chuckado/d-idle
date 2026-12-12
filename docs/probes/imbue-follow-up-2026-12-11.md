# Imbue PR follow-up: CodeRabbit on upstream #1055 (2026-12-11)

> status: result, card imbuefollow. Tags: V run (run today), U not run. The follow-up commit is NOT pushed to the PR (see "Why not pushed"). Only the PR body was edited (wording).

## What was asked

CodeRabbit on the upstream PR for Charsi's imbue (head 62f46e63c, oracle 18f539fa5) left two items: (1) `tools/emu/imbue_oracle.py` still launches `build/tools/drop-dump` when `D2_BUILD` names another build; (2) nitpick, name the unit fields with `e.view` where `docs/research/re/structs.tsv` has them.

## Changes (private fork branch `didle/imbue-follow`, commit 7b9663d3c, on the PR head)

- `tools/emu/drops.py` `run_ours`: the launched path is `emu.BUILD / "tools/drop-dump/drop-dump"` instead of `emu.ROOT / "build/..."`. `emu.BUILD` is `D2_BUILD` or `build`, so the default is unchanged. This is the only build-path use: `imbue_oracle.py` has none of its own (the docstring mentions `D2_BUILD`), the `mpq-cat` path in `emu.py` already used `BUILD`.
- `tools/emu/imbue_oracle.py`: the unit writes in `__init__`, `make_old`, `eligible` and `class_codes` go through `e.view("unit", ...)` (type, class, id, data, flags_ex, path; all registered). Left bare: the NPC's `+0x30` (no `npc_data` row), item data `+0x18` and the game and player structs.
- `tests/test_drops.cpp`: two lambda locals renamed (`imbued`, `dropped` to `imbue_made`, `drop_made`). Found while building: with the default `D2D_MSVC_PROXY_WARNINGS=ON` (`-Wshadow -Werror`) the PR's test did not compile at 62f46e63c (V run, gcc 15 on the d2-decomp container, lines 386 and 387 shadowing lines 329 and 48).

## Equivalence (V run, d2-decomp container, nice 19, own dir)

| Check | Result |
|---|---|
| `imbue_oracle.py game 1-300 class` at 7b9663d3c, `cmp` against the private `tools/emu/pn5_imbue.expect` | IDENTICAL, 300 lines |
| `imbue_oracle.py classcodes x` (runs `class_codes`, `FUN_0062bbd0`, `FUN_0062c590`) vs the `CLASS_CODES` constant | equal |
| `D2_BUILD=<own build dir> imbue_oracle.py diff 1-300 class` (drop-dump built at 7b9663d3c in that dir) | 300 jobs, 0 mismatches |
| the same call at 62f46e63c's tools with `D2_BUILD` set to another build | `FileNotFoundError: .../build/tools/drop-dump/drop-dump` (the bug) |
| the same call at 7b9663d3c with `D2_BUILD` unset and no `build/` | the same error naming `build/`, so the default path is still used when unset |
| `test_drops`, `test_classic_items`, `test_cube` built from 7b9663d3c and run | all exit 0 (U for the same three at 62f46e63c: `test_drops` does not compile there with the default flags) |

Not rerun: the `elig` mode (needs the old `drop-dump imbuable` build only for the d2d side), ctest as a whole, any live game.

## Why not pushed

`python3 tools/pr_guard.py upstream/main HEAD` on 7b9663d3c: 1 FAIL, 0 WARN. The guard's "process launch" rule fires on any added line containing `subprocess`, and the one-token change in `drops.py:474` is such a line, so the PR would need the `security-reviewed` label that only a maintainer adds. The brief required 0 FAIL, so the commit was left on the private fork branch and the PR head is untouched. Options for the owner: (a) push anyway and let the maintainer label it (the change is the path only); (b) push without `drops.py` (the `e.view` and test rename only; item 1 stays open); (c) reply to CodeRabbit that item 1 sits in shared test infrastructure outside the PR's scope.

## PR body check against `gh pr diff --name-only` (5 files)

The diff is `item_gen.hpp`, `rules.cpp`, `test_drops.cpp`, `drop-dump.cpp`, `imbue_oracle.py`. No sentence relies on `pn5_imbue.expect` or another private file: the body says the game.exe lines are not committed and the run needs game files plus the emulator image. Three wording fixes made with `gh pr edit`:

1. The writer-scan sentence now says the scan used a local script that is not in the PR.
2. The checklist item "each commit builds and the three tests pass" is unticked with the reason (the `-Wshadow` failure above).
3. "870 of 871 at each commit" became "when the author ran it (not rerun on this tree)".

## Shared-file lines for the merger

None (the card generates them).

## Update (coordinator decision): item 1 deferred, item 2 pushed

- Pushed, fast-forward on the PR branch: cde81fd94 (the `e.view` naming in `imbue_oracle.py` plus the `test_drops.cpp` rename; no `drops.py`). `pr_guard` 0 FAIL, 0 WARN. V run on d2-decomp at that commit: `game 1-300 class` identical to `pn5_imbue.expect`, `classcodes` equal to `CLASS_CODES`, `diff 1-300 class` 0 mismatches, `test_drops`, `test_classic_items`, `test_cube` exit 0. One PR comment posted; body checklist wording adjusted.
- `-Wshadow` claim re-checked on a clean clone of 62f46e63c with upstream's defaults (`RelWithDebInfo`, `D2D_WERROR` ON, `D2D_MSVC_PROXY_WARNINGS` ON, GCC 15.2, the same compiler as upstream's ubuntu-26.04 job): `test_drops.cpp` fails to compile at lines 386 and 387 (V run). Why the earlier builder runs reported a pass is U: the builder's build cache in the container predates the option (its CMakeCache has no `D2D_MSVC_PROXY_WARNINGS`), so a stale configure is the likely cause.
- Item 1 (`D2_BUILD` for the comparison executable) is deferred, not done: the patch is `tools/emu/drops.py:474`, `emu.ROOT / "build/tools/drop-dump/drop-dump"` to `emu.BUILD / "tools/drop-dump/drop-dump"`. It adds a `subprocess` line, which `pr_guard` sends to maintainer review. The patch is kept as commit 7b9663d3c on the private fork branch `didle/imbue-follow` (plus the e.view and rename, which went out as cde81fd94).
