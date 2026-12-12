# Radament search PR candidate r2: independent re-verification (2026-12-11)

> status: current, 2026-12-11 (card radverify2, Opus verifier, second round). Docs only; nothing posted, the fork checkout only read (builds and the oracle ran from `git archive` copies and a scratch clone). Subject: fork tip `71188c8c5` (follow-up on fix `9a41ebc26` and test `217060d4a`, upstream `db6d9cb32`), docs commit `360a9363b` (draft `docs/upstream/drafts/radament-search.md` r2 and the addendum `docs/probes/radament-search-verification-addendum-2026-12-11.md`). First round: `docs/probes/radament-search-verification-2026-12-11.md`.

Tags: **V run** (run here on the worker host, command given), **V read** (disassembly of the stock 1.14d game.exe, capstone over the mapped image), **S** another doc's claim, **I** inferred.

## Verdict

**PASS WITH CHANGES.** The code, the test, the rows and the oracle stand: rebuilt from scratch, the oracle is byte-identical, the test fails 48 rows before the fix and 0 after on the squashed trees, the other three tests pass, and every superunique exit sets bit 8. The changes are draft text (one statement wrong, two incomplete) and the posting procedure (squash, author, rebase on today's upstream). No code change required.

## 1. Real makers in the oracle; the superunique rows (claim 1)

- **V read, champion and unique makers.** `FUN_005a48c0` calls `FUN_005a0320` at `0x5a48f4` then `or word [eax+0x16], 5` (`0x5a4905`); `FUN_005a4940` does `or [eax+0x16], cx` (`0x5a4967`), calls `FUN_005a0320` (`0x5a496e`), then the mod roll `FUN_005a0760` (`0x5a4978`). `FUN_005a0320` sets bit 8 unconditionally for a monster with data (`0x5a0369..0x5a0375`; the `0x547bb0` test before it only gates a counter at `0x5a0362`).
- **V read, the superunique maker makes its own unit.** `FUN_005a49b0(x, y, idx)` looks up the SuperUniques row (`call 0x6556e0`, `0x5a49eb`), takes the class from row `+4` and spawns a new unit with `FUN_005a09e0` (`0x5a4a4e`); it never takes a unit argument. So it cannot be applied to the oracle's skeleton, vampire or panther candidate; the author's reason holds.
- **V read, skipping it cannot change what the search reads.** All eight successful exits of `FUN_005a49b0` call `FUN_005a4850(unit, 0x16, 1)` (`0x5a4c27`, `0x5a4c5d`, `0x5a4c8a`, `0x5a4cb7`, `0x5a4d53`, `0x5a4da9`, `0x5a4e13`, `0x5a4e4b`, each after `push 1; push 0x16`), and `FUN_005a4850` calls `FUN_005a0320` when its second argument is non-zero (`0x5a4871..0x5a487b`). The two other exits return 0 (no unit, `0x5a4e65`) or a unit with no monster data (`0x5a4a68 -> 0x5a4e50`; then `FUN_005a0180` returns 0 for it too). So every superunique the game makes carries bit 8, which is the only thing the search reads of it (section 3); the hand-written `0xb` has bit 8. Other bits the real maker leaves (`2` at `0x5a4a99`, mod bits) are not read.
- **V read, bit 8 is never cleared.** The only `and` writes to `+0x16` in `0x5a0000..0x5a5400` clear `0x100`, `0x80` and `0x4` (`0x5a29fe`, `0x5a37bc`, `0x5a44aa`). The generic setter `FUN_005a01b0(unit, mask, on)` (`or`/`and` with a register mask, `0x5a01c9`, `0x5a01d3`) has no call, jump or absolute reference anywhere in the image (byte scan), so the "only `FUN_005a0320` writes bit 8" claim holds for reachable code; the draft should say "the only referenced writer" (change 4).

## 2. Rebuild and rerun (claim 2)

The two trees the squashed PR would carry, built here from the fork objects, not from the author's build:

- **A** = squashed test commit: `71188c8c5` with `components/game/ai/act2.cpp` from `217060d4a` (V run: a scratch clone replaying the squash gives this tree exactly; section 5).
- **B** = squashed fix tip: tree of `71188c8c5`.

Commands (worker host, GCC 16.2.1, Debug, Ninja, nice 19): `cmake -S <t> -B build-<t> -G Ninja -DCMAKE_BUILD_TYPE=Debug -DD2D_BUILD_APPS=ON -DD2D_BUILD_TESTS=ON`, `cmake --build build-<t> -j 4 --target test_radament_search test_act2_search test_radament_think_quest test_monster_ai`, each binary run from the tree root.

| tree | `test_radament_search` | `test_act2_search` | `test_radament_think_quest` | `test_monster_ai` |
|---|---|---|---|---|
| A (upstream + squashed test) | exit 1, **rows 864, mismatches 48** | exit 0, ok (16 cases) | exit 0, ok | exit 0, ok |
| B (+ fix) | exit 0, **rows 864, mismatches 0** | exit 0, ok (16 cases) | exit 0, ok | exit 0, ok |

Oracle (V run, `$PY radament_search.py` and `--inc` from tree B's `tools/emu`, emulator env of the worker host, `D2_BUILD` pointing at an upstream build for `mpq-cat`): 864 lines, `cmp` byte-identical with `tools/emu/radament_search.expect`; the `--inc` output is byte-identical with `tests/radament_search_cases.inc`. Both files are unchanged since `217060d4a` (`git diff --quiet`), so the r2 oracle with the real makers reproduces the rows generated with hand-written flags. The first 20 printed mismatches on A are Radament in Nightmare: skeleton champion, unique and superunique (6 each) and two vampire rows; the 36/12 split of all 48 is still not printed (I, as before).

The other three tests were not re-run by the author after the follow-up (addendum, "Not covered"); they are now (table).

## 3. The unique maker's extra bits; the search reads bit 8 only (claim 3)

- **V read, the callback.** `FUN_005f2a00` touches the candidate's monster data `+0x16` once: `mov edx, 8; mov ecx, esi; call 0x5a0180` at `0x5f2a96..0x5f2a9d`, skipped when block `+0x18` is non-zero (`0x5f2a90`). `FUN_005a0180` is `([data+0x16] & dx) != 0` (`0x5a0193..0x5a01a1`). None of the callback's callees, two call levels deep (`0x650d70`, `0x6259b0`, `0x63a770`, `0x451f80`, `0x63e990`, `0x5b0bd0`, `0x63a320`, `0x625480`, `0x625d10`), has any `+0x16` operand or calls `0x5a0180` (scripted scan). So bits other than 8 cannot change a row.
- **V read, the think.** Block `+0x14 = 1` and `+0x18 = 1` (difficulty byte 0 only) are written at `0x5f2c69` / `0x5f2c6e` only on the path where the unit's class equals `0xe5` (`0x5f2c1d..0x5f2c41`, `0xe5` or `-1` when MonStats has too few rows); an Unraveler takes `0x5f2c41 -> 0x5f2c71` with both zero (low undead through the row's `+0xd` mask, specials always skipped). Matches the draft's "What changes".
- **V run, the author's finding is incomplete.** With a `stderr` print of the maker's result added to a copy of the oracle (rows output still byte-identical), over the 216 unique rows the unique maker left `0x9` 173 times, `0xd` 30, `0x2d` 8 and `0x4d` 5. Bit `0x4` comes from `FUN_005a0760` (`0x5a083e`); `0x20` and `0x40` are written at `0x5a1258` and `0x5a10c5` (other mod paths, V read, not traced further). Champion rows: `0xd` all 216; superunique rows: `0xb` (written) all 216. The oracle's `made & nominal == nominal` assert holds for all. Conclusion unchanged (bit 8 only); the wording "or `0xd`" is not the whole set (change 2).

## 4. The draft text (claim 4)

Checked every statement of the PR body (title to the end) against sections 1 to 3 and the first round.

- **Wrong:** "How this could be wrong" item 1 says "The champion, unique and superunique makers run in the oracle's level and leave bit 8". In r2 the superunique maker does not run in the oracle; its rows are written. Contradicts the Limits section of the same draft (change 1).
- **Incomplete:** the unique maker leaves more than `0x9`/`0xd` (section 3, change 2).
- **Proof standard, stubs:** the Evidence says "Nothing in the search is hooked" (true), but the oracle stubs the three outputs of Radament's quest hook `FUN_00599420` (`FUN_00544350`, `FUN_00544300`, `FUN_005537d0` return 0), called by the think at `0x5f2c47` before the search. Only the oracle's docstring says so; a reviewer reading the PR body cannot see the stub or why it is harmless (change 3).
- **Hygiene:** no private path, host, branch name or person in the PR body (V run, grep over the draft for home paths, host names, lab names, "didle", "d63", "Gidbinn", "rs4", "unpublished": hits only in the local status line, which is not posted), nor in the fork's four added files. The status line correctly names no branch. Upstream's `tools/pr_guard.py db6d9cb32 HEAD` on the squashed branch: `0 FAIL, 0 WARN` (V run). One topic; the code diff is `act2.cpp` only (+6/-4).
- **Proof standard otherwise met:** the oracle starts at `FUN_005f2b10`'s entry (`THINK = 0x5F2B10`), units come from the game's own `FUN_00555230`, champion and unique flags from the game's own makers, flags and reach from the think's own code; the search draws no random number, so a per-seed comparison does not apply (V read for the think: no seed access between `0x5f2bee` and `0x5f2c85`, and the two rolls before it are skipped by `+0x14 = 5`; S for the callback's callees, not traced).

## 5. Squash (claim 5)

- **V run.** In a scratch clone: `checkout 217060d4a; cherry-pick -n 71188c8c5; commit --amend --no-edit; cherry-pick 9a41ebc26`. No conflict (the follow-up touches only the test file and the oracle, the fix only `act2.cpp`). The resulting tip tree equals `71188c8c5`'s; the squashed test commit is tree A; both commits keep the owner's noreply author and the `Agent: Claude Code` trailer of `217060d4a` / `9a41ebc26`.
- **Must squash.** `71188c8c5` is authored `Claude <noreply@anthropic.com>` with no body and no `Agent:` trailer; posted as is it breaks the project's community rule (never author a commit as a tool) and the draft's own "authored under the owner's noreply identity". `fixup` (not `squash` with a new message) keeps the right author and the existing message; set the committer to the owner too.
- **Upstream moved.** `git ls-remote` on upstream today: `main` is `fb5e7f041`, 80 commits past `db6d9cb32`. None touches `components/game/ai/act2.cpp`, the test, the rows or the oracle's modules; `tests/CMakeLists.txt` and `components/game/ai/units.hpp` changed (+3 lines). `git merge-tree` of the squashed tip onto `fb5e7f041`: clean (V run). Not built on the new base.

## Changes required before the user's go

1. Draft, "How this could be wrong" item 1: "The champion and unique makers run on the candidate in the oracle; every superunique the game makes carries bit 8 (all eight successful exits of `FUN_005a49b0` call `FUN_005a4850(unit, 0x16, 1)`, which calls `FUN_005a0320`), so the superunique rows write `0xb`."
2. Draft Limits and the oracle docstring (`radament_search.py`) and its in-code comment: the unique maker leaves `0x9` plus mod bits (`0x4`, `0x20`, `0x40` seen: `0xd`, `0x2d`, `0x4d`); the search reads bit 8 only.
3. Draft Evidence: one sentence that the three outputs of the quest hook `FUN_00599420` (called at `0x5f2c47`) are stubbed to 0 and why that cannot change the search (they do not write the search block or the candidate; the block is filled after the call, `0x5f2c4c..0x5f2c6e`). (I for "do not write the candidate": not traced; the rows are produced with them stubbed.)
4. Low: "written in the maker region only by `FUN_005a0320`" -> "the only referenced writer of bit 8 is `FUN_005a0320`" (the unreferenced generic setter `FUN_005a01b0`, section 1).
5. Posting: `fixup` `71188c8c5` into the test commit (section 5), rebase onto current upstream `main`, rebuild `test_radament_search` and rerun (48 on the test commit, 0 on the fix), update the hashes the draft cites (`217060d4a`, `9a41ebc26`, `db6d9cb32` all change), push the fork the same day.

## Not covered

Live game; a two-player game; the full fork build and `ctest`; a build on the new upstream base; the 36/12 split; the code paths writing `0x20` / `0x40`.
