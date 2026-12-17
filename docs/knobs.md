# Knobs and settings reference

Everything a user can turn: tuning knobs (`internal/env/tuning_*.go`), handicap profiles, `d2bot` / `d2fleet` / `d2soak` / `d2cheat` flags and environment variables.
Tags: V = read from the code in this worktree (cross-checked by grep and by `tools/knobdump`, which prints the knob tables below), U = not verified live.
Written 2026-10-29 from master `6b920b0`. Regenerate the tables between the `knobdump` markers in section 2 with `go run ./tools/knobdump` (reads code only; `go test ./tools/knobdump` fails when they drift).

## 1. How knobs are set (V)

- Every knob has a dotted key `group.name` (groups: `nav combat town loot bot boss merc resource ladder senses watch`) and a range. All writes are clamped to `[min, max]` and rounded for int fields (`bot.SetKnob`).
- Order of precedence (V: `go test ./internal/bot -run TunerOrder`; later wins, tested through the real `NewTuner` path; the list below is checked against the test):

<!-- knob-order:begin -->
1. code default
2. handicap profile
3. mode overlay
4. app preset and config file (Config.Tuning; player preset, then d.idle preset, then the config file's own keys)
5. saved tuning.json (instance file or the per-character file swapped in; only keys the player edited)
6. post hooks (the ladder flag)
7. earned automations, only for a key the player has not set
<!-- knob-order:end -->

  A saved edit reset (`null`) falls back to the config or preset value, not the code default. A key the config file names also beats an automation. Dashboard edit beats an earned automation (owner decision 2026-12-10); reset gives the key back to the automation. At run time: `PUT /api/v1/instances/{id}/knobs` with `{profile?, overrides?: {key: number|null}}` (the edit is all-or-nothing). `GET` returns every knob with its current value and source. Doc: docs/api.md.
- config.json (`D2BOT_CONFIG`, default `<data>/config.json`, the `"bot"` object or the whole file; unknown keys are errors): `profile`, `custom` {Name, Desc, Level, Per}, `tuning` {"bot.clearRadius": 20}. Doc: docs/bot.md "Tuning and handicap profiles".
- The "worst" column is the end of the range a profile moves toward (the end the bot is least efficient at). Knobs where the default already sits on that end do not change under any profile (list in section 7).
- Verified live: the key -> field -> clamp plumbing is tested offline (`go test ./internal/env ./internal/bot -run EveryKnob`). The EFFECT of an individual knob on a live game is mostly NOT verified: only the behaviours the domain docs mark VERIFIED LIVE are (combat death/rest/potions: docs/combat.md; town/nav walking: docs/town.md, docs/nav.md; leveler points: docs/leveler.md; resting before packs: docs/resource.md). No knob has a recorded live A/B test of its range. Ranges are offline-simulation windows (Sorceress, Normal Act 1), tagged U for anything else.
- The doc each group is explained in: merc -> docs/merc.md; nav -> docs/nav.md; combat -> docs/combat.md; town and loot -> docs/town.md, docs/items.md; bot -> docs/bot.md, docs/leveler.md, docs/merc-farm.md; resource -> docs/resource.md.
- Counts: nav 20 knobs, combat 38, boss 1, merc 13 (was 10; +3 in mercrevive2), resource 28 (fixed in docs/nav.md, docs/combat.md, docs/resource.md, docs/bot.md on 2026-10-29).

## 2. Tuning knobs (V: defaults, ranges, readers from the code)

Column "readers" is the heuristic count of non-test uses outside `internal/env`: `accessor` = read through a `NavTuning` method (`Poll()`, `Replan()`, `Stuck()`, `WalkTimeout()`, `ExploreLimit()`, `LoadWait()`, `PanelWait()`, each with 1 to 10 callers); `local var` = read as a local copy (`rt.WaitMaxSec`, internal/combat/resource.go:293). Units: subtiles (5 per tile), ms, s, %, gold. Bool knobs are 0/1.
Notes on defaults that are switches: `combat.missileDodge` default 0 (U, off until verified live), `combat.kiteEnabled` 1, `town.keyTarget` 0 (never buy keys), `town.sellJunk` 1.


<!-- knobdump:begin -->

### nav.*

| key | default | range | unit | worst (rookie) | readers | what it changes |
|---|---|---|---|---|---|---|
| nav.pathQuality | 1 | 0.1..1 | 0..1 | 0.1 | 1 | 1 = shortest, smoothed paths. Lower values make paths longer and wobblier (inflated A* heuristic, no smoothing below 0.5, sideways waypoint jitter) but still reach the goal. |
| nav.sloppiness | 8 | 0..14 | subtiles | 14 | 1 | Largest sideways displacement of a waypoint at path quality 0; scaled by (1 - quality). |
| nav.waypointSpacing | 8 | 4..24 | subtiles | 4 | 5 | Distance between walking clicks. Smaller spacing follows the path more exactly but clicks more often. |
| nav.arriveTolerance | 2 | 1.5..6 | subtiles | 6 | 5 | A walk ends within this distance of the goal. |
| nav.pollMs | 100 | 50..400 | ms | 400 | accessor | Observation period while walking; larger values react later to stops and monsters. |
| nav.replanMs | 1500 | 500..8000 | ms | 8000 | accessor | Earliest time a changed map or monster layout triggers a new plan. |
| nav.stuckMs | 1200 | 600..4000 | ms | 4000 | accessor | No progress for this long starts the recovery ladder. |
| nav.maxRecoveries | 6 | 2..12 | count | 2 | 1 | Stuck-ladder rungs tried before the walk fails with ErrStuck. |
| nav.wallClearance | 3 | 0..6 | cells | 0 | 5 | Cells next to walls that cost extra, keeping paths off corners. |
| nav.wallWeight | 0.75 | 0..3 | cost/cell | 0 | 5 | Extra path cost per cell of missing wall clearance. |
| nav.monsterRadius | 8 | 0..16 | subtiles | 0 | 3 | Paths keep this distance from monsters and NPCs when a detour is cheap. |
| nav.monsterPenalty | 6 | 0..20 | cost | 0 | 2 | Extra cost of a cell at a monster, fading to zero at the avoid radius. |
| nav.exploreInformed | 1 | 0..1 | bool | 0 | 1 | 1 prefers large, forward frontiers; 0 always walks to the nearest frontier. |
| nav.exploreBucket | 10 | 5..30 | subtiles | 30 | 1 | A frontier within this distance of a place already visited counts as inspected. |
| nav.walkTimeoutSec | 120 | 30..600 | s | 30 | accessor | Hard cap for one GoTo. |
| nav.exploreTimeoutSec | 300 | 30..1800 | s | 30 | accessor | Hard cap for one Explore. |
| nav.exitPush | 8 | 3..20 | subtiles | 3 | 1 | How far past a border gap or exit tile the walk continues to trigger the level change. |
| nav.loadWaitSec | 20 | 5..90 | s | 5 | accessor | How long to wait through a loading screen. |
| nav.panelWaitMs | 2500 | 800..8000 | ms | 800 | accessor | How long to wait for a clicked panel (waypoint) to open. |
| nav.useWaypoints | 1 | 0..1 | bool | 1 | 12 | 1: travel, the corpse run and the way back from town take an activated waypoint instead of walking (saves minutes and walking deaths; the route guard still applies to every area on the way). 0 walks everything. |
| nav.wpMinDistance | 2 | 2..8 | levels | 2 | 4 | A waypoint trip is taken only when it skips at least this many level hops; shorter routes walk. 2 is the shortest trip that saves a level. |
| nav.wpCooldownSec | 0 | 0..20 | s | 0 | 2 | Deprecated, default 0 (no wait): game.exe has no arrival cooldown in single player (docs/research/waypoint-trace.md) and d2d dropped its own in #153. A value above 0 makes the bot wait this long (plus 1 s) after arriving before clicking a row, for an old d2d binary. |
| nav.executor | 1 | 0..1 | bool | 1 | 2 | 1: every level crossing runs the transition executor on its table row (one obstacle handler for doors and breakables, far-side doors fail fast, a crossing that ends on another level replans from there; docs/nav-transitions.md). 0: the old ExitTo with its fixed chain of door rules, kept for one release as the way back. |
| nav.badEdgeTTLSec | 300 | 0..3600 | s | 300 | 2 | A level link or gate that a walk failed on is routed around for this long (game time), and forgotten at once when the game is re-entered; a link the level map itself shows is never marked. 0 restores the old behaviour: marks last for the rest of the run, and a character cut off from a gate it can see is not walked out of its pocket (townwedge). |
| nav.cautionRadius | 20 | 8..40 | subtiles | 8 | 1 | A corpse run stops and reports when a living monster comes this close; its paths avoid monsters at twice the usual radius. |
| nav.roamSpacing | 16 | 5..30 | subtiles | 16 | 1 | Distance between the coverage points a fully known level is roamed by (d2d). Fewer, farther points mean shorter clears; the bot fights whatever comes within its clear radius on the way. Read when a level is first roamed. docs/roamspacing.md. |
| nav.roamCover | 10 | 3..20 | subtiles | 10 | 1 | A coverage point counts as visited when the hero comes within this radius (Chebyshev); clamped to nav.roamSpacing so a visit can never skip a whole grid cell. docs/roamspacing.md. |
| nav.teleReservePct | 40 | 0..90 | % | 40 | 2 | A Teleport hop is skipped (the walk goes on, no waiting for mana) when the mana after it would be below this share of max mana, so fights are not starved. Default: about eight casts of a 5 to 8 mana attack on a 150 mana pool (UNSURE, docs/teletune.md). |
| nav.teleMinLeg | 13 | 0..120 | subtiles | 13 | 6 | A hop is skipped unless it skips more than this much of the planned walking path: running speed times the measured time of a hop (0.5625 x 18 ticks = 10, DRILLS24) plus a margin of 3 (docs/teletune2.md). 0 hops whenever mana allows. |
| nav.teleEscapeReservePct | 15 | 0..90 | % | 15 | 1 | After a walk stalled at the character's spot, a hop ignores the minimum leg and may spend mana down to this share of max mana (never above nav.teleReservePct): leaving a pocket beats keeping mana for fights. Default: about three casts of a 5 to 8 mana attack on a 150 pool (UNSURE). |
| nav.stuckFightLifePct | 60 | 0..100 | % | 60 | 1 | A walk stalled for the second rung of the stuck ladder or later, with hostiles inside the fight radius and life below this share, hands control to the fight (or the town portal once the fights are used up) instead of side-stepping on (Gate 2 g2c seed 13 died walking the ladder through a boss pack). 0 switches it off. |
| nav.pursuitRadius | 10 | 0..20 | subtiles | 10 | 2 | An explore, roam or exit walk with a living monster this close for nav.pursuitPolls observations in a row stops and hands over to the fight (the Yield hook) instead of walking on with it behind (d2play 2026-11-10: the Paladin walked away from two followers at full life). Class generic; the fight decides attack or retreat. 0 switches it off. |
| nav.pursuitPolls | 4 | 1..20 | count | 4 | 1 | How many observations in a row (nav.pollMs apart) a monster must stay within nav.pursuitRadius before the walk turns to fight; a monster the hero outruns or passes does not count. |
| nav.pursuitMinLifePct | 50 | 0..100 | % | 50 | 1 | The pursuit rule only turns the walk to fight at or above this life share; below it the safety guard, potions and the stuck ladder decide. |

### combat.*

| key | default | range | unit | worst (rookie) | readers | what it changes |
|---|---|---|---|---|---|---|
| combat.drinkLifePct | 55 | 35..80 | % | 35 | 9 | Life percent that triggers a healing potion. |
| combat.drinkRejuvPct | 35 | 20..60 | % | 20 | 7 | Life percent that triggers a rejuvenation potion. |
| combat.fightRefillN | 4 | 0..16 | potions | 0 | 2 | With no healing or rejuvenation potion in the belt and two or more in the pack, the fight (also where Decide would take a town portal for the empty belt) spends one panel visit shift-clicking up to this many potions into the belt (the belt drinks by hotkey, a pack drink costs about 1.2 s of panel time for one Minor Healing). 0 = drink one from the pack per visit (the old rule). Card potgrade, docs/probes/potgrade-2026-12-06.md. |
| combat.packDrinkPct | 55 | 0..80 | % | 0 | 2 | Life percent below which a fight drinks a healing potion straight from the pack while the belt holds no healing or rejuvenation potion (the belt refill never runs with a hostile near). 0 = only below combat.drinkRejuvPct (the old window, which a crowd crosses in one tick). Card potsupply, docs/probes/barbarian-andariel-2026-12-05.md. |
| combat.drinkRejuvBossPct | 50 | 0..70 | % | 0 | 0 | Life percent that triggers a rejuvenation potion in a fight against champions, uniques or bosses (danger 1+); 0 = off. SME advice, EXP. |
| combat.championEarlyPct | 10 | 0..25 | pp | 0 | 0 | Percentage points added to the healing potion line and the rejuvenation (boss) line while champions (not bosses) are in range, in Normal below character level 15. Champions have about 3x life and +50% damage. 0 = off. SME rule of thumb, EXP. |
| combat.portalEarlyPct | 40 | 0..70 | % | 0 | 5 | In a fight (not a staged boss fight) with a town portal scroll, open the town portal below this life percent instead of drinking, down to the leave-game line; an exposed cast still becomes a drink. 0 = off (drink first, the old rule). Card portalearly, docs/probes/deathsum-2026-12-16.md. |
| combat.chickenPct | 25 | 10..45 | % | 10 | 8 | Life percent at or below which the bot leaves the game (Normal, Nightmare). |
| combat.chickenHellPct | 30 | 20..50 | % | 20 | 7 | Same as chicken, in Hell. |
| combat.drinkManaPct | 25 | 5..60 | % | 5 | 2 | Mana percent that triggers a mana potion. |
| combat.townPotionMin | 2 | 0..4 | count | 0 | 2 | Healing potions left in the belt at which the bot wants a town trip. |
| combat.crowdN | 8 | 0..20 | count | 20 | 18 | Hostiles within 8 subtiles that make a crowd: below it the normal drink and chicken rules apply alone. 0 turns the crowd rule off. |
| combat.crowdPortalPct | 70 | 40..90 | % | 40 | 13 | In a crowd, open a town portal at or below this life percent when a scroll exists and fewer than 3 monsters are adjacent (a 2 s cast fails when surrounded). |
| combat.crowdDrinkPct | 65 | 40..85 | % | 40 | 3 | In a crowd, drink a healing potion below this life percent (the portal cannot be cast when surrounded); the normal rule drinks at 55. |
| combat.crowdAdjacent | 8 | 3..12 | subtiles | 12 | 7 | A hostile within this distance (centre to centre) is in melee reach and counts as adjacent: three or more make a town portal cast a non-escape (potion, else leave the game) and a crowd 'surrounded'. Default 8 from the live zombie reads (drills11), UNVERIFIED for other monsters. |
| combat.crowdAbandonN | 15 | 0..30 | count | 30 | 1 | Hostiles within 8 subtiles on a travel or quest walk that make the bot abandon the walk at once, retreat 20+ subtiles and open a portal. 0 turns it off. |
| combat.crowdStepSec | 3 | 1..8 | s | 8 | 1 | A crowd-retreat step walk is cut off after this many seconds and does not yield into a fight; a step that left the hero within 2 subtiles counts as a failed retreat at once (the old rule counted it when the 15 s safety context ended). |
| combat.dangerScore | 0 | 0..1 | bool | 0 | 4 | [dark-launch] 1 adds the expected damage score to the safety decision: damage the hostiles near the hero can deal in the next 2 s over the life above the chicken line; from 100 percent a potion is drunk, else the hero leaves (portal, else a step away), from 60 percent a potion is drunk early. 0 = the crowd count rules and life lines alone. Falls back to them whenever a monster has no damage term (card dangerscore). |
| combat.dangerHorizonMs | 2000 | 1000..4000 | ms | 4000 | 1 | Damage window of the danger score. |
| combat.dangerHitMs | 1500 | 600..3000 | ms | 600 | 1 | Time between two attacks of one monster in the danger score (U: monstats has no attack frames; Andariel measured 1500 to 2000). |
| combat.dangerHitClass | 0 | 0..1 | bool | 0 | 1 | [dark-launch] 1 = a monster family in the cycle table (Fallen 1000 ms, Shaman 1280, Zombie 1240, Brute 1080, Crow 1040, Rogue 1240, Skeleton 1360, Wraith 1320, Arach 1080; game.exe mode length plus think delay, decomp48, I) uses its own attack interval in the danger score instead of dangerHitMs; other rows keep dangerHitMs. Has no effect while dangerScore is 0. 0 = the flat interval (card decomparms). |
| combat.packDangerNormal | 0 | 0..1 | bool | 0 | 1 | [dark-launch] 1 = in Normal a Lightning Enchanted pack counts as danger 2 (elite), Cold Enchanted and Cursed as danger 1, Aura Enchanted as danger 1 instead of 2 (decomp50 B1, B2, B4, B5, S); the rating feeds the poverty pack skip and the unique-fight ladder. 0 = today's rating (card decomparms). |
| combat.dangerHitChance | 80 | 30..100 | % | 100 | 1 | Share of attacks that land in the danger score (U: the hero's defence is not read). |
| combat.dangerEliteMult | 150 | 100..300 | % | 300 | 1 | Damage of a unique, champion or minion in the danger score over its base row (U). |
| combat.dangerMeleeReach | 3 | 1..6 | subtiles | 6 | 1 | A melee monster at most this far hits at once; farther ones lose their walking time from the window. |
| combat.dangerRangedReach | 12 | 6..20 | subtiles | 20 | 1 | A shooter at most this far hits at once. |
| combat.dangerDrinkAt | 60 | 30..100 | % | 100 | 2 | Score in percent from which a healing potion is drunk before the normal drink line. |
| combat.dangerLeaveAt | 100 | 60..200 | % | 200 | 2 | Score in percent from which the hero drinks if a potion is ready, else leaves. |
| combat.dangerDrinkMaxPct | 90 | 50..100 | % | 100 | 1 | The early danger drink only happens at or below this life percent. |
| combat.crowdFailSec | 5 | 1..30 | s | 30 | 1 | After a failed crowd retreat the hero does not retreat again for this many seconds: it drinks when a potion is ready, else fights in place. |
| combat.crowdFarN | 5 | 0..20 | count | 20 | 2 | Hostiles within crowdFarRadius subtiles (archers and casters stand outside the 8 of crowdN) that make a far crowd: with life at or below crowdFarPct the hero opens a town portal, else drinks. 0 turns the far crowd rule off. |
| combat.crowdFarPct | 55 | 30..90 | % | 30 | 1 | In a far crowd, leave by portal (else drink a healing potion) at or below this life percent. |
| combat.crowdFarRadius | 14 | 8..30 | subtiles | 30 | 2 | Radius that counts hostiles for the far crowd rule (crowdN counts within 8). |
| combat.crowdAbandonQuestN | 40 | 0..60 | count | 60 | 0 | Like crowdAbandonN, but while a quest chunk the player started runs and the hero's readiness for it is not too hard: the hero fights the crowd instead of leaving. 0 = use crowdAbandonN. The drink, portal and chicken lines still apply. |
| combat.arrivalRowOff | 0 | 0..1 | 0/1 | 1 | 1 | 1 switches the crowd-on-arrival rule off (admission.json arrival: the hero leaves by portal at once when a listed Act 2 dungeon shows its arrival crowd). Default 0 = on. For drills that test the quest step and not survival; a played hero keeps the rule. |
| combat.potionGapMs | 1000 | 900..3000 | ms | 3000 | 6 | Minimum time between healing or mana potions. |
| combat.potionEmergencyPct | 30 | 10..50 | % | 10 | 2 | Below this life percent a healing potion is drunk even while an earlier one is still working. Above it the bot drinks again only for a higher tier: the game adds a same-tier drink to the running effect (longer, not faster; fid-potions.md Q5). |
| combat.rejuvGapMs | 300 | 250..1500 | ms | 1500 | 2 | Minimum time between rejuvenation potions. |
| combat.reactionMs | 120 | 40..700 | ms | 700 | 1 | Delay before the bot acts on a survival event. |
| combat.pollMs | 60 | 30..400 | ms | 400 | 15 | How often the fight loop looks at the game. |
| combat.targetQuality | 100 | 20..100 | % | 20 | 3 | 100 picks the best target; lower picks the nearest more often and loses ticks. |
| combat.rangeMargin | 3 | 0..8 | subtiles | 0 | 1 | Distance kept inside a skill's maximum range. |
| combat.clearRadius | 40 | 15..80 | subtiles | 15 | 1 | Radius around the start point cleared when the caller gives none. |
| combat.fightRadius | 22 | 10..40 | subtiles | 10 | 25 | A hostile monster this close counts as a fight. |
| combat.maxTargetSec | 45 | 20..90 | s | 90 | 1 | Give up on one target after this long. |
| combat.noProgressSec | 12 | 5..30 | s | 30 | 1 | Give up on a target whose life did not drop for this long. |
| combat.clearMaxSec | 180 | 30..600 | s | 30 | 2 | Upper bound of one Clear call. |
| combat.castGapMs | 650 | 250..1200 | ms | 1200 | 13 | Minimum time between two casts. |
| combat.castPerSkill | 1 | 0..1 | bool | 0 | 1 | 1 = the gap after a cast is at least that skill's cast length (Lightning and Chain Lightning take 760 ms in Game.exe, longer than the flat gap; d2d casts them as plain SC and keeps 650); 0 = the flat cast gap for every skill. |
| combat.castMarginMs | 90 | 0..400 | ms | 400 | 1 | Added to the cast length (in 40 ms ticks, plus one dispatch tick) for the per-skill gap; 90 ms keeps the early Sorceress bolts at the old 650. |
| combat.castFCR | 0 | 0..200 | % | 0 | 3 | Faster cast rate the per-skill gap assumes; 0 is safe for any gear, a real value shortens the gap of the slow skills. |
| combat.lowManaWaitMs | 700 | 300..3000 | ms | 3000 | 1 | Pause when out of mana. |
| combat.staticCasts | 4 | 0..8 | count | 0 | 1 | Static Field casts that open an elite or boss fight. |
| combat.staticCastsBR | 0 | 0..8 | count | 8 | 1 | Static Field casts that open the Blood Raven fight; 0 keeps the mana for the attack skill (Charged Bolt for the Sorceress). |
| combat.staticFloorNorm | 25 | 10..60 | % | 60 | 1 | Target life percent below which Static Field is not cast. |
| combat.staticFloorNM | 33 | 10..60 | % | 60 | 1 | Same in Nightmare. |
| combat.staticFloorHell | 50 | 10..70 | % | 70 | 1 | Same in Hell. |
| combat.novaManaFloor | 25 | 0..60 | mana | 60 | 1 | Frost Nova on a crowd of 3 or more is not cast with less mana than this, so the mana stays for the bolts. |
| combat.kiteEnabled | 1 | 0..1 | bool | 0 | 2 | 1 backs away from melee monsters that get close. |
| combat.kiteDistance | 10 | 4..20 | subtiles | 4 | 3 | Back away when a melee monster is closer than this. |
| combat.kiteLifePct | 60 | 40..100 | % | 40 | 2 | Step back from a single melee monster only below this life percent (and falling). |
| combat.kiteMaxSteps | 6 | 0..12 | count | 0 | 4 | Retreat steps per target before standing to fight. |
| combat.kiteRetreat | 12 | 6..20 | subtiles | 6 | 10 | Length of one retreat step. |
| combat.dodgeRadius | 4 | 0..8 | subtiles | 0 | 6 | Step away from hostile missiles closer than this. |
| combat.missileDodge | 0 | 0..1 | bool | 0 | 2 | 1 sidesteps fire walls, lightning, hydra and chaos missiles (unverified live, off by default). |
| combat.dodgeReactMs | 400 | 100..800 | ms | 100 | 2 | Poll plus click time the threat model assumes before the character moves; a missile reaching us sooner is not dodged and its owner is fought first (I; combat.threatDodge graduated 2026-11-29). |
| combat.shooterKillMin | 0 | 0..200 | pts | 0 | 4 | Ranged monsters with an elemental-only attack and a peak hit of at least this are fought first; 0 = off (derived from monstats, U). |
| combat.runnerGuard | 1 | 0..1 | bool | 0 | 1 | 1 skips the kite, step-back and curse retreat while a monster that runs at the player (Zombie, Brute, Blood Hawk, Corrupt Rogue) is close; walking away cannot break contact. |
| combat.standOK | 0 | 0..1 | bool | 0 | 1 | [dark-launch] 1 does not drop a monster whose AI is in combat/classdata/standers.json (the Fallen: it stands until the hero is inside aip2 = 10 or it is hit or rallied) as never in range; the per-unit time and no-progress limits still end the fight. 0 = dropped as never in range (S, off until a live drill, card monstand). |
| combat.curseRetreatPct | 60 | 30..90 | % | 30 | 2 | With Amplify Damage or Iron Maiden on the player, retreat and drink below this life percent. |
| combat.maxApproaches | 12 | 4..30 | count | 4 | 1 | Approach steps per target before it is dropped as unreachable. |
| combat.reachSec | 15 | 6..40 | s | 40 | 1 | Give up on a target that was not shot at once in this long (unreachable, no line of sight). |
| combat.ignoreMemorySec | 90 | 20..300 | s | 20 | 1 | How long an ignored target is left alone (the memory doubles with every repeat). |
| combat.auraCheckMs | 1500 | 500..5000 | ms | 5000 | 1 | How often the fight loop re-reads the active aura and re-applies it. |
| combat.leftFailSec | 60 | 10..300 | s | 10 | 1 | After a left skill could not be selected, wait this long before trying it again. |
| combat.sacrifice | 1 | 0..1 | bool | 0 | 1 | 1 lets a profile attack with Sacrifice (about x1.9 damage over Attack, costs 8 percent of the damage dealt in life, docs/palprofile.md); 0 keeps plain Attack. |
| combat.sacrificeMinLifePct | 70 | 40..100 | % | 40 | 2 | Sacrifice only at or above this life percent; below it plain Attack until life is 10 points above the floor again. |
| combat.sacrificeMinPotions | 1 | 0..8 | count | 0 | 1 | Sacrifice only with at least this many healing or rejuvenation potions in the belt (and no dead merc). |
| combat.deliveryUpkeep | 2 | 0..2 | mode | 2 | 1 | 2 = the driver acts (default since 2026-12-04); 0 = old buff pass; 1 = shadow: the old pass acts and a line is logged wherever the driver would decide otherwise; the driver (mode 2, the default): buff state ids from the game tables (Skills.txt aurastate), curses never kept up as self buffs, inside a fight non-vital upkeep limited to one cast in the profile's share and above its mana reserve, and a pass after each clear (combat plan 3.2, Q7). |
| combat.holyFireMinMonsters | 3 | 1..10 | count | 10 | 1 | A needsCrowd aura (Holy Fire) is wanted only with at least this many hostiles within 8 subtiles; fewer and Might is used (Might wins below about 3 monsters, docs/palprofile.md). |
| combat.buffRecastSec | 150 | 60..300 | s | 300 | 1 | Upper bound and fallback: recast armors and shields this long after the last cast. An armor whose real duration is known (Frozen Armor 120 s at level 1) is recast earlier, see buffMarginSec. |
| combat.buffMarginSec | 6 | 0..30 | s | 30 | 1 | Recast an armor or shield this many seconds before its real duration (Skills.txt auralencalc at the skill's level) runs out. |

### town.*

| key | default | range | unit | worst (rookie) | readers | what it changes |
|---|---|---|---|---|---|---|
| town.healBelowLifePct | 70 | 10..100 | % | 10 | 1 | Visit the healer in town when life is below this. |
| town.healBelowManaPct | 30 | 0..100 | % | 0 | 1 | Visit the healer when mana is below this; 0 disables. |
| town.tripMinHPPotions | 2 | 0..8 | count | 0 | 1 | Go to town when fewer healing potions remain (belt and pack). |
| town.tripMinMPPotions | 1 | 0..8 | count | 0 | 1 | Go to town when fewer mana potions remain (only if the belt plan has a mana column). |
| town.tripBeltColumnPct | 50 | 0..100 | % | 0 | 2 | Go to town when a planned belt column is filled below this. |
| town.tripPackUsedPct | 80 | 40..100 | % | 100 | 6 | Go to town when the backpack is this full. |
| town.tripRepairPct | 20 | 0..60 | % | 0 | 1 | Go to town when an equipped item is below this durability. |
| town.beltFillPct | 100 | 25..100 | % | 25 | 1 | Refill each potion type to this share of its planned columns. |
| town.plan | 0 | 0..5 | stage | 5 | 18 | 0 = old town code (default). 1 = shadow: every chores visit logs 'town plan (shadow)' with what the supply plan needs, has and would buy; no behaviour change. 2 = guards, chunk preconditions and the shop read the plan (belt plus pack counted; a guard blocks only on a line the plan cannot close). 3 = the purse is settled once per visit to the plan's spend plus the carry line. 4 = the sell chore never sells a pack potion the plan line needs (keeps max(target, min) belt plus pack, best tier first; the rest is surplus under pack pressure); pickup still reads the old buffer. 5 = route (the enabled chores run in the order of the cheapest walk under precedence rules, one stash stop; nav path cost when the navigator can price it, else straight line). Measured run records carry the stage. |
| town.equipKindFails | 2 | 1..10 | count | 10 | 1 | Failed equips of one item kind (base class) into one slot before that kind is skipped until the character gains a level. The memory is by kind, so a fresh game (new item ids) does not repeat the same refused swap (g2g E1: Cap to head failed in every game). |
| town.tpScrollTarget | 2 | 1..20 | count | 1 | 6 | Scrolls to hold when no tome is owned. |
| town.tpTomeTarget | 7 | 1..20 | count | 1 | 2 | Scrolls the shop tops a Tome of Town Portal up to (was a fixed 5). Portal-first crowd retreats (profile safety block) burn one scroll per retreat, so a deeper tome keeps a long fight from running dry (barbsmelevers: one of eight Barbarian seeds ran out of scrolls). Capped at the tome size; the poor-purse rules still cut it. |
| town.looseScrollKeep | 2 | 0..10 | count | 0 | 3 | Town portal and identify scrolls kept loose in the pack while a tome of the same kind is owned. The pickup rule takes no more, and the sell chore sells the surplus (sandbox hero: 22 loose scrolls beside a tome of 10 filled the pack to 82%). |
| town.tpReserve | 2 | 1..5 | count | 1 | 3 | Town portal scrolls a poor character buys once it carries its minimal healing kit (a dive then does not start with the only scroll spent). 1 = one scroll, the old cap. |
| town.tpMinGold | 0 | 0..1000 | gold | 1000 | 1 | Below this gold the first town portal scroll is not bought and a missing scroll is no trip reason, so a poor character puts its gold into potions first (XPGAP: 62% of the gold of a fresh d2d character went to scrolls). 0 = always buy at the scroll price. |
| town.tpTomeMinGold | 450 | 0..5000 | gold | 5000 | 4 | Buy a Tome of Town Portal when gold is at least this. |
| town.idScrollTarget | 2 | 0..20 | count | 0 | 4 | Scrolls to hold when no tome is owned. |
| town.identifyTome | 0 | 0..1 | bool | 0 | 8 | 1 lets the town chore buy a Tome of Identify and fill it to 20 (before identify and sell, only from gold above the repair, kit and merc reserves; a logged reason when short). 0 (default) = the bot never buys it by itself; the watch UI Buy scrolls errand always works and ignores this knob. |
| town.identifyTopUpBelow | 10 | 1..20 | count | 1 | 1 | With identifyTome on, refill the Tome of Identify to full when it holds fewer scrolls than this. |
| town.minGoldReserve | 100 | 0..1e+04 | gold | 1e+04 | 5 | Optional purchases never spend below this. |
| town.keyTarget | 0 | 0..12 | count | 0 | 6 | Keys to hold; 0 never buys keys. |
| town.repairBelowPct | 30 | 0..90 | % | 0 | 3 | Repair when any equipped item is below this durability. |
| town.stashGoldBase | 300 | 0..2e+04 | gold | 2e+04 | 3 | Deposit inventory gold above this plus level times stashGoldPerLvl. Death takes ALL carried gold (LIVE G1 attempt 12: 1125 to 0), so keep little. |
| town.stashGoldPerLvl | 50 | 0..2e+04 | gold/lvl | 2e+04 | 3 | Deposit inventory gold above stashGoldBase plus level times this. |
| town.beltBuyLevel | 10 | 0..40 | clvl | 0 | 4 | From this level on a town visit buys the cheapest belt with more potion slots than the worn one (after the potion kit, never below the gold reserve plus a minimal kit). 0 = never. docs/sme/potion-policy.md. |
| town.sellJunk | 1 | 0..1 | bool | 0 | 2 | 1 sells items the pickit rates as sell; 0 keeps them. |
| town.rebuyGearTier | 1 | 0..3 | tier | 0 | 1 | After a death: 0 potions only, 1 weapon and body armor, 2 also helm/boots/gloves/belt, 3 also shield. |
| town.potionSpendPct | 70 | 0..100 | % | 0 | 1 | Share of a visit's starting gold potions beyond the kit floor may use (the rest stays for the portal scroll and the repair); 0 = off. |
| town.rebuyPotionPct | 40 | 0..100 | % | 0 | 1 | Share of the rebuy budget potions may use before gear. |
| town.rebuyItemMaxPct | 60 | 10..100 | % | 10 | 1 | One rebuy item may cost at most this share of the budget. |
| town.npcStopDist | 4 | 2..10 | subtiles | 10 | 1 | Distance from an NPC at which the walk ends and the click starts. |
| town.npcOpenTries | 3 | 1..6 | count | 1 | 2 | Attempts to open an NPC dialog before the chore is skipped. |
| town.uiTimeoutMs | 2500 | 800..8000 | ms | 800 | 2 | Wait for a panel flag after a click. |
| town.clickSettleMs | 150 | 40..800 | ms | 800 | 9 | Pause after a UI click before memory is re-read. |
| town.dropTries | 6 | 1..8 | count | 1 | 1 | Ground clicks tried, each on another cell beside the character, to drop a held item (then a free pack cell, then the failsafe). |
| town.cursorStuckMax | 3 | 1..8 | count | 1 | 2 | Pack spots tried to put a held item away (a refused spot is skipped); after this many failed clears in a row loot drops the item on the ground without trying the pack. |
| town.beltUpgradeMax | 8 | 0..16 | count | 0 | 3 | Most belt potions one town visit swaps for a better grade of the same kind from the pack (Minor Healing out, Light Healing in; best grade the plan band allows). 0 = off. |
| town.moveTries | 3 | 1..6 | count | 1 | 4 | Attempts to move one item between grids (each verified in memory). |
| town.portalSettle | 4500 | 1000..8000 | ms | 8000 | 1 | Wait after arriving in an area before using a portal. |
| town.portalReuseDist | 40 | 0..100 | subtiles | 0 | 1 | ToTown walks into an open portal this close instead of reading a scroll. |
| town.portalClickFails | 2 | 1..6 | count | 6 | 1 | BackToField drops a town portal id after this many failed entries (click without level change) and falls back to a fresh portal, then the waypoint, then the walk. |
| town.greetingWaitS | 90 | 0..180 | s | 180 | 1 | Wait for an NPC menu after a click (first contact plays a long speech). |
| town.greetingSkip | 0 | 0..3 | mode | 3 | 2 | How the first-contact greeting is skipped when the menu is not open 1 s after the click: 0 wait it out (greetingWaitS), 1 click the NPC again, 2 Esc then click again, 3 left click on the NPC tile without hover. docs/npc-skip.md. |
| town.futileGoldStep | 100 | 0..5000 | gold | 5000 | 4 | After a town visit could not fix a trip reason, do not ask again until gold grew by this. |
| town.makeRoomMin | 5 | 0..60 | min | 60 | 1 | Valuables left on the ground for lack of room raise a town trip below the 80 percent pack line when the pack holds something sellable, but not sooner than this after the last trip. 0 keeps only the 80 percent line. |
| town.leftBehindPackPct | 80 | 0..100 | % | 100 | 1 | Valuables left on the ground raise a town trip once the pack is at least this full (town.makeRoomMin can raise it earlier when something is sellable). H10 in docs/research/gates-hardcoded-2026-12-08.md. Prior art: none; the old constant 80. |
| town.povertyWalkMinItems | 4 | 1..16 | items | 16 | 2 | A poor hero without a portal scroll walks to town to sell junk only with this many sellable items (resource.povertySellMin can only raise it). H09. Prior art: none: SoloLeveling and SoloPlay trip on an empty belt, not on junk; the old constant 4. |
| town.povertyPortalMinItems | 6 | 1..20 | items | 20 | 2 | The same with a town portal scroll, which the trip burns (100 gold): fewer items lose money (D2DECON, V). H09. Prior art: none; the old constant 6. |
| town.futileMinutes | 10 | 0..120 | min | 120 | 3 | A trip reason a visit left unfixed is not raised again for this long. |
| town.tidyEnabled | 1 | 0..1 | 0/1 | 1 | 2 | 1: the Tidy chore stashes by the tidy policy table and drops pure junk from a full pack; it never touches equipment or marked items (docs/tidy.md). |
| town.tidyMaxActions | 12 | 1..40 | count | 40 | 2 | Most stash and drop actions of one tidy pass (safety valve). |
| town.tidyMinPackPct | 60 | 20..100 | % | 100 | 1 | A tidy pass drops junk only when the backpack is at least this full. |
| town.mercReserve | 1 | 0..1 | 0/1 | 0 | 2 | 1: while the merc is dead the shop keeps its revive price back from the tome, spare town portal scrolls and mana potions (hero14: 950 gold went to a tome and scrolls, then 600 for the revive was missing). Healing potions and the first portal scroll still come first. 0 = off. |
| town.spareKeep | 4 | 0..30 | count | 0 | 1 | A full pack sells spare potions and identify scrolls beyond this many per kind (they fill the pack but are never belted). |
| town.sellMaxS | 60 | 15..300 | s | 15 | 2 | Time the sell chore alone may take before it is cut off. |
| town.potionsFirst | 1 | 0..1 | bool | 0 | 3 | 1 buys the kit potions before the first town portal scroll, which then needs gold for the scroll plus tpScrollPotions potions (d2-sme order, decision D3). 0 = scroll first (old). |
| town.sellLowGems | 1 | 0..1 | bool | 0 | 1 | 1 sells chipped and flawed gems until the Horadric Cube is in the pack or stash (decision D4, SME: the Cube recipe comes in Act 2); better gems, runes and charms stay. 0 keeps them (the player cubes by hand; the bot cube chore is retired). |
| town.tpFirstLevel | 0 | 0..30 | clvl | 30 | 1 | potionsFirst: extra floor, no first town portal scroll below this level. 0 = none (default, the SME gold rule decides); 4 with tpScrollPotions 0 restores the old BASICSFIX rule. |
| town.tpScrollPotions | 2 | 0..10 | potions | 10 | 2 | potionsFirst: the first town portal scroll is bought only when the gold left after the kit potions covers the scroll plus this many healing potions (d2-sme order, decision D3). 0 = no gold margin. |
| town.idScrollNeed | 1 | 0..1 | bool | 0 | 2 | 1 buys identify scrolls only while an unidentified set, rare, unique or crafted item is in the pack; 0 = always idScrollTarget (old). |
| town.withdrawShop | 1 | 0..1 | bool | 0 | 1 | 1 takes gold out of the stash up to the shopping list (portal scrolls, tome, potions) when the pack cannot pay it; 0 = only when no healing potion is carried. |
| town.bankFirst | 1 | 0..1 | bool | 0 | 1 | 1 deposits gold above the keep line (never below the minimal kit) before the shop; 0 = the shop spends first (old). |
| town.repairLatch | 1 | 0..1 | bool | 0 | 1 | 1 retries a repair that changed nothing only after durability changed or gold grew by futileGoldStep; 0 = every visit (old). |
| town.tripMaxPerHour | 0 | 0..120 | trips | 120 | 2 | [dark-launch] N above 0: at most N routine potion trips (a restock with no sell, stash or identify chore, not an emergency) start in one game hour; later ones wait until the hour has room (log: town trip held, reason cap). Emergency trips (no healing potion), free heals and every other trip kind are never held. Baseline earned runs made 420 to 480 trips each (card andlog); 0 = no cap (card andfix P2, docs/research/andariel-retreat-loop-diagnosis-2026-12-14.md). |
| town.beltTrigger | 0 | 0..1 | on/off | 0 | 7 | [dark-launch] Treatment, off by default (gates synthesis 2026-12-08, item 4). 1 = the prior art's trigger replaces the potion-COUNT gates: the hero goes to town when no healing potion is left in the belt and pack, from clvl 3, with more than 500 gold and a town portal tome; the count rules (trip below N potions, belt column fill, road and tower kit counts, kit floor tiers, road kit portal charges, kit band minimum) stop holding or rerouting the hero. 0 = today's count gates. |
| town.tripEmptyHPBelt | 1 | 0..1 | on/off | 0 | 1 | Go to town when the belt and pack hold no healing potion (Rejuvenation does not count, as in the BELT gate) and the gold buys one. 0 = off. |
| town.tripMinSpend | 0 | 0..500 | gold | 500 | 2 | A pure restock trip (healing potions below the resupply line, mana, belt columns, portal scroll) with a healing potion still in the belt starts only when the planned purchase is worth this much; a character with gold under the kit line and under 2 healing potions also buys no portal scroll (potions first). docs/goldfloor.md: 83% of NAVSOAK trips bought under 30 gold. 0 = off (old), the default: levers A and B are off after the failed A/B of 2026-10-31. |
| town.mpCapEarly | 0 | 0..8 | count | 0 | 3 | Mana potions one visit buys below mpCapLevel; only used while mpCapLevel > 0, so set mpCapEarly 1 together with mpCapLevel 10 for the goldfloor lever (OFF by default after the failed A/B, docs/goldfloor.md finding 3: mana was 74 to 305 gold/h at clvl 1-10). |
| town.mpCapLevel | 0 | 0..40 | clvl | 40 | 1 | Below this level mpCapEarly caps the mana purchase and a low mana belt raises no town trip. 0 = off (old). |
| town.choreBudgetS | 150 | 30..600 | s | 30 | 2 | Time one Chores call may take before it gives up. |

### loot.*

| key | default | range | unit | worst (rookie) | readers | what it changes |
|---|---|---|---|---|---|---|
| loot.vaultKeep | 1 | 0..1 | 0/1 | 1 | 1 | 1 (default): the Keep button of the Ethereal Vault queues the item and the bot creates it in the hero's stash at the next safe moment in town, exactly as dropped (docs/vault.md, Keep). 0: the queue stops creating at once (kill switch); queued items stay queued. Needs d2d with --vault-verbs; forced off in measured runs (D2BOT_RUN). |
| loot.vaultEquip | 0 | 0..1 | 0/1 | 1 | 1 | 1 (with loot.vaultKeep 1): the item sheet of the Ethereal Vault offers Equip: the bot takes the item out and wears it in the same town visit, vaults the item it replaced and pins the slot (docs/vault.md, Equip). 0 (default): the sheet offers Take out only. Forced off in measured runs (D2BOT_RUN). |
| loot.vaultKeepPerVisit | 20 | 1..100 | items | 100 | 1 | Most items the Keep queue creates in one town visit, so a long queue does not stall the trip; the rest follows at the next safe moment. |
| loot.vaultSellPerVisit | 10 | 1..50 | items | 50 | 1 | Most vault items the Sell errand creates in the pack and sells at the vendor in one town visit (docs/vault.md, Sell); the rest follows at the next safe moment. |
| loot.vaultSellPrompt | 0 | 0..1 | 0/1 | 1 | 3 | 1: when the town budget (repair, potion floor, mercenary reserve) is short of gold, a Needs-you row offers to sell the lowest-value unpinned vault items (never rare or better); Yes queues them for the Sell errand. 0 (default): no prompt. Nothing is ever sold without the answer. |
| loot.vaultAutoTrim | 0 | 0..1 | 0/1 | 1 | 1 | 0 (default, user decision 2026-11-21): a full vault never removes, sells or replaces an item; new drops are not recorded (they are counted as missed drops on the Vault page) and only the player takes items out. 1: an unlock for later, the old behaviour: a worthwhile drop trims the least valuable unpinned item, and items marked for sale are sold at the next visit without a confirm (docs/vault.md, Decision 2026-11-21). |
| loot.vaultPoorPickup | 1 | 0..1 | 0/1 | 1 | 1 | 1 (default): below loot.poorGoldBelow gold the looter picks up the items worth loot.poorMinSell gold or more instead of only recording them, so a broke hero earns gold (docs/vault.md). 0: it records them. |
| loot.vaultRevealGold | 0 | 0..1 | 0/1 | 1 | 1 | 1 (with loot.vaultKeep 1): the Reveal bar of the Vault page offers Gold as a payment. A gold reveal is an order the player gives: the price (the vendor price of one Scroll of Identify per item) is subtracted from the STASH gold at once through the d2d fork's `debug paygold` (needs d2d --vault-pay; ledgered with the reason 'vault gold reveal order <id>'; ADR 0029) and the items whose affixes the vault holds are revealed in the same moment: no town visit, no scroll, no tome charge. Never in a measured run (D2BOT_RUN), never above the stash gold, never the purse. 0 (default): off. |
| loot.vaultDirectEquip | 1 | 0..1 | 0/1 | 1 | 1 | 1 (default): Equip and Wear set on the Vault page put the items on the hero at once through the fork's direct equip verbs (no town trip, no waiting; the hero may be fighting; the pieces that come off go to the Vault as records; ledgered with a reason, player-ordered only, never in a measured run, the bot's own play never uses it). Needs a fork build with the verbs (probed at start); an older build, or 0, keeps the order flow of loot.vaultEquip (docs/vault.md, Equip v2). |
| loot.vaultSellInstant | 1 | 0..1 | 0/1 | 1 | 1 | 1 (default): Sell removes the records from the Vault at once and adds what the engine's own sell function pays for them to the STASH gold (the fork's debug creditgold and item price verbs, ledgered, once per order id, never in a measured run). A fork without those verbs keeps the old queue. 0: the old behaviour, the hero sells them at the vendor at the next town visit. |
| loot.vaultSellConfirm | 2000 | 0..2.5e+06 | gold | 2.5e+06 | 1 | A sale worth this much gold or more asks for a second confirming press on the page (Sell N items for G gold? Stash after: S). |
| loot.vaultRevealGoldConfirm | 2000 | 0..1e+05 | gold | 1e+05 | 2 | A gold reveal that costs this much or more (paid from the stash gold) asks for a second confirming press on the page. |
| loot.vaultRevealMethods | 4 | 1..7 | mask | 7 | 1 | Which ways to reveal an unidentified vault item the Vault page offers, a bit mask: 1 Free (Cain, scrolls, tome charge), 2 Ether, 4 Gold. Default 4: only Gold (hidden for now: user decision 2026-11-21). The other routes and the keeper still work; this only decides what the page draws and which payments the Reveal bar quotes. |
| loot.vaultTidyAuto | 0 | 0..1 | 0/1 | 1 | 1 | [dark-launch] 1: at a safe town visit the Vault runs the same Tidy plan the Vault page's Tidy button shows (every item to the tab it belongs in, each tab sorted; nothing is sold, discarded or revealed; every move is one ledger line; an unchanged vault is never touched twice). Laid only by the earned automation auto_vault_tidy (data/unlocks/automations.json, ADR 0036): locked by default in the app, a per-hero switch once unlocked, DIDLE_DEV=1 unlocks it. Never in a measured run (D2BOT_RUN). 0 (default): only the player's Tidy order. Card vaulttab. |
| loot.vaultAll | 0 | 0..1 | 0/1 | 1 | 1 | 1: every ground item that is not gold, a gem or a stack and that no other rule takes is recorded too, plain and low items included. 0 (default): the Vault preset only. |
| loot.pickRadius | 30 | 5..60 | subtiles | 5 | 2 | Ground items within this distance are considered. |
| loot.pickStrictness | 1 | 0..3 | level | 3 | 4 | 0 loose (also items worth selling), 1 normal, 2 keepers only, 3 gold/runes/gems/uniques only. |
| loot.pickTries | 3 | 1..6 | count | 1 | 1 | Click attempts per item. |
| loot.walkDist | 4 | 2..8 | subtiles | 8 | 2 | Walk to within this distance before clicking an item. |
| loot.confirmMs | 1500 | 400..4000 | ms | 400 | 1 | Wait after a click for the item to leave the ground. |
| loot.gapMs | 150 | 0..1000 | ms | 1000 | 1 | Pause between two pickups. |
| loot.goldMinStack | 10 | 0..2000 | gold | 2000 | 4 | Ignore gold piles smaller than this (a ceiling: see goldPileShare). |
| loot.goldPileShare | 50 | 0..100 | percent | 100 | 2 | The min-pile bar never skips more than this share of the area's piles: pile size is ilvl to 6 ilvl - 1 coins (treasure-trace section 4), so Blood Moor piles (1..5) would all fall under 10. 0 keeps the flat bar. |
| loot.freeCellsKeep | 2 | 0..12 | cells | 0 | 2 | Inventory cells that must stay free after a pickup. |
| loot.potionBuffer | 4 | 0..10 | count | 0 | 1 | Extra healing potions carried in the pack beyond the belt (SME EXP, docs/levelplan.md: 4). |
| loot.potionBufferMana | 2 | 0..10 | count | 0 | 1 | Extra mana potions carried in the pack beyond the belt. |
| loot.rejuvSpare | 3 | 0..6 | count | 0 | 5 | Rejuvenation potions carried in total (belt plus pack); more are left on the ground or sold, Full Rejuvenation preferred over regular. Pack ones are moved to a free belt slot in town so the belt hotkey can drink them. |
| loot.lowGoldBelow | 2000 | 0..1e+05 | gold | 1e+05 | 3 | Below this gold, also pick items worth selling. |
| loot.minValuePerCell | 100 | 0..5000 | gold | 5000 | 1 | Sell value per cell an item needs to be picked in low-gold mode. |
| loot.valuableMinGold | 1500 | 100..1e+05 | gold | 1e+05 | 4 | Unequipped items worth at least this are valuables (stash before dangerous trips). |
| loot.valuableMinPrio | 70 | 1..100 | prio | 100 | 8 | Items whose pickit rule prio is at least this are valuables. |
| loot.carryValuables | 0 | 0..20 | count | 0 | 1 | Valuables allowed in the pack outside town (insurance: the rest stay in the stash). |
| loot.poorGoldBelow | 300 | 0..1e+04 | gold | 1e+04 | 3 | Below this gold every gold pile and junk weapon or armor worth selling is picked. |
| loot.poorMinSell | 20 | 0..500 | gold | 500 | 7 | Estimated sell value a junk item needs to be picked in poor mode. |
| loot.maxPerCall | 30 | 1..100 | count | 1 | 1 | Upper bound on pickups in one PickUp call. |
| loot.memEnabled | 1 | 0..1 | 0/1 | 0 | 2 | 1: remember wanted drops beyond the pickup radius and walk back for them at quiet moments. |
| loot.memMinGold | 20 | 0..5000 | gold | 5000 | 1 | Smallest remembered gold pile worth a walk-back at clvl 1; the bar grows by 10 percent per character level. |
| loot.memMaxDist | 120 | 20..400 | subtiles | 20 | 1 | Remembered drops farther away than this are not fetched. |
| loot.memMaxTrips | 6 | 0..30 | count | 0 | 2 | Walk-back trips per visit of an area. |
| loot.goldPriority | 1 | 0..1 | 0/1 | 0 | 8 | 1: gold piles are fetched right below survival: mid-fight when safe, before the next roam leg, and before an area is left (walk-back also for small piles, no trip cap). 0: old behaviour. |
| loot.goldGrabDist | 20 | 5..40 | subtiles | 5 | 0 | A pile this close is picked up during a fight when no hostile is near. |
| loot.goldSafeDist | 8 | 2..30 | subtiles | 2 | 0 | A mid-fight grab needs every hostile at least this far from the hero. |
| loot.goldMaxDanger | 0 | 0..3 | level | 0 | 0 | Highest pack danger (0 none, 1 champions or shamans, 2 elite, 3 deadly) at which a mid-fight grab is still made. |
| loot.goldMinLifePct | 60 | 0..100 | percent | 100 | 0 | Below this life percent gold is ignored (survival comes first). |
| loot.rulesEngine | 1 | 0..3 | stage | 3 | 1 | 0: today's pickit and tidy table decide. 1 (default): the loot rules engine (docs/lootrules.md, Starter preset = today's pickit written as rules) decides what to pick up from the ground, with today's strictness, minimum priority, per-cell and small-gold filters still applied on top. 2: ground and the tidy chore's stash and drop decisions. 3: plus the sell chore (the five sell decisions of docs/lootrules.md section 13: marks first, then the sell rules, then the ground rules as the pickit judges today). If the engine errors or panics, that one decision falls back to today's code and is logged once. |
| loot.rulesEngineLate | 1 | 0..2 | stage | 2 | 2 | [dark-launch] Stages 2 and 3 of loot.rulesEngine as their own knob (split 2026-12-08, docs/research/darklaunch-review-2026-12-08.md; stage 1 is the closed default of loot.rulesEngine). 0: the ground stage only. 1 (default since 0.1.9): also the tidy chore's stash and drop decisions (replay differential: 0 mismatches in 264,600 decisions). 2: also the sell chore, still dark. Needs loot.rulesEngine 1 or more; the higher of the two settings wins, so an old loot.rulesEngine 2 or 3 still works. |
| loot.goldRetries | 4 | 1..10 | count | 1 | 4 | Failed pickups of one pile, over all calls, before it is given up. |
| loot.memCap | 64 | 4..512 | count | 4 | 2 | Remembered drops kept at most; the lowest value is evicted. |

