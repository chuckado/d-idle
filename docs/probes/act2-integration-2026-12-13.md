# Act 2 integration run on merged main (2026-12-13, card act2integ)

> status: finding. Every run is a CHEATED setup (SETUP verbs, mechanics only), Unverified, `writes after start: 0` (no_writes assert GREEN in each result). Tree: origin/main 8dc24019f (before the act2fixes merge). Engine pinned per job: `PG_D2D_BIN=<lab fork bin>/d2d.tyraeldoor-line20261209-29e0d578-linuxbuild` (d2d.current untouched). Local lab slot 0, nice 19, one run at a time, seed 11, no game.exe instance. Run id = directory under `provingground-out/` of the worktree (gitignored).

## Results
| row | class | run id | result | note |
|---|---|---|---|---|
| drill.act2.cube | Paladin | 20261213-174051 | GREEN | |
| drill.act2.cube | Sorceress | 20261213-190902 | BLOCKED | setup selfcheck "potions" (engine seeding, not the bot); not rerun (time) |
| drill.act2.amulet | Paladin | 20261213-174338 | GREEN | was RED 0/3 on 11-25 |
| drill.act2.amulet | Sorceress | (killed unfinished, 190906) | not run | stopped at the coordinator's time box |
| drill.act2.duriel.stepexec x3 | Paladin | 20261213-174836 | GREEN 3/3 | |
| drill.act2.summoner.stepexec x3 | Paladin | 20261213-181119 | GREEN 3/3 | |
| drill.act2.town | Paladin | 20261213-182611 | GREEN | |
| drill.act2.waypoints.oasis | Paladin | 20261213-182621 | GREEN | |
| drill.act2.town x4 (capture on) | Sorceress, Paladin, Sorceress, Paladin | 20261213-191929, -191941, -192006, -192016 | GREEN 4/4 | Sorceress town is covered by these; 2 stall lines in one Paladin rep (191941) |
| drill.act2.merc.standin | Paladin | 20261213-182646 | GREEN | |
| drill.act2.radament.stepexec x3 | Paladin | 20261213-182655 | GREEN 3/3 | regression row |
| cain.scroll.stepexec x3 | Paladin | 20261213-183916 | GREEN 3/3 | regression row |
| cain.read.stepexec x3 | Paladin | 20261213-184713 | GREEN 3/3 | regression row |
| drill.act2.shaft.stepexec x3 | Paladin | 20261213-185051 | GREEN 2/3 | rep1 RED: no shaft; the log shows `nav: stuck at {95 12} going to {92 0}` (Lut Gholein to Rocky Waste exit) after 6 recoveries, then "escaped from level 41 to 40 after a repeated stall", then chores `menus still open after 4 rounds`. Root cause: nav stall at the level 41 border; same family as the Lut Gholein stall below. |
| drill.act2.assemble.stepexec x3 | Paladin | 20261213-190338 | GREEN 2/3 | rep3 BLOCKED by setup (`worn cap: the give left no new cap`), engine seeding, not the bot |
| all rows listed above | Sorceress | n/a | NOT RUN except cube (BLOCKED) | the Sorceress chain was stopped after the cube row and half of amulet because of the time box. Needs a rerun. |

Paladin: 10 of 12 rows GREEN 3/3 or 1/1, two GREEN 2/3 (gate passes); no RED row. Sorceress: not covered (per-row Sorceress results of the same rows exist only for summoner and duriel from the 12-13 branch docs: GREEN 3/3 each).

## Sancgate mapping check (Sanctuary row, `gate.quests_cleared`: cube, staff, Radament)
- NOT verified live. The scratch probe (`gate.act2.*`, Sorceress clvl 26 with Teleport point, quest words, Cube and Staff in the pack, resist 35) was BLOCKED in 7 of 8 variants: the engine's `debug stat` accepts only stat ids 0..15, so the resist (stats 39/41/43) cannot be set by SETUP; the Sanctuary gate also needs min resist 30, which a naked hero never has. The one variant that ran (no resist) logged no farm picker line (goal already met), so it shows nothing. Next step: give worn gear with resists (pre.worn) or add a resist verb, then compare the `farm picker` candidates (area 74) between the variants.
- V by reading code (internal/bot/plan_gate.go, cmd/d2bot/task.go) and the lab logs: the reader maps a quest word to a stage as Done (bit 0 or 15), else Cleared when Started and bit 1 (reward pending) is set, else Started. Lab words seen: `radament=0x0001` (handed in), `radament=0x2026` (after kill, bit 1 set, bit 2 started: Cleared), `horadric_staff=0x0018` (Started only, no pending bit, even with the Staff made). So:
  - Radament: Cleared or Done by the word; a word of exactly 0x2022 (kill bits without a started bit) would read Needed and fall through to the `killedBoss` memory raise only (U whether the game ever writes that word without bit 2).
  - Staff: the word alone never reads Cleared (0x0018, no bit 1); the gate depends on the pack proxy (Staff in pack raises Cleared). After the Staff is placed in the orifice the proxy is gone and the word is not Done, so the Sanctuary row drops out although the quest is done. The act2fixes card (staff must be held/placed) addresses this.
  - Cube: no word, only the item proxy (pack, stash or cube slot); fine while held.
- Paladin without Teleport skipped: pinned offline by `TestSanctuaryRowIsGated` (Sorceress passes, Paladin does not); not live.
- Board Summoner chunk: its prerequisite in data/questboard/act2.json is `arcane_sanctuary` (not the cube/staff/Radament gate), so the chunk is not gated by the Sanctuary row at all; only the farm row is.

## Lut Gholein stall capture
- The stall line `nav stalled by monsters, yielding` appears in every Paladin run (area attribute 40 with near=1 in 88 log lines, but the area field in the log is the last tick's value and is unreliable); the town row itself (drill.act2.town, Paladin) logged 0. The four town reps at the end ran with `D2BOT_GRIDCAPTURE` (files in the lab dir, not committed): 2 stall lines in one rep, 0 in three; no level-40 stall with the `near=1` signature was reproduced in town, so no level-40 nav fixture was recorded and no offline nav test written.
- Nothing fixed (no owned code files, no clear bug).

## Needs a rerun after act2fixes lands
All Sorceress rows above; shaft.stepexec Paladin (rep1 stall); the Sancgate probe with a resist source.

## Bugs found
1. Level 41 border exit stall at (95,12) to (92,0) in shaft.stepexec Paladin rep1 (nav stuck after 6 recoveries, then escape to town; hero never got the shaft). Not fixed.
2. `debug stat` rejects ids above 15: scenarios cannot set resists (no bot bug; a SETUP gap).
