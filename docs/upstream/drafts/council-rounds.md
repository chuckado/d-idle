# Draft (local, NOT posted): the Council's flail and cube rounds, PR packaging r4

> status: draft r4, 2026-12-11 (cards councilfix5 text, councilfix6 packaging: rebuilt on upstream `fb5e7f041` as the private branch `didle/council-rounds-pr4`, tip `6f4926c36`, three commits test `45b82c09b`, oracle `63a772afd`, fix `6f4926c36`; nothing posted). Replaces r2/r3. LOCAL, NOT PART OF THE PR BODY: parts 2 and 3 and this header. Part 1 is the body (the poster copies from `## What changes` through the `Agent:` line). Basis: the third verification [../../probes/council-rounds-final-verification-2026-12-11.md](../../probes/council-rounds-final-verification-2026-12-11.md) (PASS WITH CHANGES; its changes 1 to 6 are applied here or listed in part 3) and the trace [../../research/prnext3-council-rounds-2026-12-11.md](../../research/prnext3-council-rounds-2026-12-11.md). The code under test is the private fork's two-commit r3 (tip `bfdd9be9a`, on the private remote). Upstream rules followed: AGENTS.md sections 5 and 6 and `.github/pull_request_template.md` (read 2026-12-11). Our own precedent for the body: the Radament PR (#1049).

PR title: `quests: the Council's flail and cube drops count every player in Act 3 by their own level`

## Part 1: PR body (from `## What changes` to the `Agent:` line)

## What changes

When a Council leader dies, game.exe recounts (until both rounds are done) who needs a Khalim's Flail and who needs a Horadric Cube, over every player in the game, each by the act of their own level. The flail round drops that many flails and is done only if at least one landed; a later death's round drops the Cube count and is done. d2d counted only the players on the killer's level, used the killer's act for all of them, and ended the flail round at the first Council death whether or not a flail dropped.

`World::act3_kill` now counts with `each_in_game` (acting as each player, with the act of their level) and `BlackenedTempleQuest::council_died` takes the counts. The flail round ends only if a flail landed (`Loot::put` already answers false when there is no room; `act3_kill` counts the true answers). The Cube round ignores its drop's result, as game.exe does.

One single-player effect, as game.exe does it: a lone hero who already has the Flail, the Will, or Khalim's Will done now gets no Cube from the Council (the flail round stays open at every death and the Cube round is never reached). Before, that hero got a Cube at the second death if they had none.

## Evidence from game.exe 1.14d

| Address | What it shows |
|---|---|
| `FUN_00543a30` | the monster-died event calls each record of the dying unit's list (`+0x74`) |
| `FUN_005bbc00` `0x5bbc52..0x5bbc64` | the recount runs unless both flags (`+0xd`, `+0xe`) are set: it zeroes `+0x3c` and `+0x40` and walks the players with `FUN_005537d0` |
| `LAB_005bb7b0` `0x5bb7b0..0x5bb847` | per player: room (`FUN_00620bb0`), level (`FUN_0061a1b0`), act of that level (`FUN_006427f0`) is 2, record 0x13 present, word 0x12 bit 0 clear (`FUN_0065c310`), no `qf1`/`qf2` carried (`+0x3c`); no `box` carried (`+0x40`) |
| `FUN_005bbc00` `0x5bbc72..0x5bbced` | flail flag clear: code `qf1 `, `FUN_00559a30` called `+0x3c` times; `+0xd = 1` only if one landed (`0x5bbcad` tests the result, `0x5bbcc3..0x5bbcc9` set the flag) |
| `FUN_005bbc00` `0x5bbcf3` | the Cube flag (`+0xe = 1`) is set before the Cube loop |
| `FUN_005bbc00` `0x5bbd23` | the Cube loop calls `FUN_00559a30` and nothing after the call reads its result |
| `FUN_00555da0` (from `0x559c11`) | the drop returns 0 when the spot search finds no room; d2d's `Loot::put` returns false when `find_landing` fails |

## Claims (a batch only)

