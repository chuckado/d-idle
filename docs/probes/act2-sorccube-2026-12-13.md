# Act 2 Sorceress cube route (card act2sorccube, 2026-12-13)

> status: current. Engine d2d tyraeldoor-line20261209-29e0d578 (Linux build), CHEATED setup (mechanics only), `writes after start: 0`.

Root cause (V, read in run 20261213-145031 bot log): not class data. The level planner picked "Arcane Sanctuary: Summoner (Horadric staff chain)" (clvl 22 window 22-26) in town, the hero took waypoint 74 as a farm trip, and the Cube chunk then started from 74. The Sanctuary has no exit (a portal object links it), so `travelTo(60)` failed "no route from 74 to 60": `wpOnly` needs a waypoint at the target and Halls of the Dead 3 has none. The chunk's own waypoint step (57) never ran first.

Fix: `wpHub` in `internal/bot/goal.go`, tried after `wpOnly` when no walk exists: take the waypoint of the level with the fewest known hops to the target (Plan.Waypoints plus the route graph, no class read). Test: `TestTravelTakesAHubWaypointWhenTargetHasNone` (fails without the fix).

Live: drill.act2.cube Sorceress seed 11 GREEN and Paladin seed 11 GREEN (both CHEATED setup, Unverified label). In the Sorceress run the cube chunk ran before the Sanctuary trip (40 -> 57 three times, then 74), so the stranded case did not recur; the hub path itself is not verified live (U).
