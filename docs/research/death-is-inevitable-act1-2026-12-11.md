# Death is inevitable: pricing our Act 1 death-avoidance rules against SoloLeveling (2026-12-11)

> status: research, docs only (card deathprice, task 71907; the brief asked for id 72600, `new_task.py` allocated the next free id). No Go, no game, no run, nothing built. Classic 1.14d Normal softcore, Sorceress `sololeveling_sorceress_leveling`; nothing here is D2R. Hardcore is a separate system with its own variables and is out of scope.
>
> Prior-art rule (owner 2026-12-05): SoloLeveling is a public GPL-3.0 repo studied read-only for IDEAS; nothing is copied. Everything below is paraphrase; no table or code is reproduced.
>
> Tags: V = read this session (SoloLeveling source at commit `e938a70` cloned shallow and read as data, paths below are relative to `libs/` of that clone; our repo files read in the worktree); S = derived by me from V numbers, method stated; U = unverified or from memory. "G1 row" and "hash" follow `docs/process/progression-levers-2026-12-11.md` (LEV).

## 0. Verdict first

1. **SoloLeveling does not avoid death in Act 1; it prices it at one new game.** Its softcore chicken is at 10 percent life, there is no potion-count gate on any road, no level gate before Andariel, and the script list restarts from the top in every game (V, section 1). Our Act 1 stalls are all machinery SoloLeveling does not have.
2. **Measured, our avoidance rules cost hundreds of minutes per seed and avoided a number of deaths nobody can show.** Potion-floor closures cost about 315 virtual minutes per seed; the lean loop about 530; the clvl 18 gate about 1,700 minutes of delay to the first Andariel attempt (S, section 3). A death costs us about 40 seconds of game time on the logs we have, no XP in Normal, and a small gold toll at our purse sizes (V, section 2.1). To break even the potion floor would have to avoid 30 to 300 deaths per seed; the whole 5-seed run had 12 road deaths at clvl 14+, none from the farm picker (V, `docs/probes/road-guard-catacombs-2026-12-11.md` section 5).
3. **Proposal (owner decides, nothing changed):** remove the Andariel-kit switch from the road gate and the lean loop above clvl 13; soften the potion floor, the retry spacing and the repeat-site escalation to bounded costs; keep chicken, in-fight drink rules, the Den and Blood Raven floors and the Barracks floor (they cost almost nothing). Section 3 has the table, section 4 the smallest experiment (the existing andy11 arm plus knob-only softenings, no default change, no hash change).
4. Honest limit: the cost side is measured, the benefit side (deaths avoided) is a counterfactual nobody measured. The doc says so per row. Where the avoided number is U, the break-even column is the argument.

## 1. What SoloLeveling does at each decision (V, source read this session)

### 1.1 The order and the per-game loop

- Act 1 scripts, in order: den, bloodraven, tristram, countess, pits, andariel, cows; Act 2 follows in the same list (V, `SoloLeveling/Functions/Globals.js:15-21`, smith is commented out). The main file runs the list once per game, skipping a script whose test is false, and tries a failing script up to five times (V, `bots/SoloLeveling.js:37-80`).
- There is no persistent plan across games except the quest bits: every new game re-evaluates every test from the top. A death, a chicken or a failure therefore costs "restart the list", not a special state (S from the structure above; the death handling itself is in 1.5).

### 1.2 The leveling logic for clvl 5 to 18 is a by-product of two tests (V, `Globals.js:228-247`, `ProtoTypesOverrides.js:811-821`)

| script | runs when | consequence |
|---|---|---|
| den | the Den quest bit is not set; no level test | runs at clvl 1 |
| bloodraven | Normal and the bit not set | no level test |
| tristram | Normal and clvl under 15 | repeated every game until clvl 15 |
| countess | Normal: the rune target is not met, or gold plus stash under 10,000 (the "low gold" property) | repeated every game while poor |
| andariel | quest bit not set (Normal) | no level, kit or life test |

