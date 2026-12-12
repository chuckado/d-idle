# Final verification: the Council rounds PR candidate, r3 (2026-12-11)

> status: current (card councilverify3, docs only). Third independent check of the Council rounds PR candidate: draft r3 `docs/upstream/drafts/council-rounds.md` and addendum `docs/probes/council-rounds-r3-2026-12-11.md` on branch `agent/councilfix3` (641a84bce), private fork branch `didle/council-rounds-pr3` tip `bfdd9be9a` (two commits on upstream `953ef361b`, on the private remote; read only). Earlier rounds: [council-rounds-verification-2026-12-11.md](council-rounds-verification-2026-12-11.md), [council-rounds-reverification-2026-12-11.md](council-rounds-reverification-2026-12-11.md). Nothing posted, nothing pushed, no game run.

Tags: **V run** run here (the worker host, nice 19), **V read** read here, **I** inferred, **U** unverified. Evidence files: [data/councilverify3/](data/councilverify3/).

## Verdict: PASS WITH CHANGES (the code is right; the PR packaging breaks upstream's own rules: do not post before change 1)

Every number the r3 draft claims reproduced from fresh builds and a fresh oracle run. The disassembly supports the unpinned Cube rule. R2 is a clean single writer, pinned by a red test. What fails is the package: upstream's AGENTS.md (already at the base `953ef361b`) requires the oracle script in the same pull request, and the branch no longer merges cleanly onto upstream main.

## 1. Oracle vs compiled d2d (V run)

| Check | Result | Draft says |
|---|---|---|
| Oracle `tools/emu/cf_council.py`, `CV_JOIN=1 CV_SU=1`, modes all/closed/noland, entry `FUN_00543a30`, record from the factory `FUN_00545d80` + first join `FUN_00546270` (+ closer `FUN_00544410` for closed), carry test `FUN_00558110` and superunique test `FUN_005a0180` unhooked | 200 + 8 + 3 rows, sorted, **identical** to the tip's `council_rounds.expect` (md5 equal); the 8 closed rows end `a0` (record really closed) | 211/211 |
| Fresh `git archive` of `bfdd9be9a`, Release, apps configured not built, `D2_REQUIRE_DATA=1`, real MPQs + 1.14d patch | **rows 211, mismatches 0** (three runs) | 0 |
| Same tests on the parent `953ef361b` sources (`act3.cpp`, `quests_act3.hpp` swapped) | **353**, rc 1 | 353 |
| r1 `1c2249909` sources (landed ignored) | 9 (the 3 `noland` rows x 3 deaths) | 9 |
| `test_temple_log`, `test_council_a1`, `test_council_s1` on the tip | pass | pass |
| Tip without data | `SKIP`, exit 77 | SKIP |

Mutants (my own edits of the tip's `act3.cpp`, written without the earlier rounds' patches; `data/councilverify3/mutants.diff`):

| Mutant | Mismatches | Draft |
|---|---|---|
| M1 recount only while the flail round is open | 40 | 40 |
| M2 `each_player`, killer's act (killer's level only) | 69 | 69 |
| M3 flail round closes at the first death | 309 | 309 |
| M4 every player in the game, killer's act | 69 | 69 |
| M5 Khalim's Will bit ignored | 96 | 96 |
| M6b Cube round closes unless a wanted Cube failed to land | **0** | M6 0 |
| M6a Cube round closes only if at least one Cube landed | **72** | not stated |
| M7 a held Flail ignored | 252 | 252 |

