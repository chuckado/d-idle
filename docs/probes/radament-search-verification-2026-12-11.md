# Radament search PR candidate: independent verification (2026-12-11)

> status: current, 2026-12-11 (card radverify, Opus verifier). Docs only; nothing posted, the fork branch only read. Subject: card prnext4, research doc `docs/research/prnext4-radament-search-2026-12-11.md` and draft `docs/upstream/drafts/radament-search.md` (branch agent/prnext4), fork tip `9a41ebc26` (test `217060d4a`) on upstream `db6d9cb32`.

Tags: **V run** (run here, command given), **V read** (disassembly of the stock 1.14d game.exe or source read here), **S** another doc's claim, **I** inferred, **U** unverified.

## Verdict

**PASS WITH CHANGES (draft text only; the code diff and the test stand as they are).** Every link of the causal chain re-ran or re-read here: game.exe's search from its real entry gives the same 864 rows (byte-identical); the compiled d2d test gives 48 mismatches before the fix and 0 after; the hand-written boss flags are exactly what game.exe's own champion, unique and superunique makers write in the same rig (they run there, contrary to the draft), and with maker-made units the real search drops exactly those units outside Normal; the hand-built control block cannot touch the flags under test (every byte the think reads listed); the difficulty source is one value per game on both sides. The changes are wording in the draft and the oracle docstring (below); no code change is required.

## 1. The hand-written boss flags (attack 1)

The author writes the candidate's monster data word `+0x16` by hand (champion `0xd`, unique `0x9`, superunique `0xb`) and says the makers abort in the oracle's thin level. Both halves were checked.

- **V read: what sets bit 8.** `FUN_005a0180(unit, 8)` (`5a0180..5a01a1`) is `([data + 0x16] & dx) != 0`, so the callback tests bit 8 only. The only writer of bit 8 found in the maker region `0x5a0230..0x5a5400` is `FUN_005a0320` (`or word [esi+0x16], dx` with `dx = 8` at `0x5a034a` / `0x5a0375`, unconditional once the unit is a monster with data). Its four callers (byte scan of `.text` for `call 0x5a0320`): `0x5a48f4` in `FUN_005a48c0` (the champion maker: then `or word [eax+0x16], 5` at `0x5a4905`, so `8|4|1 = 0xd`), `0x5a496e` in `FUN_005a4940` (the unique maker: `or [eax+0x16], cx` with `cx = 1` at `0x5a4967`, so `8|1 = 0x9`), `0x5a0b61` in `FUN_005a0760` (the mod roll the unique and superunique paths call; `or 1` at `0x5a0b76`), and `0x5a487b` in `FUN_005a4850` (adds a mod with bit 8 when its second argument is set; the superunique maker `FUN_005a49b0` calls it at `0x5a4c27..0x5a4e4b` with `push 1`). The superunique maker adds `2` (`0x5a4a99`). The minion path sets `0x10` (`0x5a47df`) and copies the leader's mods by bytes, with no call to `FUN_005a0320` (I: minions do not carry bit 8, which matches both sides counting a `Boss::minion`).
- **V run: the makers do run in this rig.** The top maker `FUN_005a43e0` aborts in the thin level (S, the author), but the three makers below it do not. With the oracle's own rig (`d63_search.Rig`, Sewers level 3, seed 3) on the worker host, calling the real functions on a fresh skeleton (class 3) and the real superunique maker:

  | maker (real code, nothing hooked) | unit | `+0x16` left by the maker |
  |---|---|---|
  | `FUN_005a48c0(ecx=game, edx=unit, 0)` champion | skeleton4 (3) | `0xd` |
  | `FUN_005a4940(ecx=game, edx=unit)` unique | skeleton4 (3) | `0x9` |
  | `FUN_005a49b0(x, y, 1, ecx=game, edx=room)` superunique 1 (Bonebreaker) | class 0 | `0xb` |
  | `FUN_005a49b0(x, y, 9, ...)` superunique 9 (Bone Ash) | class 276 | `0xb` |

  Exactly the hand-written values. Then the real think `FUN_005f2b10` for Radament with those units on the level, per difficulty: block `+0x14 = 1` in all three, `+0x18 = 1` on Normal and `0` on Nightmare and Hell, in-reach count `9` on Normal and `5` on Nightmare and Hell: the four maker-made units drop out outside Normal, the rest (I: the superuniques' minions and the rig's other units) stay. So the claim holds with no hand-written flag at all.