So a Sorceress in Normal runs Tristram while under clvl 15 and the Countess while under 10k gold (poor for the whole of Act 1), then Andariel, in the same game, every game, until the bit is set. There is no area-by-clvl table (V, confirms the earlier read `docs/research/sololeveling-act1-vs-ours-2026-12-11.md` section 0).
- Tristram: waypoint walk (Dark Wood tree for the scroll when Cain is not yet rescued), the Stones, then the portal; it ends with a clear of 14 fixed spots in Tristram (V, `Scripts/tristram.js:19-90`). The portal wait loop has no give-up (V, line 66-68).
- Countess: below clvl 15 it clears every floor of her dungeon (floors 20 to 25 of the area list), from 15 on only walks through to her (V, `Scripts/countess.js:152-162`). Any failure is caught and the game goes on (line 166-168).
- Our inversion (S): their Countess is an XP script for clvl under 15; our Countess-dungeon floor opens at clvl 15 (`route.towerMinLevel`, `docs/knobs.md:487`) and the Countess windows were the best XP bucket of the 12-11 recert (135,856 XP in seed 6112, V `docs/probes/recert-time-budget-2026-12-11.md` section 1d).

### 1.3 Andariel (V, `Scripts/andariel.js:1-55`)

- It first does the town chores, then takes the Catacombs Level 2 waypoint, finds the stairs, and walks a fixed path to her. There is no level, life, potion-count or merc check before the attempt.
- The only kit rule: if poison resistance is under the cap it buys antidotes and returns (V, line 105-110).
- The kill is wrapped in a catch; a failure to kill is logged, nothing more (V, 120-126). If the quest bit is still unset afterwards it tries to change act (line 128-130), which needs the quest, so the game ends and the next game runs the list again (S: the act change cannot succeed without the bit; U not tested).
- So "a failed Andariel is a retry" is literal: no counter, no spacing, no extra gate. Ours: `autoRetry` levels 2, max 3 on the board (`data/questboard/act1.json:484-487`; `internal/questboard/def.go:169-176`: the next try needs a changed state such as 2 more levels or a filled body slot, and after 3 the quest is left to the player).

### 1.4 Waypoints and give-up rules (V)

