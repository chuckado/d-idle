# Healer stamina PR candidate: independent verification (healerverify, 2026-12-11)

> status: result, card healerverify. Verifies `docs/probes/healer-stamina-2026-12-11.md` (on branch agent/decompnext f4ceb7a84, not yet on main) and the private fork branch `didle/healer-stamina-pr` (f339e219c, base upstream 7d2e71db1). Tags: V read (disassembly read by me today), V run (run by me today, output compared), I inferred, U not checked. Nothing pushed, nothing posted to GitHub. No game, no worker host; heavy steps on the shared d2-decomp container, own dir `/data/healerverify/` only, nice 19.

## Verdict: PASS WITH CHANGES

The code claim holds (V read + V run): game.exe's healer talk sets stamina to its maximum when below, d2d did not, the one line fixes it, the differential reproduces from scratch for the two seeds and a third, and every mutation of the fix fails the test. Before posting: two changes applied here as new local commits (oracle name and docstring, stale comments), two for the owner (commit author identity, PR body from the template). Full ctest: 858 passed, 0 failed, 14 skipped. Details in "Changes" below.

## 1. What FUN_00578d30 does (V read, my own disassembly of the 1.14d game.exe on the container)

- Entry 0x578d30, ecx = NPC record, edx = player unit, one stack argument. Owner check `FUN_00554d00` must equal the argument, else return with no effect (0x578d3c..0x578d44).
- Life (stat 6, max from `FUN_00625d10`), mana (8, `FUN_00625d60`), stamina (0xa, `FUN_00625db0`): read with `FUN_00625480`, `cmp eax, edi; jae` (unsigned) at 0x578d6c, 0x578d9c, 0x578dce; only when below: set to the max (`FUN_00627260`), client update `FUN_00548520`, changed flag = 1.
- Then: state 2 (poison) and state 1 (freeze) removed when present (`FUN_006256b0` / `FUN_006277e0`), curses `FUN_00578c20`, merc and pets through the walker `FUN_00574de0` with callback 0x578ca0. No gold, no quest bits, no party effect in this function.
- Last: `cmp [ebp-4], ebx; jne` at 0x578e48..0x578e4d, then `FUN_00553380(npc id, 0xa, 0)`: the NPC feedback runs only when something changed. The oracle's verbose mode confirms it (feedback 1 for stamina_low, all_low, frac; 0 for full, above_max, max_zero). V run.
- No life check: the function refills a unit at life 0 too (no dead gate here; the talk path decides who can talk). V read.
- Callers (V run, rel32 call/jmp scan of .text plus a raw pointer scan of every section): `FUN_00578e70` (0x578ec1, the talk; class ids 0x94, 0x201, 0xb0, 0xb2, 0x195, 0xff) and `FUN_00578ed0` (0x578fdd, a paid heal: needs-heal test, cost, gold check). `FUN_00578ed0` has no reference of any kind, matching upstream `docs/research/re/collision.md` ("No xref of any type"). So the talk is the only live path. `FUN_00578e70` is called from 0x572e90 once per interaction entry (flag at +4 set to 1 first; I, read of 0x572e60 only).
- Upstream already says it: `docs/research/re/combat.md`, "Cures": "NPC heal (FUN_00578d30 ...): life, mana, stamina to max". The d2d code lagged its own research doc. V read.
- Other heal paths in game.exe are separate functions (well `FUN_00585720`, shrines, potions) and are not touched by the PR.

## d2d callers of rules::heal (V read, fork branch, grep of components, apps, tests)

| Caller | What it is | Stamina refill right? |
|---|---|---|
| `components/game/world/tick.cpp:805` | healer talk (`is_healer(npc.hc_idx)`), then `fight.cure` | yes: the game.exe talk path above |
| `tests/test_rules.cpp:682` | unit test (life, mana only; stamina 0 and max 0) | unaffected: 0 stays 0 |
| `tests/game/test_healer_refill.cpp` | the new test | yes |

