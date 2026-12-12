# El rows of a monster swing: slots 2 and 3 take El1's numbers in game.exe, not in d2d (decompnext3, 2026-12-11)

> status: result, card decompnext3 (Sonnet; docs, `tools/emu/dn3_*` and a local fork branch; no game, no Go change, nothing pushed to GitHub, nothing posted). Heavy steps on the shared d2-decomp container, own dir `/data/decompnext3/`, nice 19, one job at a time. Tags: **V read** disassembly read today (`disasm.py`), **V run** game.exe's own code run under the emulator and compared with d2d's, **D** tables, **I** inferred, **U** unverified. Matrix rows MA18 to MA20 are the ones it touches.

## 0. Result in eight lines

1. **MA18 (mana, stamina, life drain El rows) is closed on the d2d side.** The row said "d2d drops every El row whose type is not fire, lightning, cold, poison or magic". It is stale: upstream wired the drains on 2026-12-06/07 (`9baf321c1`, `2e9fcfdb6`, `5651eb8c2`, `9f62323c7`; own oracle `monster_drain.py`), and `decomp56` (2026-12-10) compared the El stat words. I did not know that when I started and repeated the stat comparison (section 2, most of the first hour of this card); the new work is Q3 to Q6 below.
2. **El drain amounts through the real melee gate equal d2d on 2,940 of 2,940 cases (V run, new):** the El life, mana and stamina rows as `FUN_005a4f50` stores them (whole points in stats 0x3c to 0x41), through `FUN_0057dbf0` -> `FUN_0057b7d0` to the record's `+0x38 / +0x3c / +0x40`, against `rules::monster_blow`. The roll order (life, mana, stamina) and the combination of several drains agree. (Q4.)
3. **One d2d deviation is proven and fixed locally (D1): El2 and El3 take El1's min, max and length.** Cause now **V read** (decomp56 had it as I): the overlay passes mask `0x40 + slot` to `FUN_006538a0`; bit 6 of the mask is El1's numbers; the El2 and El3 groups (bits 7 and 8, `0x653c30`, `0x653ca4`) are never asked. 64 of the 867 comparable rows differ before, 0 after (V run, section 4).
4. **A second finding (D2): a chance of 0 never rolls in game.exe** (`0x5a521d`), d2d reads 0 as 100 (`monsters.cpp` `pct ? pct : 100`). It was hidden by the "max 0 means no damage" rule; the D1 fix needs it (section 4).
5. **D1 is wider than decomp56 said.** It hit "no Normal Act 1 or 2 row", true; but the 64 rows are Normal Act 3 (Will-o-the-wisp 1 in Dungeon 1 and Jungle 2), Normal Act 5 (Snow Yeti, Claw Viper 6 to 9), and Nightmare and Hell rows from Act 1 (Big Head 1 to 4 in Catacombs, Cathedral, Monastery and Caves) up (section 4).
6. **PR candidate: yes, local, unproven by a verifier.** Private fork branch `didle/el-slot-numbers` (base `7d2e71db1`, tip `6476a3c0f`, on the private remote): test and oracle, then the fix. All 853 test binaries of the unfixed build give the same exit code with the fix loaded (838 pass, 13 skip, 2 need an argument: V run, preload, section 6). Needs a rebase check, a full build and ctest, and the independent verifier before the owner's go.
7. Bot finding B1 (section 7): `internal/data/monsterdmg.go:41` reads each slot's own El columns. Effect small (it takes the strongest slot).
8. A constant extra draw of the game's melee gate on the attacker's seed (+1 on every case, with or without drains) is a harness difference (I, section 5), not a drain finding.

## 1. Questions

