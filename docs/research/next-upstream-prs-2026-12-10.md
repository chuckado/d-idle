# Next upstream PR candidates after Fire Hit #1034 (2026-12-10)

> status: row 78-D1 and PR B step 1 and 3 (Gidbinn drop trigger) DROPPED 2026-12-10, see [decomp78-correction-2026-12-10.md](decomp78-correction-2026-12-10.md); 78-D2 (pack size) stands.

> status: current, 2026-12-10 (card nextprs, docs-only survey: no game, no Go change, nothing posted). Reads the decomp doc set on origin/main (decomp50 to decomp79, the verify* docs) and the d2d source of the fork worktree `wt-didle-rebase-20261208` (e1c33aac0, upstream merged). Line numbers are of that tree.

Tags: **V run** a game.exe or d2d run in a harness; **V read** disassembly or source read; **S** secondary (another doc's claim, not re-read); **I** inferred; **U** unverified. A PR candidate needs, by the owner's standard (memory d2-pr-proof-standard): a differential with mismatches before > 0 and 0 after, then an independent d2-reviewer verification.

## 0. Answer

1. **Not one decomp doc from decomp69 to decomp79 names a PR candidate.** Every one says "No PR candidate" because the d2d side of each deviation was transcribed or read, not run. The earlier candidates (decomp58b Duriel HF, decomp61c Fire Hit) came with a d2d-side differential; the Duriel one was REFUTED by `decomp58c-duriel-hf-verify-2026-12-10.md` (the oracle skipped the think's own `FUN_0056deb0` call), the Fire Hit one merged as #1034.
2. **READY (best first): decomp76 D1, Baal kill credit uses the kill's level for every player.** Real rule difference, game side already run, d2d fix is a few lines, but the d2d side needs a two-player world test. Details in section 3.
3. **Second: decomp78 D1+D2 (Gidbinn drop trigger and pack size)**, pure-rules unit tests, but D1 is a signature change.
4. The rest are cosmetic, unreachable for a legal client, or not worth upstream (section 2).
5. The user's list said decomp69/70/72 D1 for Baal credit. The file that holds it is **decomp76 D1** (decomp72 D5 is a different, harmless credit point; decomp69 and decomp70 D1 are the Baal-throne "others near" test and Diablo/Act 4 rows, not kill credit).

## 1. Table

Evidence = what exists for the DEVIATION itself (game side / d2d side). "Verifier" = independent re-run so far. Size is an estimate for the fix (I).

| id | doc | what deviates | evidence | d2d file:line | size | verifier | risk | verdict |
|---|---|---|---|---|---|---|---|---|
| 76-D1 | decomp76-baal-unlock | game.exe `FUN_0058dea0` tests each player's OWN level is 132 for bits 13+0 and progression; d2d tests the KILL's level (`in_chamber`) and applies it to every player. With a second player on the Throne (131) at the kill, game gives that player bit 14 and d2d gives 13+0 (or, since `each_player` only iterates players on this level, nothing: see section 3) | game V run (`kill.txt`, "other ... 131" rows); d2d V read | `components/game/world/quests/act5.cpp:279-282` (`in_chamber`, two `each_player` lambdas), `components/rules/quests/quests_act5.cpp:631-633` (`EveQuest::reward(bits, in_chamber)`) | 1 file, about 10 lines, plus 1 test | none | low: co-op only; single player identical | READY |
| 78-D1 | decomp78-gidbinn | game: the first flagged or boss-class death anywhere drops the Gidbinn; d2d drops only when `unit_id == guardian` (leader id), at the dying unit's own spot | game V run (`decomp78-kill.txt` rows 5-36); d2d V read | `components/rules/quests/quests_act3.hpp:413` (`BladeQuest::killed(int)`), caller `components/game/world/quests/act3.cpp:199-200` | 2 to 3 files; `killed()` needs the unit's flags (signature change) | none | medium: changes which kill drops a quest item; bot kills the whole pack anyway | READY after D2 harness |
| 78-D2 | decomp78-gidbinn | pack size: game 3 to 6 uniform (400 seeds), d2d `2 + rng % 6` = 2 to 7 | game V run (`decomp78-minions.txt`); d2d V read | `components/game/world/quests/act3.cpp:304` (`party = 2 + ...`) | 1 line | none | low | READY (bundle with D1) |
| 78-D3 | decomp78-gidbinn | placement: game rings of radius 3 in a free spot of the altar's room; d2d at altar offsets (`:300`, `:307`) | V read both, effect I | `act3.cpp:300`, `:307` | needs room cell map | none | medium | NOT READY (no oracle) |
| 74-D1 | decomp74-act3-orb | flail round closes only when a drop landed (game) vs at the first counted death regardless (d2d), so a second death can open a Cube round | game V run; d2d V read | `components/rules/quests/quests_act3.hpp:711` (`BlackenedTempleQuest::council_died`) | 1 file, few lines | none | low | Only differs if every player already holds the Flail and one lacks a Cube; cheap but low value; READY for a unit test, batch candidate |
| 74-D2 | decomp74-act3-orb | game dispatcher refuses object clicks with an item on the cursor; d2d `act3_operate` has no cursor check | game V run; d2d V read of an absence | `components/game/world/objects.cpp:423-471` | small | none | low | Unreachable for a legal client? U (client may block it); NOT worth upstream alone |
| 74-D3 | decomp74-act3-orb | orb's own 29-frame FrameCnt1 event not modelled | V run game; V read d2d | `objects.cpp:447`, `:816-830` | unknown | none | none seen | NOT worth upstream (no visible effect) |
| 74-D4 | decomp74-act3-orb | mist flight time (missile Vel 2) not run on either side | I, U | `orb_mist` | n/a | none | n/a | NOT READY |
| 67-D2 | decomp67-act-hop | game refuses the caravan travel packet (0x38) outside a 50 subtile box around the NPC; d2d has no range test in the Caravan arm | game V run (`hp_caravan.py range`); d2d V read | `components/game/world/commands.cpp:173-221` (Caravan arm) | 1 file, about 4 lines + 1 test | none | low; the doc itself says "not a PR": a legal client cannot send it | READY technically, not worth a PR alone; fold into a "packet validation" bundle if one ever exists |
| 67-D4 | decomp67-act-hop | Meshif A3 to Lut Gholein: game asks spawn index 5 (group 5..9); d2d uses `lut->start` (group 0 spot) | game V run (index); d2d V read | `components/game/world/commands.cpp:397` (vs `:419` Warriv uses `spawn_at[5]`) | 1 line | none | low (arrival spot only); whether level 40 has an index-5 entry is U (fallback) | READY for a quick differential (read spawn list of level 40 with `diff_drlg.py`), lower value |
| 66-D1 | decomp66-arcane-summoner | pad landing `nearest_free` 1-2 subtiles different in 110 of 400 pads | game V run (400 cases); d2d side TRANSCRIBED (I) | pad landing code, not located | needs a `--pad-spot` mode | none | low (distance from the twin equal in all 400) | NOT READY: build the d2d runner first |
| 72-D1 / 70-D1 | decomp72, decomp70 | Baal throne "others near": octagonal < 64, flag +0xc6, alignment; d2d `Act5Ai::baal_throne` `ai/act5.cpp:261` | game V run (`d72_throne.py`, 60 cases); d2d V read, "equal by reading" | `ai/act5.cpp:261` | none known | none | unknown | NOT READY: no deviation is shown; needs the d2d harness first |
| 70-D2/D3 | decomp70 | wave spawn group size and the Rite state machine | S, U | n/a | n/a | none | n/a | NOT READY |
| 69-D5 | decomp69 | Diablo think differs in 72 of 3000 cases (open since earlier covmonai2) | S | Diablo think | unknown | none | n/a | Open fidelity work, not a PR yet |
| 72-D2 | decomp72 | refused click on 566/547 sends client event 0x13; d2d silent | game V run; d2d V read | `act4.cpp:460`, `act5.cpp:614` | tiny | none | none | Cosmetic, effect U: not worth upstream |
| 76-D2 | decomp76 | progression write uses `[game+0x6d]` vs d2d `header.active_difficulty()` | V run game; V read d2d | `open_act` | n/a | none | none | Equal in single player: not worth upstream |
| 76-D3 | decomp76 | Baal's gold: game `FUN_004bc500(seed, 1500+6000d, min(3000+6000d, 0xffff))`, d2d comment says "1500..2999"; inclusive upper bound not run | V run (args), U (bound) | `components/game/world/quests/act5.cpp:285` | 1 line if it differs | none | low | Cheap to settle: run `FUN_004bc500` natively on one seed against `store_range`; fold into the 76-D1 PR if it differs (same block) |
| 64-D1 | decomp64 | Duriel lair mismatch only in a classic game | V run | n/a | n/a | n/a | n/a | Out of scope (LoD) |
| 58-D1 | decomp58 / 58b | Duriel Holy Freeze level | was V run, REFUTED | n/a | n/a | decomp58c REFUTED | n/a | Dropped: d2d already equals game 5/5/6 |
| 68-D1 | decomp68 | town object-group pass advances a room seed (0 of 6 and 0 of 3 seeds equal) | game and d2d V run (`diff_drlg`) | cause not located | unknown | none | n/a | Real on a harness but no effect shown and no fix: lower priority; locating the cause is a decomp task |
| 65, 62, 63, 57, 60, 56, 55, 54, 53, 52, 71, 73, 75, 77, 79 | the matching decomp docs | no unfixed proven deviation (the rows I read say "No PR candidate" or "none") | S (I did not re-read each body) | n/a | n/a | n/a | n/a | No action. I grepped the PR-candidate sections only; a doc whose body lists a deviation outside that section could be missed (U) |

## 2. Not worth upstream

- 67-D2: unreachable for a legal client (the doc says "not a PR"). 74-D2, 74-D3, 72-D2, 76-D2: no visible effect or equal in single player. 67-D1, D3, D5, 72-D3..D5: equal or cosmetic.
- 66-D1 and 68-D1 have a visible harness difference but no consequence shown; they are decomposition leads, not PRs.
- Anything where "the bot plays alone" is the only effect: the maintainer's repo is a faithful port, so fidelity in co-op counts upstream even if it does not change our bot. That is the case for 76-D1 and 78-D1; judge by fidelity, not by bot effect.

## 3. The top candidate, 76-D1, in detail

- Game (decomp76 V run): `FUN_0058dea0` checks each player's own level == 132. A player on 131 (the Throne) at Baal's death gets bit 14, no progression; players in the Chamber get bits 13 and 0 and `progression = max(old, 5 x (difficulty + 1))`. The save is written in the same call (V run).
- d2d, `act5.cpp:279-282`: `in_chamber` is computed once from the KILL's level, then used for all players through `each_player`. `each_player` (`world.hpp:394-398`) iterates only players on the CURRENT level (`here(*player)`), so a hero standing on the Throne at the kill is not visited at all by either lambda: he gets neither bit 14 nor anything (V read, **I** for the consequence; `each_player_anywhere` at `world.hpp:385` is what the party share uses). Whether the second lambda was meant to cover other-level players is the question for the code (U).
- Fix shape (I): evaluate the chamber test per player (`here`-independent, `level of that player == kChamber`) with `each_player_anywhere`, keep `EveQuest::reward(bits, in_chamber)` as is. Test: a two-player world, killer in the Chamber, partner on the Throne; assert killer 13+0 and progression, partner 14 only.
- Risk: touches a fork-sensitive block (quest bits to saves). The progression byte and gold (`:285`) are in the same block; do not widen the PR past credit.

## 4. Batching under CodeRabbit's limits

`gh pr list --repo psi29a/d2decomped --author shatteredeagle --state all --limit 15` (V, fetched 2026-12-10): 14 of 15 merged within hours (#965 to #1012, #1034 merged 2026-12-10 18:40Z), one closed (#1005, "bounds-check mon_bin lookups", a hardening change with no game.exe difference). Pattern of the quick merges:

- A single mechanism applied across several sibling functions merges fine as ONE PR: #995 (ally filter plus area_reach in six functions), #996 (`FUN_005dc380` near_distance in three searches), #997 (act 2 search filters), #1010 (three search filters), #1011/#1012 (two or four functions).
- Single-topic one-function PRs (#965, #972, #978, #1034) merge equally fast.
- The only closure was a PR without a game.exe differential.

So: one PR per mechanism, bundled across sibling functions, never across unrelated mechanisms. For this survey: **PR A** = 76-D1 (+ 76-D3 if it differs: same block, same quest). **PR B** = 78-D1 and D2 (Gidbinn trigger and pack, both `BladeQuest`/act3 spawn block). 74-D1 and 67-D4 are separate mechanisms; each only as a cheap one-liner PR later, not bundled with A or B. Stay under the owner's CodeRabbit round limits (memory palimpsest hub: wait for a clean round before the next PR) by opening PR B only after PR A's review round is done.

## 5. Next steps for the top two (worker brief outline)

### PR A: Baal kill credit per player (76-D1)
1. Card for a d2-worker (or d2-decomp for the differential) in the fork worktree; exclusive: `fork-branch:didle/baal-credit`, `upstream-pr:baal-credit`. Docs here, code only in the private fork, pushed the same day.
2. Read `d76_baal.py` and `kill.txt` (decomp76 section 8) to get the game cases (one player Chamber, one on 131; killer and non-killer; three difficulties).
3. Build the d2d side: a test in `tests/game/` with a two-player `World` (one on level 132, one on 131), call the Baal kill path, record bits per player (word 40 bit 13/0/14) and the progression byte. Run BEFORE the fix: record the mismatches (expected: other-level player gets nothing or the wrong bits). Rule: before > 0.
4. Fix `act5.cpp:279-282` (per player level test; `each_player_anywhere`); run after: 0 mismatches. Also run `FUN_004bc500` natively against `store_range` for the gold bound (76-D3).
5. Commit and push to the fork (`didle/baal-credit`), per-package tests on the worker host at nice 19.
6. Independent d2-reviewer (Opus) re-runs `d76_baal.py` from the real entry (`FUN_0058dea0` with the caller `FUN_0058dd30` path of the kill, not the function in isolation: the Duriel lesson of decomp58c) and the d2d test, and checks the claim "players on other levels are not visited". Only a CONFIRMED verdict leads to a draft in `docs/upstream/drafts/`; nothing is posted without the user's go.

### PR B: Gidbinn trigger and pack (78-D1, D2)
1. Unit test on `rules::BladeQuest` as `tests/game/test_gidbinn_altar.cpp` does: `spawned`, `open`, `guardian = 7`, `killed(8)` for a unique / champion / bit 8 / boss-class unit; expected rows from `decomp78-kill.txt`. Before: mismatches on every non-guardian row.
2. Run the d2d spawn block 400 times (rng sweep), count minions per spawn, compare with `decomp78-minions.txt` (100 each of 3, 4, 5, 6). Before: 2 and 7 appear.
3. Fix: `killed(int unit_id, flags)` (signature change; callers `act3.cpp:199`), pack `3 + rng % 4` at `act3.cpp:304` (verify the game's exact draw order from the oracle first; the "uniform 3..6" is from counts, the formula is I). Leave D3 placement alone (no oracle).
4. Fork push, d2-reviewer re-run from the real entry (`FUN_005b9980`'s dispatcher), then draft.

## 6. Open questions

- Is `each_player`'s `here()` filter intended to skip the Throne player in 76-D1, or does upstream expect the second lambda to reach them? Decides whether the fix is a bug fix or a fidelity extension (U).
- Bodies of decomp53 to 63, 65, 71, 73, 75, 77, 79 were not re-read beyond their PR-candidate sections (S).