The other `heal(` hits are a different function (`ai.cpp` `heal(Monster&, int)`, `scmd::heal`). Stamina refills elsewhere in d2d (shrine 14, respawn, level-up, `fight/setup.cpp` refill) do not go through `rules::heal` and are unchanged. No caller exists that must not refill stamina, so no regression path. V read.

## 2. Differential from scratch (V run)

Fresh clone of the fork branch into `/data/healerverify/src`, own Release build (`test_healer_refill` target), oracle under `/opt/emu/bin/python`, env as in [imbue-oracle-rerun-2026-12-11](imbue-oracle-rerun-2026-12-11.md). Commands, from `src/tools/emu` (names as on f339e219c):

```sh
pn6_heal.py gen 20000 SEED > cases; pn6_heal.py game cases > game
test_healer_refill --heal-stats cases | grep -E '^[A-Za-z_]\w* -?[0-9]+( -?[0-9]+){5}$' > d2d; cmp game d2d
```

| Seed | cases | stamina below max (awk) | differ before (fix removed) | differ after | cmp | md5 (12) cases / game |
|---|---|---|---|---|---|---|
| 1 | 20,006 | 11,968 | 11,968 | 0 | identical | 0ddec1640b8e / bd03ec01470b |
| 7 | 20,006 | 11,896 | 11,896 | 0 | identical | f4387d17e0d0 / 077460af7e67 |
| 4242 (mine) | 20,006 | 11,960 | 11,960 | 0 | identical | 01505dcf07d1 / c8fc429bacb0 |

Seed 1 and 7 hashes equal the report's, so the generator is deterministic and the game answers reproduce. The embedded test (106 rows) prints OK, rc 0.

## 3. Mutation check (V run)

The test object was linked against a replacement `d2d::rules::heal` (control m0 = the fix verbatim):

| Mutant | Embedded test | differ seed 1 / 7 / 4242 |
|---|---|---|
| m0 control (fix as is) | rc 0 | 0 / 0 / 0 |
| m1 no stamina line (the parent) | abort (rc 134) | 11,968 / 11,896 / 11,960 |
| m2 stamina raised to max mana | abort | 15,949 / 15,899 / 16,038 |
| m3 stamina set to max always (lowers stamina above max) | abort | 3,985 / 4,038 / 4,043 |
| m4 stamina refilled only when life > 0 (a dead gate game.exe lacks) | abort | 2,465 / 2,482 / 2,392 |

The brief's "refilled also on poison" mutant is not expressible: `rules::heal` takes only the stats, the cures are `Fight::cure`. m4 covers the condition side instead.

## 4. Rebase, ctest, pr_guard

