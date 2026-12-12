# decomp78: the Gidbinn guardian pack (Blade of the Old Religion), game.exe vs d2d vs bot (2026-12-10)

> status: PARTLY RETRACTED 2026-12-10: the drop-trigger claim (section 0 item 3, Q3, D1, B3, section 6 text, "first flagged death anywhere") is false; see [decomp78-correction-2026-12-10.md](decomp78-correction-2026-12-10.md). Pack class and count, timer, hand-in and the skip decision survive.

> status: current, 2026-12-10 (card decomp78, Sonnet; docs, `tools/emu/d78_*` and `docs/research/data/decomp78-*` only: no game, no Go change, no fork change, nothing pushed or posted). Closes Q8 left open by [decomp77](decomp77-act3-chain-2026-12-10.md). Method as [decomp58c](decomp58c-duriel-hf-verify-2026-12-10.md) and decomp74/77: the oracle starts at the real entry of the function whose behaviour is claimed (the death event dispatcher `FUN_00543a30`, the timer callback `FUN_005b9a30`), on the decomp74 rig with the real 1.14d tables booted.

Tags: **V run** game.exe's own code under the emulator; **V read** disassembly; **D** tables from the MPQs (`mpq-cat`); **S** an upstream trace (`docs/research/re/quests-act3.md` of the upstream checkout) or the d2d source of that checkout; **I** inferred; **U** unverified. Level data (altar spot, distances) is decomp77's V run, quoted.

## 0. Answer

1. **The unit.** The guardian is a unique of MonStats class **407** (`fetish11`, hcIdx 407, name string "RatMan", AI Fetish, monster type fetish, rows Level 10 / 43 / 76 for Normal / Nightmare / Hell, `SetBoss` 1; D). Its pack members are class **143** (`fetish3`, "Flayer fetish"; the leader's minion1 column, which is the only minion column the game reads, `FUN_005a0bb0` reads +0x26; V read). Count: **3 to 6, uniform** (`FUN_005a0c00(0, 3, 6)`: `rand(4) + 3` from the leader's seed; 400 seeds gave 100 each of 3, 4, 5, 6, V run). `minion2` (`fetishblow3`) is never made. It is not a preset (I: no row names it in the tables read here); the pack is made by code (`FUN_005b9930` calls the unique maker `FUN_005a43e0` with class 0x197 = 407).
2. **The trigger.** The altar (object 252, level 78) drops nothing. Its OperateFn (`FUN_005b9b40`) needs none of word 0x13 bits 0, 7, 8 and record 0x11 open, then sets the altar to mode 1 and starts a **7-tick timer** (`FUN_005b9a30`). When it fires the pack is made **only if a player stands in the altar's room or the rooms near it** (a monster in that room does not count). It looks once: no player then means no pack, and the altar is in mode 1 so it cannot be used again (V run, `decomp78-timer.txt`, 32 cases: 4 make the pack, all with altar level, altar used, pack not made yet, and a player in the room; the monster-only and empty rooms make none). If the level is re-entered later with the altar already used and no pack made yet, the altar's InitFn (`FUN_005b9ae0`) calls the pack maker itself (V read, not run).
3. **The drop.** Not tied to the leader. Record 0x11's death slot `FUN_005b9980` is called by the death dispatcher for **every monster that dies in the game** while the slot is set. With the pack made and the record open, **the first dying unit that is flagged unique (flags word +0x16 bit 2), champion (bit 4), flagged bit 8, or whose MonStats row has the boss bit** drops `g33` at its own spot, whatever its class, level or killer. Then the slot clears and nothing else drops. A pack minion (flag 0x10 only), a plain monster, a ghostly (0x40) monster and a pack leader without flags do not drop it (V run, `decomp78-kill.txt`: 10 unit kinds x open x made, 40 cases). In practice the leader (unique) usually dies first, but a Jungle champion or unique, or another boss of the game, that dies first takes the drop instead. The boss-bit classes (V run over all 734 rows): 156, 211, 229, 242, 243, 250, 256, 267, 333, 365, 526, 544, 546 to 550, 559, 570, 704 to 709 (`decomp78-bossflag.txt`; mask 0x40).
4. **The quest word.** After the drop every player in the game gets word 0x13 bits **2 and 4** set (the walk `FUN_005537d0` with callback `FUN_005b8b20`; V run); the pickup sets bit 5 (carried, state 4; S, upstream; the hand-in needs bit 5 and not bit 8, decomp77 Q7). The hand-in sets bit 6 and the game bit 13 and state 5 (S). Ormus then gives the rare ring on 593 (bit 8), Asheara the free mercenary on 589 (bit 7).
5. **Who takes it.** Ormus, NPC class 255, message 587 (`FUN_005b9240`, decomp77 Q7, V read). Hratli (571) only opens the quest. The worker branch `agent/w-act3chain` (tip 48179c6c4) already moves the board's hand-in to Ormus; nothing else in this trace contradicts it.
6. **Where it sits.** The altar is one object per seed in level 78 (decomp77 Q6, 8 of 8 seeds, seven distinct spots), reachable on foot in every seed: 52 to 116 steps from the Dungeon-Hole tile (LvlWarp 54, 4 seeds measured), 367 to 693 from the waypoint (8 seeds), 388 to 721 from the Fort tile (53). The pack stands where `FUN_005a09e0` places a free spot in the altar's room (position arguments 0, 0 go to `FUN_0054dc40`, V read, placement not run: I), its minions in rings of radius 3 around the leader (`FUN_005b23c0`, V read). So the fight is within one room's reach of the altar.
7. **Mandatory?** No. The chain before Mephisto needs the three relic chests, the Flail, the Cube recipe and the orb, none of which reads record 0x11 or any Ormus word (decomp77 Q4 and Q13, decomp74). The Gidbinn pays a rare ring (item level 21 / 35 / 75 by difficulty, `rin `, S) and a free Iron Wolf mercenary (S). The Jungle is on the Brain route (decomp77 Q1) so the bot walks it anyway; the altar adds a detour of 52 to 116 steps from the Hole tile on the way to Dungeon 1 (the tile leads to Dungeon 1 only if the Vis order holds, U, decomp77) plus a fight with a pack of 4 to 7 units.
8. **Plan advice.** Skip the leg by default (keep it opt-in on the board as today), because the gain (a rare ring, a free mercenary) is small and the step has the one failure the bot cannot see on the ground (B1). If it is built, build it as in section 4.

