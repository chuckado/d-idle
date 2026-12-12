# Verification: the Gidbinn guardian roll PR candidate (2026-12-11)

> status: current (card gidgverify, docs only). Independent verification of prnext2 (task-55400): trace `docs/research/pn2-gidbinn-guardian-2026-12-10.md` and draft `docs/upstream/drafts/gidbinn-guardian-roll.md` on branch `agent/prnext2`, private fork branch `didle/gidbinn-pack-pr` tip `c099fb929` (read only, nothing pushed or edited there). Method per docs/process/upstream-pr-standard.md and the two earlier verifications ([gidbinn-pr-verification](gidbinn-pr-verification-2026-12-10.md) FAILED for hand-attached oracle state).

Tags: **V read** disassembly or source read here, **V run** run here, **I** inferred, **U** unverified.

## Verdict: PASS WITH CHANGES

The claim holds and is now proven **seed by seed**, not only as an outcome set: given game.exe's own game-seed state just before the timer's call, the patched d2d makes the same guardian (kind, exact mod ids in order, pack size) in **450 of 450** rows; the parent makes none of them (section 3). The changes below are to the test and the draft; the 14-line fix in `act3.cpp` needs no change.

## 1. Entry path (item 1, 2, 7: V read)

| Step | Evidence | Tag |
|---|---|---|
| The timer `FUN_005b9a30` gates on the record (`[esi+0x18]==1`, `[esi+3]!=0`, `[esi+2]==0`), takes the room at the altar's spot `FUN_00619da0([game+0xc4], [esi+8], [esi+0xc])`, lists it and its neighbours (`FUN_00619790`) and looks for a type-0 unit (player) in their unit lists (`5b9a94..5b9aa1`) | `5b9a30..5b9ab2` | V read |
| On a player it calls `FUN_005b9930(ecx = game, edx = the altar's room)` with `esi` still the record data, then sets the death slot `[game+0xc0] = 0x5b9980` | `5b9abd..5b9aca` | V read |
| Between the gate and the call nothing draws a seed (room lookup and neighbour list only) | same | V read |
| `FUN_005b9930` pushes `0, 0x197, 1, 0, 0, 1` into `FUN_005a43e0`; there `[ebp+0x10] = 1` is pushed as the second stack argument of `FUN_005a0760` (the champion flag), x, y = 0, 0 (free spot) | `5b9930..5b9943`, `5a4412..5a4419` | V read |
| `FUN_005a2120` gets `ecx = 3`, `eax = 6`; `FUN_005a0c00` returns on data flag 4 (`5a0c14`) and otherwise draws `rand(max - min + 1) + min` on `unit + 0x20` (`5a0c44..5a0c55`) | `5a441e..5a442c`, `5a0c00..5a0c55` | V read |

So the oracle's entry (calling `FUN_005b9930` with the room of the altar's spot) is exactly the timer's call; the player-in-room gate decides only WHETHER the call happens, not its inputs or draws. W7 / item 2 are answered by reading; running the timer with a real player unit in the emulator was not done (not needed for the claim).

Item 3 (all rooms up): the call happens only with a player in the altar's room or a neighbour, so that 3x3 block is up in a real game too; the leader is placed in the altar's room and the pack at radius 3 round it (draft). A smaller active set could only make a placement fail (fewer fetishes than rolled); 330 of 330 unique rows here made exactly the rolled count (section 2). Tag: I for the real-game claim, V run for the oracle.

## 2. The oracle's own seeds explain every row (items 4, 5, 6: V run)

The oracle line records `gamestream` (game seed before the call) and `roll_seed` (unit seed at `FUN_005a0760` entry). Python check on the 450 committed rows, D2 seed step `lo * 0x6AC690C5 + hi`:

- **Unit seed origin**: in 450 of 450 rows the unit seed = `{lo = one step of the game seed, hi = 666}` advanced by **exactly 3 draws** before the roll (look, variant or region set, life). Nothing else draws in between; no MonEquip or MonProp draw comes before the roll for class 407 (answers W5 / item 5 on the game side).
- **Champion**: first draw `% 100 < 20` (MonUMod constants row 0) equals the leader's flag 4 in 450 of 450 rows.
- **Pack**: for the 333 uniques, `(draw[n + 2] & 3) + 3` (draw 0 champion test, 1 the `rand(1)` count draw, one draw per mod, then the pack) equals the pack size in 333 of 333.
- **26 percent**: 117 champions of 450 (the trace's "120 of 450 / 330 uniques" in section 0 and Q4/Q5 is a typo for 117 / 333; its table says 117). The rule applied to the recorded seeds gives exactly those 117, so the excess over 20 percent is in the sample of unit seeds, not in the rule. Rows are not correlated across difficulties (same seed number, three difficulties: the three game seeds differ in 150 of 150, outcome agreement 63 of 150 against 63 expected if independent). Random unit seeds through the same 3 draws give 20.1 percent (200k samples). Whether the emulator's game seeds after `new_game` are biased is U and does not matter once the comparison is per seed.

## 3. d2d re-run, seed by seed (items 4, 7: V run)

Per-seed comparison IS possible (item 4): game.exe takes the guardian's unit seed from one step of the game seed, and d2d's `act3_update` takes it from `fight.spawning.game.next()` with the same `Rng{value}` (hi 666). So a test can set `fight.spawning.game` to the oracle's `gamestream` and compare row by row. The draft's "the draws cannot line up" is wrong after the fix.

Harness (scratch, not committed anywhere): `git archive c099fb929` of the fork, its `test_gidbinn_pack.cpp` changed to read the raw oracle file and, for each row, reset `world.fight.spawning.game = {gamestream}` before every tick until the guardian is made; compare kind, mod ids in order, and pack (monsters naming the guardian as leader). Built with clang, Release, `nice -n 19 ninja -j6` on the worker host; run with the real 1.14d data, `D2_REQUIRE_DATA=1`. The parent column is the same build with `act3.cpp` of `953ef361b`.

| tree | rows identical (kind, mod ids, pack) | mismatches |
|---|---|---|
| parent `953ef361b` + test | 0 of 450 (every row: a unique with no mods and a pack of 2 to 7) | **450** |
| tip `c099fb929` | **450 of 450** (117 champions with the same single mod id, 333 uniques with the same 1 / 2 / 3 mod ids and pack 3..6) | **0** |

This also answers item 5 on the d2d side: d2d's `make_monster` plus `own.next()` puts the roll on the same draw as game.exe for class 407 on level 78 (the identical mod ids would fail otherwise). The missing `monster_gear` walk in the fix is harmless here because there is nothing to walk before the roll (V run by the identity; general claim for other classes not made).

Hand-set d2d state (item 1): the test still places the hero by assignment and calls `World::operate` directly, as the draft says. The fix's code path (the spawn block in `act3_update`) runs unchanged under the real quest clock; the click and the player-in-room gate are d2d's own and outside the claim (V read: the spawn block reads no player state but `game_players()` and the active difficulty). Not run with `cmd::Interact`: U, low risk.

## 4. Findings

| rank | finding | file | recommendation |
|---|---|---|---|
| high | The committed test compares outcome SETS; with 100 runs per difficulty a set test passes any rule that produces the five shapes, whatever the rate or which mods. Per-seed is possible and passes 450/450 | fork `tests/game/test_gidbinn_pack.cpp` | Make the test per seed: extend `gidbinn_pack_expect.py` to emit `game SEED DIFF KIND MODIDS PACK GLO GHI`, set `fight.spawning.game` from `GLO GHI` before each tick, compare exact mod ids and pack per row; keep the set summary as a printout only |
| high | Draft "Limits" says the two sides draw from different streams and the draws cannot line up | draft, section "Limits" bullet 1 | Replace with the per-seed result (450/450 after, parent column) and the command |
| medium | Trace section 0 item 1 and Q4/Q5 say 120 champions / 330 uniques; the data and its own table say 117 / 333 | `pn2-gidbinn-guardian-2026-12-10.md` | Fix the numbers (pn2 card owner) |
| medium | Oracle docstring is stale: names `pn2_gidpack.py`, claims a hook on `FUN_00555230` and `FUN_005b2f20` (only `FUN_005a0760` entry is read for the seed; `made` is collected and never printed), and a line format the script does not print | fork `tools/emu/gidbinn_pack.py` lines 1-14, 71 | Rewrite the docstring to the printed line; drop the unused `on_make` hook or print it. A reviewer bot will flag both |
| low | Draft "How this could be wrong" item 4 (unit seed through MonProp/MonEquip before the roll) is now answered | draft | Mark it answered: exactly 3 draws, per-seed identity |
| low | Draft item 2 (run from `FUN_005b9a30`) is answered by reading: the timer adds a gate and no draws | draft | Cite `5b9a94..5b9ac2` |
| low | The fix places fetishes at fixed offsets round the altar, game.exe at radius 3 round the leader with a free-spot search | `act3.cpp` (unchanged lines) | Not this PR's topic; say "placement unchanged" in the draft |

Minimal diff and wording (item 8): one mechanism, one file plus test, oracle and expect; the fix reuses `rules::roll_boss` and the `own(4) + 3` pack of `objgroups.cpp` `lone_pack` (the same `FUN_005a43e0` path). Draft has no private paths or hostnames (V read); its V/U wording is honest apart from the "cannot line up" bullet. Upstream may ask why `lone_pack` is not called directly; a one-line answer (the quest places at the altar, not at a room spot) belongs in the draft.

## 5. Not done

Live game: not run. Two players: not run. The emulator was not re-run (the committed 450 rows were re-analysed; their internal consistency with the rule is the check). Timer run with a player unit in the emulator: not done (V read instead).