- Upstream main fetched today is still 7d2e71db1, the branch's base: the rebase is a no-op (local branch `healerverify/rebased` in `/data/healerverify/src`). V run.
- `python3 tools/pr_guard.py upstream/main HEAD`: 0 FAIL, 0 WARN; `--sorted`: 0 FAIL (on f339e219c and again on the branch tip with my two commits). No process launch or network use added. V run.
- `tools/presubmit.py --quick`: 0 FAIL, 3 WARN (docs-sync: no .md changed; build and gcc skipped by `--quick`). V run.
- Full ctest (V run, tree f339e219c, own Release build of `tests/all` and the `d2d` app, `D2_MPQ_DIR` = the container's game data, `ctest -j2` at nice 19): **872 tests: 858 passed, 0 failed, 14 skipped**. The first pass ran before the app was built (840 passed, 18 failed with `No such file or directory: .../apps/d2d/d2d`: smoke, coop, pad, touch and quests_act1..5); after building `d2d`, `ctest --rerun-failed`: 18 of 18 passed. Time: 307 s plus 470 s of test time; the build took about 40 minutes of the box at today's load. The 14 skips are the 13 oracle-mode tests (no emu `.venv` in `tools/emu`) and `test_exe_tables`. Earlier, with `D2_REQUIRE_DATA=1`, the 20 tests that mention a healer, `heal(`, `is_healer` or stamina: 20 passed. My two later commits change comments and the oracle's Python only; they were not rebuilt (I).

## 5. Commit hygiene against upstream AGENTS.md sections 5 to 7 (V read, fetched today)

| # | Rule | Candidate | Severity | Action |
|---|---|---|---|---|
| H1 | "The commit is theirs: their name as git author" (section 6); reference PRs #1049, #1051, #1055 use the owner's GitHub noreply identity | f339e219c is authored `Claude <noreply@anthropic.com>` | high | owner: rewrite the author before the push (`git rebase upstream/main -x 'git commit --amend --no-edit --reset-author'` with the owner identity); not done here, it rewrites the original commit |
| H2 | Comments that describe the changed code stay true (tools/review-checklist.md) | `rules.cpp` and `points.hpp` still said "Healers restore life and mana" | medium | applied: 7b2e0d7b0 |
| H3 | Oracle as `tools/emu/<name>.py`, readable to a reviewer | `pn6_heal.py`, `pn6_inc.py` (internal card name) | medium | applied: renamed `healer_refill.py`, `healer_refill_inc.py` in d4b771afb; the regenerated `.inc` and seed-1 cases are byte-identical |
| H4 | Evidence wording true to the disassembly | docstring called FUN_00553380 the "nothing changed" message; it is the change feedback | medium | applied: d4b771afb (hook renamed `feedback`) |
| H5 | Body at most 3 lines, `Agent: Claude Code` trailer | 2 body lines + trailer | ok | none |
| H6 | One claim per PR, test with the change, oracle in the PR | yes, one commit | ok; the container pipeline prefers oracle-and-test first (fails on the parent), then the fix, as #1049 and #1051 do | optional: split before the push |
| H7 | presubmit docs-sync WARN must be answered | no .md changed | low | answer in the body: combat.md "Cures" already states stamina |
| H8 | PR body follows .github/pull_request_template.md; labels asked first | decompnext draft is a free paragraph | medium | owner: fill the template (What changes, Evidence table per address, How to re-check, Checklist with ctest counts, `Agent: Claude Code`); labels `port`, `oracle`, `test` after asking |
| H9 | Registering in `d2d_oracle_tests` | not registered | ok | keep: registering would replace the CI run of the 106 embedded rows with an oracle run CI skips |

## 6. What the PR body may claim

Reproducible from the PR alone (no game files): the one-line change, the 106 embedded rows and `test_healer_refill` passing (they are game.exe's answers, copied, so CI checks d2d against them); pr_guard.
Needs game.exe 1.14d and the emu .venv (say so): the disassembly addresses, `healer_refill.py game` and the 20,006-case counts per seed (11,968 / 11,896 before, 0 after). The counts are "cases whose stamina is below its max", nothing else differs.
Must scope: the cases give the unit no other stats, so no gear raises a maximum (I: the same getters would pass it through; d2d's saved maxima are base values, `fight/setup.cpp:167`, a known gap the existing comment already names). Must not claim: ctest counts other than the ones run (858 / 0 / 14 here, on f339e219c); anything about the NPC feedback or the cure half; "matches game.exe for every player".

## Changes (local only, `/data/healerverify/src`, branch `healerverify/rebased`)

f339e219c (original, untouched) -> d4b771afb (oracle rename, docstring) -> 7b2e0d7b0 (comments). Both new commits: owner noreply identity, `Agent: Claude Code`, body at most 2 lines; pr_guard 0/0 and `--sorted` 0 on the tip. Not pushed to the private remote or anywhere (the brief says do not push; the fork rule wants fork commits pushed the same day, so the owner or the next agent pushes them or drops them).

## Load note

The 20-test subset build, the oracle runs and the mutants ran while my test build was also running, so two of my processes overlapped at times (both nice 19); the ffmpeg external project inside the first full build ran its own `make -j16`. The full test build and ctest finished inside the box; nothing of mine is left running on the container.