| Commit | Claim or change | Evidence | Re-check |
|---|---|---|---|
| 1 | test: 211 rows of Council deaths (game.exe's output, committed) against `World::act3_kill`; red on the parent | `FUN_00543a30` | `build/tests/test_council_rounds tools/emu/council_rounds.expect` |
| 2 | oracle: `tools/emu/council_rounds.py` regenerates the 211 rows from game.exe's own code | `FUN_00543a30` | the `tools/emu` call below |
| 3 | fix: the recount covers every player by their own level; the flail round closes only if a flail landed | `FUN_005bbc00`, `LAB_005bb7b0` | the same test, now green |

## How to re-check

```sh
python3 tools/pr_guard.py
cmake --build build --target test_council_rounds test_temple_log test_council_a1 test_council_s1
export D2_MPQ_DIR=<directory with d2data.mpq> D2_PATCH_INSTALLER=<the 1.14d patch installer> D2_REQUIRE_DATA=1
build/tests/test_council_rounds tools/emu/council_rounds.expect   # expect: rows 211, mismatches 0
# the oracle (needs game.exe and the emulator image, see tools/emu):
for m in all closed noland; do python3 tools/emu/council_rounds.py --exe <path to game.exe> --mode $m > oracle-$m.txt; done
{ cut -d' ' -f1-7 oracle-all.txt oracle-closed.txt; cut -d' ' -f1-6 oracle-noland.txt; } | sort | diff - <(sort tools/emu/council_rounds.expect)   # expect: no output
```

Without game data the test prints SKIP and exits 77; with `D2_REQUIRE_DATA=1` it fails instead. The expect file has one line per case: `K S LEVEL OPEN D1 D2 D3` with `CODE:COPIES:FC` per death (`noland K S D1 D2 D3` for the no-landing rows).

What the oracle runs in game.exe, unhooked: the record from the game's own factory (`FUN_00545d80`), the first-join path (`FUN_00546270`) and the closer (`FUN_00544410`) for closed records, the record constructor `FUN_005bbeb0`, `FUN_005bb550` (Council member made), the attach `FUN_005436b0` kind 0x13 on the three leaders, the carry test `FUN_00558110` over a real inventory, the superunique test `FUN_005a0180`, and `FUN_00543a30` for each death. Case inputs set by hand: the players' quest words, rooms and levels, and the drop's answer (landed, or not in the `noland` rows).

The 211 rows: 161 where the killer stands in Travincal in one of seven states, alone with the record open or closed (7 + 7), or with a second player in one of seven states on level 83, 75 or 40 (7 x 7 x 3); 47 more with the Flail in hand (1 + 1 + 45); 3 `noland` rows. Three leader deaths each. d2d side: `World::act3_kill` for the three leaders (`kill.super` 26, 27, 29), counting the items on the ground and the two round flags after each death; in the `noland` rows the kill is off every room, so only the flags are compared.

| 211 rows (`test_council_rounds`) | mismatching deaths |
|---|---|
| upstream parent plus the test | 353 |
| an earlier revision (flail round closes whether or not a flail landed) | 9 (the `noland` rows) |
| this change | **0** |
| mutant M1: recount only while the flail round is open | 40 |
| mutant M2: players on the killer's level only, killer's act | 69 |
| mutant M3: flail round closes at the first death | 309 |
| mutant M4: every player in the game, but the killer's act | 69 |
| mutant M5: Khalim's Will bit ignored | 96 |
| mutant M6: Cube round closes only if a Cube landed | 72 (strict) / 0 (only when a wanted Cube found no room) |
| mutant M7: a held Flail ignored | 252 |

The mutants are edits of `components/game/world/quests/act3.cpp`; each was run against the same 211 rows.

## Limits (said plainly)

- The Cube round's closing rule is pinned only in part. The rows pin that the Cube round closes when nobody needs a Cube (the strict landed-only variant fails 72 rows). They do not pin the case of a wanted Cube that found no room: M6 gives 0 mismatches in that reading. That case rests on the disassembly: the flag is set at `0x5bbcf3` before the loop and the drop result is unused at `0x5bbd23`.
- The game's drop is a recorded call in the oracle (landed, or not in the `noland` rows): its answer is given, not computed from a real room. That the oracle's "no room" and `Loot::put`'s "no landing" are the same condition rests on reading both functions.
- The `apps/d2d` targets were not built for this change (`apps/d2d/ui.cpp` fails to compile with GCC `-Werror=array-bounds` on the host used, a file this diff does not touch), so the app-level tests (`smoke_d2d`, `quests_act1` to `quests_act5`) did not run against the patch.
- Two players were run in d2d (the rows); three players were not.
- Record 0x10's counter (`+0x1c += landed`, `+0x27 = 1` after the flail round) is not modelled in d2d and not touched here; what reads it is not traced.
- The last death's per-player credit runs over all players in game.exe and over the killer's level only in d2d (same shape as the Baal credit); not part of this change.
- Placement of the dropped items is not compared.
- d2d's `World::carries` has no skip for list items whose item data `+0x45` is 1 (game.exe's `0x558194`); that byte's meaning is not traced and this change does not touch it.
- Two real players on different levels were not run in the game; the rows are the game's code with the players' levels as inputs. Live game: not run.

