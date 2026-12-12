# Radament search PR candidate: changes after the independent verification (2026-12-11)

> status: current, 2026-12-11 (card radfix). Docs only; nothing posted. Applies the four changes of the verification (PASS WITH CHANGES, card radverify, `docs/probes/radament-search-verification-2026-12-11.md` once merged). Draft: [../upstream/drafts/radament-search.md](../upstream/drafts/radament-search.md).

Tags: **V run** (run here on the worker host), **V read** (disassembly), **I** inferred.

## What changed

1. **Wording (done).** The draft no longer says the makers abort. It says the top maker `FUN_005a43e0` aborts in the oracle's thin level, while `FUN_005a48c0` (champion), `FUN_005a4940` (unique) and `FUN_005a49b0` (superunique) run (V run, verifier) and leave `0xd`, `0x9`, `0xb`. The oracle docstring says the same.
2. **Citations (done).** The draft cites the disassembly: bit 8 is written in the maker region only by `FUN_005a0320`, callers `0x5a48f4`, `0x5a496e`, `0x5a0b61`, `0x5a487b` (V read); the control-block reads at `0x5f2b2e..0x5f2b8f`; the difficulty byte at `0x5f2c4c`. No unpublished oracle is named.
3. **Real makers in the oracle (done for two of three).** The oracle now calls `FUN_005a48c0` for champion rows and `FUN_005a4940` for unique rows on the candidate, instead of writing `+0x16`. It asserts the unit carries no boss bits first and that the maker left at least the nominal bits. One finding: the unique maker's mod roll (`FUN_005a0760`) sometimes also sets bit 4, so the unit then holds `0xd` rather than `0x9` (V run); the search reads bit 8 only, so the rows are unaffected and the printed flag column keeps the nominal value. The superunique rows still write `0xb`: `FUN_005a49b0` makes its own unit of a fixed class, so it cannot be applied to the panther and vampire candidates without changing the row set (I).
4. **Includes (done).** `<cassert>`, `<cmath>`, `<iterator>` and the unused "shattered corpse" sentence are gone from the test.

## Re-proof (V run, the worker host, Debug build of the one test target from a `git archive` of each tree)

| check | result |
|---|---|
| oracle from the real entry, 864 lines vs the committed expect file | byte-identical |
| oracle `--inc` output vs the committed rows file | byte-identical |
| test on the parent of the fix plus the new test commit | rows 864, **mismatches 48** |
| test on the fix tip | rows 864, **mismatches 0** |

Fork commits (private remote): test and oracle `217060d4a`, fix `9a41ebc26`, follow-up `71188c8c5` (the follow-up should be squashed into the test commit before any posting).

## Not covered

The other test targets (`test_act2_search`, `test_radament_think_quest`, `test_monster_ai`) were not re-run: the change since the verified tip touches only the test file's includes and the oracle script, no component code (I). Live game and two players: not run.
