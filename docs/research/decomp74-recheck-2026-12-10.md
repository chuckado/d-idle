# decomp74 recheck: which units get quest record 0x13, from game.exe's own attach path (2026-12-10)

> status: current, 2026-12-10 (card councilre, Sonnet; docs and tools/emu only: no game, no Go change, nothing pushed). Follows the audit row of the decomp78 correction (branch agent/gidfix, not yet on main) ("an oracle must derive attachment from the game's own attach path"): [decomp74](decomp74-act3-orb-2026-12-10.md) ran the Council slot `FUN_005bbc00` on hand-bound units and said the bind was S/U. This doc runs the real attach.

Tags: **V run** game.exe 1.14d code run under the emulator on the real room population (`tools/emu/cr_attach.py`, data in `docs/research/data/councilre/`); **V read** disassembly (`tools/emu/dc22_dis.py`); **D** MPQ table; **I** inferred; **U** unverified.

## 0. Verdicts

| Claim | Verdict | In one line |
|---|---|---|
| decomp74 Q5 slot rule (first death `qf1`, second `box`, class 366 skipped) | **CONFIRMED** (rule of the slot, unchanged) | The slot ran on hand-bound units; the real attach binds the same classes the slot handles (below). |
| decomp74 Q6 "which units carry record 0x13: the three leaders only, or also their company: S, not run (U)" | **CHANGED, now V run** | Exactly **four** units per Travincal: the three leaders (superuniques 26, 27, 29) and the orb monster (class 366). Company never; class 347 never. 9 of 9 runs. |
| decomp74 Q6 / D1 text "the flail drops at the first death of the game" (docs/act3.md draft rows) | **CHANGED** | At the first death of a **bound** unit: one of the three leaders, not a company member (class 345 / 346 minions carry no record, so their death runs no slot). |
| decomp68 "the Council is classes 345, 345, 346; no class 347 in Travincal" | **CONFIRMED** (V run, 9 more runs, 0 units of class 347) | and class 347 has no attach path at all (section 1, Q3). |
| "the dead class-347 script" (decomp74 B2) | **CONFIRMED, sharper** | Not a game script: the bot's third script can never match in Travincal; in Durance 3 four class-347 units exist but carry no quest record. |
| Orb monster (class 366) shares the slot | **CONFIRMED (V run)** | Gets record 0x13 through `FUN_005b1cf0` (BaseId 366), one per Travincal. |

## 1. Questions