## Checklist

- [x] A test in `tests/` (`tests/game/test_council_rounds.cpp`, with its oracle output `tools/emu/council_rounds.expect`)
- [ ] C++ follows AGENTS.md "C++ house rules": the change is in `act3.cpp` and `quests_act3.hpp`; the rows marked "you" were not separately re-checked
- [ ] The finding in `docs/research/re/` (trace only): not applicable, this is a fix
- [x] `python3 tools/pr_guard.py upstream/main HEAD` passes on the rebased branch: 0 FAIL, 0 WARN
- [ ] `ctest` with the game data: not run as a whole. Rebuilt on upstream `fb5e7f041` (Release, tests only): `test_council_rounds` (211 rows, 353 mismatches on the parent, 0 with the change), `test_temple_log`, `test_council_a1`, `test_council_s1` pass; the d2d app targets were not built. Fails on main too: none seen in these targets
- [ ] Labels: `port`, `oracle`, `test` as it touches (not applied by me)

---

Agent: Claude Code

## Part 2: the commits (to be applied at rebase time; author is the owner's GitHub noreply identity, no `Co-Authored-By`)

Order: test, oracle, fix. Each stands alone as upstream asks (the Gidbinn PR #1043 did test, oracle, fix). Subject plus at most three body lines, then the trailer.

1. Test (red on the parent: 353 mismatches). Files: `tests/game/test_council_rounds.cpp`, `tools/emu/council_rounds.expect`, the `tests/CMakeLists.txt` entry.

```
quests: test the Council's flail and cube rounds against game.exe

211 oracle rows (three leader deaths each): who is counted, which
round closes, flail and cube copies. Fails on the parent: 353.

Agent: Claude Code
```

2. Oracle. File: `tools/emu/council_rounds.py` (self-contained over upstream's `tools/emu` helpers; it replaces the repo-internal `cf_council.py`, which imports two helper modules that upstream lacks).

```
oracle: tools/emu/council_rounds.py for the Council's death slot

Runs FUN_00543a30 from the real record factory, join and attach;
modes all, closed, noland. Regenerates the 211 expect rows.

Agent: Claude Code
```

3. Fix (green: 0 mismatches). Files: `components/game/world/quests/act3.cpp`, `components/rules/quests/quests_act3.hpp`.

```
quests: count Council needs per player, close the flail round on a landing

FUN_005bbc00 recounts over every player by their own level's act
(LAB_005bb7b0); the flail round ends only if a flail landed (0x5bbcc3).
The Cube drop's result is unused (0x5bbd23), as in game.exe.

Agent: Claude Code
```

## Part 3: rebase and rebuild checklist (for the later run, when the worker host is allowed again; nothing here was run)

1. Start from the private fork's r3 branch (two commits on upstream `953ef361b`; tip on the private remote). `git fetch upstream` (upstream main was `fb5e7f041` at the third verification, 154 commits ahead; it moves).
2. Rebase onto upstream main, do not squash: `git rebase upstream/main`. Expected conflict: `tests/CMakeLists.txt` (upstream added `elseif` branches for `test_act_hop_landing` and `test_gidbinn_pack` at the same spot). Keep both; put the council `elseif` after the gidbinn one. `act3_update` changed upstream (the Gidbinn guardian) but does not overlap `act3_kill`. A rebase of a pushed branch needs `--force-with-lease`: private remote only, and ask first for anything on the public fork.
3. Split into the three commits of part 2 (test, oracle, fix); no interactive rebase here, so use `git reset` and fresh commits or `git cherry-pick -n`. Messages exactly as in part 2, bodies three lines or fewer, area prefix on the subject, trailer `Agent: Claude Code`, author the owner's noreply identity, no `Co-Authored-By`. Check: `git log --format='%an %ae%n%B' upstream/main..HEAD`.
4. Write `tools/emu/council_rounds.py` (change 1 of the verification, a blocker): the oracle must ship in the PR (upstream AGENTS.md section 5 and the template's "How to re-check"). Make it self-contained over upstream's `tools/emu` helpers: fold in the parts of `d74_orb` and `d62_mephisto_death` that `cf_council.py` uses (about 800 lines of this repo's rig); same hooks and case inputs; modes `all`, `closed`, `noland`. Its output is `tools/emu/council_rounds.expect` (sorted; `all` and `closed` rows cut to fields 1-7, `noland` to 1-6).
5. Oracle run (nice 19, the worker host): `all`, `closed`, `noland` through the new script; the diff against the committed expect file must be empty (211 rows: 200 + 8 + 3), and the 8 closed rows end `a0`. Also run the old `cf_council.py` once and check both outputs are identical (the port changed no row).
6. Build the rebased tip fresh (Release, tests on, apps not built), `D2_REQUIRE_DATA=1`, real MPQs and the 1.14d patch: `test_council_rounds` must print rows 211, mismatches 0 (expectation 211/0; three runs agreed on the earlier base). Also `test_temple_log`, `test_council_a1`, `test_council_s1`.
7. Red check on the test commit alone (parent sources of `act3.cpp` and `quests_act3.hpp`): expect 353 mismatches, exit 1. Optional: re-run the mutants M1 to M7 (expect 40, 69, 309, 69, 96, 0 or 72 by the M6 reading, 252).
8. `python3 tools/pr_guard.py upstream/main HEAD`, expect 0 FAIL, 0 WARN. Update the body's checklist lines with the real numbers; change "not run" only for what ran.
9. Check the body: no fork branch names, private hosts, home paths, people's names; no internal tags (V run, V read); five short words in a row avoided. Run `go run ./cmd/leakcheck -mode fail` on this repo's copy.
10. Push to the private remote the same day and cite only that commit in our docs. Labels `port`, `oracle`, `test` and the post itself need the user's go. Poster: `gh pr create --repo psi29a/d2decomped --base main --head <public fork>:<branch> --title "<PR title above>" --body-file <the body from part 1>`.

## Part 4: packaging done (card councilfix6, 2026-12-11)

- Branch `didle/council-rounds-pr4` on the private remote, base `fb5e7f041`, three commits in the order test, oracle, fix (`45b82c09b`, `63a772afd`, `6f4926c36`); author and `Agent: Claude Code` trailer as in #1049's commits. The fix commit also carries the `test_temple_log.cpp` change of r3. The `tests/CMakeLists.txt` entry went in without conflict.
- Built on the builder host (Release, tests on, apps not built, `D2_REQUIRE_DATA=1`): `test_council_rounds` rows 211, mismatches 0 at the tip; the same test against upstream's `act3.cpp` and `quests_act3.hpp`: mismatches 353; `test_temple_log`, `test_council_a1`, `test_council_s1` pass; `pr_guard` 0 FAIL, 0 WARN.
- The oracle script `tools/emu/council_rounds.py` ships in the set (304 lines). It was NOT re-run in this card (no Wine/emulator run; the 211 rows were compared as committed): its output vs the expect file is the open re-check of step 5 above.
- Mutants M1 to M7 were not re-run on the rebased tip.