| Q | Question | Answer | Address | Tag |
|---|---|---|---|---|
| Q1 | Do d2d's El rows (type, min, max, length) equal the stat words game.exe writes, per class, per difficulty? | 877 comparable rows after the fix (963 before it: the rest of the 996 game cases is skipped by the compare: `rand` slots, multi-slot chance rows, rows without a d2d line); level equal on all; after the D1 fix 870 equal and 7 differ (section 3); before the fix 892 equal and 71 differ | `FUN_005a4f50` `0x5a4f50..0x5a5443`, stats 0x30 to 0x42 | V run |
| Q2 | Why do El2 and El3 differ? | Mask `0x40 + slot` = 0x40, 0x41, 0x42 reaches `FUN_006538a0`; its bit 6 group (`0x653bbc`) writes El1's min / max / length into the record; bits 7 and 8 (`0x653c30`, `0x653ca4`, El2 and El3) are never set. The slot keeps its own mode, type and chance bytes only | `0x5a51d7..0x5a51ee` (`0xffffff42 - rec`, `rec + 0xfe + slot`: sum `0x40 + slot`), `0x5a5252..0x5a525c` (`push ecx` as the mask), `0x653bbc..0x653c2f` | V read; V run (62 of 62 differing rows follow it, 0 counter-examples; 0 rows where the slot's own columns equal the game and El1's would not) |
| Q3 | Is a chance of 0 a "never"? | Yes: the slot's chance byte is tested `jbe` at `0x5a521d` (skip when below or equal 0), so a blank chance never rolls. d2d's loader uses `pct ? pct : 100` | `0x5a5219..0x5a521d`, `monsters.cpp:322` | V read; V run (Big Head 6 to 10 Normal slot 2: chance blank, game wrote nothing, 400 calls) |
| Q4 | Do the El drain rows make the same record in game.exe as in d2d? | Yes. 2,940 cases (12 life ranges x 3 mana x 2 stamina x 40 seeds, plus 100 seeds of all three): record `+0x38 / +0x3c / +0x40` equal on 2,940 of 2,940, roll order life, mana, stamina | `FUN_0057dbf0` -> `FUN_0057b7d0` -> `FUN_0057a8e0` / `FUN_0057a880` | V run |
| Q5 | Is the chance rolled at the mode start or per hit? | At the mode start (decomp56 Q7, V read). Game landing rate over 400 calls on the rows with a chance equals the table chance within 12 points on every row except the Fire Golem (level 0, no numbers): V run | `0x5a5223..0x5a523f` | V run |
| Q6 | What is the unit of El drain and El element words? | Whole points of the level's damage after the table percent (not 256ths): Wraith 3..5 at level 7 Normal, 31..62 at 36, 152..228 at 67; Black Locust stamina 7..9, 31..62, 76..152; stun the length alone. The melee gate then shifts a drain by 8 (the roll runs from `min << 8` to `max << 8`). d2d keeps the same (V run, Q1 and Q4) | stat words `0x3c..0x42` | V run |

## 2. What I repeated, and what decomp56 already had

