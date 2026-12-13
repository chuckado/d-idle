# Act 2 changes of 2026-12-13 reviewed as one change set (card act2review)

> status: finding. Read-only review of code and tests on origin/main at `b36379383`. No game, no lab slot, nothing run live. Every scenario below is read from code (tag V: read, with file and line) or is a reading that no test or run backs (tag U). The evidence the five cards carry is CHEATED setup on a lab d2d engine (mechanics only, never game.exe); this review adds none.

Cards: act2town (TASK-74387), act2duriel (TASK-74389), act2summoner (TASK-74390), act2sorccube (TASK-74393), act2sancgate (TASK-74394). Probe docs: [duriel](../probes/act2-duriel-2026-12-13.md), [summoner](../probes/act2-summoner-2026-12-13.md), [sorccube](../probes/act2-sorccube-2026-12-13.md), [town and waypoints](../probes/act2-town-waypoints-2026-12-13.md).

## Verdict

- No Blocker. I found no new gate that can stall Act 2 for good. Both new gates fail closed to "the farm row is not offered"; the Summoner and Duriel quest chunks read neither of them (M3, section "Does the chain still progress").
- Safe to stay on main and on the canary. Not safe to count as evidence for a release: main's effective config hash is `c39c1d973780` and `release/gates.json` still names `bfaf8094fdc6` (H2).
- The 0.1.8 prerelease is not touched: the tag `didle-v0.1.8` does not contain any of these merges and plan data is embedded in the binary (section "Config hash and 0.1.8").
- Fix H1 before a hero that was not given every waypoint by a setup write depends on `wpHub`. All drill evidence for it uses kits with every waypoint set, and the probe doc says the hub path itself did not fire live.

## Findings

### High

**H1. `wpHub` picks the hub by hop count only and gives up after one failed try.** `internal/bot/goal.go:1607-1639`.
- V (read): the candidate loop skips a waypoint only when it failed lately (`wp.failed`, line 1615). It does not ask `activeWaypoints` or `wpTripWorthTrying` (`internal/bot/waypoints.go:117`), which the normal waypoint branch does (line 1473). On a failed `TakeWaypoint` it records the failure for `wpFailedFor` (10 minutes, `waypoints.go:35`) and returns false; `travelTo` then ends with "no route" (line 1459).
- Scenario: a hero in the Arcane Sanctuary (74) with the target Halls of the Dead 3 (60). The fewest hops come from Halls of the Dead 2 (57). A hero that walked past that waypoint without touching it has it inactive: one panel round trip is spent, 57 is closed for 10 minutes, the travel fails. The next call tries Dry Hills, the one after that Lut Gholein. A quest travel step has three tries (`"tries": 3` on the travel rows of `data/questspec/act2.json`; the same "parked after three" is recorded in `internal/nav/route.go:69`), so the chunk can park before the town waypoint, which always works, is reached.
- Why the drills cannot show it: the kits set every waypoint bit, and the sorccube probe says the stranded path was not re-hit live.
- Fix: order the candidates as known active first (town always counts), then by hops; on a failed hub go on to the next candidate inside the same call; keep the act town as the last candidate. Add the test: hub inactive, second hub taken in the same `travelTo`.