- Script (about 40 lines, run from a copy of the branch's `tools/emu/d63_search.py`, `$PY` from the emulator env): boot `d63_search.Rig()`, `e.call(0x5A48C0, 0, ecx=g, edx=u)`, `e.call(0x5A4940, ecx=g, edx=u)`, `e.call(0x5A49B0, x, y, idx, ecx=g, edx=room)`, read `r16(r32(u+0x14)+0x16)`, then the oracle's own think call and block read at `0x5f2c80` / `0x5f2c85`.

## 2. The hand-built control block (attack 2)

V read, `FUN_005f2b10` `5f2b10..5f2c85`, every read of the control block `[ebp+8]` before the search: `+0x1c` (the MonStats row, `ebx`), `+0x14` (`ebp-8`, compared with 5 at `0x5f2b8f`), `+8` (the target, `ebp-4`, only passed to `FUN_005ddf90` on the skill branches) and `+0x18` (`0x5f2b2e`, gates the first roll). Nothing else. Both rolls end in `ret` after a skill (`0x5f2b8a`, `0x5f2be9`) or fall through; neither writes the search block. The search block `ebp-0x40..-0x28` is zeroed at `0x5f2bf2..0x5f2c10` and its `+0x14` / `+0x18` are written only at `0x5f2c69` / `0x5f2c6e` from the class (`[esi+4]` vs `0xe5`) and `al = [game+0x6d]`. So the flags under test depend on the class and the difficulty byte only; the hand-built block can change how often the search is reached (the rolls), never what it counts. The reach reads `[row + diff*2 + 0x6e]` (aip5): the oracle asserts 24/27/31 on every row, and d2d reads `aip[4]` of the same difficulty. The author's claim is right.

## 3. Difficulty source in a multi-player game (attack 3)

- game.exe: the search reads the game's byte `game+0x6d` (`0x5f2c4c`); one value per game (V read).
- d2d: `World::join` (`components/game/world/setup.cpp:384-388`, fork tip) rewrites a joining player's header so they play "the game's difficulty (the first player's)"; monsters take `monster.difficulty` from `make_monster(..., difficulty)` (`ai.cpp:3589`) and summons from the owner's active difficulty, which after the join is the game's (`fight/summons.cpp:328`). V read: in d2d there is one difficulty per game too, so `monster.difficulty` equals `game+0x6d` for every monster in a co-op game. The input was already `monster.difficulty` before the fix; the PR does not change the source, only the two conditions. No change needed; the draft's "Two players: not run" can say "same input by construction (V read), not run".

## 4. Re-runs (attack 4)

- **Game side, V run.** `$PY tools/emu/rs4_search.py` (branch agent/prnext4 copy) from the real entry on the worker host: 864 lines, `cmp` byte-identical with `rs4_search.expect`, and `sort` identical with the fork's `tools/emu/radament_search.expect`. The fork's `tests/radament_search_cases.inc` holds exactly the same 864 tuples (parsed and compared as sets: equal).
- **d2d side, V run.** Both fork commits exported with `git archive` (the fork checkout untouched) into scratch trees, configured with `cmake -G Ninja -DCMAKE_BUILD_TYPE=Debug -DD2D_BUILD_APPS=ON -DD2D_BUILD_TESTS=ON` and built with `nice -n 19 cmake --build <dir> -j 6 --target test_radament_search test_act2_search test_radament_think_quest test_monster_ai` on the worker host (GCC 16.2.1); each binary run from the source root:

  | tree | `test_radament_search` | `test_act2_search` | `test_radament_think_quest` | `test_monster_ai` |
  |---|---|---|---|---|
  | `217060d4a` (upstream + test) | exit 1, **rows 864, mismatches 48** | ok (16 cases) | ok | ok |
  | `9a41ebc26` (+ fix) | exit 0, **rows 864, mismatches 0** | ok (16 cases) | ok | ok |

  The first 20 printed mismatches before the fix are all Radament in Nightmare: skeleton champion, unique and superunique (6 each) and a vampire (hUndead only) with no boss flag (2); the 36/12 split of the 48 is not printed by the test (the print stops at 20), I.
- **What "the app targets do not build under this GCC" means.** Configure needs `D2D_BUILD_APPS=ON` (with it OFF, `tests/CMakeLists.txt:113-118` fails on `$<TARGET_FILE:d2d>`: some ctest entries run the `d2d` binary). Only the four test targets were built; the `d2d` binary and the rest of `ctest` (about 2,000 targets) were not, by the author or here. The four targets above do not link the app, so the before/after result stands; what is not shown is that the fork tree's whole test set is green after the fix. Upstream CI (MSVC and its Linux validator) will build the rest; the diff touches one function in `act2.cpp`, so the risk is low (I).

## 5. PR hygiene (attack 5)

- One topic, minimal diff: V read, `git diff 217060d4a 9a41ebc26` touches only `components/game/ai/act2.cpp` (6+, 4-; two condition lines and the comment). The test commit adds the test, the rows, the oracle and its expect.
- No private paths in the fork files (grep for home paths, host names, `d2d-lab`, `didle` in the oracle, test and rows: none). The draft body names no branch; its status line does (local header, not posted).
- CodeRabbit risk, low: the test includes headers it does not use (`<cassert>`, `<cmath>`, `<iterator>`: no `assert`, no math call, no iterator helper in the file; V read by grep); its header says "a spent corpse and a shattered one are dropped" but no row has a shattered candidate (only `corpse_used`).

## Changes required before the user's go

1. **Draft "Limits" and the oracle docstring** (`radament_search.py`, `rs4_search.py`): replace "the makers themselves abort in this thin level" with what is true: the top maker `FUN_005a43e0` aborts, but `FUN_005a48c0`, `FUN_005a4940` and `FUN_005a49b0` run in this rig and leave `0xd`, `0x9`, `0xb` (section 1). Better (optional, preferred by the proof standard): make the oracle call those three makers for the champion, unique and superunique rows instead of writing `+0x16`, so no state is hand-written; the superunique rows then use a real undead superunique class (Bonebreaker, class 0) rather than skeleton4, which changes no answer (the class row's `+0xd` mask is what the test reads).
2. **Draft "Limits"** cites "the Gidbinn oracle" and `d63_spawn.py`, which are not upstream: cite the disassembly instead (bit 8 written only by `FUN_005a0320`; callers `0x5a48f4`, `0x5a496e`, `0x5a0b61`, `0x5a487b`).
3. **Draft "How this could be wrong" items 1 to 3**: mark 1 and 2 as checked (sections 1, 2) and 3 as "same input by construction" (section 3).
4. Low: drop the unused includes and the "shattered" sentence in the test header (or add a shattered row).

## Not covered

Live game (not run, as the brief asked); the full fork build and `ctest`; the frozen-candidate and quest-hook deviations (the author's D3..D5, out of this PR).