[decomp56](../research/decomp56-melee-el-side-parts-2026-12-10.md) ran the same overlay (996 cases, `d56_el_game.py`) and found D1 (as a hypothesis with one call site), D3 (rand), the Nightmare Andariel clamp. I rebuilt an overlay harness (`tools/emu/dn3_drain.py game`, 996 game cases, each of 3 difficulties a fresh game, about 6 minutes at the container's load) before I read decomp56; the numbers agree where they overlap (level equal on all rows, the same families differ). New against decomp56: the cause as a read (Q2), the chance-0 rule (Q3), the fix and its before/after on one test, the affected spawn lists, and the drain record chain (Q4). The two harnesses were written independently, so the agreement is also a check on both.

Dead ends, kept: (a) my first compare keyed d2d's rows by the MonStats Id and showed 89 differences on the last rows of the table (Skeleton Mage, Wraith 9, Vampire 9, Will-o-the-wisp 8): that is the loader's known one-row shift after the second `cr_lancer8` (`docs/research/re/bugs.md`); the driver now takes the row by class index like the game. (b) A stat missing in the game output means 0, not "absent" (a blank min is a real 0 in the stat words); the compare drops zero words on both sides. (c) `rand` slots share the stats of the kind they roll, so the compare skips them (18 cases; decomp56 D3).

## 3. The 7 rows that still differ after the D1 fix (all outside D1)

| Row | Game | d2d | Cause | Tag |
|---|---|---|---|---|
| Fire Golem A1, 3 difficulties (level 0) | no stats (level 0 numbers are 0) | fire 5..10 | a pet class at level 0 | V run (also decomp56) |
| Andariel Nightmare, Uber Andariel A1 poison | min 240 max 130 (780 / 420) | min = max = 24 (78) | d2d clamps max up to min; the roll gives min either way (`0x57a8ac`) | V run stats, V read roll; no effect (decomp56 Q4) |
| Baal's Crab, Uber Baal A2 `frze`, Nightmare and Hell (4 rows) | nothing written in the 400 calls | cold with numbers | not explained: a `frze` row never lands (decomp56 D5) | U |

## 4. D1 and D2 in numbers (V run)

Harness: `dn3_drain.py game` (996 cases, one fresh game per difficulty) against `test_el_rows` (d2d's `rules::monster_stats` on the real loaded tables, row by class index, level taken from the game's unit); `dn3_drain.py compare`.

| | rows compared | equal | differ | of which D1 | other |
|---|---:|---:|---:|---:|---:|
| upstream main `7d2e71db1` (before) | 963 | 892 | 71 | 64 (62 slots 2 and 3 equal El1's numbers; 2 Snow Yeti Normal, where d2d also types the blank-numbers slot as no-damage) | 7 |
| with the fix (after) | 877 | 870 | 7 | 0 | 7 (section 3) |

(The row count differs by 86: the slots with a chance of 0 now have no d2d row, as in the game.) The permanent form is the committed test `test_monster_el_numbers`: 867 game rows, **64 fail before, 0 after** (the failing rows are exactly the 64 D1 rows).

Affected classes and where they spawn (Levels.txt `mon` / `nmon` / `umon` lists, D; a class with no list line is U):

| Class | Difficulties | Spawn lists |
|---|---|---|
| Big Head 1 to 4 (lightning, slot 2) | Nightmare, Hell | Act 1 Catacombs 1 to 4, Cathedral, Monastery, Caves 3 and 4 |
| Big Head 5, Will-o-the-wisp 3 | Nightmare, Hell; Will-o-the-wisp also Normal | Act 4 Mesa 2 and 3 |
| Will-o-the-wisp 1 (SC lightning, slot 2) | Normal, Nightmare, Hell | Act 3 Dungeon 1 A, B, Treasure; Jungle 2 |
| Big Head 6, Bloodlord 7, Claw Viper 6 to 9, Snow Yeti 1 and 2, Will-o-the-wisp 5 to 7 | Normal (Claw Viper, Yeti, Will-o-the-wisp), Nightmare, Hell | Act 5 ice caves, Hell 2 and 3, Siege 1, Temple Boss, Baal Temple 2, Throne Room |
| Big Head 7 to 10, Will-o-the-wisp 2, 4 and 8 | Nightmare, Hell | no level list (U) |

Sizes (V run, stat words at the unit's level): Nightmare Big Head 1 to 5 slot 2 lightning game 43..55, d2d 3..6 (level 36); Will-o-the-wisp 1 SC lightning Normal game 1..8, d2d 0..16 (level 21); Claw Viper 8 slot 2 fire Normal game 24..36, d2d 7..12 (level 38). The direction is not one-sided: d2d is stronger on the Will-o-the-wisp Normal (up to 16 against 8), weaker on Nightmare Big Heads.

The fix (fork, `components/rules/monsters/monsters.cpp`, 7 lines): in the slot loop use `per_difficulty.elements[0]` for min, max and length (and for the "does no damage" test), the slot's own chance (a blank chance skips the slot), type and mode.

## 5. Deviations D1..D4, d2d against game.exe

| id | rule, game.exe | rule, d2d | tag | differential |
|---|---|---|---|---|
| D1 | slots 2 and 3 take El1's min, max, length | each slot its own columns | V read, V run | yes, built (`dn3_drain.py`, `test_monster_el_numbers`); fixed on the fork branch |
| D2 | chance byte 0: slot skipped | 0 read as 100 | V read, V run (via D1 rows) | the same |
| D3 | `rand` slot: kind `rand(5) + 1` drawn at the overlay, stats of that kind | typed -3, no damage | V read both sides (decomp56 D3) | yes, same harness plus a seed per case (not run: 18 cases skipped) |
| D4 | the melee gate draws one more value from the attacker's seed than `monster_blow(sure = true)` on every case (3 draws against 2 with a life drain, 2 against 1 with none) | one draw less | I: the gate's hit roll that `sure` skips; the amounts are equal, only the seed after differs | partly (`dn3_chain.py compare` shows it; a non-sure call with the same gate flags would settle it: U) |

## 6. PR candidate

Local branch `didle/el-slot-numbers` on the private fork remote, base `7d2e71db1` (upstream main when the healer and imbue branches were cut; whether upstream moved is U, rebase check needed), tip `6476a3c0f`:

1. `47ddaf1eb` test and oracle: `tools/emu/el_rows.py`, `tests/monster_el_rows_cases.inc` (867 game rows), `tests/game/test_monster_el_numbers.cpp`. Red on the parent (64 of 867).
2. `889febb55` fix (above). Green (867 of 867).
3. `6476a3c0f` scratch drivers of the differentials (not built by cmake).

Proof status against the standard: differential vs game.exe's own code, mismatches before 64, after 0 (V run); cause read (V read); the 853 test binaries of a build of the unfixed tree (the healer-verification build, same upstream base) give the same exit code with the fixed `monsters.cpp` loaded with `LD_PRELOAD`: 838 pass, 13 skip (oracle modes, no argument), 2 exit 1 with and without the fix (`test_act_hop_landing`, `test_gidbinn_pack`: they need their EXPECT argument, which ctest passes and this pass did not), 0 differ; a first pass over the 133 tests that mention monster stats, elements or `make_monster` gave the same. V run, but a preload is not a rebuild. Open: a full ctest on a rebuilt tree with the arguments, the rebase, the independent verifier (d2-reviewer, own harness), `pr_guard` and presubmit. Not posted; draft text in [docs/upstream/drafts/el-slot-numbers.md](../upstream/drafts/el-slot-numbers.md).

## 7. Bot findings B1.. (described, not changed)

- B1. `internal/data/monsterdmg.go:41`: the peak elemental hit is the maximum over the three El slots, each from its own columns (`MonElem`, `internal/data/monsters.go:88`). Game slots 2 and 3 carry El1's numbers (D1), so on a row such as Nightmare Big Head 1 the game's slot 2 is as strong as El1's (43..55) and the bot's own columns say 3..6; the bot's peak is the same only where El1 is the stronger slot (I, not checked per row), and the type of the slot 2 numbers is its own type in both. Effect small to none in the peak, wrong in the slot's size (I).
- B2. `internal/combat/hard.go:40`, `:63`, `:128`: the mana burn watch reads only `AffixManaBurn`. A plain Specter or Apparition drains mana through its El row (Q4: 3 to 5, 38 to 69 and 46 to 84 points at their levels, d2d equal), and the bot has no watch for it (unchanged from act2 monster fidelity C B1; the d2d side is now modelled, so the finding is live on d2d too, I).
- B3. [fidelity-matrix MA18](../research/fidelity-matrix.md) and [fidelity-open-items rank 3](../research/fidelity-open-items-2026-12-05.md) still say "d2d drops the drain rows, EASIER": stale since 2026-12-07 (section 8).

## 8. Matrix and doc cell updates (proposed text, not applied)

- **MA18:** replace "DEV ... d2d drops every El row ..." by: "the El drain rows (mana, stamina, life) and stun are wired in d2d since upstream 9baf321c1 / 2e9fcfdb6 (2026-12-06/07). V run, decompnext3: stat words equal on every typed row of all three difficulties (877 rows) and the record the drains make through the melee gate equal on 2,940 of 2,940 cases (`dn3_drain.py`, `dn3_chain.py`); the roll order is life, mana, stamina. Open: the hero-side effect (stamina and stun on a hero defender) U, the extra hit-roll draw of the gate (D4) I." Status DEV -> OD.
- **MA19 / MA20:** "El slots 2 and 3: game.exe gives them El1's numbers (decomp56 D1, cause V read `0x5a51d7`, `0x653bbc`); a chance of 0 never rolls (V read `0x5a521d`); d2d fix on local branch didle/el-slot-numbers (64 of 867 rows fail before, 0 after)."
- **fidelity-open-items rank 3:** closed for the El drains (above); rank 16 (Foul Crow Nest, Arach, Fetish) unchanged.
- **decomp56 D1:** upgrade "I (one call site)" to "V read: mask `0x40 + slot`"; "affects no Normal Act 1 or 2 row" stays true, "none reachable" is not: Normal Act 3 and Act 5 rows and Nightmare Act 1 rows are affected (section 4).
- **decomp56 section 11 open item** "why `FUN_006538a0` returns El1's numbers for the other slots": answered by Q2.

## 9. Drill recipe for the fork verbs (NOT run; lab binary per `docs/d2d-fork.md`, verbs `docs/forkdbg.md`)

- U1 (D1 on a Normal row): `debug goto` an Act 3 Dungeon 1 level, `debug spawn willowisp1 1 near`, stand in its cast range with a large life pool, `debug stat` for the resists, `step` and `dump stats` after each lightning cast: the lightning part should be 1 to 8 whole points at level 21 on game.exe, 0 to 16 on d2d before the fix. Statistical: the cast has its chance.
- U2 (Nightmare Act 1): set the difficulty (`docs/forkcheats.md`), `debug goto` Catacombs 3, `debug spawn bighead1 1 near`, take a few swings: the lightning part of the hit should reach 43 to 55 on game.exe at level 36 and 3 to 6 on d2d before the fix.
- U3 (the drain on a hero, MA18): `debug goto` a tomb level, `debug mana full`, `debug spawn wraith4 1 near`, `step` 25 at a time and `dump stats` for the mana after each landed hit: the loss per hit should be in 46 to 84 points at level 20, equal on d2d (Q4) and game.exe.

## 10. How to re-run (container, nice 19, one job)

Environment (as in [imbue-oracle-rerun](imbue-oracle-rerun-2026-12-11.md)): `D2_MPQ_DIR` the game data directory, `D2_PATCH_INSTALLER` the 1.14d patch installer, `D2_BUILD` a build tree that holds `tools/mpq-cat/mpq-cat`, `/opt/emu/bin/python`. `MONSTATS.txt` from `mpq-cat <dir> 'data\global\excel\monstats.txt'`.

```sh
cd <fork checkout>/tools/emu                                  # branch didle/el-slot-numbers
python el_rows.py game MONSTATS.txt > game.txt                 # about 6 minutes, 996 cases
python el_rows.py cases game.txt MONSTATS.txt > cases.txt
el_rows_dump cases.txt | grep -E '^[a-z0-9_]+ [0-9] ' > d2d.txt   # tools/emu/dn3/el_rows_dump.cpp, linked like test_mana_burn
python el_rows.py compare game.txt d2d.txt
python dn3/el_chain.py gen > ch.txt; python dn3/el_chain.py game ch.txt > chg.txt   # next to life_apply.py and mana_burn.py; 2 seconds
el_chain_dump ch.txt > chd.txt; python dn3/el_chain.py compare chg.txt chd.txt     # record equal, seed after differs by one draw (D4)
```

Repo-side copies of the harness scripts: `tools/emu/dn3_drain.py`, `tools/emu/dn3_chain.py` (this repo; the fork branch carries `el_rows.py` and `dn3/el_chain.py` as the same code under upstream-style names).

Cost on the container: one overlay run about 6 minutes (4 to 5 CPU minutes), the chain 2 seconds, the regression pass about 12 minutes of nice 19 time; load stayed under 4; own files under `/data/decompnext3/`; nothing outside it touched (the other agents' build trees were read, never written).

## 11. Open and unverified

- Full ctest of the branch on a rebuilt tree with the oracle arguments (V run only for the parameterless preload pass of 853 binaries; the argument tests `act_hop_landing`, `gidbinn_pack` and the 13 oracle-mode skips were not exercised).
- Rebase on current upstream main (U); upstream may have touched `monster_stats` or the loader since `7d2e71db1`.
- Independent verification (d2d reviewer, own harness) before the owner is asked: the claim rests on one harness family (mine plus decomp56's, written separately).
- Frze rows (Baal's Crab, Uber Baal): game writes nothing in 400 calls (U), left alone by the fix.
- D3 `rand` slots and D4 (the extra draw): see section 5.
- Hero-side effects of stun, stamina and life drain (apply path): `monster_drain.py` (upstream) covers the record apply with made-up records; not re-run here.

Missing glossary term: "El side part" (decomp56 asked for it too); "El slot" (one of El1, El2, El3 of a MonStats row).
