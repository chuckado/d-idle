# SoloLeveling Act 1 against our Act 1 stalls (2026-12-11)

> status: research, docs only (card slact1, task 71904). No Go, no game, no web, nothing pushed. Owner question 2026-12-11: "Why are we tuning Act 1 performance when we have handcrafted paths from SoloLeveling?" Classic 1.14d Normal; nothing here is D2R. Prior-art rule (owner 2026-12-05): SoloLeveling and Kolbot are read for IDEAS only, GPL, read-only; facts such as script order are cited, no code or tables are copied.
>
> Tags: V = read this session in a repo doc (the doc's own tag and its source citation are named; I did NOT open the SoloLeveling source this session); S = secondary or derived by me, method stated; U = unverified or not read. Every SoloLeveling fact below is V-through-our-docs (a prior card read the source at commit `e938a70`), so treat it as "V, second hand".

## 0. Verdict first

1. **There is no handcrafted Act 1 leveling route in SoloLeveling to adopt.** What the docs describe is a fixed list of seven Act 1 scripts (den, bloodraven, tristram, countess, pits, andariel, cows), each with a one-line "still needed" test. There is no area-by-clvl table, no Blood Moor loop, no Catacombs or Tamoe farming, no potion-count road guard and no level floor on Andariel (V, `docs/research/priorart-sololeveling-gates-2026-12-08.md` rows A1, A2, A6 to A13, B1, B16).
2. **It avoids our stalls by absence, not by a better path.** Their hero never needs the stall zone (clvl 13 to 18 in the fields) because it does not wait for clvl 18: Andariel runs as soon as the quest bit is open, at any level, and a failure is a retry (V, same doc, B1, A3). Our stall exists because of our gate (clvl 18, owner decision 2026-12-04) plus the guards we built around the walk.
3. **Adopting their order as data is not a tuning step; it is the `andy11` question** (a lower Andariel gate), which is already an arm in the ledger (V, dark-launch listing: `quests.andarielGateLevel`, review 2026-12-12, paired arms `level.fresh-andariel-b-andy11` and `-sorc-b-andy11`). Their own Sorceress Start build killed Andariel 0 of 8 at clvl 18 in our arena against 8 of 8 for ours (V, `docs/probes/sololeveling-builds-test-2026-12-05.md` section 4, runner judged).
4. **Recommendation:** do not import a route. One read-only step: a researcher reads five SoloLeveling scripts for the clvl 11 to 18 behavior that no doc covers (section 2.3), while `andy11` answers the real question. Pause new Act 1 lever cards (section 5).

## 1. What we actually took from SoloLeveling for Act 1

| Area | Taken? | Where | Tag |
|---|---|---|---|
| Skill and stat build tables (all 34 build files, 6 classes) | YES, as plan data and tests | `internal/plandata/build-sololeveling_*.json` (35 files), `data/sololeveling-builds.json`, `internal/leveler/sololeveling_test.go`; extraction and diff in `docs/probes/sololeveling-builds-test-2026-12-05.md` | V (files exist on origin/main) |
| Which build our Sorceress hero plays now | their `sololeveling_sorceress_leveling` (named in every recert doc) | `docs/process/progression-levers-2026-12-11.md` header | V |
| Potion pack buffer, belt column layout by clvl, town-trip trigger "no HP potion in belt" | IDEAS only, written up as cards (1901, 1908) and gate rows D2 to D4; not shipped as their numbers | `docs/research/priorart-sololeveling-gates-2026-12-08.md` D2 to D4 | V (doc); shipped state U |
| Act 1 area order, route, level gates | NO. Our Act 1 rows come from our own XP table (`internal/levelplan/areaxp.csv`, V game.exe room population, I time model) | `internal/plandata/levelplan-normal.json`, `farmband.json` ("Our measured kill XP per area ... beats any imported band") | V (read this session) |
| Our `campaign.worthFloor` | explicitly "Prior art: none: SoloLeveling B16 has no level floor on areas" | `docs/knobs.md:474` | V |
| Acts 2 to 5 routes and gates | Compared, not imported: card slpaths (task 5470) covers Acts 2 to 5 ONLY; its title and card say so | `docs/research/priorart/sololeveling-act2-5-paths-2026-12-07.md`, `backlog/tasks/task-5470` | V |
| Act 1 in the other docs | Only as list order and gate predicates (A1 to A13); the per-script route inside den, bloodraven, tristram, countess, andariel was NOT read for SoloLeveling: the gates doc marks those scripts "PARTIAL (grep for conditions)" except `andariel, countess, den, bloodraven, duriel, mephisto, hellforge` which it marks FULL for boss prep | `priorart-sololeveling-gates-2026-12-08.md` file table | V |
| SoloPlay (a different Kolbot layer) Act 1 | Gate predicates read in `Tools/SoloIndex.js`; the in-script routes of `corpsefire, bloodraven, countess, ...` are "NOT READ" | `priorart-soloplay-gates-2026-12-08.md` | V |

Answer to "which docs cover Act 1": the deep read section 2.2 (script list, `Check.Task` lines), the gates doc rows A1 to A13 and B1 to B20, and the SoloPlay gates doc rows A1 to A18. None of them has a clvl-by-clvl route for clvl 1 to 18 because the source has none: leveling in SoloLeveling is a by-product of running the script list (V, deep read section 0 item 2).

## 2. Their Act 1 route as the prior-art docs describe it

### 2.1 Script order and each script's rule (V, gates doc A2 to A13, all `Globals.js:214-260` unless noted)

| # | Script | Runs when | Level or kit test | What it does (as far as the docs say) |
|---|---|---|---|---|
| 1 | den | Den not done | none; "runs first, at clvl 1" (A6) | clears the whole level; leaves if Corpsefire cannot be hurt |
| 2 | bloodraven | Normal, not done | none (A7) | Blood Raven; later difficulties clear the Mausoleum every game |
| 3 | tristram | Normal and clvl under 15 | clvl < 15 is the only XP-style band in Act 1 (A8, B16) | Cain rescue and the Tristram clear (route inside: not read) |
| 4 | countess | rune target unmet, or low gold outside Hell | below clvl 15 clears every floor of the dungeon; at 15 and above only walks through to her (A9) | rune and gold errand |
| 5 | pits | Hell only, not Sorceress | none (A11) | not Normal |
| 6 | andariel | quest bit not set (Normal); every game in Nightmare/Hell | none at all; "readiness is an accident of order and XP scripts" (B1); a failed kill is caught and the run goes on (B11) | town chores, waypoint, precast, door; antidotes if poison resist under cap (B2) |
| 7 | cows | Hell only | | |

Act 2 follows at once: `accessToAct` is the only gate between acts, "NO character level test" (A5). Normal XP bands after Act 1 are Tombs under clvl 24 and Travincal under 24 (B16), so the hero's clvl 15 to 24 XP comes from Act 2 (S: the doc lists no other Normal level band).

### 2.2 Their gates in the stall zone (clvl 13 to 18), one line each

- Potions: the town trip is requested when the belt has NO health potion at all (or no mana potion), from clvl 3, with more than 500 gold and a tome; restock when a column is two short (V, gates D4, C4). No count floor on a road, no level-band closure. Softcore town trip at 35 percent life (V, C4).
- Resists: none in Act 1; poison is the only test, at the Andariel door (V, B2).
- Life or merc: no check before any boss (V, B1, B18).
- Gold: below a floor the pickit takes sellable items worth 10 gold per cell (V, deep read 2.3, line 79); Teleport itself is gold-gated (V, A-list item 3 in the gates doc) which is irrelevant at clvl 13.
- Retreat: none in their own code; Kolbot's chicken thread (separate thread, V deep read 2.3) leaves at 10 percent life softcore.

### 2.3 What no doc covers (do not guess): "not read: needs the SoloLeveling source (public repo, read-only)"

Not in any doc on origin/main (U), and decisive for the clvl 11 to 18 band:

1. What a Sorceress at clvl 5 to 14 does between the scripts. Den runs at clvl 1 with no floor (A6), Blood Raven with no floor (A7). Our SME says a clvl 1 to 4 caster dies in the Den (V, `docs/knobs.md:463`, `campaign.denMinLevelCaster` 5). How their hero survives is U: fast death-and-retry (S, deep read 2.2 end) or class settings (U).
2. The in-script routes and clear ranges of `tristram.js`, `countess.js`, `bloodraven.js` (Tristram under 15, Countess "every floor" under 15 are the only XP-shaped rules; their XP per minute is not measured anywhere in our docs).
3. How the Andariel script reaches Catacombs 4 and whether the engine activates the Cloister and Catacombs waypoints on the way (our WP finding: only waypoint 32 matters and 3 of 6 heroes got it by passing, V `docs/probes/act1-waypoints-reachability-2026-12-11.md`). Kolbot's `Pather` waypoint helpers are not in their repo (V, deep read section 0 item 1), so this needs the Kolbot checkout too.
4. The retry cost: how often the loop restarts after an Andariel death and how many deaths a SoloLeveling Sorceress takes to reach clvl 18 (no data anywhere in our repo).

Files to read, read-only, in a shallow clone outside this repo (do not fetch from this agent run):
- `libs/SoloLeveling/Scripts/den.js`, `bloodraven.js`, `tristram.js`, `countess.js`, `andariel.js`
- `libs/SoloLeveling/Functions/Globals.js` lines 214 to 260 and `Functions/PatherOverrides.js` lines 30 to 142
- `libs/SoloLeveling/Builds/Sorceress.Start.js` and `config/Sorceress.SoloLeveling.js` (attack by level, belt, `TownHP`, `QuitHP`)
- `libs/SoloLeveling/Tools/ToolsThread.js` lines 680 to 790 and `Tools/TownChicken.js`
- Kolbot `libs/common/Pather.js` (`getWP`, `useWaypoint`) and `Town.js` (potion buying), because SoloLeveling calls them (S).

## 3. Their rule against ours, per level band

Ours: `internal/plandata/levelplan-normal.json` sorceress slices (`active` is false for the Sorceress row, so the live Sorceress plan is the shipped `progression-normal.json` and `farmband.json` caster bands; V read this session: `levelplan-normal.json` Sorceress `active=false`, `farmband.json` bands below), the road guard (`docs/probes/road-guard-catacombs-2026-12-11.md`), and `actgates.json` (Andariel caster 18, 6 potions, torso).

| clvl | SoloLeveling (V, via docs) | Ours (V) | Measured effect on us |
|---|---|---|---|
| 1 to 4 | Den at clvl 1, then Blood Raven, no floor | Blood Moor to clvl 4, Den only from clvl 5 (`campaign.denMinLevelCaster`) | none measured as a stall |
| 5 to 8 | script list only; no field farming | Cold Plains 5 to 8, Cave 1 6 to 9 (farmband) | none |
| 8 to 12 | Tristram while clvl < 15, Countess clears every floor while clvl < 15 | Stony Field 8 to 12, then Tamoe/Marsh/Dark Wood 9 to 13 (farmband); Blood Raven at clvl 9; Countess and Malus as optional quest chunks | quest roads (Countess, Malus) are 45 percent of XP (V, levers doc 2.4) |
| 13 to 14 | same two scripts, last clvl they run | caster Catacombs band 13 to 21 in `farmband.json`; lean loop and poverty rules (`admission.json`) | the stall: 575 Blood Moor minutes at 5.8 XP/min in one seed (V, levers doc section 4 item 2) |
| 15 to 17 | no Act 1 XP script runs; Andariel is next; then Act 2 | road guard `route=N healing potions < M`, M 3 then 5 from clvl 16; Catacombs/Tamoe closed 59 percent of minutes at 37 XP/min vs 77 open (V, levers doc point 3) | the stall: median 1 to 2 potions, 20 to 30 gold |
| 18 | Andariel has been fought since the quest bit opened | Andariel only at clvl 18 + 6 potions + torso | 0 of 6 recert heroes reached an attempt (V, levers doc section 4 item 8) |
| 18 to 24 | Tombs under 24, Travincal under 24 (Act 2 and 3) | Act 2 fields after Andariel (`rocky_dry_hills`...) | n/a (not reached) |

## 4. Verdict on the stalls: construction or luck

| Stall we measured | Does their route avoid it? | By what |
|---|---|---|
| Potion-floor closures (59 percent closed minutes) | Yes, there is no floor | construction: no kit gate exists; they restock when the belt has no HP potion at all (V) |
| Gold root (median 20 to 30 gold at the pick) | Not solved; softened | construction: low-gold pickit takes sellables (V, deep read 2.3); the rest is U (no gold data) |
| Barracks chickens (196 of 294 road chickens) | Not visited by a script at all in the list (no Barracks script) | construction for Barracks (S: no jail or barracks script in the Act 1 list, V list); but Andariel's route still crosses the Cloister to Catacombs (S: the quest needs Catacombs 4) |
| Unreached waypoints (160 reachability refusals) | Unknown | U (section 2.3 item 3): the refusal is OUR rule (`N hops and no activated waypoint`), they have no such rule in any doc |
| Blood Moor lean loop (starvation) | Yes | construction: no lean rule, no farm loop; the clock moves by script |
| clvl 13 to 18 XP gap (13k to 122k XP) | Yes, as a non-problem | construction: they never need clvl 18 before Andariel |

The honest cost of that absence (V, builds test): the same table + build played on their approach is a hero that fights Andariel under-leveled and dies; our arena: their Sorceress Start 0 of 8 at clvl 18 vs ours 8 of 8, and the Paladin and Necromancer arms were a floor (V section 4). A death is cheap for them (softcore retry, V deep read 2.2) and not for a hero the owner wants to keep (V, same line).

### 4.1 Which of our tuning levers become unnecessary if the route is data

Lever ids are from `docs/process/progression-levers-2026-12-11.md`. "If adopted" means: our plan rows say den, Blood Raven, Tristram under 15, Countess under 15, Andariel at a low gate, then Act 2 (S: this is the `andy11` shape, not their code).

| Lever | Unnecessary? | Why |
|---|---|---|
| L1 Akara heal for mana | No | gold economics of the potion spend is route-independent (S) |
| L2 potion policy A (fewer heal-only trips) | No | same; they have an easier trigger, not a different economy (U) |
| L3 road potion floor | Mostly yes | if the road kit guard is removed or applied only for the Andariel walk, there is nothing to relax; but the guard exists after 3 deaths of one hero (V, road-guard doc section 2), so removing it is a safety decision, not a tuning one |
| L4 waypoint activation | No | Andariel still needs Catacombs reachability (S) |
| L5 Barracks handling | No | the walk to Catacombs 4 still crosses the Barracks road (S) |
| L6 Tamoe/Pit row | Yes | Tamoe is not in their list (V); the row is only a clvl 14 to 16 filler |
| L7 Catacombs 1 to 3 farm | Yes | it is a farm for clvl 13 to 18; their route does not farm there (V list) |
| L8 lean thresholds | Yes | no lean loop to tune |
| L11 window, L12 gate | L12 is the decision itself | adopting their order = lowering the Andariel gate (owner decision 2026-12-04, V levers doc) |

## 5. Cost, risk and the 0.1.8 Andariel rows

- Effort (S, my estimate): a new `levelplan` or `farmband` slice set for the Sorceress with the five scripts is small data work (about a day of data plus tests against two builds, AGENTS.md build flexibility), but it has no evidence behind it: our SoloLeveling-derived XP numbers do not exist and the Act 1 rows are keyed on our own XP table.
- Hash: any change to `farmband.json`, `levelplan-normal.json`, `admission.json` or `actgates.json` moves the config hash `bfaf8094fdc6` (V, `release/gates.json`; levers doc section 2.8). G1 evidence binds to the cut commit and config hash (V, levers doc section 2.9), so a route change after G1 rows exist voids them. Not a 0.1.8 change.
- 0.1.8 Andariel rows: G1 needs 8 of 10 seeds per class on the shipping engine (V, `release/gates.json`). A lower gate raises the early Andariel attempts and the death count in those rows; the clvl 18 gate is "never for a measured run" (V, levers doc L12). The `andy11` arm answers it as a separate Earned run, label Unverified for G1 until the judge says otherwise (V, levers doc L12).
- Risk of copying their order: heroes die at Andariel with no kit (V, builds test); the owner's rule keeps heroes alive (V, deep read 2.2).
- Prior-art rule: only ideas travel. The idea worth a card is the shape "Tristram and Countess as XP scripts with a clvl 15 stop rule" (V gates A8, A9), which we already have as quest chunks.

## 6. Recommendation (one step) and what to pause

Next step for the owner: approve ONE read-only research card, "slact1b: read SoloLeveling den, bloodraven, tristram, countess, andariel and the Kolbot Pather waypoint code, report XP-shaped rules for clvl 5 to 18 and the waypoint behavior" (files in section 2.3, public repo, read-only, no copying, about half a day, Sonnet). It closes the four U items above and costs no run, no hash change.

Meanwhile (all brief-stated, U for the live state): nothing in flight is tuning Act 1 tonight except merged bug fixes (`roamloop`, `leanloop`, `w-tapskip`, `w-brcount`); the 0.1.9 held patches are not running. PAUSE new Act 1 lever cards L3, L6, L7, L8 (they presume the clvl 18 gate stands) until the `andy11` arm reads out; KEEP L1 and L2 (gold, route-independent) and the research card for L5. Do not lower the gate for measured runs (V, levers doc L12).

## 7. Open questions

- Does their hero reach Andariel with a clvl in the 11 to 14 range in practice? No data in our repo (U). SoloPlay refuses Andariel below clvl 11 and aborts below 12 in-script (V, SoloPlay gates doc A13, A14), which is the nearest documented value and still well under our 18.
- Is "retry until it works" acceptable as an unattended policy for the owner's heroes? Owner decision (2026-12-04 gate says no, V).
- A doc fix proposal for others: `docs/process/progression-levers-2026-12-11.md` does not mention that SoloLeveling has no Act 1 level gate for Andariel; a one-line cross-reference to this doc would close the owner's recurring question.