| Q | Question | Answer | Where | Tag |
|---|---|---|---|---|
| Q1 | Which function attaches record 0x13 to a monster? | The real attach is `FUN_005436b0(ECX game, EDX unit, kind on the stack)`: it finds the record (`FUN_00543640`, game +0x10f4 list) and pushes it on the unit's record list at unit +0x74 (`FUN_005435c0`: head insert, no duplicates). Callers with kind 0x13: `0x5a4641`, `0x5a4c47` and `0x5b1e47`. | `0x5436b0`, `0x5435c0` | V read, V run (hook on entry, list at +0x74 non-empty afterwards) |
| Q2 | Which monsters get it from the superunique makers? | Two makers of a unique monster switch on the **superunique id**: the one ending at `0x5a4672` (9 args; the id is its last argument, stored into monster data +0x26) and the one at `0x5a4b60` (reads the SuperUniques row +8). Both map ids **26, 27, 29** to the 0x13 arm (`0x5a463b`, `0x5a4c41`) and nothing else (42 other ids are no-ops or other records). SuperUniques 26 = class 345, 27 = class 346, 29 = class 345 (decomp68). Company units are made by the minion maker `FUN_005a2120` and never run this switch. | `0x5a45b8` (byte table `0x5a46a0`, jump table `0x5a4680`), `0x5a4be4` (`0x5a4ea4`, `0x5a4e7c`) | V read (tables decoded), V run (9 of 9 runs: 2 x class 345 with word 26 and 29, 1 x class 346 with word 27) |
| Q3 | Which monsters get it through the act-boss prelude `FUN_005b1cf0`? | The prelude switches on MonStats **BaseId** (row +2): 156, 175, 211, 229, 242, 243, 250, 256, 267, 284, 292, 340..343, 366, 402, 407, 409 and 0x1b2, 0x20e, 0x21c, 0x220 have arms; all other ids (including 345, 346, 347) fall to the no-op arm `0x5b2058`. **Only BaseId 366 pushes 0x13** (`0x5b1e41`, with flag 0x20000 and a stat call); 407 pushes 0x11 (the Gidbinn guardian, decomp78 correction); 340..343 only set flag 0x20000. | `0x5b1d4f..0x5b2058`, tables `0x5b2060`, `0x5b20a4` | V read, V run (the prelude ran on all 83 units of the Travincal population) |
| Q4 | Run: which units of the real Travincal population carry 0x13? | Normal / Nightmare / Hell, seeds 1 to 3 (9 runs, identical): class 345: 4 / 5 / 6 units made, **2** with 0x13 (superunique words 26 and 29); class 346: 3 / 4 / 5 made, **1** with 0x13 (word 27); class 366: 1 made, 1 with 0x13. No unit of class 347. Durance 3 (2 seeds): class 346 x1 and class 347 x4: **none** has 0x13; class 346 there carries record 0x12 and Mephisto (242) record 0x14. | `docs/research/data/councilre/L83_d*_s*.txt`, `L102_d0_s*.txt` | V run |
| Q5 | Where is the orb monster's id stored for the orb's break? | Record init (just before `0x5bbbc1`): it makes a class `0x16e` monster (`FUN_005b3090`), sets flag 0x20000 and stores its unit id in record data +0x2c (`0x5bbbf6`), a flag at +0x28. The orb's break (decomp74 Q3) kills the unit with that id. | `0x5bbbd4..0x5bbbf9` | V read; not run (U for the order of the init against the population, which is a second path to the same unit: both give class 366 the record) |
| Q6 | What are records 0x12 and 0x14 on the Council members? | One class 345 leader in Travincal and the class 346 member in Durance 3 get kind 0x12; Mephisto gets 0x14. Not identified here. | the attach log, `L83_d0_s1.txt` | V run (that they exist), U (what they are) |

## 2. Deviation list (d2d vs game.exe)

| Dn | Rule on both sides | Tag | Differential |
|---|---|---|---|
| D1 | game.exe: record 0x13 on the three leaders (superunique 26, 27, 29) and the orb monster only; company never; so a death of a company unit runs no slot and counts nothing. d2d `BlackenedTempleQuest::council_died` (`quests_act3.hpp:711`, decomp74 D1) counts "counted deaths" of whichever units it registers; **whether d2d registers the company** was not read here | V run (game), U (d2d side) | Game side done (`cr_attach.py`). d2d side: read how `quests_act3.hpp` binds the Council (by class or by superunique id) and run a unit test killing a company unit first: the flail must not drop |
| D2 | game.exe makes class 347 only in Durance 3, never bound. d2d: not read here | V run (game), U (d2d) | list d2d's Travincal population for class 347 (should be none) |

No PR candidate: no d2d-side harness ran; D1 would need one.

## 3. Bot findings (described, not changed). The held branch `agent/w-act3` (tip `95d94052d`) is read from git, not edited