### bot.*

| key | default | range | unit | worst (rookie) | readers | what it changes |
|---|---|---|---|---|---|---|
| bot.zoneDial | 1 | 0..2 | mode | 1 | 1 | Risk setting of the quest board's readiness margin: 0 cautious, 1 balanced, 2 bold. Moves the enter and stay lines of the margin. The zone choice itself is the plan tables (bot.zoneModel is retired). |
| bot.portalCastMs | 3000 | 500..5000 | ms | 5000 | 1 | Time of the town portal scroll or tome read used by the guard (generous upper bound, U, drill R3 measures it). Longer blocks more casts. |
| bot.portalWalkMs | 3000 | 0..5000 | ms | 5000 | 1 | Walk from the cast spot into the portal used by the guard (generous upper bound, U, drill R3 measures it). Longer blocks more casts. |
| bot.portalHitMs | 700 | 300..3000 | ms | 300 | 1 | Assumed time between two hits of one adjacent monster in the guard (its strongest attack lands every time: an upper bound, U). Shorter blocks more casts. |
| bot.portalLifePct | 50 | 10..100 | % | 10 | 1 | The guard blocks a portal cast when the expected damage over the exposure reaches this share of current life. Lower blocks more casts. |
| bot.monDmgPct | 0 | 0..1 | bool | 0 | 1 | [dark-launch] 1 reads the monstats damage columns as percentages of the monlvl DM row of the monster level (what game.exe does) in the portal cast guard and in bot.shooterKillMin; 0 reads them as points, which overstates a hit about 12 times at monster level 12 and 4 times at 40. With 1 the guard blocks far fewer casts at the same bot.portalHitMs and bot.portalLifePct; to keep today's blocking divide bot.portalLifePct by the ratio, or lower bot.portalHitMs (docs/research/monster-damage-units-2026-12-08.md section 5). An unknown monster or monlvl row falls back to the count rule. |
| bot.tickMs | 100 | 100..1000 | ms | 1000 | 6 | How often the bot re-plans between actions. Slower means more idle gaps. |
| bot.watchMs | 50 | 50..300 | ms | 300 | 5 | How often events, hazards and death are checked while an action runs. Above 300 the bot dies on Hell packs. |
| bot.reactionMs | 0 | 0..300 | ms | 300 | 1 | Extra delay before reacting to low life or a chicken condition. |
| bot.resupplyPotions | 2 | 2..4 | potions | 4 | 5 | Healing potions left in the belt that trigger a town trip. Higher means more trips. |
| bot.invFullPct | 85 | 40..85 | % | 40 | 2 | Share of occupied inventory cells that triggers a town trip. Lower means more trips. |
| bot.levelMargin | 0 | 0..8 | levels | 8 | 10 | Levels above a step's enter level the planner requires. Higher is safer but slower. |
| bot.leaveSlack | 0 | 0..6 | levels | 6 | 8 | Levels past a step's leave level before moving to the next area. Higher wastes time in easy areas. |
| bot.corpseRetries | 3 | 0..3 | count | 0 | 3 | Attempts to recover the corpse in the field after a softcore death, whatever it is worth. After the last failed try the game is reset: the corpse moves to town and is taken there. 0 abandons the gear. |
| bot.portalSettleMs | 600 | 600..4500 | ms | 4500 | 1 | Pause in town after chores before going back out. |
| bot.clearRadius | 30 | 12..45 | subtiles | 12 | 39 | Reach of one clear sweep: how far away a monster is noticed and fought. Smaller means more walking between sweeps; above 30 is the Aggressive stance (UNVERIFIED survival). |
| bot.exploredPct | 100 | 30..100 | % | 100 | 2 | Share of a zone's roam coverage points the hero must have visited before a clear run calls the zone explored and moves on (the planner then takes the next area or a fresh game). 100 visits every point (the old behaviour). Quest and boss runs always explore everything. Needs a roaming (fully known map) backend; others ignore it. docs/exploredpct.md. |
| bot.farmResetPct | 85 | 50..100 | % | 85 | 2 | Share of a zone's roam coverage points that must be visited before the farm loop may reset it (docs/farmloop.md). A zone below this share is never reset. |
| bot.farmResetCooldownMin | 5 | 1..60 | min | 5 | 2 | Least minutes between two farm resets: a reset that did not pay cannot repeat at once. |
| bot.reflexDrink | 1 | 0..1 | bool | 1 | 3 | 1: when the safety check wants a life or rejuvenation potion from the belt, the guard sends the key itself through the input controller and does not cancel the running action (a drink needs no stop). 0: the old way, the guard cancels the action and the loop drinks after it returns. A drink that needs the pack, a portal, a chicken and a crowd retreat always cancel. Measured by safetyLatAvgMs, safetyLatMaxMs and reflexDrinks on the minute line. |
| bot.fieldPauseWatch | 1 | 0..1 | bool | 1 | 1 | 1: while the loop pauses outside town with no action running (the wait after a refused or failed step, a gate, a retry), it reads the game every slice and the safety check drinks, portals or leaves as in a fight; the wait after a refused step ends early when a hostile is within the fight radius, so the next step can fight. 0: the old blind pause, where no guard runs (earned Paladin 2026-12-06: clvl 7, 15 s refusal pauses in Stony Field, died with 8 healing potions in the belt and none drunk). |
| bot.reflexDeadlineMs | 1000 | 0..5000 | ms | 1000 | 3 | A portal, chicken or crowd cancel gives the running action this long to return; after that the guard carries the safety action out itself, so a stuck action cannot hold a flee back. 0 turns the deadline off. |
| bot.yieldRoundSec | 4 | 2..20 | s | 4 | 0 | A walk that meets a pack hands over to the fight in rounds of this length (short so the stuck guard can see a character that is going nowhere); rounds repeat while the pack loses units or life (bot.yieldStaleRounds, bot.yieldMaxRounds). |
| bot.yieldStaleRounds | 4 | 1..10 | count | 4 | 0 | Rounds in a row of a walk's pack fight with no kill and no fall in the hostiles' life percent that end the fight and let the walk go on. Was 2 and counted kills only; 25 to 42 percent of Paladin fights ended with the pack alive (docs/research/combat-flow-review-2026-12-04.md E1). |
| bot.yieldMaxRounds | 15 | 1..40 | count | 15 | 0 | Hard cap on the rounds of one pack fight on a walk (cap in seconds is this times bot.yieldRoundSec). Was 10. |
| bot.holdEngaged | 1 | 0..1 | bool | 1 | 2 | 1: the guard does not cancel a fight for the level-up re-plan or a routine town trip while a hostile is within combat.fightRadius (survival, pause, player commands, emergency trips and area changes still pre-empt; the list is data in internal/bot/engaged.go). 0: today's behaviour before card engagefix (100 Paladin fights were cancelled by the level-up re-plan). |
| bot.engageHoldMaxSec | 120 | 10..600 | s | 120 | 1 | Longest one engagement may hold back a re-plan or routine trip (bot.holdEngaged); afterwards they go ahead. |
| bot.lootShadow | 1 | 0..1 | bool | 1 | 1 | 1: the loot rules engine (docs/lootrules.md) judges every ground pickup, tidy and sell decision next to today's code and logs the differences as `loot shadow: ...` lines (read-only report at /api/lootrules/shadow). Log only: it never changes what the bot does. 0 turns it off. |
| bot.corpseValueMin | 1000 | 1..2e+04 | gold | 2e+04 | 2 | Only the older-body search reads it now: a body worth less than this does not count as the one holding the gear. The corpse run itself no longer depends on value (bot.corpseRetries tries, then a fresh game moves the corpse to town). |
| bot.spiralDeaths | 4 | 3..8 | deaths | 8 | 4 | Deaths in one area within the spiral window that make the bot avoid that area (one fewer when the area is clearly too high for the level or the character died with no potions and no gold). Dying is normal: the default allows three deaths on the same goal. Higher tolerates more. |
| bot.dangerBanMin | 20 | 5..120 | min | 120 | 1 | How long the spiral breaker keeps the character out of an area. Longer stalls the goal more. |
| bot.starterBanMin | 3 | 1..30 | min | 30 | 1 | A ban of the first field of an act is cut to this once the character stands in town because of it (it is the only way out). |
| bot.repeatSiteBanMin | 30 | 0..120 | min | 120 | 2 | A second death in one area within the repeat-site window, or a death within the repeat-site gap of the previous one, bans the area this long and writes a planner dump. 0 turns the rule off. Dying is normal: this changes where the bot farms, not how careful it is. |
| bot.repeatSiteEscalate | 0 | 0..1 | bool | 0 | 1 | 1: the second repeat-site ban of the same area within 12 hours lasts 4 times the ban length, the third and later 12 times (capped at 6 hours). It stops a bot from walking back into the same death spot every half hour. 0 (default since 2026-12-11, card deathrules, owner decision: death is inevitable, an escalating ban up to 6 hours is the only unbounded wait of the death rules, docs/research/death-is-inevitable-act1-2026-12-11.md R11) keeps every ban at the base length (bot.repeatSiteBanMin). |
| bot.repeatSiteWindowMin | 30 | 5..120 | min | 120 | 2 | Two deaths in one area within this many minutes make it a repeat site. |
| bot.repeatSiteGapSec | 180 | 30..600 | s | 600 | 1 | A death within this many seconds of the previous death (any area) makes the area a repeat site. |
| bot.corpseMinValue | 50 | 0..5000 | gold | 5000 | 0 | No longer read: a corpse with anything on it is chased (user 2026-11-25); one worth 0 is skipped. |
| bot.corpseReachLvl | 2 | 0..5 | levels | 5 | 1 | A corpse is fetched when its area's monster level is at most the character level plus this (the plan's enter level when the monster level is unknown). 2 matches the death rule that calls an area clearly too high at 3 levels over. Card corpseretrieve. |
| bot.corpseSpotTries | 3 | 0..9 | count | 0 | 2 | Corpse runs the bot makes to one death spot (same area, nearby cells, last 12 h, counted over all deaths there) before it gives up on that spot and lets a fresh game move the corpse to town. 0 = no limit. Card corpseretrieve. |
| bot.navSkipSec | 150 | 30..900 | s | 900 | 1 | How long a navigation fault (stuck, no exit to the area) keeps the planner out of an area. Short on purpose: it is a bot fault, not danger. |
| bot.noExitCoolSec | 20 | 0..300 | s | 300 | 1 | After an action failed with "no exit to that level" the loop waits this long before the next try (the map link may appear when the hero is near the edge) instead of five immediate retries; 0 keeps the short retry pause. |
| bot.failFightN | 3 | 0..20 | count | 20 | 1 | A step that failed in the field (a travel with no exit, a refused step) waits before its retry: up to bot.noExitCoolSec, during which nothing fights. With this many hostiles within bot.clearRadius the hero fights where it stands first (one sweep, the fight's own crowd, drink and portal rules apply) and waits only once none is near. Card monkgate: a clvl 13 to 17 Paladin died 11 times in the Monastery Gate arrival nook, standing 20 s among 5 to 16 Dark Stalkers after the walk to the Outer Cloister failed (job 20261206-183352-61d8d-c306c6). U: the count. 0 = the old blind wait. |
| bot.navStallReplans | 1 | 0..5 | tries | 5 | 2 | Card navstall. A board step the progress watchdog cancelled (no kill, no damage, no real move) is replanned this many times at the same spot; the next cancel there fails the step as nav_no_progress, a park code the pause policy retries on a timer. 0 keeps the old silent retry (the step starts over without a count). |
| bot.navStallRadius | 15 | 2..60 | subtiles | 60 | 1 | Two watchdog cancels of one board step in the same area closer together than this are one stall. |
| bot.areaIdleSec | 60 | 15..600 | s | 600 | 1 | When every candidate area is skipped or banned, the bot waits this long in town at most, then farms the least bad area anyway (a death streak waits at least the starter ban cap). |
| bot.questBlockedFarmMin | 10 | 1..120 | min | 120 | 1 | A quest step the guards refuse is waited out this long; then the hero farms the best leveling area of the level plan and retries the step after this wait, doubling each time (cap x64). Shown as journeyBlocked in the status. |
| bot.parkAfter | 2 | 0..10 | blocks | 10 | 3 | A quest step that fails with 'not found' this many times (planning blocked, the same step) is parked: the hero farms the level plan instead of waiting in town. 0 turns the rule off. |
| bot.parkMinutes | 15 | 1..240 | min | 240 | 1 | How long a parked quest step stays parked before the planner offers it again. The reason shows as journeyBlocked in the status. |
| bot.stallWarnMin | 30 | 0..240 | min | 240 | 1 | Virtual minutes without campaign progress (no kill or xp, no non-town area entered, no purchase, no quest step) before the bot logs 'campaign stalled' and starts a fresh game. 0 turns the stall ladder off. Longest legitimate stretch in the navsoak logs: 19 min. |
| bot.townStallMin | 10 | 0..60 | min | 60 | 1 | Virtual minutes the hero stays in town with an active goal and no campaign progress before the town stall watchdog acts: first rung logs the cause and drops the trip so the chores are planned again, second rung (one window later) forgets the per-game memory (cleared areas, buffs, steps); the campaign stall ladder (bot.stallWarnMin) stays the last resort. 0 turns the watchdog off. |
| bot.townLoopTrips | 3 | 0..10 | trips | 10 | 1 | Town arrivals in a row with no kill, xp or quest step between them (the first one only arms the count, so 3 means two full round trips) before the bot logs 'town loop:' and drops the trip and its cooldown clock so the same chore sequence is not planned again at once (card townloopguard; Kolbot-SoloPlay issues 86 and 66: town loops that never end). 0 turns the guard off. |
| bot.stallExitMin | 30 | 5..240 | min | 240 | 1 | Virtual minutes still without campaign progress after the fresh game before the bot exits (status 5) so the supervisor restarts the whole process. |
| bot.spiralMinutes | 15 | 5..15 | min | 5 | 5 | Window in which the deaths are counted. Shorter forgets sooner. |
| bot.pauseDeathsPerHour | 8 | 8..20 | deaths | 20 | 1 | Deaths in the last hour after which the bot pauses itself and asks the user. |
| bot.pauseCapMin | 60 | 0..720 | min | 720 | 2 | A Pause the player asked for (the frozen game) ends by itself after this many wall minutes and a Needs you row says how long it was. 0 = no cap. |
| bot.stalePackHostiles | 4 | 0..12 | count | 12 | 3 | Hostiles near the hero when it left a field by chicken, town portal or crowd exit that make the area a stale pack: no return by portal and no planner pick of that area until bot.stalePackMinutes pass or the kit is rebuilt. 0 turns the rule off. Seed 13 of Gate 2 g2f died 2 s after re-entering a 12-hostile pack at clvl 4. |
| bot.stalePackMinutes | 10 | 1..60 | min | 60 | 1 | How long a stale pack keeps its area closed. Monsters of a live game stay where they are (U), so the hold is a guess at the time the kit needs to be rebuilt. |
| bot.stalePackMinHP | 5 | 1..8 | count | 8 | 1 | Healing potions (belt and pack) that lift the stale-pack hold early, together with bot.stalePackMinTier. |
| bot.stalePackMinTier | 2 | 1..3 | tier | 3 | 1 | Best healing potion tier in the belt that lifts the stale-pack hold early (1 Minor Healing, 2 Light Healing). |
| bot.potionBurstN | 5 | 0..12 | count | 12 | 2 | Life drinks within bot.potionBurstSec that turn the next drink into a town portal while bot.potionBurstHostiles or more hostiles are near and a portal exists. 0 turns the rule off. Seed 13 drank 11 potions in about 17 s and then died. |
| bot.potionBurstSec | 20 | 5..60 | s | 60 | 2 | Window in which the life drinks are counted. |
| bot.potionBurstHostiles | 3 | 1..8 | count | 8 | 1 | Hostiles within the fight radius the potion burst rule needs before it retreats. |
| bot.povertyTier | 0 | 0..2 | tier | 2 | 4 | Gear tier bought after an abandoned corpse: 0 is the cheapest viable weapon and armor, potions first. |
| bot.goldFloor | 2000 | 0..2000 | gold | 0 | 7 | Gold town visits must not spend, kept to rebuy gear after a death. |
| bot.pointsRetrySec | 30 | 30..300 | s | 300 | 2 | Wait before spending stat and skill points again after an attempt that did not finish. Longer leaves points unspent. |
| bot.gearCheckSec | 60 | 60..600 | s | 600 | 1 | Minimum time between gear passes in town (equip better items, shop). Longer wears worse gear for longer. |
| bot.gearMinGold | 150 | 150..1500 | gold | 1500 | 4 | Gold needed before the bot shops for weapons and armor. Higher shops rarely. |
| bot.gearBudgetPct | 70 | 20..70 | % | 20 | 2 | Share of the gold above the potion reserve one shopping pass may spend on gear. |
| bot.gearReserve | 100 | 0..100 | gold | 0 | 3 | Gold kept for potions when shopping for gear. Lower risks starving after a shopping spree. |
| bot.sellMinItems | 4 | 4..12 | items | 12 | 3 | Sellable pack items that justify a town trip for a character without gold. Higher carries loot longer. |
| bot.difficultyBanMin | 60 | 60..600 | min | 600 | 3 | Minutes the bot stays in its difficulty after a switch to the next one did not happen. |
| bot.savePointMin | 20 | 0..120 | min | 20 | 2 | Minutes in one game before the bot, in town and idle, saves and re-enters it (a crash loses what came after the last save); 0 is off. |
| bot.saveAtSplit | 1 | 0..1 | switch | 1 | 1 | 1 writes the character file through d2d's save verb when a quest split fires (no restart, no state change), so a split snapshot is exact; 0 is off. Needs a d2d control channel. |
| bot.savePointInPlace | 0 | 0..1 | switch | 0 | 1 | [dark-launch] 1 makes a due save point write the character file through d2d's save verb and stay in the game (no Save and Exit, no re-entry); 0 keeps the relaunch. Needs a d2d control channel, else the relaunch runs. |
| bot.savePointCapMin | 0 | 0..240 | min | 0 | 2 | [dark-launch] Adaptive spacing: the age at which a save point is due whatever the xp at risk. Works only with bot.savePointRiskPct above 0 and a value above bot.savePointMin; 0 is off. |
| bot.savePointRiskPct | 0 | 0..100 | % | 0 | 2 | [dark-launch] Adaptive spacing: from bot.savePointMin the save point waits while the xp at risk is under this percent of the current level's xp span, until bot.savePointCapMin. 0 is off. |
| bot.heapLimitMB | 4096 | 0..8192 | MB | 4096 | 1 | Go heap in use above which d2bot writes a heap profile and exits for a supervisor restart (a runaway allocation would otherwise end in the OOM killer); the GC gets a soft limit 25 percent above it. 0 is off. Normal runs use under 100 MB. |
| bot.failsafeRung3Max | 6 | 0..50 | count | 6 | 1 | Leave-and-re-enter cycles of failsafe ladder rung 3 allowed without real progress (XP, kills, levels) before the ladder skips to the pause rung. 0 is unbounded. |
| bot.rung3WindowMax | 3 | 0..20 | count | 3 | 1 | Failsafe leave-and-re-enter cycles allowed inside the burst window even when kills come between them. One more ends in a field reset (skip the area, no new game). 0 is off. |
| bot.rung3WindowMin | 20 | 1..240 | min | 20 | 2 | Virtual minutes the re-entry burst cap counts over. |
| bot.droughtMin | 8 | 0..60 | min | 8 | 1 | Virtual minutes without a kill or XP gain in a field area at healthy life before the bot leaves the area (second time in a row: a fresh game). Keep below the Gate 2 no-kill limit of 10. 0 is off. |
| bot.droughtStage2Min | 2 | 0..30 | min | 2 | 1 | Virtual minutes after the first drought action (leave the area) before the second (a fresh game). The old rule waited a full bot.droughtMin, which can never help under the Gate 2 limit of 10. 0 uses bot.droughtMin. |
| bot.droughtSlowMin | 10 | 0..60 | min | 10 | 1 | Early game: after this many minutes in one field area with fewer than bot.droughtSlowKills kills in them (a depleted Blood Moor gives a straggler every few minutes, which keeps bot.droughtMin quiet; V, tester realtime drill: 45 kills in 25 min, then one per 1 to 5 min) the bot starts a fresh game, which refills the field. 0 is off. |
| bot.droughtSlowKills | 3 | 1..30 | kills | 3 | 1 | Kills the slow-field window must hold to go on in the same game. |
| bot.droughtSlowMaxLevel | 10 | 0..40 | level | 10 | 2 | The slow-field rule applies below this clvl only (small early fields deplete; later levels clear on purpose). 0 is off. |
| bot.recoveryDryMin | 5 | 0..30 | min | 5 | 1 | While a recovery farms gold, after this many minutes in one field area with fewer than bot.recoveryDryKills kills in them (a depleted Blood Moor: 141 s since the last kill, V realtime Paladin drill) the hero moves on to the next area the recovery rules allow, or starts a fresh game when there is none. The safe-range rules (route guard, kit gate, bans) still decide which areas qualify. 0 is off. |
| bot.recoveryDryKills | 5 | 1..60 | kills | 5 | 1 | Kills the dry-recovery window must hold to stay in the same area. |
| bot.recoveryDrySkipMin | 15 | 1..60 | min | 15 | 1 | Minutes the recovery stays out of an area it left as dry (a new game or a respawn refills it). |
| bot.noPortalWaitSec | 20 | 0..240 | s | 20 | 1 | Low life, no potion and the way to town fails because there is no town portal (and no walk back for this area): seconds after the first such failure before the hero leaves the game, which restarts it in town. 240 keeps the old two minute waits. |
| bot.portalRetryWaitSec | 3 | 0..30 | s | 3 | 3 | A town portal cast cancelled before the click (a drink or a retreat cut it, nothing spent) is retried once as a town trip after this many seconds. 0 is off: the next planning tick decides. |
| bot.checkpointEnable | 0 | 0..1 | bool | 0 | 4 | 1 casts a town portal on purpose at a danger area while the hero is healthy and nothing is near, retreats to it at low life and returns through it after a death. 0 is off (docs/design/danger-protocol-2026-11-25.md). |
| bot.checkpointMinLifePct | 80 | 50..100 | % | 80 | 1 | A checkpoint portal is cast only at or above this life percent. |
| bot.checkpointRetreatPct | 40 | 10..70 | % | 40 | 1 | At or below this life percent a live checkpoint within reach is walked to and taken (potions and the crowd rule act first). |
| bot.checkpointGapSec | 60 | 10..600 | s | 60 | 1 | At least this many seconds between two checkpoint casts. |
| bot.checkpointMinScrolls | 2 | 0..10 | count | 2 | 1 | A checkpoint is cast only with more portal casts than this in the pack, so the last ones stay for escapes. |
| bot.checkpointSafeRadius | 30 | 10..60 | subtiles | 30 | 1 | The checkpoint spot must have no hostile this close. |
| bot.checkpointEntryDist | 40 | 5..120 | subtiles | 40 | 1 | The cast happens at most this far from where the hero entered the area (the entrance of a cleared stretch). |
| bot.checkpointReach | 60 | 10..200 | subtiles | 60 | 1 | A retreat to the checkpoint is tried only when the portal is at most this far away. |
| bot.checkpointArrivalHostiles | 4 | 1..20 | count | 4 | 1 | After a death, arriving through the checkpoint portal into this many hostiles near the exit sends the hero straight back to town. |
| bot.freshAfterRecoverySec | 180 | 0..900 | s | 180 | 1 | No unplanned fresh game (no target left, drought) this long after a lost-game recovery, unless life is below the resume line. A second restart right after the recovery fails the Gate 2 fault criterion. 0 is off. |
| bot.emptyFieldSec | 150 | 0..900 | s | 150 | 1 | A quest-run area with no hostile in sight and no kill for this long counts as cleared, so the route moves on. Other areas follow the sweep setting. 0 is off. |
| bot.clearIdleMin | 3 | 0..30 | min | 3 | 1 | A leveling area where the hero has killed nothing for this long counts as cleared, so the planner moves on to the next area (a human leaves an emptied field). 0 is off. |
| bot.failsafePauseMaxSec | 3600 | 300..1.44e+04 | s | 3600 | 1 | Longest failsafe self pause. The pause starts at 5 minutes and doubles with every consecutive pause without real progress. |
| bot.flailMoves | 6 | 0..100 | moves | 6 | 1 | This many area changes inside the flail window without a kill or XP count as a loop (any cause: the quest board, area done and waypoint fallbacks undoing each other). The bot then holds in place. 0 is off. |
| bot.flailWindowMin | 10 | 1..120 | min | 10 | 1 | Length of the window in which the area changes of the flail guard are counted. |
| bot.flailHoldMin | 5 | 1..120 | min | 5 | 2 | How long the bot stays in the current area (fights in the field, rests in town) after a flail was found. Doubles for each repeat within an hour, at most eight times. |
| bot.invariants | 1 | 0..1 | bool | 1 | 4 | 1 checks about twelve named invariants once per tick (a potion not drunk under the drink line, a field entry without the kit, a refusal counted as a failure, ...) and logs one rate-limited `invariant` line per hit plus per-name counts in the minute line. Logging only, nothing changes for the hero. 0 is off (docs/invariants.md). |
| bot.typedOutcome | 1 | 0..1 | bool | 1 | 9 | 1 makes a refusal of the quest board step (early road, route guard, gate: not ready) a typed Refused outcome with a need and a wake fact: it is handled in one place, never counted as a failure, and logged once per change as `step refused`. 0 is the legacy path (the refusal goes through the failure counter). Other paths are not converted yet (docs/outcomes.md). |
| bot.arbiterControl | 0 | 0..1 | bool | 0 | 3 | [dark-launch] 1 lets the intent arbiter act for the families in bot.arbiterFamilies: the goal chain's hooks of such a family defer to its decision, and the old chain is the fallback when the arbiter chooses nothing or fails.  0 is off: nothing changes (docs/arbiter.md, data/darklaunch.json). |
| bot.arbiterFamilies | 3 | 0..255 | mask | 3 | 4 | Arbiter control: which families the arbiter controls, one bit each in the order survive 1, player 2, chores 4, claim 8, goldfarm 16, recovery 32, quest 64, level 128. 3 is survive and player, the first family. Every bit is wired (arbfam entries 1 to 4); with bot.arbiterControl 0 none acts (docs/arbiter.md). |
| bot.arbiterDwellSec | 120 | 10..1800 | s | 120 | 1 | Arbiter shadow: how long a chosen intent holds its lease; only a higher priority class preempts it inside this time. |
| bot.arbiterTravelSec | 600 | 30..7200 | s | 600 | 1 | Arbiter shadow: an area change that would undo the previous one inside this window is refused unless a kill, XP, gold or belt change happened in between. |
| bot.arbiterLogGapSec | 60 | 1..3600 | s | 60 | 1 | Arbiter shadow: minimum seconds between two divergence lines of the same (chain, arbiter) pair. |
| bot.mercRetryMin | 10 | 1..60 | min | 10 | 1 | Minutes between merc chore attempts; a failed hire or revive is not retried sooner. |
| bot.mercHireMinGold | 400 | 0..2000 | gold | 400 | 1 | Gold in Act 2 town below which no hire is attempted: a floor. The bot waits for the larger of this and the dearest Desert Mercenary row at the hero's level and difficulty (internal/plandata/hireprice.json, V: docs/research/merc-hire-price-correction-2026-12-11.md; 350 to 455 at clvl 12, 875 at clvl 20). |

### boss.*

| key | default | range | unit | worst (rookie) | readers | what it changes |
|---|---|---|---|---|---|---|
| boss.andarielMinLevel | 0 | 0..22 | levels | 0 | 5 | Override of the per-class Andariel level floor without a living merc (a dead or unknown merc counts as none); 0 = the class row (internal/plandata/boss_levels.go; every class 11, recommended 14, and a warning below the recommended level instead of a wall). The kit gate (potions, town portal, at least 2 antidotes) applies on top. 22 is the old hold. |
| boss.andarielMinLevelMerc | 0 | 0..22 | levels | 0 | 1 | The same override with a living merc; 0 = the class row (every class 10, recommended 13). The quest board starts her by itself only above the act gate level (internal/plandata/actgates.json), never below these floors. |
| boss.retreat | 0 | 0..1 | bool | 0 | 8 | 0: only encounter rows with onByDefault run (data, internal/boss/encounters.json: today the Paladin Andariel row); the rest keep today's behaviour (the shared chicken line and the safety town portal). 1: every enabled row runs. A running row (today Andariel) opens a staging portal before the pull, retreats through it under retreatPct to heal, and uses the row's own leave line instead of the field chicken line while the portal is open (docs/boss-staging.md). Lets the Boss Testing Ground compare on and off. |
| boss.behaviour | 1 | 0..1 | bool | 1 | 14 | 1: while a boss staging portal is open a ready healing potion is drunk before the boss chicken line leaves the game, and after a death to a boss whose encounter row says corpseRetrieve (data, internal/boss/encounters.json: Andariel) the hero goes back for its corpse instead of writing it off. 0: today's behaviour before card bossbehaviour (the before arm of docs/probes/boss-behaviour-2026-12-04.md). |
| boss.holdRings | 1 | 0..1 | bool | 1 | 8 | 1: with boss.behaviour on, a row with holdRings (data, internal/boss/encounters.json: Andariel) clears the crowd in the stairs room, then the next ring, and walks back to the staging portal between rings to heal. 0: the single outer sweep of before (the 'current' arm of docs/probes/boss-behaviour-2026-12-04.md). |
| boss.pullHold | 1 | 0..1 | bool | 1 | 3 | 1: with boss.behaviour on and the staging portal open, a row with pullHoldMs (data, internal/boss/encounters.json: Andariel) clears around the stage point for that long before the boss is looked for, so followers die at the portal. 0: the pull follows the crowd clear at once (the old arm of docs/probes/andystage-2026-12-05.md). |
| boss.restockVisit | 1 | 0..1 | bool | 1 | 5 | 1: with boss.behaviour on and the staging portal open, a row with restockVisit (data, internal/boss/encounters.json: Andariel) makes one town trip before the crowd when the antidote stock is under its carry count or life is under the pull line, then returns to the one fixed stand point (card stageonce; the two-visit staging of the Koolo bot). 0: no extra trip. |
| boss.mercShare | 1 | 0..1 | bool | 1 | 5 | 1: while a merc lives the town visits buy the row's mercAntidotes on top of carryAntidotes (data: Andariel 4 + 4) and the restock visit hands them to the merc (card mercantidote; Koolo buys 4 antidotes, 8 with a merc). 0: the hero kit only. |
| boss.andarielGateFromPlan | 0 | 0..1 | bool | 0 | 1 | [dark-launch] 1: the campaign's Andariel wall (task.BossGate) also wants the class row of internal/plandata/actgates.json: its level (merc or not, the no-retreat level when the staged retreat is off), its healing potion count and its antidotes, whichever is higher than the floor knobs and the flat 4 potions. A class without a row holds the quest with a reason that names it. 0: the floor knobs (boss.andarielMinLevel*, class row of boss_levels.go) and 4 potions only (diagnosis docs/research/andariel-retreat-loop-diagnosis-2026-12-14.md, P3). |
| boss.andarielHold | 1 | 0..1 | bool | 1 | 3 | 1: the board-off campaign (quests.board 0) does not enter Andariel unattended (log: boss: held for andariel (unattended hold ...)) until the throwaway fight of card m3-andariel has won once; the level farms instead. With quests.board on (the default) it has no effect: the board starts her itself when the act gate holds. Attended runs (bossrun) are not affected. ADR 0011 gate 3. |
| boss.brCasterLevel | 11 | 6..14 | levels | 11 | 0 | Character level a Sorceress, Druid or Amazon needs before the campaign attempts Blood Raven (the free Rogue). SME: below 8 it is a death trap, 11 with the kit is the first clean try for a no-merc caster (SME 2026-12-12: 9 is two levels early; Paladin keeps 8). |
| boss.brMeleeLevel | 8 | 6..14 | levels | 8 | 0 | Same floor for the Necromancer (skeletons and Clay Golem do physical damage, her 0 percent resist) and the melee classes. |
| boss.brPotions | 4 | 2..8 | count | 4 | 0 | Healing potions (belt and pack) the kit needs before each Blood Raven attempt. |
| boss.brManaPotions | 4 | 1..6 | count | 4 | 0 | Mana potions a caster needs before each Blood Raven attempt (she resists every element by half: a mana race). |
| boss.brTPCharges | 2 | 1..5 | count | 2 | 0 | Town portal tome charges or scrolls needed before each attempt. The bot cannot read charges yet (U), then any portal counts. |
| boss.brGold | 250 | 0..1500 | gold | 250 | 0 | Gold needed at each attempt: a retreat trip refills potions and a portal, and an empty purse made G1 attempt 8 drain its gold. Below it the character levels and farms first. |
| boss.brMaxRetreats | 2 | 1..4 | count | 2 | 2 | Retreats to the entry (drink, regroup) one attempt may use. The last one ends the attempt with a town portal; the next attempt waits for more levels. |
| boss.preAntidotes | 0 | -1..9 | count | 0 | 10 | Antidotes drunk in a row before the first attack when poison resist is under the script's line (Andariel 75); 0 = the script's own single drink, -1 = none, N = N (each adds 30 s to the running state in the game, V read). Card antidotestack probe. |
| boss.drinkPct | 0 | 0..90 | % | 0 | 17 | Life percent below which a boss fight drinks a healing potion; 0 = the encounter row (drinkPct) or the script's own line (Andariel 50, other bosses 45 to 50). Kolbot SoloPlay drinks at 80 (card bossdrink A/B, docs/probes/drink-thresholds-2026-12-05.md). |

### merc.*

| key | default | range | unit | worst (rookie) | readers | what it changes |
|---|---|---|---|---|---|---|
| merc.reviveMaxPerHour | 2 | 0..12 | count | 2 | 2 | Most merc revives in one hour; a merc that keeps dying costs more than it saves. |
| merc.reviveGoldMult | 1 | 1..10 | x | 1 | 3 | Revive only with gold of at least this many times the quote plus the revive reserve (merc.reviveReserveLow/High). |
| merc.stopDeathsPerHour | 3 | 1..12 | count | 3 | 3 | More merc deaths than this in an hour stop reviving until gold reaches the stop multiple. |
| merc.stopGoldMult | 5 | 1..20 | x | 5 | 2 | While reviving is stopped by deaths, revive only with gold of at least this many times the price. |
| merc.hireGoldMult | 1 | 1..10 | x | 1 | 2 | Hire or replace only when gold is at least this many times the quote plus merc.kitReservePct of the full kit refill. |
| merc.freeRogueOnly | 0 | 0..1 | bool | 0 | 2 | 1 never pays for the Act 1 Rogue, even once Blood Raven is skipped for good; 0 allows that fallback. |
| merc.replaceAtAct2 | 1 | 0..1 | bool | 1 | 2 | 1 swaps the Rogue for a Desert Mercenary with the class aura at the first Lut Gholein visit per difficulty. |
| merc.swapGainPct | 10 | 0..100 | % | 10 | 4 | A merc item is swapped only when its score is this much better. Lower swaps more often. |
| merc.reqStrDex | 1 | 0..1 | bool | 1 | 2 | 1 checks the merc's own Strength and Dexterity against gear (d2decomped finding, UNVERIFIED live); 0 checks only level. |
| merc.potionLifePct | 75 | 10..80 | % | 75 | 3 | A healing potion goes to the merc only below this life percent in a non-trivial fight. |
| merc.kitReservePct | 100 | 0..500 | % | 100 | 2 | A hire also needs this percent of the full kit refill cost (town portal, resource.kitMinHP healing, resource.kitMinMP mana) in gold on top of the price: potions first, then the merc. |
| merc.kitReservePctFullKit | 50 | 0..500 | % | 50 | 2 | The kit reserve used instead of merc.kitReservePct while the kit is already full (potions and portal just bought, so the next refill is not due soon). |
| merc.reviveReserveLow | 0 | 0..2000 | gold | 0 | 2 | Gold a revive keeps back on top of the real quote while clvl is below merc.reviveReserveClvl. A dead merc is revived as soon as the purse (pack plus stash) covers the quote plus this, before potions and repair (SME rule, user 2026-11-06). merc.kitReservePct applies to hires only. |
| merc.reviveReserveHigh | 50 | 0..2000 | gold | 50 | 2 | The same reserve from clvl merc.reviveReserveClvl on: enough for a few potions, never a full kit refill. |
| merc.reviveReserveClvl | 13 | 1..99 | levels | 13 | 2 | First clvl that uses merc.reviveReserveHigh instead of merc.reviveReserveLow. |
| merc.goldFarmBudgetMin | 40 | 0..600 | min | 40 | 4 | One gold farm arming lasts at most this many virtual minutes, and ends early when gold reaches the revive bar; then merc.goldFarmCooldownMin applies. 0 = no time limit. |
| merc.goldFarmCooldownMin | 60 | 0..600 | min | 60 | 3 | Minutes after a budget end before the gold farm may arm again. |
| merc.goldFarmMaxLevel | 17 | 0..40 | levels | 17 | 3 | While the merc is dead or missing and gold cannot pay for a revive or hire, a Normal Act 1 character below this clvl levels only in Blood Moor, Cold Plains, Stony Field, Den, Caves, Burial Grounds and Crypt. 17 equals boss.andarielMinLevel, the no-merc Andariel floor: at that level farming buys nothing. 0 turns it off. |
| merc.rehireRatio | 0 | 0..20 | x | 0 | 2 | [dark-launch] A dead merc that wears no gear is replaced by a new hire when the revive quote is at least this many times the hire quote and the offered level is within 1 of his; unknown quote, level or gear means revive. 0 (default) = revive only. Ships dark because no hire-window reader is wired in production and town.Hire picks the menu line by a fixed index, so with a dead merc it could click Resurrect (docs/research/merc-revive-economics-2026-12-02.md section 6); the proposed on value is 3. |
| merc.quoteMaxAgeHours | 4 | 0..48 | h | 4 | 1 | The revive price read from the Kashya menu is used for the gold farm trigger and the revive bar for this many game hours while the merc level is unchanged; after that, or at a new level, the next visit reads it again. The level formula is only the fallback before any quote was read. 0 = never stale. |
| merc.leaveGapSec | 5 | 0..60 | s | 5 | 1 | With the merc down in a crowd the fighter leaves (town portal or a retreat step) at most once per this many seconds (Kolbot: one merc trip per 5 s); the boss scripts that switch the merc watch off (Andariel) never leave for the merc. 0 = every safety tick. |
| merc.auto | 1 | 0..1 | bool | 1 | 4 | 1: the bot hires and revives the mercenary by itself (lab and measured runs, and the packaged app once Andariel is dead on Normal: the earned automation auto_merc). 0: the packaged app's start state, the mercenary is the player's: the bot does not hire, rehire or revive, and does not detour to earn gold for it; the Revive button acts on the player's order only. The free Blood Raven Rogue is claimed by the bot whatever this says (owner 2026-12-14); the Claim row stays for a claim not yet made. The reader and the status stay on (merc.enabled). A hero that already employs a mercenary keeps him; nothing dismisses him (the game has no dismiss). Owner decision 2026-12-10; docs/research/merc-player-managed-spec-2026-12-10.md. |
| merc.autoHire | 0 | 0..1 | bool | 0 | 2 | 1: the bot hires and rehires the mercenary by itself (the Act 2 hire, the rehire rule and the legacy hire chore). 0 (default): hiring stays the player's, whatever merc.auto says; revive and the free Rogue claim follow merc.auto. Owner decision 2026-12-10: an automated buy-best hire is a later unlock at the Duriel kill (not built yet; nothing lays this knob today). |
| merc.revivePursePct | 0 | 0..100 | % | 0 | 5 | An AUTOMATIC revive (merc.auto 1) is refused while its price is more than this percent of the gold held (pack plus stash): the 22 revives for 19.4k gold of docs/research/earned-hero-broke-2026-12-10.md passed every other limit. The player's own Revive order ignores it. 0 (default, lab and measured runs: unchanged) = no share limit; the earned automation auto_merc lays 50. U: 50 is a first value, the spec leaves the number to the owner (Q3). |
| merc.claimErrandClvl | 20 | 0..99 | levels | 20 | 0 | A Normal Act 1 hero in the field whose free Rogue claim is open (Blood Raven dead, no merc ever seen) goes home once at the next safe moment when its clvl is below this; the claim then runs in town. Town trips for chores claim on arrival anyway. 0 = no level trigger. |
| merc.claimErrandWaitMin | 15 | 0..600 | min | 15 | 0 | The same one trip home at any clvl once the claim has been open this many virtual minutes (counted from the first tick the quest word allowed it), so a hero cannot skip the Rogue for hours. 0 = no wait trigger. |
| merc.enabled | 1 | 0..1 | bool | 1 | 5 | 1 runs the mercenary policy in the bot (revive, Act 2 hire, merc state for the route guards, status line); 0 leaves the bot exactly as it was. On by default since the 2026-11-02 merc decision (docs/merc-wire.md). |

### campaign.*

| key | default | range | unit | worst (rookie) | readers | what it changes |
|---|---|---|---|---|---|---|
| campaign.imbueMinLevel | 20 | 8..40 | levels | 20 | 4 | Below this character level the optional Tools of the Trade quest (kill Smith in the Barracks, Charsi imbues an item) is skipped; Sorceress, Necromancer, Druid and Amazon never do it. G1 attempts 11 to 15 died on its walk three times at clvl 12. |
| campaign.imbueNeedsMerc | 1 | 0..1 | bool | 1 | 2 | 1: the Imbue quest is also skipped while no mercenary is alive (an unknown merc counts as none). 0: the level floor alone decides. |
| campaign.denMinLevelCaster | 5 | 1..12 | levels | 5 | 1 | Sorceress, Necromancer, Druid and a bow-less Amazon enter the Den of Evil (always the first quest) only from this clvl; below it they level in Blood Moor (log: den: waiting for clvl N in Blood Moor). SME: a ~40 life caster dies to Fallen packs on floor 1; 5 is the safe end of clvl 4-5. |
| campaign.denMinLevelMelee | 3 | 1..12 | levels | 3 | 1 | Same for Barbarian, Paladin, Assassin and a bowed Amazon. |
| campaign.denNoKitMinLevel | 5 | 1..12 | levels | 5 | 3 | The Den floor of a hero with neither a town portal nor 3 healing potions (every fresh hero), on top of campaign.denMinLevel*: the larger of the two applies. Found offline 2026-10-29 (a kit-less clvl 1-3 hero died or stalled in the Den, S, U: 5 is a judgment). 1 lets the class knob alone decide, the SoloLeveling rule (Den first at clvl 1; opt-in treatment rows level.fresh-andariel-b-den1, docs/research/gates-synthesis-2026-12-08.md A19). |
| campaign.kitMinPotions | 3 | 0..8 | potions | 3 | 3 | A hero with no town portal and fewer healing potions than this is kit-less: the Den floor is then campaign.denNoKitMinLevel (and the same rule on other entries that carry a kit-less floor). H05 in docs/research/gates-hardcoded-2026-12-08.md; the old constant 3. |
| campaign.denPotionEntry | 2 | 0..8 | potions | 2 | 1 | Normal only: below this many belt healing potions the farm planner removes the Den of Evil from every pick (a dungeon quest needs a potion buffer). 0 = never removed. A second wall behind campaign.denNoKitMinLevel for a clvl 1 Den entry (H03); the old constant 2. |
| campaign.denPotionStay | 1 | 0..8 | potions | 1 | 1 | A hero already inside the Den leaves it below this many belt healing potions (docs/denshuttle.md: a lower stay than entry stops a flip at the second to last potion). 0 = never leaves for potions. H03; the old constant 1. |
| campaign.denWaiverPotions | 2 | 0..8 | potions | 2 | 1 | When the Den floor yields because nothing else fits (cleared Blood Moor), the hero still needs this many belt healing potions (an unreadable belt counts as enough). H04, the old literal 2. |
| campaign.denYieldGap | 1 | 0..4 | levels | 1 | 1 | The Den floor may yield for a hero at most this many levels below it (see campaign.denWaiverPotions). 0 = only at the floor. H04; the old constant 1. A clvl 1 caster in the Den drank 4 potions in 12 s (D2DPACE live, S). |
| campaign.hireGoldAct2 | 0 | 0..5e+04 | gold | 0 | 1 | The Act 2 merc hire step reports 'not enough gold' until the purse holds this much (the price rises with the hero's level). 0 = the dearest row the seller can show at the hero's level and difficulty (internal/plandata/hireprice.json, V: docs/research/merc-hire-price-correction-2026-12-11.md); a value above 0 overrides it. H14 in docs/research/gates-hardcoded-2026-12-08.md. Prior art: Kolbot-SoloPlay D7 hires only above ((clvl-1)^2/2)*7.5 gold, SoloLeveling D10 reaches Act 2 only (priorart-soloplay-gates-2026-12-08.md, priorart-sololeveling-gates-2026-12-08.md, S). |
| campaign.hireGoldAct3 | 0 | 0..5e+04 | gold | 0 | 1 | The Act 3 merc hire step reports 'not enough gold' until the purse holds this much (the price rises with the hero's level). 0 = the dearest row the seller can show at the hero's level and difficulty (internal/plandata/hireprice.json, V: docs/research/merc-hire-price-correction-2026-12-11.md); a value above 0 overrides it. H14 in docs/research/gates-hardcoded-2026-12-08.md. Prior art: Kolbot-SoloPlay D7 hires only above ((clvl-1)^2/2)*7.5 gold, SoloLeveling D10 reaches Act 2 only (priorart-soloplay-gates-2026-12-08.md, priorart-sololeveling-gates-2026-12-08.md, S). |
| campaign.hireGoldAct5 | 0 | 0..5e+04 | gold | 0 | 1 | The Act 5 merc hire step reports 'not enough gold' until the purse holds this much (the price rises with the hero's level). 0 = the dearest row the seller can show at the hero's level and difficulty (internal/plandata/hireprice.json, V: docs/research/merc-hire-price-correction-2026-12-11.md); a value above 0 overrides it. H14 in docs/research/gates-hardcoded-2026-12-08.md. Prior art: Kolbot-SoloPlay D7 hires only above ((clvl-1)^2/2)*7.5 gold, SoloLeveling D10 reaches Act 2 only (priorart-soloplay-gates-2026-12-08.md, priorart-sololeveling-gates-2026-12-08.md, S). |
| campaign.worthFloor | 4 | 0..12 | levels | 4 | 1 | A farm area whose leave level is more than this many levels below the hero is not picked when better areas are only excluded (cleared, unreachable): the experience penalty makes it worthless, so the bot starts a fresh game instead. 0 = rule off. H11 in docs/research/gates-hardcoded-2026-12-08.md. Prior art: none: SoloLeveling B16 has no level floor on areas and SoloPlay only has upper XP windows (priorart-sololeveling-gates-2026-12-08.md, priorart-soloplay-gates-2026-12-08.md, S); the old constant 4. |
| campaign.earlyGap | 2 | 1..8 | levels | 2 | 1 | A step whose entry level is this many levels or more above the hero is refused as the first-eligible fallback while a cleared step still covers the level (the hero waits or starts a fresh game); a step with its own early_gap in the plan data keeps it. H11. Prior art: none: SoloLeveling and SoloPlay do not gate this (same two rows); the old constant 2. |
| campaign.fullKitPotions | 4 | 0..8 | potions | 4 | 1 | Healing potions (plus a town portal) that make a full kit for the farm planner: plan rows that carry a kit_clvl are skipped without it, which confines a short-belt hero to the rows without one (Cold Plains and later). 0 = a town portal alone is a kit. H05 in docs/research/gates-hardcoded-2026-12-08.md. Prior art: SoloLeveling D4 and SoloPlay C19 trip on an empty column, with no count (priorart-sololeveling-gates-2026-12-08.md, priorart-soloplay-gates-2026-12-08.md, S); the old constant 4. |
| campaign.journeyAskWaitMin | 10 | 0..240 | minutes | 10 | 0 | RETIRED, no effect (the Journey was removed with the quest board, docs/questboard.md S9; the key stays so saved overrides still load). Guided journey (docs/campaign.md): a 'go to the next chapter at the floor?' question with no answer counts as yes after this many minutes; 0 = never by default (the hero keeps farming until answered). U: judgment. |
| campaign.journeyFarmBudgetMin | 30 | 0..600 | minutes | 30 | 0 | RETIRED, no effect (the Journey was removed with the quest board, docs/questboard.md S9; the key stays so saved overrides still load). After this many minutes in a level step for a chapter that is ready at its floor (but under its recommended level) the hero asks whether to go at the floor; 0 = never asks. U: judgment, one level step budget. |
| campaign.journeyGoAtFloor | 0 | 0..1 | bool | 0 | 0 | RETIRED, no effect (the Journey was removed with the quest board, docs/questboard.md S9; the key stays so saved overrides still load). 0: Auto chapters go at the recommended level (comfortable); 1: at the floor (ready). The default for a hero that never set the policy row on the Journey panel; the hero's own choice wins. |

### route.*

| key | default | range | unit | worst (rookie) | readers | what it changes |
|---|---|---|---|---|---|---|
| route.monasteryMinLevel | 10 | 10..40 | levels | 10 | 4 | The Monastery road (Tamoe Highland, Monastery Gate, Cloisters, Barracks, Jail, Cathedral, Catacombs, so Andariel too) is entered without a living merc only from this clvl, and always with the supply kit (4 healing, 2 portals, mana for casters). Otherwise the bot levels in Cold Plains to Black Marsh and the caves. Interim (ADR 0011, grill 0003; merc decision 2026-11-02): 14 with a full kit, was 16 and 20, so a dead or missing merc does not block the road (the living-merc floors rate a 140-HP Rogue too high). If road deaths fail the death rule at 14 in the act1run soak raise it to 16 or 18 and re-grill. 20 restores the old number. |
| route.monasteryMinLevelMerc | 10 | 0..40 | levels | 10 | 2 | The same floor with a living merc (unknown counts as none). Was 14 (ADR 0011 interim); 10 since the user's recalibration of 2026-11-24 (docs/probes/andariel-gate-recalibration-2026-11-24.md). 0 restores the old rule: a living merc opens the road at any level. |
| route.towerMinLevel | 15 | 0..40 | levels | 15 | 8 | The Forgotten Tower and Tower Cellar 1 to 5 (areas 20-25, the Countess, a no-reward quest in Normal) are entered without a living merc only from this clvl AND with route.towerMinLife max life, and with the supply kit (4 healing, a portal with charges, route.towerKitMana mana potions for a class that uses mana). Below it the quest is skipped as optional (log: route guard: blocked tower (no merc, clvl N < 15) or (no merc, life N < 150)), corpses there are abandoned and a character standing there walks out first. G1 attempt 17: a clvl 14 caster died twice in the cellars. SME 2026-11-04 (user-approved, numbers U): 15 plus life 150, was 16 (ADR 0011 interim) and 20. 0 turns the tower guard off. |
| route.towerMinLevelMerc | 14 | 0..40 | levels | 14 | 4 | The Forgotten Tower floor with a living merc while route.towerNeedsMerc is 0. Interim (ADR 0011): 14. 0 means the no-merc floor applies to a merc too. |
| route.towerMinLife | 150 | 0..1000 | life | 150 | 4 | Without a living merc the Forgotten Tower also needs this max life (log: route guard: blocked tower (no merc, life N < 150)). U: SME number, tuned by the death loop. 0 turns the life rule off. While max life cannot be read the fallback floor route.towerMinLevelNoLife applies and the log says so. |
| route.towerMinLevelNoLife | 16 | 0..40 | levels | 16 | 1 | The no-merc clvl floor while max life is not readable (the pre-life rule, ADR 0011 interim). Log: route guard: blocked tower (no merc, clvl N < 16 (max life unreadable, fallback floor)). |
| route.towerKitMana | 3 | 0..12 | potions | 3 | 2 | Mana potions the Forgotten Tower kit wants for a class that uses mana every attack (Sorceress, Necromancer, Druid; resource.ManaNeed 2). A melee build such as the Barbarian is not asked. U: SME number. |
| route.towerNeedsMerc | 0 | 0..1 | bool | 0 | 3 | 0: a living mercenary only lowers the Forgotten Tower floor to route.towerMinLevelMerc (an unknown merc counts as none). 1: a living merc opens the tower at any level (the old rule). |
| route.barracksMinLevel | 11 | 0..60 | levels | 11 | 7 | The Tools of the Trade chunk (the Smith in the Barracks) is not started below this clvl for a melee class; the board shows 'level N needed' and the hero levels instead. Live and lab 2026-11-23: a clvl 20 Paladin with 279 life lost 150 to 250 life in the first seconds of the arrival (Plague Fester, Ice Fang, Sin Kill, four Champion Black Rogues, 19 to 35 more) and never reached the Smith. d2-sme ballpark (EXP, not looked up): clvl 24 to 26 with 400 life. 0 = no floor. |
| route.barracksMinLevelCaster | 11 | 0..60 | levels | 11 | 0 | The same floor for a caster class (Sorceress, Necromancer, Druid): was 22 (d2-sme ballpark, EXP); 11 since the user's recalibration of 2026-11-24 (Barracks monsters are level 9). 0 = no floor. |
| route.barracksMinLife | 0 | 0..3000 | life | 0 | 5 | Max life a melee class needs besides the level (unspent stat points do not count: the allocator or the player must spend them). While max life is unreadable (0) only the level counts. 0 = no life rule. |
| route.barracksMinLifeCaster | 0 | 0..3000 | life | 0 | 0 | The same max life floor for a caster class. 0 = no life rule. |
| route.barracksLifeWaiver | 4 | 0..40 | levels | 4 | 2 | The max life floor of the Barracks stops applying once the character is this many levels above the level floor (the log says 'life floor waived'), so a build whose life grows slowly (a Paladin with its points mostly in strength, a caster with little vitality) cannot train forever. 0 = never waived. |
| route.freshGapSec | 600 | 0..7200 | s | 600 | 0 | When every leveling area is cleared or blocked the bot starts a fresh game. If the previous fresh game gained under route.freshMinXP the next restart waits until this many seconds have passed (in town, log: leveling: fresh game held back). Gate 2 rerun seed 13 (clvl 15) restarted 75 times in 4 h with no XP. 0 = no gap. |
| route.freshMaxNoGain | 3 | 0..50 | restarts | 3 | 0 | After this many fresh games in a row that each gained under route.freshMinXP, the bot logs 'leveling: blocked: needs input' and only probes one more restart every route.freshBlockedSec, waiting in town in between. A cycle with enough XP resets the count. 0 turns the bound off (the old endless restart loop). |
| route.freshMinXP | 200 | 0..1e+05 | xp | 200 | 0 | Experience gained between two fresh-game restarts that resets the no-gain count (log field xpGained). U: a starting number, tune from the Gate logs. |
| route.freshBlockedSec | 1800 | 0..1.44e+04 | s | 1800 | 0 | Once the no-gain bound is reached the bot waits this long in town between restart probes, so the loop never spins; bans expire and the picker is asked again after each wait. |
| route.kitRelaxMin | 5 | 0..600 | minutes | 5 | 1 | When the Monastery road and the Forgotten Tower stay closed on healing potions alone (the hero holds fewer than the kit floor) for this many game minutes, the road guards forgive one more potion until the hero holds the full floor again (log: route guard: kit self-heal). The boss gate stays strict. Live 2026-12-06: fresh Paladins at clvl 19-20 with 2700 gold looped 114-122 times between town and the field on 'healing potions < 5'. Default 30 until 2026-12-11, 5 since (card deathrules, owner decision 2026-12-11: death is inevitable, a floor the hero cannot hold for 5 minutes costs more than the potion it asks for; docs/research/death-is-inevitable-act1-2026-12-11.md R1). 0 = off. |
| route.catacombsMinHealing | 0 | 0..12 | potions | 0 | 1 | [dark-launch] N above 0: the Cathedral and Catacombs 1 to 4 (areas 33 to 37; 44 of 60 baseline deaths were in area 33) are not entered with fewer than N healing potions in belt and pack, and route.kitRelaxMin never forgives it (log: route guard: catacombs entry ...); the hero farms an easier area or shops instead. A hero already inside is not sent out by it. The Barracks level and life floors apply as before. 0: the road kit floor alone (card andfix P4, docs/research/andariel-retreat-loop-diagnosis-2026-12-14.md). |
| route.earlyRoute | 1 | 0..1 | bool | 1 | 5 | 1 (default): the Underground Passage level 1 and the Dark Wood, the only way to the Tree of Inifuss, stay closed to a hero under the class level in plandata/earlyroutes.json (melee 7, caster 8, U) or short of 2 healing potions and a town portal source; the board says 'level N needed' and the hero levels in the first fields instead. The owner's try anyway opens it. 0: no guard (a clvl 4 Paladin with no potions died there, Questy bed 2026-11-25). |
| route.roadFloorsOff | 0 | 0..1 | bool | 0 | 2 | 0 (default): every road row of plandata/admission.json (Underground Passage, the Act 2 dungeons) keeps its level and max life floor. 1: those two floors are not asked on any road, the kit (potions, portal) still is. A paired-run treatment (gates synthesis 2026-12-08 items 1 and 5: neither SoloLeveling nor Kolbot-SoloPlay has a level or life gate on these roads; ours caused the 1412-refusal stall of sorc-b 2722). Pair it with route.towerMinLevel 1, route.towerMinLevelMerc 1, route.towerMinLife 0, route.towerMinLevelNoLife 1 to lift the Forgotten Tower floors and keep its kit. Never part of a gate or soak without the control row. |

### resource.*

| key | default | range | unit | worst (rookie) | readers | what it changes |
|---|---|---|---|---|---|---|
| resource.restStartManaPct | 60 | 20..90 | % | 20 | 2 | Casters rest in place until mana reaches this percent (or the pack's cast budget) before engaging. |
| resource.castsPerMonster | 3 | 1..6 | count | 1 | 3 | Casts budgeted per monster of the next pack when deciding how much mana is enough. |
| resource.restMaxSec | 45 | 10..120 | s | 10 | 5 | Longest rest before a pack; beyond it the policy drinks, falls back to melee or goes on. |
| resource.engageLifePct | 65 | 40..90 | % | 40 | 4 | Life percent below which the bot fixes its life before a pack. |
| resource.minEngageLifePct | 40 | 25..70 | % | 25 | 8 | Life percent below which a pack is not engaged at all. |
| resource.retreatDanger | 2 | 1..3 | level | 3 | 1 | Pack danger at which resting happens out of sight. |
| resource.hpReserve | 1 | 0..4 | count | 0 | 1 | Healing potions kept for emergencies, not spent on engaging. |
| resource.economyManaPct | 40 | 10..70 | % | 10 | 1 | Below this mana percent the cheapest attack skill is used. |
| resource.meleeMinLifePct | 50 | 30..80 | % | 30 | 4 | Life percent needed for the melee fallback when out of mana. |
| resource.meleeMaxPack | 3 | 1..6 | count | 6 | 3 | Largest hostile count the melee fallback accepts. |
| resource.lowManaWaitMs | 700 | 300..2000 | ms | 2000 | 2 | Wait when out of mana and nothing else is possible. |
| resource.waitMaxSec | 8 | 2..30 | s | 30 | local var | Longest stretch of waiting for mana inside a fight before retreating. |
| resource.backoffMaxSteps | 8 | 0..30 | steps | 30 | 2 | Consecutive out-of-mana back-off steps before a weak caster swings its weapon instead of running on (any pack size, danger below 3, life above the melee line). 0 = never. |
| resource.idleBasicClvl | 12 | 0..30 | clvl | 30 | 4 | Below this character level a caster that is out of mana, holds no mana potion and has a weapon swings it instead of waiting for mana (any pack size, danger below 2, life above the melee line; Kolbot-SoloPlay issue 31). 0 = off. |
| resource.recoveryManaFloor | 2 | 0..4 | count | 0 | 1 | While recovering, a caster may also buy mana potions up to this many (belt plus pack), after the healing floor. 0 = none. |
| resource.poorGold | 150 | 50..500 | gold | 50 | 1 | Below this gold life potions come before mana potions. |
| resource.reserveGold | 30 | 0..200 | gold | 0 | 2 | Never spend below this on potions. |
| resource.potionGoldPct | 80 | 30..100 | % | 30 | 1 | Share of spendable gold potions may take when not poor. |
| resource.hpFirst | 3 | 1..6 | count | 1 | 12 | Healing potions bought before any mana potion. |
| resource.mpFirst | 2 | 0..6 | count | 0 | 4 | Mana potions bought for casters after the first healing potions. |
| resource.tripHPMin | 1 | 0..4 | count | 0 | 2 | Town trip when healing potions are at or below this. |
| resource.tripMPMin | 0 | 0..4 | count | 0 | 1 | Town trip (casters) when mana potions are at or below this. |
| resource.tripMinGold | 60 | 30..300 | gold | 30 | 3 | Below this gold a potion trip is futile. |
| resource.futileStep | 100 | 30..500 | gold | 30 | 1 | After a trip that could not fix a need, gold must grow this much before the next. |
| resource.tripTownSec | 90 | 0..300 | s | 0 | 2 | A mana-starved caster that can still swing (melee class, free attack, or below idleBasicClvl) goes to town for mana only when resting to its cast budget would take longer than this; a trip costs about this much farming time plus a portal scroll. Earned act 1 trips card: the clvl 8 Sorceress replay spent half an hour in town on 23 starved trips. 0 = old rule (trip as soon as the rest exceeds restMaxSec). |
| resource.tripHealPct | 50 | 25..80 | % | 25 | 5 | Life percent below which a character that cannot regenerate goes to town for free healing. |
| resource.healPortalPct | 35 | 0..60 | % | 0 | 2 | A trip that only wants the free heal (no potion needed, kit fine) takes a town portal scroll only below this life percent; above it the hero walks home when near town and otherwise rests and keeps going. Potion trips are unchanged. 0 = every heal trip portals (old rule). Potion policy A of docs/process/potion-spend-policy-proposal-2026-12-11.md; does not touch D3. |
| resource.mercDeadPack | 2 | 1..6 | count | 6 | 1 | Hostiles at which a fight is left once the merc is dead. |
| resource.fleeLifePct | 50 | 30..80 | % | 30 | 1 | Life percent below which a character with no healing potion and no portal breaks away from hostiles instead of trading blows. |
| resource.kitTPGold | 100 | 50..200 | gold | 50 | 13 | Price of one town portal scroll, for the minimal-kit cost. |
| resource.kitPotionGold | 30 | 20..100 | gold | 20 | 16 | Price of the cheapest healing potion, for the minimal-kit cost. |
| resource.povertyMargin | 60 | 0..300 | gold | 0 | 1 | Gold above the minimal kit cost at which poverty mode ends. |
| resource.retreatBelt | 0 | 0..3 | count | 0 | 2 | In a fight with life under the drink line and at most this many healing potions left, leave (portal, or walk home near town) instead of drinking. 0 = off. |
| resource.retreatCountPack | 1 | 0..1 | 0/1 | 0 | 1 | 1 = spare healing/rejuvenation potions in the backpack (up to the free belt slots) count towards retreatBelt, so a full pack does not trigger a retreat; 0 = belt only. |
| resource.manaPaysCasts | 3 | 0..6 | casts | 6 | 2 | Below the mana drink line a caster skips the potion while its mana still pays this many casts of the cheapest spell. 0 = drink at the line regardless (veteran play: drink at 30 percent before the skill swap). |
| resource.minFieldBeltPct | 0 | 0..100 | % | 0 | 2 | Leave town for the field only with at least this percent of the planned healing potions (unless poor, then Blood Moor only). 0 = off. |
| resource.gearGateMode | 1 | 0..1 | 0/1 | 0 | 3 | 0 = hard gate (no weapon, no body armor or no potions and no gold closes the field), 1 = graded risk model (docs/gear-gate.md). |
| resource.gearGateLevel | 5 | 1..30 | clvl | 1 | 1 | From this character level missing potions and gold count against the character in the gear gate (graded risk points, or the hard gate's destitute rule); below it a fresh hero is never gated on them (a fresh hero has no armor and few potions). Blocks: a clvl 5+ hero with no potion and no gold is gated to the safe field (and a death there is judged unfavorable). Prior art: Kolbot-SoloPlay C19 (potion check needs clvl above 2) and SoloLeveling D4 (trip from clvl 3), priorart-soloplay-gates-2026-12-08.md and priorart-sololeveling-gates-2026-12-08.md, both S. H08/gear gate in docs/research/gates-hardcoded-2026-12-08.md; the old constant 5. |
| resource.potionTripMinGold | 30 | 1..1500 | gold | 1 | 3 | Below this gold no potion is bought and no potion trip is raised (poverty and low-gold sell chores do not stock potions either). Blocks: a hero with less than a Minor Healing Potion's price never queues the potion step. The shop price is arithmetic (30, VERIFIED LIVE), but SoloPlay C18 buys nothing under 450 gold and C19 checks potions only above 1000 gold (priorart-soloplay-gates-2026-12-08.md, S); SoloLeveling D4 restocks above 500 gold. H08 in docs/research/gates-hardcoded-2026-12-08.md; the old constant 30. |
| resource.gearRiskMedium | 3 | 1..10 | points | 10 | 0 | Risk points at which gear risk is medium (logged, rebuy priority). |
| resource.gearRiskHigh | 6 | 2..20 | points | 20 | 0 | Risk points at which gear risk is high and only the first field is open. |
| resource.gearDeathsHigh | 4 | 2..10 | deaths | 2 | 0 | Deaths in the hour or in one area from which deaths add gear risk. Dying is normal: a few change nothing. |
| resource.gearDecisions | 0 | 0..1 | 0/1 | 1 | 0 | 0 = the player: the bot never equips, swaps or buys equipment and never fills an empty slot (it only advises); 1 = the bot (legacy: drills, soaks, measured runs set it through D2BOT_RUN, and the Gear Sets unlock). Potions, scrolls, keys, ammo, repair, selling and pickup are not equipment and do not change. docs/gear-policy.md. |
| resource.pointsApi | 1 | 0..1 | 0/1 | 0 | 0 | 1 = serve the read-only stat and skill points sheet (GET /api/hero/points) and show the Points tile; spending is always an explicit player action, never automatic. docs/points.md. |
| resource.pointsDecisions | 0 | 0..1 | 0/1 | 1 | 0 | 0 = the player: stat and skill points are banked and the hero asks (Needs you, return screen); 1 = the bot from its plan table (legacy: drills, soaks and measured runs set it through D2BOT_RUN; a hero's autopilot switch does the same for that hero). docs/points.md. |
| resource.earlyGearMax | 15 | 0..40 | level | 0 | 3 | Below this level armor is ignored (worn only if it drops and is better, never bought, never a trip or gate reason) and a weapon matters only for Amazon, Paladin, Barbarian, Assassin. 0 = off (old rebuy and gate). docs/sme/early-gear-policy.md. |
| resource.tripBudget | 3 | 0..10 | trips | 0 | 3 | Finished town trips allowed per window before a thin belt no longer sends the bot home (it drinks and fights on). 0 = no budget. |
| resource.tripWindowMin | 10 | 1..60 | min | 1 | 3 | Minutes the trip budget looks back. |
| resource.tripGoldFloor | 300 | 0..1000 | gold | 0 | 4 | Below this gold a thin belt does not trigger a retreat and town buys only one portal scroll. 0 = off. |
| resource.recoveryOn | 1 | 0..1 | 0/1 | 0 | 2 | 1 = a broke character pauses its quest step, farms gold and sellable loot in a safe area and returns at the target (docs/recovery.md). 0 = old behaviour. |
| resource.recoveryKitGold | 500 | 200..1000 | gold | 1000 | 7 | Recovery starts when gold is below this and the missing kit (portal, potions) costs more than the gold. SME: about 400-600. |
| resource.recoveryTargetGold | 900 | 400..2000 | gold | 400 | 2 | Recovery ends at this gold once the loot is sold. SME: 800-1000. |
| resource.recoveryMaxMin | 45 | 10..120 | min | 10 | 3 | Longest recovery cycle; it ends at the cap even when the target is not reached. SME: 30-60. |
| resource.recoveryCooldownMin | 15 | 0..120 | min | 0 | 1 | Minutes after a recovery before the next one may start. |
| resource.recoveryStallMin | 20 | 0..120 | min | 0 | 2 | A recovery that gained under recoveryStallGold after this many minutes ends as stalled: at clvl 1 to 4 a plain kill drops a few gold, so the bar is out of reach for hours (V, tester realtime hour: 28 gold in 11 min) and the campaign never resumed. 0 = off. |
| resource.recoveryStallGold | 100 | 20..500 | gold | 20 | 1 | Gold a recovery must have gained after recoveryStallMin minutes to go on. |
| resource.recoveryStallHoldMin | 60 | 0..240 | min | 0 | 1 | Minutes after a stalled recovery during which a low kit does not start another one (a death streak still does). |
| resource.recoveryPotionFloor | 2 | 0..6 | count | 6 | 4 | While recovering, town buys healing potions only up to this many in the belt (no mana, no rejuvenation) so the last gold stays for the kit. 0 = normal belt plan. |
| resource.recoveryXPPick | 1 | 0..1 | 0/1 | 0 | 1 | 1 = a recovering Normal act 1 character farms the safe area with the best XP per kill for its level (gold per kill is the same everywhere, d2d); 0 = the plan area of a character povertyLevels lower. |
| resource.recoveryMaxAreaAbove | 1 | 0..4 | levels | 4 | 1 | XP pick: the recovery area's monster level may be at most this many above the character level. |
| resource.recoveryXPEarly | 0 | 0..3 | levels | 0 | 1 | XP pick: a recovering character may enter an area this many levels below its plan enter and kit level (XPGAP: Cold Plains pays 1.5x the XP per kill of Blood Moor at the same kill rate). 0 = the plan levels. |
| resource.recoveryEndOnKit | 0 | 0..1 | 0/1 | 0 | 1 | 1 = a running recovery ends as soon as the gold covers the missing kit (the same test that stops one from starting), instead of going on to recoveryTargetGold or the stall check (TASK-183: at clvl 1 to 5 the target is for gear the character does not need yet). 0 = the old end rules only. |
| resource.recoveryKitGate | 1 | 0..1 | 0/1 | 0 | 1 | 1 = a recovering character with no healing potion in the belt or no town portal scroll farms only Blood Moor and Cold Plains and its walks avoid dungeon areas (Den, caves, Burial Grounds, Crypt, Mausoleum; KITGATE). 0 = the old area choice. |
| resource.kitGateLevel | 8 | 0..20 | level | 20 | 3 | KITGATELEVEL: below this character level an incomplete kit holds a recovering character in Blood Moor and Cold Plains; from it the gate holds only a character with no portal and no healing potion, any other incomplete kit makes a town trip and the area progression goes on. 0 = the gate holds at every level. |
| resource.kitMinHP | 4 | 1..6 | count | 1 | 3 | Minimum kit from kitGateLevel: healing potions (belt, pack, rejuvenation). Advisor range 4-6. |
| resource.kitMinMP | 3 | 0..4 | count | 0 | 0 | Minimum kit from kitGateLevel: mana potions in the belt. Advisor range 3-4. Casters only (a build that needs no mana is not asked). |
| resource.kitTripCap | 2 | 1..5 | trips | 5 | 2 | Kit town trips with the kit still incomplete before the bot proceeds anyway and logs kitgate-skip. |
| resource.povertySellMin | 0 | 0..16 | items | 0 | 1 | A poor character walks to town to sell junk only with this many sellable items (XPGAP: 4-item trips netted +23 gold for 3.5 minutes). 0 = built-in 4 on foot, 6 with a portal scroll. |
| resource.beltRefillSec | 60 | 0..600 | s | 0 | 0 | Seconds between field belt refills: potions in the pack move to free belt slots (the only potions a fight can drink) when no hostile is near. 0 = no field refill (town chores still fill the belt). |
| resource.beltRefillRadius | 12 | 4..40 | subtiles | 4 | 0 | Hostile-free radius a field refill needs when the belt holds none of a potion kind the pack has (a thin belt cannot wait for the wide sweep radius to clear). |
| resource.packBufferPct | 100 | 0..200 | % | 0 | 0 | Spare potions carried in the pack on top of the kit minimum, as a percent of the class table (d2.PackBufferFor: healing by level, mana scaled to max mana). A town visit buys them after the kit when the gold allows; 0 = no pack buffer. |
| resource.packBufferGold | 250 | 0..1000 | gold | 0 | 1 | A spare potion is bought only while this much gold stays in the purse afterwards, so the buffer never takes the money of the kit, a portal scroll or a repair. |
| resource.packBufferKeepCells | 8 | 0..20 | cells | 0 | 0 | Free inventory cells the spare potions leave (they take one cell each and do not stack), so loot and scrolls still fit. |
| resource.packBufferLowPct | 50 | 0..100 | % | 0 | 0 | A hero in the field goes to town to top the buffer up when the spare potions fall below this percent of the target and the gold covers the refill. 0 = no buffer trip. |
| resource.brAttempts | 3 | 0..6 | count | 6 | 1 | Blood Raven attempts before the bot waits for more levels (or skips her). 0 = unlimited. SME: 2-3. |
| resource.brLevelGap | 2 | 1..6 | levels | 1 | 0 | Levels to gain after the last attempt before the Blood Raven budget renews. SME: clvl+2. |
| resource.beltPlan | 0 | 0..6 | template | 6 | 2 | What the four belt columns hold. 0 = the build's own plan, 1 balanced (healing, healing, mana, rejuvenation), 2 all healing, 3 all mana (risky: no healing potion is bought), 4 three healing to one mana, 5 one to one, 6 rejuvenation only. Tier follows the level and the potion tier option. docs/belt-plan.md. |
| resource.beltCol1 | 0 | 0..4 | kind | 4 | 2 | Override the first belt column: 0 = plan, 1 healing, 2 mana, 3 rejuvenation, 4 empty (nothing bought for it). |
| resource.beltCol2 | 0 | 0..4 | kind | 4 | 2 | Override the second belt column (values as beltCol1). |
| resource.beltCol3 | 0 | 0..4 | kind | 4 | 2 | Override the third belt column (values as beltCol1). |
| resource.beltCol4 | 0 | 0..4 | kind | 4 | 2 | Override the fourth belt column (values as beltCol1). |
| resource.povertyLevels | 4 | 1..10 | levels | 1 | 2 | Poverty mode farms the plan area for a character this many levels lower. |

### ladder.*

| key | default | range | unit | worst (rookie) | readers | what it changes |
|---|---|---|---|---|---|---|
| ladder.enabled | 0 | 0..1 | bool | 0 | 3 | 1: the wired decision points (t1.repair, t1.tp.lost; docs/t0-slice.md) build a context key and ask the decision-point store for the action: a learned rule, else the untrained default. The hero never waits for a question. 0: the legacy code paths, unchanged. Default off until the live drill passes. |
| ladder.cards | 0 | 0..1 | bool | 0 | 3 | 0 (the shipped value): no question card opens at any decision point; the player's policy sheet row answers where one covers the point, else the default (the legacy code's answer at a wired point), and every firing is still recorded. Learned rules are not read while this is 0 (they stay in the log). 1: today's cards: a learned rule answers, else the default is taken and a card opens for 45 s. Only matters while ladder.enabled is 1. Reversible at any time (owner decision 2026-12-05, TASK-2344). |
| ladder.repeatCooldownMin | 30 | 0..600 | min | 30 | 2 | The same question (same decision point and context key) is not put again for this long after it was asked or answered; if the player answered it, that answer acts meanwhile (no re-ask). 0: ask every time it comes up (the old behaviour, which re-asked about every minute while the situation lasted). TASK-137. |
| ladder.quietAfter | 3 | 0..20 | questions | 3 | 2 | After this many questions for one key faded unanswered in a row the bot uses the default, stops asking about it and writes one journal line. An answer resets the count. 0: never stop. Needs ladder.repeatCooldownMin above 0. TASK-137. |
| ladder.awayMin | 20 | 1..1440 | min | 20 | 2 | Minutes since the player last looked at the watch screen after which the player counts as away. The hero keeps farming where it is; a zone proposal waits for the return and is never accepted by itself (docs/proposezone.md). TASK-131. |

### senses.*

| key | default | range | unit | worst (rookie) | readers | what it changes |
|---|---|---|---|---|---|---|
| senses.tier | 1 | 0..1 | tier | 1 | 6 | Highest senses tier the watch screen shows beside the video (needs --watch). 1: the fogged map of the area and the hero (docs/senses-map.md). 0: no panel and no /api/senses. The panel only reads what the bot already knows; bot inputs are identical either way. TASK-148. |

### invdesk.*

| key | default | range | unit | worst (rookie) | readers | what it changes |
|---|---|---|---|---|---|---|
| invdesk.maxSets | 8 | 1..20 | sets | 8 | 1 | How many named gear sets the player may save per hero on the inventory page (docs/gearsets.md). A set is applied only when the player clicks Apply; the bot never chooses one. |

### quests.*

| key | default | range | unit | worst (rookie) | readers | what it changes |
|---|---|---|---|---|---|---|
| quests.board | 1 | 0..1 | bool | 1 | 1 | 1 (default since the Journey was retired, docs/questboard.md S9): a quest runs only after the player accepts its current chunk (Start); the bot does that chunk, walks to the NPC and stops, and the player taps Hand in. Nothing else starts quests: between chunks the hero acts on the player's mode (Train levels toward the next quest, Idle parks in town, Farm farms loot and gold). Quests the bot cannot do yet show 'not supported yet' and the hero trains instead. 0: the old floor planner plays the quests as before (used by measured runs and gates, no Journey); a hero on 0 has no Start button. |
| quests.stepExec | 0 | 0..1 | bool | 0 | 4 | [dark-launch] 1: quest steps that carry an exec row in data/questspec run on the generic step executor of internal/questspec (approach, act, wait for the declared fact read from the game, bounded retries with backoff, a typed outcome): the Cain scroll (take_scroll), Akara reading it (read_scroll), the Horadric Staff transmute and placing the Staff in the orifice; 0 (default): the old handlers. Card stepexec1, ledger row in data/darklaunch.json. |
| quests.autoDelaySec | 20 | 0..300 | s | 20 | 1 | Seconds an opted-in quest counts down (shown on the page, with Cancel) before it starts by itself; 0 starts at once. Only a SAFE offer ever auto-starts. |
| quests.awayMin | 10 | 1..240 | min | 10 | 1 | Minutes without any watch client asking for the board before the player counts as away: then a chunk the board started by itself is also handed in by the board. A present player taps Hand in. |
| quests.autoHoldMin | 15 | 0..240 | min | 15 | 1 | No quest starts by itself this many minutes after the player paused or reset the bot. |
| quests.autoGapMin | 30 | 0..600 | min | 30 | 1 | At least this long between two auto-started chunks (a bug can then not chain starts). |
| quests.autoDayCap | 6 | 0..100 | count | 6 | 1 | At most this many auto-started chunks in 24 hours; 0 turns auto-start off. |
| quests.autoAll | 0 | 0..1 | bool | 0 | 1 | [dark-launch] 1 (the d.idle app preset): every quest whose data allows auto-start counts as opted in without a tap (the safe-offer, calm, countdown, gap and day-cap rules above still apply, and the player's Cancel, pause and Idle mode still stop it), and the board hands in a chunk it started itself even while a page is open, so an unattended hero runs the Act 1 chain. The page still lists, reorders and skips quests. 0 (default, lab and measured runs): only quests the player marked auto start by themselves, and the board hands in only while the player is away. Card appprog. |
| quests.parkReleaseMin | 10 | 0..240 | min | 10 | 1 | Minutes a parked chunk (the bot gave up on it) holds the board before the board lets go of it and the other ready quests can start under their own readiness and gates; the released chunk is tried again later by itself (see quests.parkReleaseRetries). Owner decision 2026-12-06: a Tools of the Trade park held Andariel, the Cain scroll and the Countess for 1.7 h. A player-paused bot releases and retries nothing; the player's Stop is never undone by the board. 0: a park holds the board until the player taps Try again or Stop. |
| quests.parkReleaseRetries | 3 | 0..20 | count | 3 | 1 | Times the board starts a released chunk again by itself, the wait doubling each time (quests.parkReleaseMin, then twice that, ...), and only while no other quest wants the board; after that it waits for the hero to gain a level, change the worn gear or the gold by a fifth. |
| quests.spendCapFails | 12 | 0..100 | count | 12 | 1 | Failed or died slices on one OPTIONAL quest (data/questboard kind optional: Tools of the Trade, the Countess, ...) after which the bot gives up spending gold on it: no boss purse withdrawal and no automatic merc revive while that quest is live, and the board no longer starts it by itself. The quest row says it gave up and Try again clears the cap. The count survives a park, a release and a Stop. Evidence: docs/research/earned-hero-broke-2026-12-10.md (51 Smith attempts, 22 revives, 19k gold). 0: no cap. |
| quests.spendCapLevels | 2 | 1..20 | levels | 2 | 1 | The gold cap of quests.spendCapFails lifts by itself when the hero is this many levels above the level it gave up at, and the quest gets a fresh count. |
| quests.legacyWall | 2 | 0..10 | levels | 2 | 1 | A chunk judged only by the old level guide (no boss margin) reads too hard, and is not startable, when the hero is more than this many levels under its floor: the board said risky for a clvl 4 Paladin and the Cain scroll walk through the Underground Passage killed it (Questy bed 2026-11-25, floor 9). 0: warn only, as ADR 0011 had it (the owner's Start anyway still starts it). |
| quests.gateOverWall | 1 | 0..1 | bool | 1 | 1 | 1 (default): an act boss quest whose act gate row (internal/plandata/actgates.json: level, potions, body armour, resist; the merc-less level while no merc lives) is met reads risky, not too hard, when the survival margin walls it, so the player's Start (and a scenario tap) can start it; the margin stays as a 'hard fight' reason. A missing or dead merc lowers the odds but never blocks the boss by itself (owner direction 2026-12-06, Kolbot and SoloLeveling practice, card mercchores). Auto-start still takes safe words only. 0: the margin wall stands. |
| quests.andarielGateLevel | 11 | 0..25 | levels | 11 | 2 | Overrides the character level the Andariel act gate row wants before the board's Start (and a scenario tap) reads the boss as ready, with or without a living merc; default 11 since 2026-12-11 (card deathrules, owner decision: death is inevitable, a failed Andariel is a retry, R4 of docs/research/death-is-inevitable-act1-2026-12-11.md); 0 = the data row (internal/plandata/actgates.json: 18 for the Paladin and the Sorceress). Potions, body armour, resist and the boss kit gate stay as they are. 11 is the SoloPlay line (docs/research/andy11-arm-2026-12-09.md); the class floor boss.andarielMinLevel (11) is a separate knob. |
| quests.talkVerb | 1 | 0..1 | bool | 1 | 1 | 1 (default): the NPC quest talk (the hand-in, a reward, Charsi's imbue, Larzuk's sockets) uses the d2d quest verbs (quest talk, hear, close, service) when the connected d2d lists input.quest-talk: no pointer, the same client messages. A verb that fails for any reason but a game rule (an older build, a joined game, a talk that never opened) falls back to the click dialogue; a rule refusal (no such topic, the service does not take the item) fails the step with its reason. Owner decision 2026-12-07 (docs/design/quest-verbs-and-ui-text-2026-12-07.md). 0: the click dialogue only. The game.exe backend has no verbs and always clicks. |
| quests.staffNeedsRadament | 1 | 0..1 | bool | 1 | 1 | 1 (default): the Horadric Staff quest (Cube, shaft, assemble) is locked until Radament is done, as data/questboard/act2.json has it (S: docs/goals/execution.md s3, the scroll gates the quest). 0: that one cross term is dropped, so the Act 2 order does not stall on Radament; SoloLeveling and SoloPlay both run the order cube, Radament, amulet, Summoner, tombs, tunnels, staff, Duriel with no such lock (S, docs/research/gates-synthesis-2026-12-08.md A38). Used by the paired row level.fresh-act2-nostaffx only. |

### identify.*

| key | default | range | unit | worst (rookie) | readers | what it changes |
|---|---|---|---|---|---|---|
| identify.policy | 1 | 0..3 | code | 1 | 0 | 0 manual (only the player's commands), 1 cain-free (default: Deckard Cain identifies on a town visit that happens anyway, free; nothing is bought; manual while Cain is not rescued), 2 scrolls-above-value (Cain when open, else scrolls or the tome for items worth identify.minValue), 3 never. Forced to manual in measured runs. |
| identify.minValue | 0 | 0..1e+05 | gold | 0 | 0 | Policy 2: items whose estimated sell value is below this are not identified with a scroll. 0 = no bar. |
| identify.maxScrolls | 10 | 0..100 | count | 10 | 0 | Identify scrolls or tome charges one town visit may spend. |
| identify.goldFloor | 600 | 0..1e+05 | gold | 600 | 0 | Gold that must stay in the purse after an identify purchase; a purchase that would break it is skipped. |
| identify.tripCap | 40 | 1..200 | count | 40 | 0 | Most items one Cain visit identifies; the rest follows at the next visit. |
| identify.chunk | 10 | 1..40 | count | 10 | 0 | Items taken out of the stash per batch before Cain; each batch is verified before the next. |
| identify.autoSellRest | 0 | 0..1 | bool | 0 | 0 | 1: the sell chore may sell identified items the loot rules rate sell. 0 (default): identified items are kept for the player to see first. |
| identify.etherPerReveal | 1 | 0..1e+05 | ether | 1 | 1 | Ether one vault reveal costs when the player picks Ether instead of a scroll; 0 = Ether is not used for reveals. Default 1: a deliberate small spend (a quest hand-in pays 2 to 5 Ether, the first vault tier costs 20). Replaces the scroll: no scroll or tome charge is used; free after Cain is rescued and here. |

### items.*

| key | default | range | unit | worst (rookie) | readers | what it changes |
|---|---|---|---|---|---|---|
| items.ladderRunewords | 1 | 0..1 | bool | 1 | 3 | 1 (default since 2026-12-16, owner go): the planner may socket the ladder-only runewords (Spirit, Insight and the rest of the Runes.txt server rows) and the Return screen shows 'ladder runewords: on'. Set it only together with the fork flag --ladder-runewords (ADR 0024, d.idle mode); read at start. 0 (vanilla): they stay unavailable, as in a gate or fidelity run that sets it. |
| items.advisor | 0 | 0..1 | bool | 0 | 0 | [dark-launch] 1: the Return screen shows up to 3 advice lines from what you own (pack, stash, vault): 'you have the runes for Lore; socket base ...', a cube upgrade path, or the one rune you lack. Lines only: it never moves, sockets or cubes an item. Ladder-only runewords follow items.ladderRunewords. 0 (default): no advice section. |

### respec.*

| key | default | range | unit | worst (rookie) | readers | what it changes |
|---|---|---|---|---|---|---|
| respec.driver | 0 | 0..1 | bool | 0 | 1 | [dark-launch] 1: the free Akara respec (docs/design/respec-2026-11-30.md, docs/respec-driver.md) runs on the d2d backend for a hero with a locked build whose plan data has an enabled respec row: it walks to Akara, picks Reset Stat/Skill Points, confirms Yes, reads the points back, and re-spends toward the target table; the fork verb `debug respec` is only the typed fallback. Irreversible (one token per difficulty). 0 (default): the chore is not wired and nothing is clicked. Card respecdriver, ledger row data/darklaunch/respec.driver.json. |
| respec.planSwitch | 0 | 0..1 | bool | 0 | 1 | [dark-launch] 1: the Plan page can change plan by a respec the player orders (POST /api/respec): the open free Akara respec of the difficulty is spent first, else a paid gold respec from the stash. Irreversible (a token or gold). 0 (default): the button stays closed and a locked plan only changes as today. Card planrespecgo, ledger row data/darklaunch/respec.planSwitch.json. |
| respec.baseGold | 500 | 0..1e+06 | gold | 500 | 0 | Fixed part of the price of a respec (all skill and stat points refunded). price = clamp(minGold, maxGold, baseGold + perLevel x level) x (1 + perRespecPct/100 x paid respecs). PLACEHOLDER number: the model matters, the value is not decided (docs/autoalloc.md). |
| respec.perLevel | 250 | 0..1e+05 | gold | 250 | 0 | Gold added per character level before the escalation. PLACEHOLDER number: the model matters, the value is not decided (docs/autoalloc.md). |
| respec.perRespecPct | 50 | 0..1000 | % | 50 | 0 | Percent added to the price for every respec this hero already paid for. PLACEHOLDER number: the model matters, the value is not decided (docs/autoalloc.md). |
| respec.firstFree | 0 | 0..10 | count | 0 | 0 | How many of a hero's first respecs cost nothing (they do not count for the escalation). 0 = every respec is paid. PLACEHOLDER number: the model matters, the value is not decided (docs/autoalloc.md). |
| respec.minGold | 1000 | 0..1e+06 | gold | 1000 | 0 | The price before the escalation is at least this. PLACEHOLDER number: the model matters, the value is not decided (docs/autoalloc.md). |
| respec.maxGold | 1e+05 | 0..1e+07 | gold | 1e+05 | 0 | The price before the escalation is at most this (0 = no cap). PLACEHOLDER number: the model matters, the value is not decided (docs/autoalloc.md). |

### leveler.*

| key | default | range | unit | worst (rookie) | readers | what it changes |
|---|---|---|---|---|---|---|
| leveler.gearScore | 0 | 0..1 | bool | 0 | 1 | 0 (default): the leveler's equip and shop steps rate items with leveler.scoreOf. 1: they rate worn and pack items (and vendor stock) with internal/gearscore, a resist-capped weighted sum whose weights are data (weights.json), measured against the hero's resists without the replaced piece. Opt-in experiment (card slgear), documented in docs/gear-score-equip.md; applies only where the bot decides gear (resource.gearDecisions 1). Not a dark-launch row: default stays 0 and it is not a feature rollout. |
| leveler.farmSchedule | 1 | 0..1 | bool | 1 | 1 | 1 (default): a class whose level plan v3 row is not active (the default Sorceress) farms Act 1 by the level banded schedule internal/plandata/farmband.json (measured XP: Catacombs from clvl 13 to 21 instead of Burial Grounds, Stony Field, Black Marsh, Dark Wood and Cold Plains); Act 2 and later rows stay as in progression-normal.json. 0 keeps progression-normal.json for Act 1 too. Classes with an active v3 plan are never changed. Card farmsched, docs/research/farm-schedule-2026-12-05.md. |
<!-- knobdump:end -->

### Fields without a Knob entry (V)

None. Every `Tuning` field has a knob. The seven merc and cube fields (`bot.mercRetryMin`, `mercHireMinGold`, `mercReviveUnverified`, `cubeJobs`, `cubeMaxJobs`, `cubeRuneCap`, `cubeGemCap`) became knobs flagged `noHandicap`: no profile moves them, and the two UNVERIFIED switches (`mercReviveUnverified`, `cubeJobs`) default to 0. `tools/knobdump` test `TestKnobsDocMatchesTables` fails when a field loses its knob.

## 3. Handicap profiles (V: internal/bot/profile.go)

Select by name in config.json `"profile"`, `d2fleet add --profile`, or the PUT /knobs `profile`. `""` is optimal; names are case-insensitive; an unknown name is an error. Each knob becomes `default + strength * (worst - default)`, clamped, where worst is the Min end for HigherIsBetter knobs and the Max end otherwise.

| name | strength (Level) | description in code |
|---|---|---|
| optimal | 0 (nothing applied) | every knob at its default |
| relaxed | 0.2 | slightly slower reactions, a few extra town trips |
| casual | 0.4 | noticeably human pace, still safe |
| sloppy | 0.7 | slow decisions, long detours, over-careful levelling |
| rookie | 1.0 | the worst setting every knob allows |

`custom` in config.json defines your own `{Name, Desc, Level, Per}`; `Per` overrides the strength for one key or a whole group by prefix with a trailing dot (`"nav.": 0.9`, longest prefix wins). Custom wins over a named profile.
Effect on every knob = the "worst (rookie)" column above scaled by the strength: relaxed 20 %, casual 40 %, sloppy 70 % of the way. Example: `combat.reactionMs` default 0 -> 700 worst, so casual is 280 ms.
WARNING (V docs/combat.md lines 57-59, offline): each combat knob at its worst alone is survivable, all at their worst together die against a 5-monster pack. Rookie is therefore not guaranteed to survive; prefer `sloppy` or a `custom` with `Per` for the survival knobs (`combat.`, `resource.`). Not verified live (U).

## 4. d2bot (cmd/d2bot/main.go) (V)

Exactly one of `--sim`, `--attach`, `--managed` is required. Flags with an env fallback take the env value as their default; an explicit flag wins.

| flag | env | default | meaning |
|---|---|---|---|
| `--data` | `D2BOT_DATA` | `$XDG_DATA_HOME/d2bot` or `~/.local/share/d2bot` | data dir: prefix, tables, per-instance state |
| `--config` | `D2BOT_CONFIG` | `<data>/config.json` (optional) | config JSON |
| `--addr` | `D2BOT_ADDR` | `127.0.0.1:8420` | HTTP listen; non-loopback needs a token |
| `--token` | `D2BOT_TOKEN` | empty | API token |
| `--helper` | `D2BOT_HELPER` | derived from instance (127.0.0.1:47012+N) | d2input helper address |
| `--gamedir` | `D2BOT_GAMEDIR` | `<data>/proton/pfx/.../Diablo II` | game dir for the tables |
| `--instance` | `D2BOT_INSTANCE` | `main` | instance id (logs, paths, API routes; also the marker that selects the game process and helper) |
| `--log-level` | `D2BOT_LOG_LEVEL` | `info` | debug, info, warn, error |
| `--allow-host` | `D2BOT_ALLOW_HOST` | empty | extra Host accepted on a loopback listener (proxy, ssh tunnel) |
| `--sim` | `D2BOT_SIM` | off | simulated runner, no game |
| `--attach` | `D2BOT_ATTACH` | off | dev: attach to a running game |
| `--managed` | `D2BOT_MANAGED` | off | d2bot launches game and helper (docs/launch.md) |
| `--dry` | `D2BOT_DRY` | off | read-only observe, no input, no goals; needs attach or managed |
| `--once` / `--dry-for D` | - | off / 0 | with --dry: one observation / stop after D |
| `--char` | `D2BOT_CHAR` | name read from the game | character for re-entering via the menus |
| `--goals` | `D2BOT_GOALS` | empty | e.g. `farm:Blood Moor;reach:3;idle`; starts playing |
| `--autostart` | `D2BOT_AUTOSTART` | off | play saved goals at startup (config key `autostart`) |
| `--run-for D` | - | 0 (until signal) | graceful stop after D |
| `--stub-behaviors` | - | off | failing combat/town stubs, fake input |
| `--stop-game` | - | off | managed: also stop the game on shutdown |
| `--sim-speed N` / `--sim-seed N` | - | 4 / 1 | with --sim: virtual s per real s / seed |
| `--probe-states` | `D2BOT_PROBE_STATES` | off | debug: log StatList changes (docs/boss.md) |
| `--soak-dir` | `D2BOT_SOAK_DIR` | off | dashboard shows the newest soak run read-only |
| `--supervise` / `--supervise-max N` | `D2BOT_SUPERVISE` | off / 10 | restart as a child with backoff; give up after N restarts per hour |
| `--clean-start` | - | off | managed: stop a leftover game first (set by --supervise on restarts) |
| - | `D2BOT_PPROF_HTTP` | off | `1` mounts the on-demand CPU profile routes on the answer listener (docs/probes/bot-cpu-fix-2026-11-16.md) |
| `--version` | - | - | print version |

Boolean env values are true only for `1`, `true`, `yes`, `on` (`envBool`). Other env vars read elsewhere in the code (V):

| env | where | meaning |
|---|---|---|
| `D2BOT_REAP` | internal/env/reap.go | default on; `0/off/false/no` disables killing orphaned winedevice.exe after a managed stop (docs/soak.md). Not applied for i0 |
| `D2BOT_RECYCLE_CYCLES` / `_FDS` / `_MIN_INTERVAL` | internal/launch/recycle.go | game recycle policy. Defaults 500 leave/re-enter cycles, 4000 fds of Game.exe, 30 min between recycles; ints, 0 = trigger off; interval is a Go duration |
| `D2BOT_HWND` | internal/input/client.go | pin the helper to one window handle |
| `D2INPUT_ADDR`, `D2INPUT_EXE`, `D2GAME_BIN` | input / launch | helper address override, test helper exe, d2game binary (default `~/d2lod-live/d2game/d2game`) |
| `D2_ROOT`, `PROTON` | internal/launch/config.go | i0 game root (same as tools/d2-prefix.sh), Proton path |
| `D2BOT_SETUP_PROBE` | internal/setup/probe.go | internal: the setup wizard's re-exec probe |
| `D2BOT_AGENT` | internal/cheat | actor name recorded in the cheat ledger |

config.json `bot` section scalars beyond profile/tuning (V internal/bot/config.go; zero = default): `acts` [1]; `autostart` false; `hardcore` false (disables corpse retrieval); `stuckAfterSec` 120; `travelTimeoutSec` 300; `sweepTimeoutSec` 240; `townTimeoutSec` 180; `stopTimeoutSec` 60; `recoverTimeoutSec` 60; `menuGraceSec` 8; `resupplyCooldownSec` 240; `errorRetrySec` 300; `globalStuckSec` 600; `clearIdleSec` 60 (docs/stallfatal.md); `maxFailsafeRestarts` 3; `stateStuckSec` {recovering 180, resupplying 240, traveling 240, in_town 300}; `maxStepFailures` 5; `dangerBanSec` 3600; `deathLogPath`; `ignoreTownAdvice`; `levelerBuild` "fallback" or "primary"; `noLeveler`; `disableObserve`; `planDir`. Live effect U unless docs/bot.md says otherwise.

## 5. d2fleet (cmd/d2fleet/main.go) (V)

`d2fleet serve [flags]` and client commands `add|remove|list|status|restart`. Client env: `D2FLEET_URL` (default `http://127.0.0.1:8431/api/v1/fleet-admin`), `D2FLEET_TOKEN`.

| flag | applies to | default | meaning |
|---|---|---|---|
| `--url` | client | env or default URL | admin URL |
| `--class`, `--role`, `--build`, `--difficulty`, `--hc` | add | empty / false | class (when the character is created), party role, build key, normal/nightmare/hell, hardcore |
| `--profile` | add | `""` = optimal | handicap profile name (section 3) |
| `--goals` | add | empty | `campaign:T,levelto:N,farm:AREA` |
| `--force` | remove | false | remove even when leased |
| `--addr` | serve | `127.0.0.1:8431` | listen address (loopback) |
| `--data` | serve | paths.FromEnv | data dir |
| `--token-file` | serve | none | bearer token file (none = loopback only) |
| `--setup` (env `D2FLEET_SETUP=1`) | serve | off | first-run wizard at /setup.html |
| `--setup-display` | serve | `$DISPLAY` | X display for installer windows |
| `--no-bots` | serve | off | start only game and helper per slot |
| `--stop-grace` | serve | `fleet.DefaultStopGrace` | time d2bot may take to save on SIGTERM |
| `--soak-dir` (env `D2BOT_SOAK_DIR`) | serve | off | show newest soak run |
| `--fake` | serve | off | TEST ONLY: fake wizard and runtime |

Slot ids `i1..i9`; helper port 47012+N, display :10N (docs/multi.md, docs/fleet.md). Each bot child gets `D2BOT_INSTANCE=<id>` (internal/fleet/bot.go:324). The spec `profile` and goals are written into the child's config section (internal/fleet/spec.go).

## 6. d2soak and its profiles (cmd/d2soak, V) and d2cheat (V)

`d2soak run|report|status|alerts|procs`; exit 0 pass, 1 fail, 2 usage, 3 no data. Docs: docs/soak.md, docs/soak24.md.
`run` flags: `--target` (http://127.0.0.1:8420), `--instance`, `--token` (env `D2BOT_TOKEN`), `--for` (24h), `--every` (30s), `--out` (soak-YYYYmmdd-HHMMSS), `--metrics-url` (TARGET/metrics, `off`), `--sentinel-log`, `--fail-fast`, `--proc name=PID|self|match:SUBSTR` (repeatable), `--bot-log`, `--wait-target` (2m). `report`: `--in`, `--json`, `--bot-log` plus the limit flags. `status`/`alerts`: `--in` (file or run dir), `status`: `--write`.

Limit defaults (DefaultLimits) and the explicit-flag-wins profiles:

| flag | default | m1 (2 h gate) | m3 (24 h) | m24 (alpha 24 h) | v1 (72 h) |
|---|---|---|---|---|---|
| `--max-deaths-per-hour` | 6 | 1 | 1 | 1 | 1 |
| `--max-no-progress` | 10m | 5m | 10m | 10m | 10m |
| `--max-sentinel-per-hour` | 4 | 2 | 4 | 2 | 4 |
| `--max-ladder-per-hour` | 4 | 1 | 4 | 2 | 4 |
| `--xp-advisory-per-hour` (advisory, never fails) | 0 (off) | 15000 | 0 | 1000 | 0 |
| `--max-rss-mb-per-hour` | 50 | 60 | 40 | 40 | 30 |
| `--max-fds-per-hour` | 5 | 15 | 8 | 5 | 5 |
| `--max-threads-per-hour` | 10 | 10 | 5 | 5 | 3 |
| `--max-goroutines-per-hour` | 10 | 10 | 5 | 5 | 3 |

Unprofiled limit flags (defaults): `--max-unhealthy` 3m, `--max-zombie-samples` 3, `--warmup` 10m, `--area-step-fds` 8, `--wine-min-span` 2h, `--wine-max-fds-per-hour` 40, `--wine-max-growth-24h` 2000, `--min-slope-span` 30m. Alert flags: `--alert-stall` 10m, `--alert-restarts-per-hour` 8, `--alert-fd-window` 3h (0 = off); the sampler-stale alert is fixed at 5m. The profile numbers are U until a full 24 h run calibrates them (stated in the code and docs/soak24.md).

d2cheat (cmd/d2cheat, docs/cheats.md): `d2cheat [--reason TEXT] [--actor NAME] [--ledger FILE] <cmd>`; commands `heal`, `god on|off [--for 60s]`, `restore [--maxlife N]`, `gold N`, `stashgold N`, `level N`, `xp N`, `stats`, `setstat`, `overlay`, `save FILE k=v`, `quest`, `waypoints`, `unlock-difficulty`, `act`, `show`, `ledger`, `probe`. Every change needs a reason and is logged. Save edits need the game stopped and make a backup. Cheat env knobs (V internal/cheat): `D2CHEAT_ALLOW` (comma list of extra allowed character names), `D2CHEAT_ALLOWFILE` (default `~/.config/d2lod/cheat-allow.txt`, one name per line, `#` comments), `D2CHEAT_LEDGER` (default `<data>/ledger/cheats.jsonl`), `D2CHEAT_BACKUPS` (default `<data>/ledger/backups`), `D2_ROOT` (game root for table lookup), `D2BOT_AGENT` (ledger actor), `D2BOT_INSTANCE` (instance). Built-in allow list: Testy, Botty, Navi, Combi, Towni, Booti, Multi, Palli, Palli2, Amazi, Necki; the allow list is re-read on every check. The allow list is a safety rail: only name throwaway characters.

## 7. Dead and no-effect knobs (V by grep, 2026-10-29)

- REMOVED (2026-10-29): `bot.starveGold` and `bot.starveRecoverGold` had no reader (the starving logic uses `resource.poorGold`, `resource.povertyMargin`, `resource.kit*`). The struct fields and knobs are gone; the keys are listed in `env.RetiredKnobs`, so an old config.json `tuning` or saved tuner state naming them still loads and the entries are ignored. Defaults of all other knobs are unchanged.
- Default already at the worst end, so no profile changes them (V from the tables, worst == default): `combat.missileDodge`, `town.keyTarget`, `loot.potionBuffer`, `loot.carryValuables`, `resource.tripMPMin`. For these a handicap needs a `tuning` override or a different default.
- The seven merc and cube knobs are `noHandicap`: no profile moves them (rookie leaves them at default), an override still can.
- `rookie` sets every other knob to its worst end at once. docs/combat.md says the all-worst combat stack dies in the offline sim (`TestWorstAllowedSettingsDoNotDie` does not promise it); rookie has never been run live, so its survival is U.
- `nav.*` time knobs show 0 direct readers but are live through accessors (see the readers column).
- Unverified-live defaults: `combat.missileDodge` (off), `bot.cubeJobs` (off), `bot.mercReviveUnverified` (off) are intentionally disabled until a live check.
- Ranges are windows from offline simulations; resource.* ranges are tagged U in `internal/resource/tuning.go`.

## 8. Save point (bot.savePointMin)
The game writes the .d2s only on Save and Exit (V: SAVECHECK, docs/soak-analysis.md 6c). `internal/bot/savepoint.go`: in town, no trip, no panel, life >= 50%, no death in the last 2 minutes, no per-game quest memory pending, and `bot.savePointMin` minutes since the last game entry, the bot calls `Cycler.NewGame` (Save and Exit, re-enter the same character and difficulty) under `oogRun`. Every game entry (first start, recycle, farm NewGame, fresh-game leveling, crash re-entry) restarts the timer and resets the xpRisk/XPLOSS baseline. Planned entries are not counted as `restarts` in the minute line, do not feed `noteReentry` or the failsafe ladder; a failure backs off 5 minutes. 0 = off. Offline tests only (U live).

Card adaptsave (2026-12-03): the relaunch path is refused while a worthwhile corpse is unretrieved (`corpseOutstanding`: recovery open, corpse run, corpse pending in town, or a death-log body worth `bot.corpseValueMin` not retrieved within 2 h; defect X1, on by default). Dark knobs `bot.savePointInPlace` (d2d save verb instead of Save and Exit; no restart; needs a Saver, else the relaunch runs), `bot.savePointCapMin` and `bot.savePointRiskPct` (defer from age `savePointMin` while xp at risk is under the share of the level span, until the cap). The minute line carries `age` (minutes since the last save baseline), `riskXP` and `savesInPlace`. Enable plan: docs/adaptive-save.md.

## 9. Game picture on the watch page (card viewerfps, 2026-11-15)

Not tuning knobs; settings of the watch screen's video (docs/probes/viewer-fps-2026-11-15.md).
- `GET /stream?fps=N` (1 to 30): this viewer gets at most N parts a second, newest frame wins; other viewers and the capture are untouched. The page sets `fps=8` in "Low rate" mode (button in the video card, remembered per browser in local storage key `d2videolowrate`; the "Performance" hint offers it after 6 s under 15 fps). Absent: every frame.
- Identical consecutive frames (a still scene) are withheld for up to 1 s, then one is sent anyway (the page's stall watchdog is 3 s).
- `/api/glance` field `stream` (only with `-watch-video`): `viewers`, `fpsIn` (capture), `fpsOut` (all viewers summed), `kBps`, `skippedSame`, `missed` (frames a slow viewer never got). The page shows its own `stream: N fps, K KB/s` in the video card head when under 15 fps or with `?debug`; `window.d2video.stats()` returns it.
- Existing: `--watch-video-fps` (x11: 1 to 30, default 15; tap: cap 1 to 30), `--watch-video-quality` (ffmpeg -q:v, default 5), 3 viewers, 512 KiB frame cap.
