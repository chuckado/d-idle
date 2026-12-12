# Decomp: Tyrael's door (object 153) in Duriel's Lair, game.exe 1.14d vs d2d vs our bot (2026-12-12)

> status: static decomposition, docs only. Nothing here ran in an emulator or a game; every game.exe claim is V read, so none is V run and none may carry a PR yet. Nothing is posted anywhere. The fork checkout was not modified.

Consumers: card `tyraeldoor`; the fork request C1 in [docs/design/fork-requests-2026-11-28.md](../design/fork-requests-2026-11-28.md) (which said "U: the exact game.exe trigger was not traced"); TASK-1126; the ledger row `quests.stepExec`.

Tags: V read (read in the disassembly of `game.exe`, 1.14d, with `objdump -d -M intel`), V data (MPQ table, `mpq-cat` of `data\global\excel\objects.txt`), S (shown by an existing doc or the fork's own notes), I inferred, U unverified. Addresses are virtual addresses (image base 0x400000); `FUN_` names follow the fork's `docs/research/re` notes.

## Result in one paragraph

Confirmed (V read, S logs): game.exe has a door in Duriel's Lair, object 153 ("tyrael's door", objects.txt row 153, InitFn 38, no OperateFn), that stands in front of Tyrael. Its own init function stores the unit id in the Seven Tombs quest record (`data+0x2c`). Duriel's death handler of that record (`FUN_0059d050`, record +0xc0) looks that unit up and sets its mode to 1 (OP, the opening animation), queues the "animation ended" event 1 after FrameCnt1 frames, and sets `data+0x18 = 2` so a room that comes up later starts the door open. d2d runs the Duriel death hook (state 3, bit 5) but has no InitFn 38 and no door step, so the door stays in mode 0 (collision) for good: the fork's own note says "Tyrael's prison (data+0x2c) isn't opened". The fix is small: about 25 lines in the fork's Duriel kill hook plus a start mode, see "Proposed patch".

## Q1. Is the claim in the run logs true?

Run: Proving Ground `drill.act2.duriel.stepexec`, Paladin, seed 11, run `20261212-133358`, reps 1 to 3 (evidence copy kept next to the lab checkout of the card that produced them; paths below are inside the run directory).

| Item | Where | Tag |
|---|---|---|
| Object 153 is in the level 73 preset list (index 8 of the first 12 objects: `103 103 103 103 101 103 103 101 153 101 101 101`) | `rep1/drill.act2.duriel.stepexec_Paladin_11.bot.log` lines 12952 and 13535 (same in rep2 lines 12960, 13543 and rep3 lines 12957, 13540) | V read |
| The hero was in area 73 and fought Duriel there (`target_acquired ... "mon":"Duriel","cls":211`, line 12968 on) | rep1 bot.log around lines 12960 to 13700 | V read |
| Duriel died in the game: record 14 = 0x0024 (bit 2 under way, bit 5 set at his death by the player in the Lair) | `rep1/..._Paladin_11.json`, `asserts[1].got` and `state.quests["14"]` = 36 | V read |
| The last step fails: `step talk_tyrael: 2 tries used: npc_out_of_reach: npc class 251 is not in the part of area 73 the hero can walk` | rep1 bot.log line 13687 (rep2 13695, rep3 13692) | V read |
| The board step before it: `quest board: step Talk to Tyrael` | rep1 line 13678 | V read |
| The bot's door probe in area 73 lists `0 doors` | rep1 line 12953 on (`debug doors level 73: 0 doors`) | V read; it only lists the doors the fork's `debug doors` verb knows, so it neither proves nor refutes object 153 (see below) |
| Whether object 153 ever changes state | no run file records the state of class 153 in area 73: the final `state.objects` list in the result json is the one of area 40 (Lut Gholein) | U from these logs; the claim "never opens" rests on the code (Q3, D1), not on a state read |
| Tyrael npc 251 is spawned and where | the logs only say it is "not in the walkable part"; the position (subtile 78,88) and the opening (110,207) come from the TASK-1126 card (fork level dump, S) | S, U for this run |

So the symptom is confirmed V read; "object 153 never changes state" is U as an observation and V read as a consequence of the fork source (Q3).

## Q2. What does game.exe do, and on which trigger?

All V read unless stated.

1. **The object** (V data, `objects.txt` row 153): Name "Door", description "tyrael's door", Token `DX`, SizeX 1 by SizeY 5, `InitFn` 38, no OperateFn, not selectable (Selectable0..7 all 0), `HasCollision` 1 in modes 0, 1 and 3 and 0 in mode 2 (ON), FrameCnt1 = 12 (the opening animation), FrameDelta 200. Mode 2 is the open door: no collision. Objects 352 and 353 that the fork note associates with Tyrael are only light dummies ("helllightsource1"); they have nothing to do with the door.
2. **Its init** (InitFn table at 0x731bc0, entry 38 = `0x59dad0`; entry 37 = `0x59da50` is the twin for another object, `data+0x28`):
   - `0x59dad5..0x59dada`: record = `0x543640(game, 0xd)`, quest record 13 (the Seven Tombs, "record 13, quest 14" in the fork notes).
   - `0x59dae3..0x59dae6`: `data+5 = 1` (the door exists in this game).
   - `0x59daea..0x59daf9`: `data+0x2c = unit id of the door` (or -1).
   - `0x59dafc`: if the record's byte +9 (open) is 0 (the quest not started): door mode 2 at once (`0x624690(unit, 2)`, open).
   - else `0x59db0f..0x59db17`: door mode = `data+0x18` (0 until Duriel dies, 2 after). `0x624690` is the unit mode setter (stores `unit+0x10`, runs the mode-change hooks).
3. **The trigger** (`FUN_0059d050`, the record's Duriel-death handler, +0xc0; first part `0x59d050..0x59d11b` is the quest state, as the fork already ports it: state 3, an 8-tick timer to `LAB_0059cee0`, bit 5 for the players in the Lair via `FUN_0059cfb0` / `0x59cf20`; the part that matters here is the tail `0x59d120..0x59d1b6`):
   - `0x59d131`: `data+1 = 1` (Duriel dead), `0x59d13e`: `data+0x60 = killer unit`.
   - `0x59d15c`: if `data+5` (the door exists): `obj = 0x552f60(game unit table, type 2, id = data+0x2c)`; if found, `0x59d179: 0x624690(obj, 1)` sets the door to mode 1 (OP, collision still on during the animation), then `0x59d181..0x59d1a7: 0x5417d0(game, obj, event 1, delay = (objects.bin[class]+0xdc >> 8) + game+0xa8, 0, 0)` queues event 1 (the "mode 1 is over" event) after the OP length. By the fork's own notes (objects.md, "queues event 1 at FrameCnt1 ... `objects.bin +0xdc >> 8`") the event ends mode 1 and the object goes to mode 2 (ON); with HasCollision2 = 0 the footprint is cleared (`FUN_00623830`, as in the fork's `operated` loop). Here that means 12 ticks (FrameCnt1) after the death (S for the event handler, V read for the call and its arguments).
   - `0x59d1ac`: `data+0x18 = 2` (so InitFn 38 opens the door when the room is built later, for example the player leaves and returns).
4. **What is not a trigger**: no quest word bit, no portal, no timer other than the 12-tick animation event. The 8-tick timer of the quest log (`LAB_0059cee0`) is unrelated to the door. The door opens on the death event for every player in the game, whoever is near (the handler does not test distance for the door).
5. **Tyrael** is the Lair's DS1 preset (class 251, NpcStationary, `FUN_005e73a0`) and "stands there from the start" (S, fork `quests-act2.md`); he is not spawned by the death. He is only unreachable until the door is open. Tyrael's own think (leaving once his portal is open) is already ported (fork commit "Tyrael leaves the Lair in DT, then lies in DD").

U left: the exact handler of event 1 for a door (that it sets mode 2 and runs `FUN_00623830`) is S from the fork's notes on other doors, not read here for object 153; the meaning of `game+0xa8` (read as the current frame, 0 here only because `0x59d125` zeroes the record's own `+0xa8`, a different field) needs the wrought box (Ghidra) to confirm.