- A script asks "is waypoint N known"; if not it walks to find it and clicks it (`Functions/PatherOverrides.js:96-130`; the walking helper itself is in Kolbot's common library, not in this repo: U). Waypoints are collected on demand per script, not planned. There is no "N hops from an active waypoint" refusal anywhere in the files I read (V by absence in the five scripts and `PatherOverrides.js`).
- Skip rules that exist: leave the Den when Corpsefire cannot be hurt (`PatherOverrides.js:46-58`, V). Everything else is try/catch and move on.

### 1.5 Death, chicken, potions, town trips (V)

- Chicken: a tool thread leaves the game when life is at or under the chicken line (V, `Tools/ToolsThread.js:698-707`). Sorceress config: chicken 10 percent softcore, 60 hardcore; no mana chicken, no merc chicken (V, `config/Sorceress.SoloLeveling.js:98-100`). Our `combat.chickenPct` is 25 (`docs/knobs.md:86`).
- Drink lines: life potion at 75 percent softcore (90 hardcore), rejuvenation at 50 (65), mana at 65 (V, same file:105-108).
- Town trip: a second thread opens a town portal when life drops under 35 percent (softcore, only with a tome), on the town-check rule "no healing potion in the belt, more than 500 gold, clvl above 2" and at the two respec levels (V, `config:101`, `Tools/TownChicken.js:102-110`, `Functions/MiscOverrides.js:296-345`). No count floor, no road rule, no level band.
- Belt: 4 columns (1 life, 2 mana, 1 rejuvenation); refill when a column is short; no pack buffer (V, `config:110-120`).
- After a death: the game ends (a chicken quits the game the same way). The next game starts with one-time maintenance that first picks up the corpse, then clears the belt (V, `default.dbj:227-231`; the corpse routine is Kolbot's town library, not in this repo: U for its retry rules). The harness logs a death when XP went down between games (V, `default.dbj:175-180`), which is also a hint that a softcore death costs XP in their setting; ours is 0 in Normal (V, section 2.1). A minimum game length stalls short games in town (300 to 400 seconds, `D2BotSoloLevelingEntry.dbj:2`, `config:64`), the only "wait" in the whole design.
- No "do not attempt until" gate exists in the Act 1 files I read, other than the quest-bit and clvl-under-15 tests above (V).

### 1.6 What I could not read (U)

- Kolbot's common library (`Town.getCorpse`, `Pather.getWP`, `Town.buyPotions`) is not in the SoloLeveling repo; I did not clone Kolbot (quiet-machine rule, one repo). Corpse retry counts and the walking helper are U. The earlier register `docs/research/priorart/corpse-retrieval-prior-art-2026-12-07.md` covers the corpse pick-up as a second-hand read.
- How many deaths a SoloLeveling Sorceress takes to reach Andariel is not in any log I have (U). Their own Start build killed Andariel 0 of 8 at clvl 18 in our arena (V, `docs/probes/sololeveling-builds-test-2026-12-05.md` section 4, runner judged): their approach is a different build plus a retry loop, not our hero.

## 2. What a death costs us

### 2.1 Cost of one softcore Normal death (V unless marked)

| item | cost | source |
|---|---|---|
| XP | none in Normal (Nightmare 5 percent, Hell 10 percent of the span) | `docs/difficulty.md:21`; our logs agree: no xp drop across 17 Normal deaths (`docs/plan/death-data.md` section 5; `docs/floormeasure.md:279`) |
| gold | min(clvl, 20) percent of purse plus stash, floor clvl x 500, taken from the purse; at 20 to 30 gold the toll is nil | `docs/d2d-fidelity.md:232` (120/120 matched); purse median 20 to 30 at the closed picks (road-guard doc 3.3) |
| time, death to back in the field | median about 40 s, max 133 s except one stuck case of 11+ min (older attempts a8 to a12, October engine) | `docs/plan/death-data.md` section 4 (V timestamps; engine is old, U for today) |
| corpse and gear | body holds worn items; all 5 earlier corpse runs failed. Today the corpse run tries up to 3 times (`bot.corpseRetries`), then a fresh game moves the corpse to town | `docs/plan/death-data.md:92`; `docs/knobs.md:304` |
| gear value at risk | corpseValue 80 to 296 gold estimated in the older attempts (clvl 9 to 12) | `docs/plan/death-data.md` section 4 table (estimate; clvl 14+ value U) |
| spiral and ban side effects | 4th death in an area bans it 20 min; repeat site bans 30 min, escalating | `docs/knobs.md:320-326` (V); the minutes lost to bans are U (not counted in any log I read) |
| exits (chicken), the cheap cousin | 450 exits cost 18 wall minutes of 510 (3.5 percent); the lost road progress is U | `recert-time-budget` section 1c |

S, my method: take 1 minute (40 s plus slack) as the central cost of a death, 10 minutes as a pessimistic one that includes rebuilding a naked hero's kit. The break-even column below divides a rule's minutes by these.

### 2.2 Death counts we have (V)

- 5 Sorceress seeds, 8.5 h windows, clvl 14+: 10 Barracks and 2 Tamoe deaths, all during quest-chunk walks, none from the farm picker; at least 9 of them with 2 to 4 healing potions in the belt, i.e. the kit floor was met or nearly met (road-guard doc section 5).
- Seed 6112 of the recert: 1 hero death in the whole run, 284 chicken exits, 21 merc deaths (`recert-time-budget` section 1c).
- Earlier Soaky death spirals (a1, a11, a12) were gold-poor heroes walking the Monastery road repeatedly within minutes (`docs/plan/death-data.md` section 7): that is a repeat-site problem, which the repeat-site ban already covers, not a clvl 14+ potion-count problem.

## 3. Our death-avoidance rules, priced

Columns: minutes lost (S unless V), deaths avoided (what the logs can show), break-even deaths at 1 and at 10 minutes per death (rule minutes divided by cost of a death), file:line, knob. "per seed" means one 8.5 h recert window (about 2,500 virtual minutes at about 4.9x).

| # | rule | file:line and knob | minutes cost | deaths avoided (logs) | break-even deaths per seed (1 / 10 min each) |
|---|---|---|---|---|---|
| R1 | Potion-floor pick closure: the road and Tamoe (areas 7, 26-37) are excluded when the hero holds fewer healing potions than the floor (3 at clvl 10-15, 5 at 16-17) | `internal/bot/routeguard.go:342-346`; floors `internal/task/route.go:202` (constant, "U: judgment"); no knob except `route.kitRelaxMin` | V: 3,033 leveling minutes closed on potions in 5 seeds (59 percent of clvl 14+ leveling) at 37 XP/min against 77 open. S: 607 minutes per seed x (1 - 37/77) = about 315 minutes of lost XP production per seed | None attributable: all 12 road deaths were quest-board walks, not picker picks (V). Counterfactual (a looser floor lets the picker walk the road) U | 315 / 32 |
| R2 | Andariel kit profile on the road gate two levels early (floor jumps 3 to 5 at clvl 16) | `internal/bot/routeguard.go:568-576` (`andarielKitOn`), `internal/bot/actgate.go:163`; knob via `quests.andarielGateLevel` shifts it | V: 309 of 629 floor-naming picker lines (49 percent) are at clvl 16-17 where the floor is 5. S: part of R1's minutes, not additive | None shown; the 9 autopsies had 2 to 4 potions | included in R1 |
| R3 | Lean loop: with no town portal and under 4 healing potions the hero stays in Blood Moor; the poverty and kitFloor rows | `internal/bot/povertyfarm.go:99-112` (`leanHero`), `internal/bot/leveling.go:232-252`; `admission.json:30-34` (`noPortalLean.potionsBelow` 4, `kitFloor` 4, `poverty.noPotionGap` 3), all "single incident: needs seed set" | V: seed 6112 spent 575 minutes at clvl 13+ in Blood Moor at 5.8 XP/min (3,349 XP) against 80 to 140 XP/min elsewhere. S: about 530 minutes of lost production, about 21 percent of the run. `leanloop` (merged, S through LEV) already relaxes the clvl 13+ part, not yet measured on a full night | None. The incident behind it (a clvl 8-12 hero, 3 potions, 14 gold, 106 refusals) was a deadlock of the rule, not a death (V road-guard doc 2) | 530 / 53 |
| R4 | clvl 18 gate before Andariel (caster) | `internal/plandata/actgates.json` sorceress `level` 18, `levelMerc` 18; knob `quests.andarielGateLevel` (0 = data row, dark, review 2026-12-12); owner decision 2026-12-04 | V: 0 of 6 recert heroes reached an attempt (LEV section 4 item 8). S: the best case without Blood Moor is clvl 18 at about 2,090 virtual minutes, clvl 13 at about 375 (V, `recert-time-budget` section 4), so the gate delays the first attempt by about 1,700 minutes in the best case; the delay is not idle time (the hero levels, 31 to 32 XP/min at clvl 17 in the fields) | The only measurements are arena (CHEATED setup, mechanics only): Sorceress clean kills 3 of 3 at clvl 18, 20, 22 and 2 of 3 at 16 (`actgates.json` tags; `docs/research/act1-leveling-curve-2026-12-04.md`). At clvl 11 to 12: no measurement (U) | 1,700 / 170 (but see 4.1: the minutes are not all lost) |
| R5 | Retry spacing: after a failed Andariel the next try waits for a changed state (2 levels, a filled body slot, a revived merc), 3 tries in all | `data/questboard/act1.json:484-487`; `internal/questboard/def.go:169-176` | U: no run reached a second try; two levels at clvl 14 to 17 and 31 XP/min is on the order of 1,000+ minutes (S, rough; the exact XP per level is in `internal/telemetry/exp.go`, not re-read) | The point is to stop a death loop; the loop's own cost is about 1 to 10 minutes per death | n/a |
| R6 | Chicken at 25 percent life (Normal) | `internal/env/tuning_combat.go:128`; `combat.chickenPct` 25, range 10..45 (`docs/knobs.md:86`) | V: 450 exits cost 18 wall minutes of 510 (3.5 percent). S: the lost walk progress is not counted (U) | Unknown. 284 chicken exits against 1 hero death in seed 6112 is consistent with the rule working or with it over-firing (U) | 18 / 2 |
| R7 | Crowd retreat, drink lines, merc watch | `combat.drinkLifePct` 55, `combat.crowdAbandonN` 15 (`docs/knobs.md:80,94`); `resource.retreatBelt` 0 (off) | No stall: these act inside a fight, they do not wait | U | n/a |
| R8 | Countess dungeon floor: clvl 15 (no merc) plus max life plus kit | `route.towerMinLevel` 15, `route.towerMinLife` (`docs/knobs.md:487`) | V: her dungeon is the best bucket in the run (Cellar 1-2 at 340 to 800 XP/min, small n; Countess windows 135,856 XP in seed 6112). S: any minutes it keeps the hero out below clvl 15 are lost at that rate, but the quest board's own gates run the walk anyway (the picker is "closed", the tapper walks) | Unknown; SoloLeveling clears every floor of her dungeon below clvl 15 on purpose (V, 1.2) | U |
| R9 | Barracks floor and Monastery road floors | `route.barracksMinLevelCaster` 11 (`docs/knobs.md:494`), `route.monasteryMinLevel` 10 | None at clvl 14+: never the reason a pick was closed there (V road-guard doc 3.1: "`level` and `barracks` never appear at clvl >= 14") | 10 Barracks deaths at clvl 14+ happened with the floor met: this rule did not prevent them and costs nothing | 0 |
| R10 | Barracks "avoidance" by chicken: the walk leaves the road at low life | `combat.chickenPct`, `combat.crowdAbandonQuestN` 40 (`docs/knobs.md:112`) | 196 of 294 road chickens at the Barracks (V `docs/probes/act1-waypoints-reachability-2026-12-11.md`, via LEV 2.6) | 10 deaths still occurred; per-arrival death rate at most 1.8 per 100 arrivals (road-guard doc 5, upper bound) | n/a |
| R11 | Spiral ban (4 deaths in an area in 15 min bans it 20 min), repeat-site ban (30 min, escalating 4x then 12x, cap 6 h), stale-pack ban | `docs/knobs.md:320-326, 346`; code `internal/bot/deathrule.go` | U for minutes: no log sums ban waits; `idleBreak` caps one wait at 60 s (V, `docs/deathspiral.md:84`). The escalation to up to 6 hours is the only unbounded term (S) | The a1, a11, a12 spirals (V `docs/plan/death-data.md` section 6): 3 deaths in 5 to 22 minutes | U |
| R12 | Den floor clvl 5 (casters), Blood Raven floor clvl 9 | `campaign.denMinLevelCaster` 5, `boss.brCasterLevel` 9 (`docs/knobs.md:420,463`) | Small: Blood Moor to clvl 4 is the first minutes of a run (no stall in any log I read) | SME: a clvl 1 to 4 caster dies in the Den, below 8 Blood Raven is a death trap (S, knob text) | small |
| R13 | Town trip on a thin belt, the heal-only portal trips, mana buying | `docs/process/potion-spend-policy-proposal-2026-12-11.md` (branch potionpol, via LEV L1, L2) | S via LEV: 1,438 of 3,373 visits are heal-only; 42 percent of visits end under 100 gold; the closure R1 is fed by this gold drain | The resume line exists because of chicken and death chains (LEV L2) | U |

Reading the table (S):
- R1, R2 and R3 are one mechanism seen three ways: a poor hero is held to a small field because a potion count is below a number that no death record backs (`admission.json:2` itself says a floor "changes only with the margin model or a seed set, never one death", V). Together about 850 minutes per seed, about a third of the window.
- The cheap rules (R6, R7, R9, R12) are where SoloLeveling and we agree in spirit: they act inside the fight or are non-binding.
- R4 is the owner's rule (2026-12-04). It is listed because the principle puts it in question, not because I propose to overrule the decision.

## 4. Verdict per rule (PROPOSAL only, no change made)

| rule | verdict | bounded form (for the owner to pick) |
|---|---|---|
| R1 potion-floor closure | soften to a bounded cost | (a) floor 3 after clvl 16 instead of 5 (LEV L3, Go only, hash neutral); or (b) `route.kitRelaxMin` 5 instead of 30 (knob, forgives one potion sooner); or (c) the picker uses the halved leave-floor of an already-walking hero. Bound: at most 3 deaths in an area in 15 minutes before the existing spiral ban (R11) takes over |
| R2 Andariel kit on the road gate | remove from the road gate | the shop still buys the kit; only the road gate stops asking for it (road-guard doc option 1) |
| R3 lean loop above clvl 13 | remove (the Blood Moor confinement); keep the lean rule below clvl 13 | a clvl 13+ hero picks the best open field at or below clvl minus the no-potion gap even without a portal (`recert-time-budget` section 5 item 1); `leanloop` partly does this, read the 12-11 night first |
| R4 clvl 18 gate | owner's rule: question, do not remove yet | run the andy11 arm (section 5); the principle says a lower gate plus retry beats waiting, the evidence at clvl 11 does not exist yet |
| R5 retry spacing | soften | levels 2 to 0 or 1, tries kept at 3; the board stays bounded (max 3) but a death no longer costs 2 levels of waiting. Needs `data/questboard/act1.json` and a hash check (U) |
| R6 chicken 25 percent | keep; test 15 later | cost 3.5 percent of wall; SoloLeveling's 10 is a data point, not a reason |
| R7 in-fight safety | keep | no waiting cost |
| R8 Countess-dungeon floor 15 | soften (test lower) | the best XP bucket; the floor opens at 15 while SoloLeveling clears her dungeon below 15 (V). Needs a Proving Ground row; the 12-11 night's Countess-dungeon numbers are small-n |
| R9 Barracks and road level floors | keep | non-binding at clvl 14+; no cost to keep |
| R10 Barracks chicken-and-reenter | keep, accept deaths | exits are cheap; deaths on the road are "inevitable" by the principle and the logs (10 with the kit met) |
| R11 bans | keep, cap the escalation | `bot.repeatSiteEscalate` 0 or a 1 h cap so no ban exceeds a bounded stall (S) |
| R12 Den and Blood Raven floors | keep | cheap, SME-backed, not a stall in any log |
| R13 gold drain | out of scope here (LEV L1, L2) | it is the root of R1 and R3: fixing gold shrinks both |

### 4.1 Where the argument is weak (do not skip)

- The gate (R4) minutes are not lost minutes: the hero levels while waiting. The comparison that matters is XP per minute at clvl 13 to 17 in the fields (31 to 32 at clvl 17, 5.8 in Blood Moor, V) against what an Act 2 hero earns at the same level (no number in our docs: U; SoloLeveling's own Normal XP bands stop at clvl 24, V gates doc B16 via `sololeveling-act1-vs-ours` section 2.1). If Act 2 pays more per minute than the clvl 13 to 17 fields, the gate is a pure loss; if it pays less (a hero at clvl 11 meets Act 2 monsters of level 18 or more, U), the gate is a rational delay.
- Our hero is not their hero: SoloLeveling relies on gear and a merc at 11 (SoloPlay's line, `docs/research/andy11-arm-2026-12-09.md`). Their Sorceress Start build killed 0 of 8 at clvl 18 in our arena (V). "Retry until it works" with our build and kit may not converge; this is exactly what the arm measures.
- A death in Andariel's lair can cost the gear on the body and one retry's worth of kit (potions, town portal tome charges): the 10-minute pessimistic column covers a naked hero; the gold toll is negligible at our purse sizes (V).
- Hardcore: none of this applies; a death there is the end of the character (memory `d2-hardcore-same-system-own-variables`: same system, own variables).

## 5. The smallest first experiment

### 5.1 What exists, no code needed (V)

- Two arms: `level.fresh-andariel-b-andy11` (Paladin, seeds 3900 to 3903) and `level.fresh-andariel-sorc-b-andy11` (Sorceress, seeds 3904 to 3907), identical to their `-b` controls plus `quests.andarielGateLevel` 11 (`tools/provingground/scenarios/levelfresh.json:2166-2260`; design `docs/research/andy11-arm-2026-12-09.md`; ledger row `data/darklaunch/quests.andarielGateLevel.json`, review 2026-12-12). Not an official row: label Unverified for G1 (LEV L12).
- The design note itself predicts the arm may stall at the road guard before Andariel, because the Barracks and Monastery kit guard and the Countess-dungeon floors are not lowered (V, `andy11-arm-2026-12-09.md` "What the other floors do"). So on its own the arm tests R4 with R1 and R2 still on: it would show whether the kit rules, not the level, are the limiter.

### 5.2 Proposed smallest experiment (owner to approve; not run, not built)

1. **Arm A:** `level.fresh-andariel-sorc-b-andy11` as it stands (Sorceress seeds 3904 to 3907). It answers R4 and shows whether R1 and R2 stall it.
2. **Arm B:** the same row plus ONE softened rule, knobs only (no code, no data file): `route.kitRelaxMin` 5 (R1, forgives a potion after 5 game minutes instead of 30) and `route.roadFloorsOff` 1 (the level and max-life floors of the road rows off, the kit still asked; an existing paired-run treatment, `docs/knobs.md:504`). Reading Arm B against Arm A isolates what the potion rule costs inside the same Andariel attempt, with the existing deaths-per-run and minutes-to-attempt metrics. Seeds: the same four, a different arm id, registered before any run (AGENTS.md seed rule; U which block).
3. **Read** (the metrics in `andy11-arm-2026-12-09.md`): virtual minutes to the first attempt and to the kill, deaths and chickens before the kill, attempts used, `death autopsy` lines with the step (picker vs quest board), minutes spent in "closed on potions" state. Pass line for the principle (S, my proposal): time to first Andariel attempt falls by at least 500 virtual minutes against the control row, deaths per seed rise by no more than the break-even in section 3 (about 3 to 30 at 10 minutes to 1 minute; in practice any rise under 3 deaths per seed), and at least 2 of 4 seeds kill. 4 seeds give a direction only; a difference under about 2 seeds is noise (design note, U).
4. Wall cost (U, from the existing rows' budgets): 600 wall minutes per row; Arm A at 4 seeds is about 10 wall hours serially and heavy on the lab; schedule by the owner after the 00:00 overnight run, one slot at a time.

### 5.3 The 0.1.8 Andariel G1 rows and the hash

- G1 is "Andariel kill, 8 of 10 seeds per class, shipping engine", bound to the cut commit and the config hash `bfaf8094fdc6` (V, `release/gates.json`; LEV 2.9).
- Arms A and B change knobs in a scenario row only. The shipping defaults are untouched, so the hash of the shipped config stays `bfaf8094fdc6` (S: a scenario knob is a run-time override; whether an override alters the hash `effcfg` prints is an open question in LEV section 5, U). They are diagnostics, not G1 rows.
- Any adoption changes the shipped config and moves the hash: `actgates.json` (R4), `admission.json` (R3), `data/questboard/act1.json` (R5, hash membership U) or a new knob default. G1 rows already earned under the old hash would then not count for the new cut (V, LEV 2.9). Go-only changes with no knob row (R1 option a, R2) keep the hash (V, LEV 2.8) but change the engine commit, so G1 rows bind to the new cut anyway: any of these must land before the 0.1.8 G1 attempts or after them, never between (S).
- No claim here about which version is current: `release/gates.json` names `soaked_version` 0.1.6 (V); the state of the 0.1.8 rows is U (not read; the brief names them).

## 6. Open questions for the owner

1. Is "a failed Andariel is a retry, bounded by 3 tries" acceptable as the unattended policy for softcore Normal (R4, R5)? The 2026-12-04 decision says no (V, LEV L12); the principle of 2026-12-11 says yes. Arm A answers it with data.
2. Should the potion floor numbers (3, 5) stay constants in `route.go` or become data with an evidence row (R1)? They are "U: judgment" today.
3. Does an Act 2 hero at clvl 11 to 13 earn more per minute than a clvl 13 to 17 field hero? Nothing in our docs measures it (section 4.1).
4. For the registry: this research should be linked from `docs/research/priorart/REGISTER.md` as a read of SoloLeveling's Act 1 scripts (not my file to edit).

## 7. Leak check and sources

- No SoloLeveling code or table is reproduced; paraphrase and facts only (script order, "when it attempts X", config values as numbers). No names, hosts or home paths of the owner appear here.
- Sources read in our repo: `docs/probes/road-guard-catacombs-2026-12-11.md`, `docs/process/progression-levers-2026-12-11.md`, `docs/probes/recert-time-budget-2026-12-11.md`, `docs/plan/death-data.md`, `docs/deathspiral.md`, `docs/knobs.md`, `internal/plandata/actgates.json`, `internal/plandata/admission.json`, `data/questboard/act1.json`, `internal/bot/routeguard.go`, `internal/bot/povertyfarm.go`, `internal/bot/leveling.go`, `docs/research/sololeveling-act1-vs-ours-2026-12-11.md` (branch agent/slact1, `1009a41a8`; it names the files to read).
- SoloLeveling source: https://github.com/isid0re/SoloLeveling at `e938a70`, shallow clone read as data under the scratch directory, no code executed.