M6 (the brief's question). The draft is honest that "the Cube round ignores its drop's result" is unpinned. The disassembly supports it (V read with a local disassembler; the listing is not committed, docs/process/gamecode-guard.md). At `0x5bbcf3` the slot writes `+0xe = 1` before the Cube loop. The loop calls `FUN_00559a30` at `0x5bbd23`, and nothing after the call reads `eax`: the next instructions are the counter increment and the compare with `+0x40`. The flail loop does test the result (`0x5bbcad test eax,eax`, `0x5bbcb1` counts landed, `0x5bbcc3..0x5bbcc9` sets `+0xd` only if that count is nonzero). The rows pin half of it: a Cube round with nobody needing a Cube still closes (M6a fails 72). Only the "a wanted Cube found no room" case is unpinned (M6b 0). The draft's sentence "making the Cube round also wait for a landed Cube gives 0 mismatches" is true only for the M6b reading (change 6).

Per-player callback `LAB_005bb7b0` (V read): room (`FUN_00620bb0`) -> level (`FUN_0061a1b0`) -> act (`FUN_006427f0`) == 2, record 0x13 present (a game-level lookup, `FUN_00543640`), quest word 0x12 bit 0 by the game's difficulty (`FUN_0065c310`), then `qf1`, `qf2` -> `+0x3c`, and `box` (tested for every act-2 player, Will done or not) -> `+0x40`. This matches the draft's table and d2d's `wants_flail` / `wants_cube` inside `each_in_game`.

## 2. R2: one writer of `flail_dropped` (V read, V run)

- r2 -> r3 differs in one line of `quests_act3.hpp` (the provisional `flail_dropped = flails_wanted > 0;` removed, a comment added); `act3.cpp` is byte-identical.
- Readers and writers of the Temple's `flail_dropped` in the whole tip tree: `act3.cpp:187` (recount guard, read), `act3.cpp:200` (the only writer, `landed > 0`), `quests_act3.hpp:717` (round choice, read) and the tests. The `cube_dropped` in `quests.cpp`/`quests.hpp` belongs to another quest struct. No save or serialisation path reads it. Nothing else depended on the removed write.
- Red: the r2 header with r3's `test_temple_log` aborts (rc 134, assertion at `test_temple_log.cpp:91`). The r3 header passes.

## 3. C1: only landed flails close the round (V run, V read)

Inventory fullness does not apply here: the Council's drops go to the ground, never into an inventory. The failure case is "no room on the ground". game.exe's `FUN_00559a30` returns 0 when the spot search `FUN_00555da0` finds nothing (`0x559c11` -> `0x559cc5 xor eax,eax`). d2d's `Loot::put` returns false on `find_landing` failing (`loot.hpp`, same function cited). In the 3 `noland` rows the oracle's drop answers 0 and d2d's ground is blocked: the flail round stays open on both sides. r1, which ignores the answer, fails exactly those 9 checks. Limit (as the draft says): game.exe's drop is a recorded call in the oracle. Its 0 is given, not computed from a real room. The equivalence of the two "no room" conditions rests on reading (I, low).

## 4. Draft text, commits, upstream rules (V read)

- Addresses in the Evidence table all check out against the disassembly (section 1). No private host, home path, people's name or fork branch in the PR body (from `## What changes` to the end of the Limits). Commits are authored under the owner's GitHub noreply identity with `Agent: Claude Code` and no `Co-Authored-By`. That fits both our community rule and upstream's §6.
- The single-player change is stated plainly: a lone hero with the Flail, the Will or Khalim's Will done gets no Cube. The oracle rows confirm it (`flail - 0 1 -:0:00 ...`).
- Row arithmetic: 161 = 7 alone open + 7 alone closed + 7x7x3, 47 = 1 + 1 + 45, plus 3 `noland`. Correct.
- **Upstream AGENTS.md §5 (present at `953ef361b` and on current main): "The oracle goes in the same pull request as `tools/emu/<name>.py` ... A claim whose oracle isn't committed can't be re-checked."** The PR template's "How to re-check" says the same. The draft says the oracle "is not in this tree". Our own merged Gidbinn PR (#1043, commit `d0410e91e`) shipped `tools/emu/gidbinn_pack.py` and its expect generator. `cf_council.py` (181 lines) imports `d74_orb` and `d62_mephisto_death` (about 800 lines of this repo's rig), so it cannot be dropped in as is.
- Upstream §6: "commits with a short subject line and at most three lines of body". The bodies are 10 and 9 lines. Upstream subjects carry an area prefix (`missiles: ...`, `monsters: ...`).
- The PR body does not follow `.github/pull_request_template.md`: the heading should be "Evidence from game.exe 1.14d", the Checklist (ctest numbers, labels) is missing, and so is the closing `Agent: Claude Code` line, which the template puts in the body. It also contains our internal tag "V run", and "A second, independent rebuild of the oracle gave the same 161 rows" is stale (211 rows, now reproduced three times). "1029 three-player rows match the rule the patch encodes" cites a Python model that only exists in this repo (`docs/probes/data/councilverify/rule.py.txt`), so a reviewer cannot re-check it. The poster's `--body-file` range ("from What changes to How this could be wrong") is ambiguous about whether the internal "How this could be wrong (the verifier attacks first)" section goes in.