## Q3. What does d2d do?

Lab tree `didle/rebase-20261208` (merge e1c33aac0), fork note `docs/research/re/quests-act2.md` line 555: "Tyrael's prison (data+0x2c) isn't opened". Read in the source (V read, fork tree):

- `components/rules/quests/quests.cpp` line 1062: `SevenTombsQuest::duriel_died` sets state 3, log timer, bit 5 for the player in the Lair, `duriel_dead`, `tyrael_talks`. No door.
- `components/game/world/quests/act2.cpp` line 173: the kill hook calls `duriel_died` and logs "The Seven Tombs: Duriel is dead". It never looks at object 153.
- No `InitFn` 38 anywhere in `components/game` (`objgroups.cpp` handles 3, 28, 46, 60, 62 and the act 3 to 5 ones); the object enters the level as a plain object in its default start mode (NU, collision on, `gamedata_load.cpp` "Start mode ... ponytail: D2 sets it per object in its InitFn").
- The generic mode machinery exists: the `operated` map in `World` (`world.hpp` line 529) moves an object OP then ON at `object_op_ticks` and rewrites its footprint (`tick.cpp` lines 610 to 650).

## Deviations

| # | game.exe | d2d | Tag | Differential |
|---|---|---|---|---|
| D1 | At Duriel's death `FUN_0059d050` (0x59d15c..0x59d1a7) sets object 153 to mode 1 and queues event 1; 12 ticks later it is ON, no collision, Tyrael reachable | `duriel_died` never touches the door; collision stays for good, Tyrael unreachable, Act 2 quest cannot be finished by walking | V read both sides; not V run | Yes, buildable (below) |
| D2 | InitFn 38 (0x59dad0): record not open: door mode 2; open: mode = `data+0x18` (2 after the death) | no InitFn 38: always the default mode | V read game.exe, V read fork | Yes, same harness (second assertion) |
| D3 | The door opens for the game, not for the near player: it is a unit of the level, `data+0x2c` holds one id | d2d also has one level state for local co-op; no difference expected | I | not needed |

