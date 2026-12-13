# Decomp: Tyrael's door (object 153) in Duriel's Lair, game.exe 1.14d vs d2d vs our bot (2026-12-12)

> status: first pass static (V read); second pass 2026-12-12 added the emulator oracle (V run), the event-1 handler and the fork patch, see "Update 2026-12-12 (later)". Nothing is posted anywhere.

Consumers: card `tyraeldoor`; the fork request C1 in [docs/design/fork-requests-2026-11-28.md](../design/fork-requests-2026-11-28.md) (which said "U: the exact game.exe trigger was not traced"); TASK-1126; the ledger row `quests.stepExec`.

Tags: V read (read in the disassembly of `game.exe`, 1.14d, with `objdump -d -M intel`), V data (MPQ table, `mpq-cat` of `data\global\excel\objects.txt`), S (shown by an existing doc or the fork's own notes), I inferred, U unverified. Addresses are virtual addresses (image base 0x400000); `FUN_` names follow the fork's `docs/research/re` notes.

## Result in one paragraph

Confirmed (V read, S logs): game.exe has a door in Duriel's Lair, object 153 ("tyrael's door", objects.txt row 153, InitFn 38, no OperateFn), that stands in front of Tyrael. Its own init function stores the unit id in the Seven Tombs quest record (`data+0x2c`). Duriel's death handler of that record (`FUN_0059d050`, record +0xc0) looks that unit up and sets its mode to 1 (OP, the opening animation), queues the "animation ended" event 1 after FrameCnt1 frames, and sets `data+0x18 = 2` so a room that comes up later starts the door open. d2d runs the Duriel death hook (state 3, bit 5) but has no InitFn 38 and no door step, so the door stays in mode 0 (collision) for good: the fork's own note says "Tyrael's prison (data+0x2c) isn't opened". The fix is small: about 25 lines in the fork's Duriel kill hook plus a start mode, see "Proposed patch".

## Update 2026-12-12 (later): oracle run, event 1, fork patch (card tyraeldoor, second pass)

The "needs the wrought box" lines of this doc were wrong: wrought is an unrelated project. The decomposition box is the `d2-decomp` container (Unicorn, Ghidra, Wine, the stock `Game.exe` sha256 `631066c1649c4ea9...`); the same emulator image also lives under the lab checkout on the worker host. Everything below ran there.

### Q4. What does the event-1 handler do to the door? (V read + V run)

- The object event table is at `0x6e19b0` (V read, dwords at that address: entry 0 = `0x581700`, entry 1 = `0x581490`). Entry 1 is the handler of event type 1, which `FUN_0059d050` queued on the door at `0x59d1a7`.
- `0x581490` (V read, EDX = unit): when the unit's mode word (`+0x10`) is 1 and the object's objects.bin record (`FUN_00640e90(class)`) has Mode2 (`+0x141`) set, it STORES mode 2 into `unit+0x10` directly (not through the mode setter `0x624690`), then, when HasCollision2 (`+0x122`) is 0, calls `FUN_00623830(unit)` (the footprint comes out). In any other mode it does nothing.
- Row 153 (objects.txt, MPQ read through `mpq-table.sh objects`, D): Mode2 = 1, HasCollision2 = 0, FrameCnt1 = 12. The loader `FUN_0063f690` reads FrameCnt1 into `+0xdc` (type 2, dword, `txt_fields.py` column list) and then shifts it left by 8 (`shl [edi+0xdc],8` at `0x640e3a`, V read), so `+0xdc >> 8` is 12 and the event is due 12 game frames after the death. The open point of Q2 ("12 or 13 ticks", "`game+0xa8`") is settled: the delay is 12 (0x5416b0 raises a frame at or below the current frame to current + 1, which does not apply here).
- So the door is solid (collision 1 in modes 0 and 1) for 12 frames after the death and open (no footprint) from the event on. Tyrael is reachable at that frame, not before.

### Oracle (V run): `tyd_door.py`, full text in the appendix

Command (worker host, the emulator image of the lab checkout; or `d2-decomp` with `PYTHONPATH=/data/d2decomped/tools/emu`):
`. ~/d2d-lab/emu/env.sh; cd $EMU; PYTHONPATH=. $PY tyd_door.py --exe $GAMEEXE`
It runs game.exe's own code for `0x59dad0` (InitFn 38), `0x59d050` (the death handler) and `0x581490` (event 1) on a synthetic game record (frame 1000, quest record 13, door unit class 153 id 0x77, an objects.bin record with the row-153 numbers above). Hooked and logged, not claimed: the record lookup `0x543640`, the unit lookup `0x552f60`, the mode setter `0x624690`, the event queue `0x5417d0`, `FUN_00640e90`, the footprint call `0x623830` and the quest-state callees of the death handler (the killer is 0, so the player branch is skipped; a second case with a killing player is not run: U, it only reaches the same tail). Result, identical for the two record states except line 1:

| Step | game.exe output (V run) |
|---|---|
| InitFn 38, record open byte 0 (staff not placed yet) | lookup(game, 13); door mode 2; `data+5` = 1; `data+0x2c` = the door's unit id; `data+0x18` = 0 |
| InitFn 38, record open byte 1 | same lookup; door mode = `data+0x18` = 0 (not 2) |
| Death handler `0x59d050` (tail) | unit lookup (type 2, id = `data+0x2c`); mode setter(door, 1); objects.bin lookup of class 153; queue(type 1, unit = door, frame = current + 12); `data+1` = 1; `data+0x18` = 2 |
| Event 1 `0x581490` with the door in mode 1 | objects.bin lookup; `unit+0x10` = 2; footprint call on the door |
| Event 1 with the door in mode 0, 2 or 3 | nothing: mode unchanged, no call |
| InitFn 38 again after the death (record open, door created in mode 0) | door mode 2 (`data+0x18` = 2) |
| Death handler with `data+5` = 0 (no door recorded) | no unit lookup, no mode, no event; `data+0x18` = 2 anyway |

Mutation check not done (U): the oracle has no model to break; it records game.exe's calls and the d2d side is compared by the lab drill below.

### D1, D2 (updated): V run on the game.exe side

D1 (the open at the death, 12 frames) and D2 (InitFn 38: the mode a rebuilt room starts in) are now V run for game.exe. The d2d side is V read in the source (Q3) and V run before the patch (the ACT2FIX drill below). D3 stays I. D4 (new): d2d's `object_op_ticks` for an object without an OperateFn returned the client's OP counter (15 ticks for this door, `(12 - 1) * 256 / 200` rounded up), not game.exe's 12 (V read in the source, I for the 15); the patch special-cases object 153.

### Fork patch (applied, compiled, pushed): branch `didle/tyraeldoor-20261212`, commit `9137b431a` on the private forge

Not the 25-line proposal below: the lab tree already has `World::set_door_mode` (persists in `doors`, so a room laid again keeps the mode: D2) and `slime_doors_on` (mode 1 to 2 by event 1). The patch is 12 lines in 4 files: `object_ids.hpp` (`kTyraelDoor = 153`), `quests/act2.cpp` (in `act2_kill`, Duriel in the Lair: `set_door_mode(i, 1)` for object 153), `objects.cpp` (`slime_doors_on` also takes object 153) and `tick.cpp` (`object_op_ticks`: 153 gives `min(FrameCnt1, client)` = 12). Build: `build-fork.sh didle/tyraeldoor-20261212` in the builder container (Release, tests off), plus a native compile of the four files on the worker host (0 errors).

### Lab proof on the patched fork (V run, lab engine; the worker host was not used for the runs: they went to the builder)

All runs on the builder host through `labrun BUILDER`, engine binaries `d2d-rebase-20261208-e1c33aac` (baseline, the lab engine of the first pass) and `d2d-tyraeldoor-9137b431` (the patched branch, sha256 `ca7558f1eba3dcb6...`, built in the builder container). No game instance and no desktop session of the worker host was used; the Proving Ground heroes are throwaways made by SETUP verbs (CHEATED provenance: mechanics only, never evidence about game balance). Every run line carries `writes after start: 0`.

1. Door state and footprint after Duriel dies (`tyd_probe.sh`, appendix B; one hero, `debug goto 73`, `debug warp 22 41`, `debug spawn 211 near`, `debug kill`, then `step 1` and `debug objectlist` / `debug blocked 22.1 41.5`):

| Engine | Door (index 37, class 153, cell 22.1 41.5) | `debug blocked` at the door |
|---|---|---|
| baseline, before and after the kill, 43 steps | NU all the time | 1 all the time |
| patched, before the kill | NU | 1 |
| patched, step 1 to 11 after the kill (ticks 13 to 23) | OP | 1 |
| patched, from tick 25 (door set at the death tick 12 or 13, ON 12 ticks later) | ON | 0 |

A `step` is 2 ticks of 40 ms, so the ON time is bracketed (ON between tick 24 and 25, 12 ticks after the death tick within one tick), not read to the tick (U for the exact tick; the code is `object_op_ticks` = 12).

2. Reachability (raw terrain grid, `debug grid 5 raw`, subtile resolution, 4-connected flood fill of the free subtiles from the arrival side of the door, python in appendix B):

| Engine | Arrival side (1507 free subtiles) reaches Tyrael's area (78,88 +-6 subtiles) |
|---|---|
| baseline, before the kill | no |
| baseline, 30 steps after the kill | no |
| patched, before the kill | no |
| patched, 30 steps after the kill | yes (component of 13229 subtiles; the door column x=110, y=205..209 turns from `#` to `.`) |

3. Proving Ground drill `drill.act2.duriel.stepexec`, Paladin, seed 11, one run each (`-repeat 1`), the bot of origin/main `6b1bd615b`:
   - patched engine, run `20261212-214123` (job `20261212-214107-ec511-7fefba`, `D2BOT_RUN=tyd-after`): RED, `quest_bits: wanted record 14 set 0x2000, got 0x0024`; the Duriel kill assert is green (0x0024), `writes after start: 0`.
   - baseline engine, run `20261212-215552` (job `20261212-215550-10e82a-813081`, `D2BOT_RUN=tyd-before`): RED, the same line and the same board path.
   - Why RED in both: this bot never reaches the step. After `quest board: step Kill Duriel` comes `boss not found but dead: the kill step is done`, then `quest board: auto-finish seven_tombs/duriel: the quest reads done, the stale run was closed` (`internal/questboard/exec_sm.go:422` to `445`), and the hero goes to town. The step `talk_tyrael` (`data/questspec/act2.json:846`) and its `npc_out_of_reach` check are not run. The first pass's run (bot `3d68391ac`) did run the step and failed with `npc_out_of_reach`. So the drill on today's main cannot show the door; B4 below. The cause of the early Done is U (not read).
   - old bot `3d68391ac` on the patched engine (the bot of the run that showed `npc_out_of_reach`), job `20261212-220601-1192c6-8031e1`, `D2BOT_RUN=tyd-after-oldbot`: the same step failed at once: `step talk_tyrael: 2 tries used: npc_out_of_reach` (the run dir stays on the builder under that worktree; bot log lines 4145 to 4158), 20 ms of wall time and no tick after the kill: the step ran while the door was still in OP (12 ticks, 480 ms of game time) and its "walk the level" (`roam: done visited 12 points 12`) only visits coverage points it already visited in the arena (`internal/bot/stepexec.go:206` to `225`), so it never looks through the opening once it is ON. RED. The engine cannot be judged by this drill either; B5 below.

4. A hero that walks (the end-to-end proof the drill could not give; V run, lab engine, `cmd move` through `tyd_probe.sh`): `debug goto 73`, `debug warp 22.5 42.3` (the arrival side of the door), `debug spawn 211 near`, `debug kill`, `step 30`, then `cmd move 15.6 19.5` and 300 steps.
   - baseline: the hero stays at (22.5, 41.3) for all 700 steps (no way through).
   - patched: the hero walks through the opening to (17.7, 30.9), where the plain move stops at the room's wall (a straight-line walk, not a route search; the flood fill above shows the route exists), then three waypoint moves `15.7 31.5`, `15.7 26`, `15.6 19.5` reach (15.7, 19.5), subtile (78, 97): 9 subtiles south of Tyrael's preset (78, 88). So Tyrael is reachable by walking after the patch, not before.

Honest summary of the drill ask: the door opens (V run, point 1), the way to Tyrael is open (V run, points 2 and 4), the existing Proving Ground drill does NOT turn green because today's bot never gets to walk (B4 on main, B5 on the older bot), so there is no green drill line and no `0x2000` bit from the bot's own talk (U). The `0x2000` bit itself (Tyrael's reward line) is still the open point of B3.


### Open after this pass

- The d2d side of the differential is the drill, not a mismatch count against the emulator: no PR candidate (the deviation is V run on the game.exe side only; the "before mismatches > 0, after 0" harness does not exist for doors). Nothing is posted.
- U: the killer-player branch of `0x59d050` (reaches the same tail), the room-rebuild path in game.exe (`InitFn 38` runs again, V run through the oracle, but not the room machinery that calls it), whether the 12-frame event fires while no player is near the door's room (d2d only fires it near a player, as for the other doors).

### Appendix: `tyd_door.py` (the oracle, the same text as run; imports the upstream `emu` module)

```python
# Oracle for Tyrael's door (object 153) in stock game.exe 1.14d: runs the game's own InitFn 38 (0x59dad0),
# the Duriel death handler (0x59d050) and the object event 1 handler (0x581490). Callees hooked and logged.
# Run: PYTHONPATH=<upstream tools/emu> python tyd_door.py --exe game.exe
import argparse, hashlib
from pathlib import Path
from unicorn.x86_const import UC_X86_REG_ECX, UC_X86_REG_EDX, UC_X86_REG_ESI
import emu

SHA = "631066c1649c4ea9ffe48bf97e24c00bca1f7a6759c21150f1a79982589adaaf"
FRAME, DOOR_ID, CLASS = 1000, 0x77, 153
# objects.txt row 153 (read from the MPQ, mpq-table.sh objects): FrameCnt1 12, HasCollision2 0, Mode2 1.
# game.exe's loader FUN_0063f690 stores FrameCnt1 at +0xdc then shifts it left 8 (shl at 0x640e3a): 12 << 8.
FRAMECNT1, HASCOLL2, MODE2 = 12, 0, 1

def run(open_byte, mutate=None):
    ex = Path(ARGS.exe)
    m = emu.Emu(str(ex))
    game, rec, data, door, obj, ev, plr = (m.alloc(0x400) for _ in range(7))
    log = []
    m.w32(game + 0xa8, FRAME)
    m.w32(rec + 4, game); m.w32(rec + 0x18, data); m.mu.mem_write(rec + 9, bytes([open_byte]))
    m.w32(door + 4, CLASS); m.w32(door + 0xc, DOOR_ID)
    m.mu.mem_write(door + 0x10, (0).to_bytes(2, "little"))        # mode 0 (NU) at creation
    m.w32(obj + 0xdc, FRAMECNT1 << 8); m.mu.mem_write(obj + 0x141, bytes([MODE2])); m.mu.mem_write(obj + 0x122, bytes([HASCOLL2]))
    m.w32(ev, plr)                                               # ebx event: [0] killer's player data, [8] killer, [0xc] 0 (no player: skips quest part)
    def lookup(e):
        log.append(("rec", e.mu.reg_read(UC_X86_REG_ECX) == game, e.mu.reg_read(UC_X86_REG_EDX))); return rec
    def mode(e):
        u, md = e.arg(0), e.arg(1); log.append(("mode", u == door, md)); m.mu.mem_write(u + 0x10, md.to_bytes(2, "little")); return 0
    def ulook(e):
        t, i = e.mu.reg_read(UC_X86_REG_EDX), e.arg(0); log.append(("unit", t, i)); return door if (t == 2 and i == DOOR_ID) else 0
    def queue(e):
        log.append(("queue", e.mu.reg_read(UC_X86_REG_EDX) == door, e.arg(0), e.arg(1) - m.r32(game + 0xa8), e.arg(2), e.arg(3))); return 0
    def objrec(e):
        log.append(("objbin", e.arg(0))); return obj
    def cl(e): log.append(("footprint", e.arg(0) == door)); return 0
    def quiet(name, n):
        def f(e): log.append((name,)); return 0
        m.hook(*n, f) if False else None
    m.hook(0x543640, lookup, 0); m.hook(0x624690, mode, 2); m.hook(0x552f60, ulook, 1)
    m.hook(0x5417d0, queue, 4); m.hook(0x640e90, objrec, 1); m.hook(0x623830, cl, 1)
    for a, n in ((0x544070, 2), (0x620bb0, 1), (0x545760, 0), (0x5537d0, 2), (0x543f10, 1), (0x544350, 2), (0x545990, 1)):
        m.hook(a, (lambda a: lambda e: (log.append(("cb", hex(a))), 0)[1])(a), n)
    if mutate: mutate(m, locals())
    # InitFn 38 is called with ECX = a record whose [0] = game, [4] = the door unit
    init = m.alloc(0x40); m.w32(init, game); m.w32(init + 4, door)
    m.call(0x59dad0, ecx=init, limit=2000)
    out = {"init_log": list(log), "data5": m.read(data + 5, 1)[0], "data2c": m.r32(data + 0x2c),
           "mode_after_init": int.from_bytes(m.read(door + 0x10, 2), "little"), "data18": m.r32(data + 0x18)}
    log.clear()
    rec_ctx = rec
    m.call(0x59d050, ecx=rec_ctx, edx=ev, limit=5000)
    out["death_log"] = [x for x in log if x[0] in ("unit", "mode", "queue", "objbin")]
    out["mode_after_death"] = int.from_bytes(m.read(door + 0x10, 2), "little")
    out["data1"] = m.read(data + 1, 1)[0]; out["data18_after"] = m.r32(data + 0x18)
    log.clear()
    m.call(0x581490, edx=door, limit=2000)                       # event 1 handler: fastcall-ish, EDX = unit
    out["ev1_log"] = list(log); out["mode_after_ev1"] = int.from_bytes(m.read(door + 0x10, 2), "little")
    # the room is built again after the death (door mode 0 at creation): InitFn 38 reads data+0x18 == 2
    m.mu.mem_write(door + 0x10, (0).to_bytes(2, "little")); log.clear(); m.call(0x59dad0, ecx=init, limit=2000)
    out["reinit_after_death"] = (int.from_bytes(m.read(door + 0x10, 2), "little"), list(log))
    # the death handler with no door recorded (data+5 == 0): no unit lookup, no mode, no event
    m.mu.mem_write(data + 5, b"\0"); m.w32(data + 0x18, 0); log.clear(); m.call(0x59d050, ecx=rec_ctx, edx=ev, limit=5000)
    out["death_no_door"] = [x for x in log if x[0] in ("unit", "mode", "queue")]; out["data18_no_door"] = m.r32(data + 0x18)
    # event 1 on a unit that is NOT in mode 1 (mode 0 / 2): must do nothing
    for md in (0, 2, 3):
        m.mu.mem_write(door + 0x10, md.to_bytes(2, "little")); log.clear(); m.call(0x581490, edx=door, limit=2000)
        out[f"ev1_mode{md}"] = (int.from_bytes(m.read(door + 0x10, 2), "little"), list(log))
    return out

ap = argparse.ArgumentParser(); ap.add_argument("--exe", required=True); ARGS = ap.parse_args()
assert hashlib.sha256(open(ARGS.exe, "rb").read()).hexdigest() == SHA, "needs stock 1.14d game.exe"
for ob in (0, 1):
    print("=== record open byte =", ob)
    for k, v in run(ob).items(): print(" ", k, v)
```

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

Resolved in the second pass (Q4, V read and V run): the event-1 handler is `0x581490` and it does what is assumed here, the delay is 12. Left as first written: the exact handler of event 1 for a door (that it sets mode 2 and runs `FUN_00623830`) is S from the fork's notes on other doors, not read here for object 153; the meaning of `game+0xa8` (read as the current frame, 0 here only because `0x59d125` zeroes the record's own `+0xa8`, a different field) needs the wrought box (Ghidra) to confirm.

## Q3. What does d2d do?

Lab tree `didle/rebase-20261208` (merge e1c33aac0), fork note `docs/research/re/quests-act2.md` line 555: "Tyrael's prison (data+0x2c) isn't opened". Read in the source (V read, fork tree):

- `components/rules/quests/quests.cpp` line 1062: `SevenTombsQuest::duriel_died` sets state 3, log timer, bit 5 for the player in the Lair, `duriel_dead`, `tyrael_talks`. No door.
- `components/game/world/quests/act2.cpp` line 173: the kill hook calls `duriel_died` and logs "The Seven Tombs: Duriel is dead". It never looks at object 153.
- No `InitFn` 38 anywhere in `components/game` (`objgroups.cpp` handles 3, 28, 46, 60, 62 and the act 3 to 5 ones); the object enters the level as a plain object in its default start mode (NU, collision on, `gamedata_load.cpp` "Start mode ... ponytail: D2 sets it per object in its InitFn").
- The generic mode machinery exists: the `operated` map in `World` (`world.hpp` line 529) moves an object OP then ON at `object_op_ticks` and rewrites its footprint (`tick.cpp` lines 610 to 650).

## Deviations

| # | game.exe | d2d | Tag | Differential |
|---|---|---|---|---|
| D1 | At Duriel's death `FUN_0059d050` (0x59d15c..0x59d1a7) sets object 153 to mode 1 and queues event 1; 12 ticks later it is ON, no collision, Tyrael reachable | `duriel_died` never touches the door; collision stays for good, Tyrael unreachable, Act 2 quest cannot be finished by walking | game.exe side V run (oracle, Q4); d2d side V run (baseline: door NU, blocked 1, hero stuck; patched: OP then ON, blocked 0, hero walks through) | Oracle for game.exe: yes, done. Differential against d2d: lab probe (appendix B), done; no emulator-vs-d2d mismatch count exists for doors |
| D2 | InitFn 38 (0x59dad0): record not open: door mode 2; open: mode = `data+0x18` (2 after the death) | no InitFn 38: the mode a room is laid in is the default NU, then the persistent `doors` map of the fork | game.exe V run (oracle: rows 1, 2, 6); d2d: V read; the "record not open, door starts ON" branch has no d2d counterpart and no lab test (the Lair cannot be entered with the record not open, U) | oracle done; lab: re-enter the Lair after the kill (see recipe) |
| D3 | The door opens for the game, not for the near player: it is a unit of the level, `data+0x2c` holds one id | d2d also has one level state for local co-op; no difference expected | I | not needed |
| D4 | Event 1 is due FrameCnt1 = 12 frames after the death (`+0xdc` is FrameCnt1 << 8, `shl` at 0x640e3a) | `object_op_ticks` of an object without OperateFn took the client counter (15 ticks for this door) | game.exe V run (oracle: queue frame +12); d2d: V read, I for the 15 | fixed in the patch (12); lab: ON observed between tick 24 and 25, death tick 12 or 13 |

## Bot findings

- B1. `internal/bot/stepexec.go:225` turns "Tyrael's cell is behind a collision door" into a `npc_out_of_reach` failure and retries twice (`internal/questboard/exec.go:925` marks it as a same-try mark). The message is right; there is nothing for the bot to do until the fork opens the door. Described, not changed.
- B2. `internal/town/npc.go:168` (`fieldNPCAreas` {251: {73}}) is correct for the real game (Tyrael stands in the Lair) and stays.
- B3. The scenario assert `quest_bits record 14 set 0x2000` ("Tyrael's reward line", from the d2d port) is S, not V run; once the door opens the first rerun settles it (already worded "First live rerun confirms the bit").
- B4 (second pass, V run on two engines, cause U). On origin/main `6b1bd615b` the board never starts `talk_tyrael`: after `quest board: step Kill Duriel` and `boss not found but dead: the kill step is done` it logs `quest board: auto-finish seven_tombs/duriel: the quest reads done, the stale run was closed` (`internal/questboard/exec_sm.go:422` to `445`, `smAutoFinish`) because the chunk view of `seven_tombs/duriel` reads Done once record 14 is 0x0024, and the hero leaves for town. Same on the baseline and the patched engine, so it is the bot (the older bot `3d68391ac` ran the step). The chunk `duriel` has the step `talk_tyrael` (`data/questspec/act2.json:846`), whose own done test is the Tyrael talk, not the kill. Described, not changed.
- B5 (second pass, old bot `3d68391ac` on the patched engine, V run, cause U). `talk_tyrael` fails twice in 20 ms wall with `npc_out_of_reach` right after the kill: the door is in OP for 12 ticks (480 ms) and the walk "for him" (`roam: done visited 12 points 12`, `internal/bot/stepexec.go` around lines 206 to 225) only revisits the 12 coverage points of the arena, so it neither waits for the door to turn ON nor looks through the new opening. The fix lives in the bot (wait for the door or re-plan the roam once the level's collision changed); described, not changed.

## Proposed patch of the first pass (superseded by the applied 12-line patch above; kept as the record: diff text only, not compiled, U)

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

## Drill recipe for the lab (second pass: steps 2, 3 and 5 run, see "Lab proof" and appendix B; the recipe below is the first pass's plan, kept)

1. `docs/forkdbg.md` verbs: start the lab binary on a throwaway Paladin with the Horadric Staff placed (setup writes declared), enter the Lair, kill Duriel with the usual drill.
2. Read the door: `debug doors` on level 73 (or `object list` for class 153), then 2 seconds after the kill. Expected today: class 153 mode NU, collision on; expected after the fix: OP then ON, `debug doors` footprint cleared.
3. Walk test: `drill.act2.duriel.stepexec` Paladin 11 should stop failing at `npc_out_of_reach` and reach the Tyrael talk (criterion of TASK-1126).
4. Re-entry (D2): leave by the portal and enter again; the door must be ON at once.
5. Not-started control: a character that has not placed the staff cannot enter, so the `data+9 == 0` branch needs the emulator differential, not the lab.

## What the first pass left for the decomposition box (all three done in the second pass: Q4 and the oracle above; the box is `d2-decomp`, not wrought)

- Confirm that the event-1 handler of `0x5416b0` sets mode 2 and runs `FUN_00623830` for a door without OperateFn (S only).
- Confirm `game+0xa8` is the frame counter, and the delay (12 against 13 ticks).
- Run the differential above (V run), which turns D1 and D2 from V read into V run.

## Matrix and ledger lines (proposed text)

- `docs/design/fork-requests-2026-11-28.md` C1: replace "U: the exact game.exe trigger was not traced" with "V read: the trigger is the Duriel-death handler FUN_0059d050 (0x59d15c..0x59d1a7), door unit id kept by InitFn 38 (FUN_0059dad0) in the record's data+0x2c; see docs/research/decomp-tyrael-door-2026-12-12.md".
- Ledger row `quests.stepExec`: replace the blocker "Tyrael door in the fork" with "Tyrael door: fork branch `didle/tyraeldoor-20261212` (commit `9137b431a`, private forge) opens it, V run on the lab engine; today's bot does not walk to him: B4 (board auto-finish) and B5 (no wait for the door)". Act 2 matrix row 14/15 (Duriel kill, Tyrael): "door opens after the kill: V run lab (this doc); drill still RED for bot reasons".

## Report-level notes

- Glossary: "InitFn / OperateFn" and "unit mode (NU/OP/ON)" would help; not added (guard rule).
- PR candidate: no. The game.exe side is V run (oracle) and the d2d side before and after the patch is V run in the lab, but the existing differential harness (mismatch counts before > 0, after 0) has no door case and the lab drill never went green, so the "independent Opus verifier plus differential" bar of a PR is not met. The fork branch is private, nothing is posted.

### Appendix B: the lab probe (`tyd_probe.sh`, run through `labrun BUILDER` from the synced worktree) and the flood fill

```sh
#!/bin/bash
# usage: tyd_probe.sh BIN 'verbs'   (verbs: semicolon list for d2drill -probe)
set -u
export PATH=$PATH:/opt/go/bin:$HOME/.local/bin
go build -o /tmp/tyd-d2drill ./cmd/d2drill || exit 1
export D2D_BIN=$1 D2D_DATA=${PG_DATA:-/data/d2d-lab/data} D2D_AGENT=tyraeldoor2
tools/d2dslot.sh run -n 1 -t 600 -- /tmp/tyd-d2drill -group D1 -bin "$D2D_BIN" -out /tmp/tyd-drillout -probe "$2" 2>&1
```

Verb lines used (the debug verbs go through the cheat ledger, reason "probe"):
- state and footprint: `debug goto 73; debug warp 22 41; step 10; debug spawn 211 near; debug kill; step 1; debug quest list; debug objectlist; debug blocked 22.1 41.5` (repeat the last four after each `step`; `dump time` gives the tick).
- reachability: `debug goto 73; debug warp 22 43; step 10; debug grid 5 raw; debug spawn 211 near; debug kill; step 30; debug grid 5 raw`, then a 4-connected flood fill over the `.` cells of each grid (160 x 235 subtiles) from the free subtile nearest to (112,216), counting cells within 6 of Tyrael's subtile (78,88).
- why the door is not in the first level map: the list only holds the rooms that are up; the door sits in the room by the arrival spot (south end), so warp there first (`debug goto 73` alone arrives mid-level and lists braziers only, 26 of class 101, no class 153).