## 5. Rebase and squash (V run)

- `git fetch upstream` (remote-tracking refs only): upstream main `fb5e7f041` is **154 commits** past the base. `git merge-tree` shows a **conflict** in `tests/CMakeLists.txt`: upstream added `elseif` branches for `test_act_hop_landing` and `test_gidbinn_pack` at the same spot. `act3.cpp` changed upstream too (the Gidbinn guardian in `act3_update`), but it does not overlap.
- Rebased by hand in a scratch tree (upstream main + the PR diff, the council `elseif` placed after the gidbinn one): it builds, and **test_council_rounds rows 211, mismatches 0**; `test_temple_log`, `test_council_a1`, `test_council_s1` pass. The expect file is unchanged.
- Squash: no. Upstream merges with merge commits, and §5 says "each commit stands alone". The Gidbinn precedent was test, oracle, fix as separate commits. Keep test then fix, and add the oracle commit between them.

## Changes (numbered, ranked)

| # | Rank | Change |
|---|---|---|
| 1 | blocker | Commit the oracle in the PR as `tools/emu/council_rounds.py` (plus the expect-format step), self-contained over upstream's `tools/emu` helpers, as `gidbinn_pack.py` did; put its exact command in "How to re-check"; delete "the oracle script and its emulator rig are not in this tree". Re-run it and confirm it still gives the 211 rows |
| 2 | high | Rebase onto current upstream main (resolve the `tests/CMakeLists.txt` `elseif` conflict as in section 5), re-run the 211 rows on the rebased build, push to the private remote the same day; keep separate commits (test, oracle, fix), no squash |
| 3 | medium | Shorten both commit bodies to at most three lines; give subjects an area prefix (`quests: ...`) |
| 4 | medium | Rebuild the PR body on the upstream template: "Evidence from game.exe 1.14d", the Checklist (`pr_guard`, ctest counts with data: name what was not run, the app targets), labels `port`, `oracle`, `test`, and the closing `Agent: Claude Code` line; drop "V run" and the internal "How this could be wrong" heading (or recast it as plain Limits), and make the poster's body range exact |
| 5 | low | Replace "a second, independent rebuild ... 161 rows" with the 211-row fact; drop the 1029 three-player claim or ship it as an oracle mode with change 1 |
| 6 | low | In Limits, say precisely which Cube rule is unpinned: the rows do pin that the Cube round closes when nobody needs a Cube (strict landed-only variant: 72 mismatches); only "a wanted Cube found no room" is unpinned, and the code reading is `0x5bbcf3` (flag set before the loop) and `0x5bbd23` (result unused) |

Not done here: `tools/pr_guard.py` was not re-run on this tip (the re-verification ran it: 0 FAIL, 0 WARN); three players not run in d2d; apps not built (same `ui.cpp` limit). Brief note: the brief named the fork at `~/d2-lab/fork/src`; it is at the d2d-lab fork checkout used by the earlier rounds.

## Reproduce

```sh
. $D2_EMU_DIR/env.sh; export D62_EMU=$EMU PN3_TOOLS=tools/emu PYTHONPATH=tools/emu CV_JOIN=1 CV_SU=1
for m in all closed noland; do nice -n 19 $PY tools/emu/cf_council.py --exe $GAMEEXE --mode $m > oracle-$m.txt; done
{ cut -d' ' -f1-7 oracle-all.txt oracle-closed.txt; cut -d' ' -f1-6 oracle-noland.txt; } | sort | diff - <(sort council_rounds.expect)
# d2d: git archive the tip, cmake -DCMAKE_BUILD_TYPE=Release -DD2D_BUILD_TESTS=ON, build test_council_rounds;
# variants: data/councilverify3/mkvar.py.txt then variants.sh.txt (swaps act3.cpp / quests_act3.hpp, D2_REQUIRE_DATA=1)
```
