# Radament search PR candidate: r3 rebuild after the verifier's changes (2026-12-11)

> status: current, 2026-12-11 (card radfix3). Applies the changes of docs/probes/radament-search-reverification-2026-12-11.md (radverify2). Draft: docs/upstream/drafts/radament-search.md r3. Nothing posted.

## Changes applied

1. Draft "How this could be wrong" item 1, the draft's Limits and the oracle's docstring and code comment: the superunique maker `FUN_005a49b0` does not run in the oracle (it makes its own unit); all eight successful exits set bit 8 through `FUN_005a4850` -> `FUN_005a0320`, so writing `0xb` is safe (V read, verifier r2).
2. The unique maker also leaves `0x2d` and `0x4d` (13 of the 216 unique rows), not only `0x9`/`0xd`; the search reads bit 8 only (V run, verifier r2). Same three places.
3. The draft says the three outputs of the quest hook `FUN_00599420` are stubbed to 0 and why that cannot change the search (the block is filled after the call; the candidate not being touched is I).
4. Wording: the only writer of bit 8 that any code references is `FUN_005a0320`.
5. Fork history squashed: the test follow-up is folded into the test commit (author the owner's noreply identity, trailer `Agent: Claude Code`, as the merged earlier PRs from this fork), the fix is the second commit; rebased onto upstream `fb5e7f041`, then built fresh.

## Rebuild and rerun (V run, worker host, GCC Debug, Ninja, nice 19, fresh build dirs)

| tree | `test_radament_search` | `test_act2_search` | `test_radament_think_quest` | `test_monster_ai` |
|---|---|---|---|---|
| upstream `fb5e7f041` + test `1561e38da` | exit 1, rows 864, **mismatches 48** | ok (16) | ok | ok |
| + fix `676cc3570` | exit 0, rows 864, **mismatches 0** | ok (16) | ok | ok |

Oracle (`radament_search.py` and `--inc`, real game.exe code under the emulator): 864 lines, byte-identical with `tools/emu/radament_search.expect`; `--inc` byte-identical with `tests/radament_search_cases.inc`. Upstream `tools/pr_guard.py upstream/main HEAD`: 0 FAIL, 0 WARN. The new fork branch is pushed to the private remote.

Not covered: live game, two-player game, full `ctest`.