| B | Finding | Verdict |
|---|---|---|
| B1 | `internal/boss/act3.go:25..32,45..47` (roster `{345, 345, 346}`, no class-347 script, `CouncilNames` unchanged) | **Still right.** The three bound leaders are two class 345 and one class 346 (Q2, Q4), and no class 347 is ever bound (Q3) or spawned in Travincal. The 95 s idle walk of the old third script is gone. |
| B2 | `internal/boss/act3.go:56..58` (the `council()` script: `Match{Class: class, UniqueNo: -1}`): a class 345 match cannot tell a leader from company. Travincal has 4 to 6 class 345 and 3 to 5 class 346 units (Q4) and only 2 and 1 carry the record. The first script may kill a company unit, which counts nothing, and the Flail does not drop until a leader dies | **STILL U / risk.** The sweep (`PostClear: 40`) kills the rest, so the chain ends, but "first kill drops the Flail" is not true. The leaders can be told apart: superunique ids 26, 27, 29 (data +0x26; the bot's `UniqueNo` field, whether it reads that word is U) |
| B3 | `internal/boss/act3.go` comment "the Flail drops at the first death (owner decision, V decomp74)" and the loot spec asking for it by name | **CHANGED text:** "the first death of one of the three leaders (V run decomp74 recheck); a company death drops nothing". Behaviour unaffected: the loot spec asks for the Flail by name, whoever died first |
| B4 | `cmd/d2bot/objects.go` (`"Durance stairs"` spec, `objOperableMode`, `waitOperable`, `objOperableWait` 12 s) and `internal/task/act3.go:236` | **Unaffected, still right** (decomp74 Q7, Q8: mode 2 only, about 219 frames after the break, flight time I, 12 s wait is above it). It rests on the orb monster (class 366) carrying the record (now V run, Q4) and on the orb's break, not on the Council. The flight time stays U (decomp74 D4) |
| B5 | `internal/boss/act3.go:42..46` comment "which of the six Council superuniques (SU 26..31) holds which class ... is U" | **CHANGED text:** bound are 26 (class 345), 27 (class 346), 29 (class 345); 28, 30, 31 are never bound (Q2). Whether they spawn at all in Travincal: never seen in 9 runs |

**Must w-act3 change or be held?** Not held on the Council: its roster and the stairs click stand. It needs **one text correction** (B3, B5) and should not claim "first death drops the Flail" for any Council-class unit. B2 is an improvement, not a blocker.

## 4. Matrix and doc updates (proposed text)

- `docs/act3.md` row High Council: "three bosses, superuniques 26, 27, 29 (class 345, 346, 345); the quest record is attached by the superunique makers (`0x5a4641`, `0x5a4c47`) to these three only and by the act-boss prelude to the orb monster (class 366); their company and class 347 carry none; the Flail drops at the first death of a leader, a Cube at the second (V run, decomp74 recheck)".
- decomp74 Q6 tag: "which units carry record 0x13": S/U becomes V run (this doc).
- decomp78 correction audit row for decomp74: closed by this doc.

## 5. Drill recipe (lab fork verbs; nothing run here)

| What | Verb | Expected |
|---|---|---|
| Company does not count | `debug goto 83`, list monsters, `debug mon set <company 345 id> life 1`, kill it, `dump items` on the ground | no `qf1`; then a leader: `qf1` |
| Class 347 | `debug goto 102`, list monsters | class 347 x4, none quest-bound |
| Unique number of the leaders | list monsters with their unique numbers in Travincal | 26, 27, 29 on the three leaders |

## 6. Method and files

`tools/emu/cr_attach.sh LEVEL DIFF FIRST LAST OUTDIR` copies `tools/emu/cr_attach.py` next to upstream `monsters.py` and runs the real room population (`d68_mon.py`'s oracle, quest calls stubbed as there) with observation-only hooks on `FUN_00552df0` (unit made), `FUN_005b1cf0` and `FUN_005436b0`. Nothing is attached by hand. Dead ends: a first scan with capstone's linear sweep found no callers (data inside `.text` desynced it); a byte scan of `E8/E9` relative calls found them. The 0x12 and 0x14 records are not identified (Q6).

## Shared-file lines for the merger

BACKLOG: decomp74 recheck (councilre): record 0x13 binds exactly the three Council leaders (superuniques 26, 27, 29) and the orb monster, by the game's own attach path, V run 9 of 9; no class 347, no company; w-act3 roster and stairs stand, two comments to sharpen.
CHANGELOG: docs: decomp74 recheck of which units carry quest record 0x13.