## Bot findings

- B1. `internal/bot/stepexec.go:225` turns "Tyrael's cell is behind a collision door" into a `npc_out_of_reach` failure and retries twice (`internal/questboard/exec.go:925` marks it as a same-try mark). The message is right; there is nothing for the bot to do until the fork opens the door. Described, not changed.
- B2. `internal/town/npc.go:168` (`fieldNPCAreas` {251: {73}}) is correct for the real game (Tyrael stands in the Lair) and stays.
- B3. The scenario assert `quest_bits record 14 set 0x2000` ("Tyrael's reward line", from the d2d port) is S, not V run; once the door opens the first rerun settles it (already worded "First live rerun confirms the bit").

## Proposed patch (diff text only, not applied, not compiled: U)

Smallest change, in the fork tree, two parts. Part 1, the trigger, at the Duriel kill in `components/game/world/quests/act2.cpp` (`World::act2_kill`):

```diff
         if (kill.type == d2d::rules::SevenTombsQuest::kDuriel) {     // FUN_0059d050: each player in the Lair (FUN_0059cfb0)
             each_player([&](Player&) { tombs.duriel_died(quests(), level->id == d2d::rules::SevenTombsQuest::kLair); });
+            // The tail of FUN_0059d050 (0x59d15c): Tyrael's door (object 153, data+0x2c, set by InitFn 38) goes
+            // to OP, event 1 ends it after FrameCnt1 ticks (the `operated` loop plays OP, then ON and the footprint).
+            for (std::size_t i = 0; i < level->npcs.size(); ++i)
+                if (level->npcs[i].root == "objects" && level->npcs[i].object_id == d2d::rules::object_ids::kTyraelDoor)
+                    operated[{ level, int(i) }] = now_ms;
+            tombs.door_open = true;                                   // data+0x18 = 2 for InitFn 38 when the room is built again
             d2d::log::info("The Seven Tombs: Duriel is dead");
         }
```

