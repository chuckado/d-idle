# gidpr: the Gidbinn drop trigger, verdict (2026-12-10)

> status: DROPPED 2026-12-10: the PR candidate failed independent verification (the oracle bound the quest record by hand to every unit; game.exe binds it only to class 407). Do not post. See [decomp78-correction-2026-12-10.md](decomp78-correction-2026-12-10.md).

> status: current (card gidpr, Sonnet; docs only here; code on the private fork branch `didle/gidbinn-pr`, never pushed upstream, nothing posted). Builds on [decomp78](decomp78-gidbinn-2026-12-10.md).

Tags: V run (emulator or d2d test executed), V read, I inferred, U unverified.

## Answers

1. **What triggers the drop in game.exe.** The death event `FUN_00543a30` (entry of the oracle) calls record 0x11's slot `FUN_005b9980` for every monster that dies. With record open and pack made, the first dying unit flagged unique / champion / bit 8 (`+0x16 & 0xe`) or of a MonStats boss row drops `g33` at its own spot; any killer; then the slot clears (V run, 40 cases, re-run this session, identical to `decomp78-kill.txt`).
2. **What d2d did.** `BladeQuest::killed(unit_id)` dropped only for the leader's id (`quests_act3.hpp`, caller `act3.cpp`) (V read, and V run through the test's before column).
3. **Deviation proven.** Yes: 5 of 36 rows differ before, 0 after (`test_gidbinn_drop`, via the real `Fight::killed` path). Tag V run both sides.
4. **PR candidate.** `didle/gidbinn-pr` on the private fork remote, one commit on upstream `953ef361b`; draft `docs/upstream/drafts/gidbinn-drop-trigger.md`. Awaits the independent verifier; not posted.

## Limits

- Kinds with no d2d unit are not compared: a unique-less leader (flags 0), a bare bit 8. `Boss::champion` and `Boss::unique`/`superunique` are taken to carry bits 4/2 and 8 (monsters.md: a unique has 1|8, a champion 1|4|8) (I, from the upstream trace; the oracle covers the flag bits themselves).
- `FUN_00559a30` is a recorded stub, so the drop is "the call with code `g33`", not an item on the ground. The d2d test stops at `BladeQuest::killed`.
- Pack size (3 to 6 vs 2 to 7) and placement stay open (decomp78 D2, D3).
- `test_game` and `test_quest_clock_world` skip without game data.

## For the reviewer

Re-run `d78_gid.py kill` from `FUN_00543a30`; read `Fight::killed`'s two push sites (`deaths.cpp`) and `flagged_death`; confirm that champion pack members and other uniques in d2d carry `Boss::champion` / `unique` / `superunique` (`objgroups.cpp` tag calls) and that no unit of a boss column is left out; confirm the before column by building the test with the old call.