**H2. The config hash moved and the release binding did not.** `release/gates.json:3`, `tools/night-precheck.sh:12`.
- V (run): `go run ./cmd/effcfg --app --check` on `b36379383` prints `c39c1d973780`. V (read): `release/gates.json` has `"config_hash": "bfaf8094fdc6"` and its own note says "bump it in the same commit that changes the shipped config"; `tools/night-precheck.sh` defaults `PC_CFG` to `bfaf8094fdc6` and prints NO-GO on any other value. The casterband merge (`06c3ea44b075`) had already left both behind; act2sancgate moved the hash again without touching either.
- Effect: every soak or gate record bound to `bfaf8094fdc6` or `06c3ea44b075` describes a config main no longer ships. A stable cut from main cannot reuse them, and the night pin refuses until `PC_CFG` is passed by hand.
- V (read): the hash covers the embedded plan data only (`internal/effcfg/effcfg.go:379`, `tablesHash` walks `plandata.FS`). `data/questspec/act2.json` and all the Go of this change set (`wpHub`, `townHopForWaypoint`, `gotoAnchor`, the pad hop, `actAllowed`) are outside it; only the shipped-closure digest sees them, and that is report-only (`ship_digest_blocking: false`).
- Fix (coordinator, these files are not in any of the five cards' owns): bump `config_hash` and `PC_CFG` to `c39c1d973780` in one commit, record the ship digest of that commit, and treat the Act 2 evidence of 2026-12-13 as bound to the binary each probe doc names, not to a release.

### Medium

**M1. `quests_open` reads an untouched quest as closed, so the Sanctuary row is shut in the window it was written for.** `internal/bot/plan_gate.go:72-76`, `cmd/d2bot/task.go:228-252`.
- V (read): the reader leaves an untouched quest out of the view (`default: continue // untouched`, `cmd/d2bot/task.go:252`). `GateReading.Quest` then returns `ok == false`, and the `quests_open` loop returns false on `!ok`. So `"quests_open": ["duriel"]` holds only while the Seven Tombs word is started and not cleared.
- U: when word 14 first becomes non-zero. If it is after the Summoner's journal (my reading of the game, not checked in the fork source), the row "Arcane Sanctuary: Summoner" is closed for every hero until the Summoner is already dead.
- The unit test hides it: `farmReady()` sets `task.QDuriel: {Stage: task.StageStarted}` (`plan_gate_test.go:32`); no case has Duriel absent.
- Effect: no stall (fail closed, the picker falls to the rows below), but the hash was changed for a row that may never open.
- Fix: let `Quest` answer `(StageNone, true)` when the reader answered at all and the quest is untouched, keep `false` for "no reader"; add the test case "Duriel untouched".

**M2. The quest-spec `pre` on `travel_arcane` and the new `initial` lines are not read at run time, and the executor could not read them if they were.** `data/questspec/act2.json:584-586, 606-608`.
- V (read): `PreClauses()` and `InitialClauses()` are called only by the static checker and the simulator (`internal/questspec/check.go`, `sim.go`). `RunStep` (`internal/questspec/exec.go:148`) checks posts only. Acceptance box 4 of act2sancgate ("summoner chain pre on cube, staff, Radament") therefore changes no behaviour. The three new `initial` lines also make the checker's rule 2 pass by declaration.
- V (read): if a later card wires `pre` through the executor backend, `quest_state(horadric_cube,cleared)` is always false there: `execBackend.questAt` (`internal/bot/stepexec.go:362-369`) reads the reader's word only, and the reader has no word for the cube (`cmd/d2bot/task.go:42-46`, "The fetch legs (cube, viper, shaft) have no word of their own"). Radament is an optional quest. The chain would then never start, and the Canyon is reachable only after it (section below). That would be a Blocker; today it is latent.
- Fix: either remove the three lines from `pre` and `initial`, or write them as the facts a backend can read (`has_item(box)`, `has_item(hst)|quest_state(horadric_staff,done)`, `killed(radament)|quest_state(radament,cleared)`) and say in the spec that they are advisory.

**M3. The reachability pre-check of the leveling slice does not know the three travel fixes.** `internal/bot/task.go:1438-1447` (`unreachable`), called from `LevelTo` at 1236.
- V (read): `unreachable` returns "no route" as soon as `Mover.Route(cur, target)` fails. `travelTo` now has three more ways (`wpOnly`, `wpHub`, `townHopForWaypoint`), but `LevelTo` never reaches `travelTo` for such a target: it bans the area for `navSkip` and picks again, up to 8 times.
- Scenario: quest board on (the product path), hero left in the Arcane Sanctuary or in a tomb after a chunk. Every leveling target has no walk from there: 8 areas are banned as unreachable, then `freshGameToLevel` or a NotFound error. From town the rows Tal Rasha Tomb 1 and Duriel's Lair read unreachable in every slice although `wpHub` would take the Canyon waypoint.
- The drills cannot show it: they drive a plain `reach:N` goal, which calls `travelTo` directly (`goal.go:151`).
- Fix: one function that answers "which way does travelTo have from cur to target" (walk, target waypoint, hub, town hop, none), used by both.

**M4. A failed waypoint trip is remembered for 10 minutes whatever the cause, and three paths now share that memory.** `goal.go:1481, 1571, 1631`.
- V (read): any error of `TakeWaypoint` sets `wp.failed`. V (probe docs): on this engine the walk to the Lut Gholein waypoint fails for nav reasons ("panel did not open", "stuck at {33 41}", the town pocket of the duriel and town docs).
- Scenario: one pocket stall on the way to the panel closes waypoint 46 for 10 minutes. `wpOnly` then returns false without trying (line 1564), `wpHub` has no hub with a walk to 46, `townHopForWaypoint` does not apply in town: the Duriel chunk reads "no route" three times and parks, with a working waypoint.
- Fix: keep the 10 minute memory for `nav.ErrNoWaypoint` (the row is dead) only; a walk or panel fault gets a short memory (one retry after the walk cooldown).

**M5. `gotoAnchor` re-issues the walk once without any progress test, also after the hero left the level, and measures progress as straight-line distance.** `internal/boss/run.go:604-619`.
- V (read): the first `GoTo` error enters the loop and a second `GoTo` is issued before any distance is compared (the first walk's start distance is never taken). The error kind is not read. A pocket escape returns `ErrLevelChanged` with the hero in town (`internal/nav/walk.go:511-522`); the re-issue then walks in town toward a point of level 74. The summoner probe counts 10 pocket stalls in one rep, so this path is live.
- V (read): progress is `before-after >= 30` on `Pos.Dist(p)`. The same card made a stuck walk take a teleport pad (`internal/nav/nav.go:618-631`). A pad hop, or a correct walk around an arm of the maze, can end farther from the anchor in a straight line: the retry stops although the route advanced. The two halves of fix (4) work against each other. The Paladin GREEN came from the re-issue alone; the probe doc says the pad never fired (U whether it ever does).
- Bound: the step's context and `overdue()` between walks; one `GoTo` can itself run up to `goDoorTries+padMaxHops` walks of 120 s each.
- Fix: retry only on `nav.ErrTimeout`; stop when the area changed; measure the first walk too; after a pad hop accept the retry without the distance test (bounded by `anchorWalkRetries`).

**M6. A farm or kill goal accepted before the first snapshot is never checked again.** `internal/bot/runner.go:841-843`, `goal.go:1270-1272`.
- V (read): `compile` is the only act check ("the only place Start can fail", runner.go:737) and `actAllowed` now returns true for any act while `char.Level == 0`. `target0` for these goals returns `spec.area` without an act test.
- Scenario A: an Act 1 hero gets `farm: <Act 2 area>` at start. Before, Start failed with a clear line. Now each travel call tries one Act 2 hub (`wpHub` runs before `wpActTown`, line 1451), fails, closes it for 10 minutes; when the list is spent the goal waits, and starts again when the memories expire. No end, no clear message.
- Scenario B (portal rule, decisions.md 2026-12-10: the hop is "never taken while the bot is farming Mephisto"): `AutoInput.Farming` is `goldFarmOn() || boardFarming()` (`internal/bot/actgate.go:145`). A `KillBoss` or `FarmArea` goal on Durance of Hate 3 is not counted, and `boardPreempts` runs the auto tick under exactly those goals (`questboard.go:1422, 1437`). So the `firstKill` hop may start under a Mephisto kill goal. This gap is older than today; today's set widens it: an Act 4 hero can now be given that goal in the pre-snapshot window, and `wpHub` gives the short way back (Fortress to Durance 2). U whether the board reads the hop as ready again for a hero that returned to Act 3.
- Fix: keep the allowance, but check the goal's act at the first snapshot and fail it with the old message when the act is not open (`allowedActs`). Set `Farming` for a farm or kill goal whose area is the hop's `FromArea`.

**M7. A hero on a no-waypoint level of the Canyon site has no way to a target without a waypoint.** `goal.go:1586, 1608`.
- V (read): `townHopForWaypoint` needs a waypoint at the target; `wpHub` needs one where the hero stands. From a tomb (66 to 72) or Duriel's Lair to Halls of the Dead 3, Maggot Lair 3, Claw Viper Temple 2, Sewers 3 or Palace Cellar 3 neither applies: "no route".
- Fix: when no walk exists and the hero is not in town, leave by town portal whenever a plan exists from the act town (walk, waypoint or hub), not only for waypoint targets.

### Low

- **L1. `min_resist` is the stored stat, not the panel value.** `internal/bot/plan_farmband.go:140-145` passes `p.Resist.*`, which `internal/d2/player.go:43` documents as "as stored (before any display clamping)". The gate comment says "as the char panel reads them" (`plan_gate.go:19`). Equal in Normal, the only gated row today. A Nightmare or Hell row with `min_resist: 30` would pass at a displayed -10 or -70. Fix: `ResistTable.Effective` in `farmHero`, or say "stored" in the comment and the data.
- **L2. `gateCaps` is a skill name in Go.** `plan_gate.go:29` (`"teleport": "Teleport"`). AGENTS.md "Build flexibility" asks for the table (`capabilities.json` is the one hand-edited skill table, ADR 0026). The lookup is by name and class-free, so the behaviour is right; the place is wrong.
- **L3. `wpHub` and `wpOnly` land before the route guard.** `routeAllowed` runs only for a walk (`goal.go:1461`); the hub level itself is never vetted (ban, area rules, kit). The next pass refuses the walk and the hero stands at the hub's waypoint.
- **L4. `wpHub` runs before `wpActTown`** (line 1451): a cross-act target without a waypoint now lands at the nearest hub of the other act, not in its town. Fine when the waypoint is active; one more failed try when it is not.
- **L5. A bad `gate` object is a hard load error** (`plan.go:346-349`) while `LoadPlan`'s comment (`plan.go:160-162`) still promises a tolerant loader. An older binary reading a newer override file ignores `gate` and offers the row ungated.
- **L6. The staff counts only in the pack or worn** (`internal/bot/task.go:535-540`): with the Horadric Staff in the stash the row gate reads the staff as not cleared.
- **L7. `townHopForWaypoint` is tried once per call and reports true only in town**; a failed portal cast falls through to "no route" with no second try. Acceptable; the caller retries.

## Does the chain still progress (death is inevitable)

- V (read): the row gate lives in `Plan.stepsOpt` (`plan_farmband.go:98-103`) and is consulted only by `Plan.Pick` and its callers. The Summoner chunk is `summonerNodes` (`internal/task/act2.go:376-390`), gated by `a2gate(28, ...)` and the board's readiness, not by the row. A Paladin never meets `needs: teleport`, so it never farms the Sanctuary row, and still runs the chunk: the summoner probe has Paladin GREEN 3 of 3 by walking.
- V (read): Duriel's own steps wait on the Staff (`durielNodes`, `onward`), not on the Summoner word. But the Canyon of the Magi has no walk in (`internal/nav/act2hints.go:7-13`) and its waypoint is active only after a visit, which a hero that was not set up by a write gets only through the journal's portal. So the Summoner chunk is on the critical path of a real hero even though no predicate names it. Nothing new of today waits on the journal; M2 is the one place where a later change would.
- No new wait is unbounded: `wpFailedFor` 10 minutes, `anchorWalkRetries` 8 inside the step budget, one town hop per travel call.

## The "cleared" assumption (asked: prove or refute)

| quest | what the reader gives | what raises it elsewhere | verdict |
|---|---|---|---|
| `horadric_cube` | nothing: no save word, not in `taskQuestIDs` (`cmd/d2bot/task.go:34-46`) | Cube held in pack, stash or cube slot gives Done (`a2Stage`, `gateReading`) | REFUTED for the reader. True only through the item proxy. |
| `horadric_staff` | word 10; Cleared only by the generic rule "started and bit 1" (`cmd/d2bot/task.go:248`, `internal/quest/state.go:34`, itself tagged U) | Staff in the pack gives Cleared, placed gives Done | NOT PROVEN. No source in the repo says word 10 ever carries bit 1; "cleared" is in practice the pack proxy. |
| `radament` | word 9; Cleared by bit 1 until Atma's talk, then Done | a kill seen in this game | HOLDS as far as the repo's own spec goes (the Radament chain already posts `quest_state(radament,cleared)`); the bit is S, not checked live here. |

The row gate (`gateReading`, `plan_gate.go:109-119`) adds the proxies, so it works with the Cube and the Staff in hand. The executor backend does not add them.

## Config hash and 0.1.8

- V (git): `didle-v0.1.8` is `51f304da9` (2026-12-12); `git merge-base --is-ancestor f4b7e385a didle-v0.1.8` is false, and the tag is not an ancestor of main. The prerelease binary has neither the gate nor the travel fixes.
- V (read): plan data is embedded (`plandata.FS`); a shipped binary reads a progression file from disk only when a plan directory is configured. Users' knob files are not touched: the only `docs/knobs.md` change of the set is a usage count on `nav.useWaypoints`.
- So nothing breaks for 0.1.8 users. What breaks is the binding of evidence to main (H2).

## The pad and seam claim for the Normal Sanctuary

Not proven. V (probe doc): the Paladin GREEN logs no pad line; the presets fixture lists only the streamed rooms; "whether a pad route exists for the whole maze is U". The test `TestGoToHopsAPadWhenTheSeamWalkIsStuck` proves the wiring on a fixture, not a route. The `needs: teleport` gate rests on the opposite assumption (walkers cannot farm it) while the same day's drill shows a walker reaching the Summoner. One of the two needs a measured run on a hero without setup writes.

## Test gaps

- Second class: `TestGotoAnchorReissuesAProgressingWalk` sets `f.class` on a walker that never reads it; `TestTombLevelsCountAsTheCanyonSite` and the two travel tests name no class because the code reads none. That meets the letter of the rule; no test runs a second build through a path where the build matters (Teleport hop against walk in level 74 is covered only by `TestArcane74WaypointPlatformToTheWestEnd`).
- `TestTravelTakesAHubWaypointWhenTargetHasNone` ignores the error of `travelTo` and carries a `t.Skip` on the rig's waypoint set: a rig change turns it off silently.
- Missing cases: hub inactive (H1); Duriel untouched (M1); `LevelTo` from a level with no walk out (M3); a walk fault against a dead waypoint row (M4); `gotoAnchor` after `ErrLevelChanged` and after a pad hop (M5); a goal accepted before the first snapshot for an act that is not open (M6); tomb to a no-waypoint target (M7); a Nightmare row with `min_resist` (L1).
- No test runs the five fixes together; the order `wpOnly`, `wpHub`, `wpActTown`, `townHopForWaypoint`, walk is covered one branch at a time.

## What was run

On the worker host (where this session's shell runs), nice 19, one package at a time, `go test -p 1 -count=1 -short`:
- `./internal/plandata/`, `./internal/task/`, `./internal/boss/`, `./internal/nav/`, `./internal/questspec/`: ok.
- `./internal/bot/`: stopped at the 4 minute limit of the brief, not finished. The change set's own tests in that package pass: `-run 'TestTravel|TestSanctuaryRowIsGated|TestStepGate|TestActAllowed|TestFailedWaypoint|TestLevelTo'` ok (checked with `-v` that the hub test passes and does not skip).
- `env -u D2BOT_RUN go run ./cmd/effcfg --app --check`: `c39c1d973780`.

Not done: no scenario, no drill, no engine. None of the scenarios above was reproduced in a test of its own (the card owns only this doc); each fix line names the test that would.