Part 2, `components/rules/object_ids.hpp`: `inline constexpr int kTyraelDoor = 153;`, and in the level-setup path (next to the `tyrael_gone` handling in `setup.cpp` line 380) when the Lair comes up: mode ON if `!tombs.open` or `tombs.door_open` (InitFn 38), else leave NU. `SevenTombsQuest` gets the `bool door_open = false;` member (`data+0x18 == 2`). Size: about 25 lines plus one test, no data files. Open points before it can be built: the key type of `operated` in the lab tree, whether `object_op_ticks` gives 12 for a door with no OperateFn (`npc.mode2`/`operate_fn` 0 takes the client branch, `FrameCnt1 - 1 - loop_from` at the OP rate, which may give 11 or 12 ticks; the game.exe value is the event at `FrameCnt1` ticks, so a one-line special case may be needed): U, to settle by the differential.

## Differential idea (docs/pr-proof standard, not run)

Oracle: game.exe's real code under the emulator (tools/emu, the same harness as the other `*_replay.sh` scripts; `GAMEEXE` is in `emu/env.sh`), compared byte for byte with the d2d output.
1. Build a game state with the Seven Tombs record open (`data+9 = 1`), one door unit of class 153 created by running `0x59dad0` (InitFn 38) so `data+5` and `data+0x2c` are set by the game's own code, and the Lair as level 73.
2. Run `0x59d050` with Duriel's death event; then step the event queue to frame `+12`.
3. Record: door mode at frame 0, 1, 12, 13; `data+0x18`; the collision flag of its 1x5 footprint.
4. d2d side: the lab verb for the kill (`docs/forkdbg.md`: a monster kill verb) in a level-73 headless run, and `debug doors` or an object read for the mode at the same frames. Pass: identical modes at the same ticks (D1) and mode 2 at room build when `data+0x18 == 2`, mode 2 when the record is not open (D2). Fail before the patch (door stays mode 0 at tick 13), pass after: that is the "mismatches before > 0, after 0" proof an upstream PR needs. The independent Opus verifier (d2-reviewer) checks it; nothing is posted without the owner's go.

## Drill recipe for the lab (not run here)

1. `docs/forkdbg.md` verbs: start the lab binary on a throwaway Paladin with the Horadric Staff placed (setup writes declared), enter the Lair, kill Duriel with the usual drill.
2. Read the door: `debug doors` on level 73 (or `object list` for class 153), then 2 seconds after the kill. Expected today: class 153 mode NU, collision on; expected after the fix: OP then ON, `debug doors` footprint cleared.
3. Walk test: `drill.act2.duriel.stepexec` Paladin 11 should stop failing at `npc_out_of_reach` and reach the Tyrael talk (criterion of TASK-1126).
4. Re-entry (D2): leave by the portal and enter again; the door must be ON at once.
5. Not-started control: a character that has not placed the staff cannot enter, so the `data+9 == 0` branch needs the emulator differential, not the lab.

## What needs the wrought box (Ghidra, Unicorn), down at the time of writing (`labrun hosts`)

- Confirm that the event-1 handler of `0x5416b0` sets mode 2 and runs `FUN_00623830` for a door without OperateFn (S only).
- Confirm `game+0xa8` is the frame counter, and the delay (12 against 13 ticks).
- Run the differential above (V run), which turns D1 and D2 from V read into V run.

## Matrix and ledger lines (proposed text)

- `docs/design/fork-requests-2026-11-28.md` C1: replace "U: the exact game.exe trigger was not traced" with "V read: the trigger is the Duriel-death handler FUN_0059d050 (0x59d15c..0x59d1a7), door unit id kept by InitFn 38 (FUN_0059dad0) in the record's data+0x2c; see docs/research/decomp-tyrael-door-2026-12-12.md".
- Ledger row `quests.stepExec`: blocker stays "Tyrael door in the fork"; add "game.exe trigger traced 2026-12-12 (V read), fork patch of about 25 lines proposed, differential not run".

## Report-level notes

- Glossary: "InitFn / OperateFn" and "unit mode (NU/OP/ON)" would help; not added (guard rule).
- PR candidate: no. The deviation is V read on both sides, not shown by the existing differential harness (mismatches before > 0, after 0); needs the emulator run above and the Opus verifier.
