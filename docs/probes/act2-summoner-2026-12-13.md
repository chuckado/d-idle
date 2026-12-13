# Act 2 Summoner and Palace Cellar step drills (2026-12-13, card act2summoner)

> status: finding. CHEATED setup (SETUP verbs), Unverified, mechanics only; `writes after start: 0`. Local lab slots, nice 19, Paladin seed 11, engine `d2d.tyraeldoor-line20261209-29e0d578-linuxbuild` (PG_D2D_BIN; the default engine was not touched).

## travel_palace_cellar: RED cause found and fixed, GREEN 2/3
- V (run 20261213-143419, bot log `goal` field empty, slot `goals.json`): the farm goal `farm:Palace Cellar Level 1` was FAILED at start with "is in act 2; the bot cannot change acts yet". `Runner.actAllowed` compares with `act0`, which is only set by the first poll; d2bot starts `--goals` before it, so act0 was 0 and act 2 was refused. The hero then stood idle in the Harem Level 2 pack (Blunderbore, 10 to 15 hostiles around the start cell) and died: not the fight, a goal that never ran. The 11-25 RED note ("died in the Palace Cellar") has the same signature (U, that run's log is gone).
- Fix: `actAllowed` allows any act while no snapshot has been seen (internal/bot/runner.go), test `TestActAllowedBeforeTheFirstSnapshot` (class-independent, nothing build-specific).
- V rerun (run 20261213-144128, 3 reps): GREEN 2/3. Rep 2 walked toward the cellar and died in Harem 2 to the pack at the start cell (death is allowed; the gate needs 2).

## drill.act2.summoner.stepexec: still RED 0/3 (run 20261213-144314, 90 virtual min each)
- Rep 1 got record 13 = 0x0000, rep 2 = 0x0004, rep 3 not inspected beyond RED. 
- V (rep 1 log): the board chunk parks twice on "no route from Rocky Waste/Lut Gholein (41/40) to Arcane Sanctuary (74)"; the third try uses the (cheated) waypoint and arrives in 74. There the boss run logs `teleport to anchor: nav: no path: no teleport key` (a Paladin has none), the walk stalls within 0.2 s wall of the arrival cell ("nav: stalled in a pocket, escaping by town portal", pos 440,441) and the escape sends the hero to town; 2 such arrivals.
- V (rep 2): the hero got into the maze (stall at 53,473), then `goto anchor: nav: timeout: walk did not finish in 2m0s`; the Summoner was not killed. No death in either rep.
- Reading (U): the cause is the Arcane Sanctuary walk for a class without Teleport (pads/seams, TASK-1104 class D open), not the word 0x2006 of 11-28 (the watchdog fault of TASK-1104 did not recur: all reps ended on the runner's own limit). Not fixed here; next step is a nav drill on the recorded level-74 grid (pad hop from the waypoint platform), or run the drill with a Sorceress (Teleport) to separate the two causes.
- Journal and red portal (matrix row 12) were not reached.