## 1. Questions

| Q | Question | Answer | Where | Tag |
|---|---|---|---|---|
| Q1 | Which unit carries the quest item? | A unique of class 407 (`fetish11`) with 3 to 6 `fetish3` (143) minions, made by the altar's timer, not by level data. Which unit actually drops: Q3 | `5b9930` (push 0x197 at `5b9938`, call `5a43e0`), `5a43e0`, `5a0bb0`, `5a0c00`; monstats row 407 / 143 | V read, V run (count), D |
| Q2 | When is the pack made, and where? | Timer 7 ticks after the first altar use; a player must be in the altar room or its near rooms (`FUN_00619da0` at the altar spot, `FUN_00619790` near list; the first unit of each room's list that is a player). One look. The pack is placed in the altar's room, leader at a free spot (`FUN_005a09e0` with position 0, 0), minions in rings radius 3 | `5b9b40`, `5b9a30` (calls at `5b9a6f`, `5b9a83`, `5b9ac2`), `5a09e0` | V run (condition, 32 cases), V read (placement) |
| Q3 | What makes `g33` drop? | See section 0 item 3: first death of a unique, champion, bit-8 or boss-class unit, pack made, record open; anywhere in the game, any killer. The drop code is written to the dying unit (`mov [ecx+0xb8], 0x20333367` at `5b99de`) and the drop call `FUN_00559a30` runs once; a failed call resets the made flag (`5b9a1e`) so the next qualifying death tries again | `5b9980`; `543a30` and `5439a0` for the dispatch | V run (40 cases, 0 unexpected) |
| Q4 | Does a chest or the altar itself drop it? | No (decomp77 Q8; the altar's function calls no drop, V read) | `5b9b40` | V read |
| Q5 | Is the pack reachable on foot? | The altar is in 8 of 8 seeds; the pack spawns in its room. Reach numbers: section 0 item 6 | `decomp77-reach.txt`, `decomp77-objects.txt` | V run (decomp77) |
| Q6 | What quest bits record it? | Word 0x13 bits 2 and 4 on the drop (V run), bit 5 on the pickup, bit 6 on the hand-in to Ormus, bit 7 the mercenary, bit 8 the ring (S, decomp77 Q7) | `5b8b20`, `5b9520`, `5b9240` | V run, S |
| Q7 | Is the Gidbinn mandatory? | No: Q4 and Q13 of decomp77 and decomp74 | decomp77 | V run, V read |
| Q8 | Is the decoy a risk? | Weapons.txt has `d33` ("decoy dagger", also knife type, quest 18) next to `g33`; the altar's name is "gidbinn decoy" in objects.txt (S). Only `g33` drops here (V run: code 'g33 ') | decomp77 Q9 | D, V run |

## 2. Deviations d2d vs game.exe

| D | Rule on both sides | Tag | Differential |
|---|---|---|---|
| D1 | **Drop trigger.** Game: first flagged or boss-class death anywhere (Q3). d2d (`components/rules/quests/quests_act3.hpp` `BladeQuest::killed`, called at `components/game/world/quests/act3.cpp:199`): `unit_id == guardian` only (the leader's id), and the item is put at the dying unit's own spot (`act3.cpp:200`) | V run (game), V read (d2d) | Buildable and cheap: a unit test on `rules::BladeQuest` (pure rules, as `tests/game/test_gidbinn_altar.cpp`): set `spawned`, `open`, `guardian = 7`, call `killed(8)`; the game's answer for a unit that is unique, champion, bit 8 or boss class is "drops" (`decomp78-kill.txt` is the oracle, rows 5 to 36). The d2d test needs the unit flags in the call, which the current `killed(int)` does not take (so the fix is a signature change, not a one-line edit) |
| D2 | **Pack size.** Game: 3 to 6 minions, uniform, from the leader's seed, class = minion1 (143). d2d (`act3.cpp:303`): `2 + rng % 6` = 2 to 7 of `minion[0]` | V run (game, 400 seeds), V read (d2d) | Buildable: run the d2d spawn block 400 times with different rng and count; oracle `decomp78-minions.txt` (100 each of 3, 4, 5, 6) |
| D3 | **Placement.** Game: leader at a free spot of the altar's room, minions in rings of radius 3 around it. d2d: leader at altar +1, +1, minions at altar offsets (`act3.cpp:300`, `:307`) | V read (game), V read (d2d), effect I | A run of `FUN_005a09e0` with (0, 0) needs the room cell map and `FUN_0054dc40`; not built here. Effect on play: the pack is a few cells from the altar in d2d, anywhere in the room in the game |
| D4 | **Timer.** Game: 7 ticks, a player in the room, one look, pack made again by InitFn when the used altar's level is created again. d2d: the same (`kTimerTicks = 7`, `by_altar`, one look, comment cites `#394`); the InitFn re-make is in `test_gidbinn_altar.cpp` for the mode only | V run (game), V read (d2d) | None needed; equal by reading |

D1 and D2 are real differences of rule. Neither is proven on the d2d side by a run, so there is **no PR candidate** (the brief wants "mismatches before > 0, after 0" on an existing harness; none runs d2d's `BladeQuest`).

## 3. Bot findings (described, not changed)

| B | Finding | File:line | Tag |
|---|---|---|---|
| B1 | **The leg has no kill step, and the pickup waits for an item that has not dropped.** `bladeNodes` is `a2fetch(..., guard "", "gidbinn altar", ItemGidbinnRaw, ...)`: travel, then one `openAndTake` = pick up / click the altar / pick up. The click starts the timer; the pack comes 7 ticks later (the unit of `FUN_00543f10`'s delay, taken as game frames: I) and nothing in the leg fights it | `internal/task/act3.go:304..309` (branch `agent/w-act3chain`), `internal/task/act2.go:225..255` | V read, V run (timer) |
| B2 | **No class-based boss kill exists.** `KillBoss(name)` finds a named unit from the boss package; the leader's name is a random unique name, so a name cannot be given. Only the class (407) is fixed | `internal/bot/task.go:726`, `internal/task/world.go:241` | V read |
| B3 | **The pickup must not wait for the leader.** The drop is the first flagged death (Q3), at that unit's spot; the Gidbinn can lie beside a champion. A pickup tied to the leader's corpse spot misses it | `internal/bot/task.go:1030..1060` | I |
| B4 | The pack scan maps code `d33` to the name and has no `g33` (decomp77 B1c) | `internal/bot/task.go:508`, `:494` | V read |

## 4. The missing step, as data (for a worker; not built here)

| Field | Value | Tag |
|---|---|---|
| leg | after `to` (travel to level 78) and the click on object 252; the leg runs only with record 0x11 open (Hratli talked to, state 1 on entering level 78) and word 0x13 bits 0, 7, 8 clear | V read |
| wait | after the click, stay within the altar's room (a player must be there when the timer fires, about 7 ticks); do not leave the room for a few seconds (the tick length is I) | V run |
| guardian class | 407 (`fetish11`); data row `class: 407` in the leg data, not a Go literal | D |
| minion class | 143 (`fetish3`); 3 to 6 of them | D, V run |
| search area | level 78, within the altar's room and its neighbours; start from the altar object position | V read, I |
| kill rule | kill every hostile unit that appears within about 20 cells of the altar until none is left, leader first; do not chase one named unit | I |
| pickup | after each kill, look for item code `g33` on the ground within the pickup radius of that kill and of the altar; it is the first flagged death that drops it (Q3) so look at every flagged or champion death spot | V run (rule), I (radius) |
| done | `g33` in the pack, then talk to Ormus (class 255) with message 587; `done` = word 0x13 bit 6 or `g33` gone | V read |
| fail soft | no pack after a few seconds with the player in the room: the altar is spent (Q2), skip the leg for this game | V run |
| default | optional, opt-in only, the board row stays `autoStart allowed` | plan |

## 5. Drill recipe for the fork verbs (nothing was run)

Lab binary and verbs: `docs/forkdbg.md`, `docs/d2d-fork.md`, `docs/forkcheats.md`; one hidden slot, a throwaway character; the CHEATED rule of `docs/probes/test-characters.md` applies (mechanics only).

| U to confirm | Steps | Expected |
|---|---|---|
| U1 pack class | `debug goto 78`, stand at the altar, click it, step 20 ticks, `debug monsters` | one unique of class 407 and 3 to 6 of class 143 in the altar's room; game.exe: the same, d2d: 2 to 7 (D2) |
| U2 drop trigger | kill a champion first, then the leader | game.exe: `g33` at the champion; d2d: at the leader only (D1) |
| U3 timer | click the altar and leave the room at once | no pack, altar inert |
| U4 hand-in | pick up `g33`, talk to Ormus, then Hratli | Ormus takes it (bit 6), Hratli does not |
| U5 placement | compare the leader's spot with the altar over several seeds | game: any free cell of the room; d2d: altar + 1, + 1 |

## 6. Matrix-cell updates (proposed text for `docs/act3.md`)

- Blade of the Old Religion: "the altar (252, level 78) starts a 7-tick timer; with a player in its room a unique of class 407 (`fetish11`) and 3 to 6 of class 143 (`fetish3`) are made; `g33` drops from the first flagged (unique, champion, bit 8) or boss-class death in the game after that, not necessarily the leader (V run, decomp78); the Gidbinn goes to Ormus (class 255, message 587); optional, a rare ring and a free mercenary; not on the Mephisto path."

## 7. Dead ends and limits

- The pack placement and the unique mods (`FUN_005a09e0`, `FUN_005a0760`) were read, not run: they need the room cell map and the placement search.
- The drop test used the rig's player and unit fixtures (no real item generation: `FUN_00559a30` is the recorded stub, as in decomp74/77), so "drops" means the call is made with code `g33` and not that the item appears on the ground.
- The flag meaning of bits 2, 4 and 8 of the monster flags word is read from the call sites (`5a0b76` sets 1, `5a0760` sets 4, `5a0b6a` and monsters.md set 2 for uniques, `5a0cca` sets 0x10 for minions); the origin of bit 8 (MonStats +0xe & a mask) is monsters.md, not traced here.
- Whether a Jungle champion pack stands near the altar in a typical seed is not measured (level data has no champion packs; they come from the pack population, not run).
- d2d was read only; the checkout at the moment of reading is the fork's `src` tree.

## 8. Reproduction

- `tools/emu/d78_gid.py --exe <game.exe> kill|timer|minions|bossflag` with the decomp74 environment (`D62_EMU` set to the upstream emulator directory, the lab MPQ image booted); each mode takes about 10 to 100 seconds. Output copies: `docs/research/data/decomp78-kill.txt`, `-timer.txt`, `-minions.txt`, `-bossflag.txt`.
- Not run: any live game, any d2d binary, any Go test.
