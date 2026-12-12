# Recert time budget: where the 510 wall minutes went (Sorceress seed 6112), 2026-12-11

> status: current, docs only (card timebudget). Nothing run, no game, no code change. Tags: V = quoted from a log line, file:line or table I read this session; S = derived by me from V data (method stated); U = unverified. Classic 1.14d. Evidence: the drain folder of seed 6112 (`level.fresh-andariel-sorc-b-recert-6112`: `out/*.bot.log` 951k lines, `*.taps.log`, `*.board.jsonl`, `RUN.txt`), the other five seeds only for end state; the earlier diagnosis `docs/probes/recert-stall-diagnosis-2026-12-11.md` (branch agent/stall2, commit 7b02d61a5). Engine pin `e882f88b`, tree `f2da05a42` (V `RUN.txt`: `tip f2da05a42...`, `engine e882f88b`, `start 2026-12-11T05:00:06Z` = 00:00 EST, `ttl window end, not a try`).

## 0. Answer first

1. V, and it changes the picture: **clvl 18 needs 344,008 XP, not 430,010.** `internal/telemetry/exp.go:8` is indexed by level (`expTable[l]` = total XP to reach level l; comment "levels 0..10" on the first row, so the row `72144, 90180, ..., 344008, 430010, 537513 // 11..20` puts 344,008 at 18 and 430,010 at 19). Live check from the 6112 log: the first `minute` line with `clvl` 17 has `xp` 275,919 (table: 275,207 for 17). The brief and the stall diagnosis both used 430,010 for clvl 18 (that is clvl 19), so the "100k to 200k XP missing, 1300 to 6000 more minutes" claim there is wrong by one level.
2. V: the hero of seed 6112 ended at clvl 17 with 329,416 XP: **14,592 XP (4 percent) short of clvl 18.** 6113: 331,198 (12.8k short). 6110: 291,773 (52k short), 6114: 229,794 (114k), 6115: 221,675 (122k), 6111 was killed early at 200,749 (clvl 15).
3. S: the single biggest avoidable cost is the **poverty/lean loop**: poverty mode was on for 961 of 2496 virtual minutes (38 percent), and 400 of those were spent in Blood Moor at 5.3 XP per minute. Blood Moor at clvl 13 or higher cost 575 minutes (27 percent of the clvl 13+ time) for 3,349 XP, the same XP the run earned in about 25 minutes of its other time.
4. S: with the Blood Moor minutes replaced by the hero's own non-Blood-Moor rate per level, clvl 18 arrives near virtual minute 2,090 (about 425 wall minutes at the observed 4.9x), leaving about 80 wall minutes for the Andariel attempt. As it ran, 6112 would reach clvl 18 near minute 2,680 (about 545 wall minutes): after the 08:30 kill. So the G1 recert as specified is reachable for the better seeds only if the poverty loop is fixed or the window is longer; it is not reachable on the other half of the seeds by horizon alone (section 4).
5. V: the harness does **not** set `tap_try`, and the taps log has zero `try` taps. The "try overrides the readiness hold" path exists in the stand-in tapper but is not armed in this row (section 2).

## 1. Buckets for seed 6112 (question 1)

Method (S): 2,496 `minute` lines (one per virtual minute; `age` 2,554 at the end, 508.5 wall minutes first to last line, so 4.91 virtual minutes per wall minute). Each interval is charged to the `step` and `area` of its first line; XP is the `xp` delta, kills the `kills` delta. The `area` field lags a little after a transition (the diagnosis noted this; "Town" rows with 100+ XP per minute are walks that left town, not town time). Overlapping views, not additive.

### 1a. By what the bot says it is doing (`step`)

| step | vmin | share | XP | XP/min |
|---|---|---|---|---|
| Quest: fighting (Level up to N): the board hold, the bot levels while the quest is "not ready" | 792 | 31.7% | 53,469 | 67.5 |
| Fighting in <area> (farm picker / poverty farm) | 618 | 24.8% | 50,532 | 81.8 |
| Quest: travelling (Go to Tower Cellar / Barracks / Catacombs 4) | 487 | 19.5% | 147,093 | 302.0 |
| Quest: fighting (Kill the Smith) | 153 | 6.1% | 14,164 | 92.6 |
| Chores in town (emergency portal, heal, mana, returning to field) | 152 | 6.1% | 29,208 | 192 |
| Countess, Den, Blood Raven fights, other walks | the rest | about 12% | the rest | |

V for the numbers (computed from the `minute` lines in the six-seed cache; script not committed). Time: the two "level while waiting" slots take 56 percent of the run at 68 to 82 XP/min and yield 31 percent of the XP. The quest roads take 20 percent and yield 45 percent: the walk toward Tower Cellar 1-4 (Countess) and the Barracks is the best XP in the run, not the waste.

### 1b. By area (S, `area` field)

| area | vmin | XP | XP/min | note |
|---|---|---|---|---|
| Blood Moor (2) | 596 | 5,600 | 9.6 | 575 of these minutes at clvl 13+: 3,349 XP, 5.8/min |
| Town (1) | 553 | 66,483 | 117 | lag: arrival and walk-out minutes included |
| Black Marsh (6) | 348 | 29,302 | 99.7 | at clvl 17: 31/min; the band is [9-13] |
| Stony Field (4) | 209 | 27,367 | 135 | clvl 17: 32/min |
| Tower Cellar 1-5 (21-25) | 249 | not summed | 340 at TC1, up to 800 at TC2 (clvl 15-16, small n) | the Countess road |
| Barracks / Outer Cloister (27, 28) | 229 | about 15k | 85 to 170 | the Monastery road |
| Catacombs 1-3 (34-36) | 4 | 0.4k | n/a | the picker chose it ~17 times at clvl 13-17; the hero was inside for 4 minutes |

### 1c. Exits, deaths, load time

- V: `Save and Exit requested` lines: 284 `chicken / leave game`, 130 `savepoint`, 36 `newgame` (450 total, one `new game requested` each for newgame). The 792 lines `left the game to survive` are the same 284 events logged by several layers (combat move failed, nav trace, boss run, quest board), not 792 exits. `restarts` is 36 in the last `minute` line (new games only).
- S, wall cost per exit: minute-line gaps over 20 s after an exit, minus the 9.4 s median: chicken 12.3 wall minutes in total (2.6 s each), savepoint 5.2, newgame 0.7: **18 wall minutes, 3.5 percent of 510**. Load time is not the problem. The virtual `age` advances only about one minute per exit (delta sums 285, 130, 43 for 284, 130, 36 exits).
- S, virtual cost per exit: after an exit the hero stands in town for a mean 1.3 vmin (chicken), 1.0 (savepoint), 0.8 (newgame): 383 + 132 + 30 = 545 vmin with `area` 1 after an exit, 22 percent of the run, but those windows still earn 164 (chicken) to 482 (savepoint) XP per vmin, above the run mean of 132 (329,416 over 2,496), so they are not dead time. The cost of a chicken that I could not measure (U) is the lost progress of the road walk it interrupted.
- V deaths: 1 hero death (02:49:34, Outer Cloister, clvl 13, `death autopsy ... killed by Black Rogue`), 21 `merc: died` lines. Deaths are not the budget.
- Parked/waiting: the tapper skips a parked chunk for 600 virtual seconds after each Stop (`tap.go` `tapParkSkipS`, V taps log `skipped for 600 s`); the bot keeps leveling during the skip, so waiting is the "Level up to N" row above, not idle time.

### 1d. The tapper's quest attempts (S)

Start-to-Stop windows in the taps log (they overlap the step table above): Malus 27 attempts, 749 vmin, 70,373 XP; Countess 18 attempts, 1,057 vmin, 135,856 XP; Andariel 13 attempts, 172 vmin (1 to 29 each), 23,174 XP. All three were tapped as `start` (clvl 11 to 17), never `try`. Together the three chunks hold the hero 79 percent of the run and produce 70 percent of the XP, because the road to them is where the monsters worth killing are. Each ends in `gave up after 3 tries ... left the game to survive` (58 parks), then a 600 s skip and a new Start (V taps log).

**Dominant bucket:** by minutes, the board hold plus the farm picker (56 percent) at 68 to 82 XP/min; inside it, the 575 Blood Moor minutes at clvl 13+ at 5.8 XP/min are the part with no excuse. By XP, the quest road.

## 2. Does the harness override the readiness hold? (question 2)

- V: no `tap_try` key in the recert row. `tools/provingground/scenarios/levelfresh.json` row `level.fresh-andariel-sorc-b-recert`, trigger: `goals reach:30`, five knobs, `driver board-taps`, `tap_quest den_of_evil,sisters_burial_grounds,search_for_cain,forgotten_tower,tools_of_the_trade,sisters_to_the_slaughter`, `build sololeveling_sorceress_leveling`. The only rows with `"tap_try": true` are `official.paladin-andariel-t18-town`, `official.sorceress-andariel-t18-town`, `official.necromancer-andariel-t18-town` (`scenarios/official.json`, the arena rows) and the boss-arena builder (`cmd/d2scenario/bossarena.go:396`). `tools/provingground/andyrecert.sh` sets no tap variable (read in full).
- V: `cmd/d2scenario/tap.go:326` taps a chunk only when its action verb is `start` or `handin`, or `try` when `t.try` (from `tap_try`, `run.go:990`). The board offers `start` only in state Ready with `off.Startable`, and `try` ("Try anyway (risk)", confirm) only in state Available (`internal/questboard/desk_action.go`, `chunkAction`). The taps log of 6112 has no `try` line (`grep -c try` = 0).
- V: so the hero is sent to Malus (clvl 11+), Countess (14+) and Andariel (12+) only when the board itself reports them startable. Early `not startable ... readiness "too_hard" why "not ready: route guard (no merc, clvl 8 < 10)"` lines show the hold working (00:42:28). That Andariel is startable at clvl 12 is the board's own "risky" readiness (diagnosis table), a readiness-table question, not a harness override.
- Time lost to those exits: none attributable to a try override. The exits that follow a Start cost the 18 wall minutes and 545 town-arrival vmin of section 1c, and the Start windows themselves earn 70 percent of the XP. The follow-up agent's reading (the try button overrides the hold) is true of the tapper code and of the three arena rows, not of this recert row.

## 3. What the shipped bot does at the same state (question 3)

The recert hero IS the shipped bot (default config, engine pin); only the quest Starts come from the stand-in tapper. A real player presses Start when the board shows it; the leveling in between is the bot's own.

- V, farm picker at clvl 17 (`farm picker` line 07:41:14): `chose 6` (Black Marsh), `candidates` Blood Moor[1-4], Cold Plains[5-8], Cave 1[6-9], Cave 2[6-9], Stony Field[8-12], Tamoe[9-13], Black Marsh[9-13], Dark Wood[9-13], Catacombs 3/2/1[13-21], Den[2-6]; `guards`: `bossgate=Catacombs Level 4; route=3 healing potions < 5; forgotten=3 healing potions < 5`; `excluded` 7, 8, 20-37. The picker over the whole run chose Black Marsh at clvl 16-17 62 times, Catacombs 1 about 17 times (clvl 13-17), Blood Moor 6 times at clvl 17.
- V, data: `internal/plandata/farmband.json` (caster) has bands up to clvl 13 for the fields (Black Marsh [9-13], Stony Field [8-12]) and a Catacombs 1-3 band [13-21] tagged "about 600 XP/min at clvl 15-20 in the lab logs ... Act 1 pays nothing after 21". At clvl 14 to 17 the only in-band areas are Catacombs, which sit behind the Monastery road, so the fields are used on leave slack (the measured result: Black Marsh 31/min and Stony Field 32/min at clvl 17).
- Highest measured XP/min in this run (S, `area` lagged, small n): Tower Cellar 1-4 at clvl 15-17 (200 to 800/min), the Barracks road (86 to 175/min), Catacombs not measured (4 minutes). Highest in the data the bot uses: Catacombs 600/min (U for this build, from the band note).
- Why not there, V: (a) the Tower Cellar and Barracks are behind the route and tower guards, which close at `healing potions < 5` or `no merc, clvl < 15` (`internal/bot/routeguard.go:334-346`, quoted in the picker `guards` field), and the potion count is poverty-driven; (b) the Catacombs are reached through the Monastery road, where the hero chickens ("exit to Monastery Gate: combat: left the game to survive" in the taps log); only 4 minutes were spent inside after about 17 picks. (The share of the 58 parks caused by the Monastery road was not counted.)
- V, the mechanism behind Blood Moor at clvl 13+: `starveArea` (`internal/bot/leveling.go:232-251`) uses the gold-per-minute poverty farm only `&& r.resInput(s).HasTP`; the log reads `poverty mode: on ... reason "gold 3 below kit cost 190, no town portal"` (02:59-03:02), and `leanHero` (`internal/bot/povertyfarm.go`, "no town portal and fewer healing potions than noPortalLean.potionsBelow: the walk home is its only way out of a field, so it stays within the first field") confines that hero to Blood Moor (monster level 1-4). `admission.json` `noPortalLean.potionsBelow` is 4 with evidence tagged "single incident: needs seed set" (Questy hero at clvl 12, 2026-11-26). A clvl 17 hero with 157 life is held to the field of a clvl 4 hero by a rule written for one clvl 8-12 incident.
- Gold is the cause behind that (diagnosis, S, not re-checked): about 90 percent of the 42 gold per vmin income goes to Minor Healing and Mana potions and Town Portal scrolls (6110: 29k, 28.5k, 30.5k gold), so the hero re-enters poverty every few minutes (45 on/off cycles, 162 wall minutes in poverty mode).

## 4. Is clvl 18 reachable in 00:00-08:30? (question 4)

Corrected target: 344,008 XP (V, section 0).

- As run (S): 6112 had 329,416 XP at the kill (minute 2,496, 508 wall min). The last 600 minutes earned 47.5k (79 XP/min); the remaining 14.6k is about 185 more virtual minutes, so clvl 18 at about minute 2,680, 545 wall minutes at 4.9x (37 minutes past the window). 6113 (3,038 vmin in the window, about 6.0x, 331,198 XP) would reach it near minute 3,220 (about 537 wall minutes). The window ended before either could start an Andariel attempt, which needs the Monastery road, Catacombs 1-4 and a fight.
- Without the Blood Moor loop (S, method: per clvl, XP needed for the next level divided by that level's XP/min excluding minutes with `area` 2 at clvl 13+): clvl 13 starts at minute 375 (113k XP); 13: 169 min at 166/min; 14: 257 at 137; 15: 185 at 238; 16: 423 at 130; 17: 680 at 101; total about **2,090 virtual minutes** (about 427 wall minutes at 4.9x, 348 at 6.0x). That is inside the window with 80 to 160 wall minutes for the Andariel walk and fight. Cross-check, V `docs/probes/g1-recert-meaning-2026-12-10.md` section 3: the old engine's four earned Sorceress kills took 1,931 to 2,402 vmin, which brackets the 2,090.
- Optimistic best-bucket bound (U, very small samples, guards closed in the real run): clvl 15 to 18 (167k XP) at the Tower Cellar 340 XP/min is 490 minutes, so about 1,300 minutes in all. Not a planning number.
- Speed (V logs): 6112 4.91x (2,496 vmin in 508 wall min); the run's early hours are slower (2.9x at 01:37, `virtual 16825 s`), 6113 about 6.0x, 6115 about 4.4x. The 2,400 to 3,100 vmin range of the brief is right for the six seeds.
- Seeds that cannot make it by horizon alone (S): 6110 (52k short, about 700 vmin at 75/min), 6114 (114k, about 1,500), 6115 (122k, about 1,600). Those three have the same poverty loop; their gap is smaller than they look only if the loop is gone (6114 and 6115 also hit Blood Raven `too_weak`, per the diagnosis).
- Verdict: **the G1 recert is reachable as specified, but not by the bot as it ran**. It needs about 2,100 to 2,700 vmin to reach 18 plus the attempt; the observed run reached that level, if ever, after the window for 2 of 6 seeds and never for the other four. The gate is not too strict; the 38 percent of the run spent poor is what moved it out of reach.

## 5. Smallest change that gives a 00:00-08:30 run Andariel attempts (question 5)

Do not lower the clvl 18 gate (`internal/plandata/actgates.json`, owner decision 2026-12-04) and do not use the `quests.andarielGateLevel` knob for a measured run.

1. **Bot code, smallest and the one that matters (S):** stop confining a clvl 13+ hero to Blood Moor in lean mode. `leanHero` / `starveArea` (`internal/bot/povertyfarm.go`, `internal/bot/leveling.go:232-251`) should pick the best XP-per-minute open field at or below clvl minus the no-potion gap even without a portal when the hero is above the level its lean rule was written for (data: `admission.json` `noPortalLean`, `fromLevel`); a row, not a literal (AGENTS.md "builds are data"). Two-build test needed (Sorceress and a martial class). Expected effect (S): up to about 575 vmin back, 80 to 140 XP/min instead of 6. Evidence tag for the rule it relaxes: "single incident: needs seed set", so it needs a death-rate check on the Questy-type seeds. An alternative with less risk (U, not read): buy the Town Portal scroll before potions when gold is under the kit cost (shop order; the 331 scrolls bought in 6110 suggest the bot does buy them, but always at 0 gold left), so the hero is never "no town portal" at clvl 13+.
2. **Harness choice, no code (S):** extend the window or the speed, not the setup. `ANDY_WIN_END` (`andyrecert.sh`, default 08:30) to 10:00 gives +90 wall minutes, about +440 vmin: enough for 6112 and 6113 to reach 18 and start (not necessarily win) an attempt, nothing for the other four. Needs the owner's word (window decision 2026-12-10) and a change to the start-by rule (`ANDY_NEED_SORC` 490). Wall budget 600 and virtual 4000 in the row are not the limit; the window is.
3. **Harness choice that I advise against for G1:** a declared SETUP start (for example clvl 13 with 112,725 XP, 500 gold, potions). It saves at most 375 vmin (15 percent), and G1 counts only Earned kills with writes after start 0 (`andyrecert.py`, `docs/probes/g1-recert-meaning-2026-12-10.md` section 2): a SETUP row reads Verified-from-gate at best and cannot count toward MET. It is a valid separate probe of "can a clvl 18 kitted Sorceress kill Andariel on this engine", not of recert.
4. **Doc fix (not mine to write):** the 430,010 figure and the "1300 to 6000 more minutes" line in `recert-stall-diagnosis-2026-12-11.md` should read 344,008 and "about 190 to 700 for the two nearest seeds". Proposed text for the coordinator; the file is on another branch.
5. **Not worth doing:** more tapper retry caps (`tapRetryMax` 8, `tap.go:51`) or the 6-failure give-up: the quest windows are 70 percent of the XP, and the exits cost 3.5 percent of the wall time.

## 6. Confidence and dead ends

- V: the per-run totals, the bucket tables, the exit counts and the tap windows come from one seed (6112); other seeds only for the end state (clvl, XP). The poverty share (38 percent) is from that seed; the diagnosis reports `poverty mode: on` 38 to 59 times per seed, so the pattern is shared, the exact share is not measured on the others (U).
- U: all XP/min by area are averages over lagged `area` values; small-n rows (Tower Cellar 2, Underground Passage) are marked as small.
- U: whether the Blood Moor confinement is the `leanHero` rule or the `starveStep` fallback at every moment (the log line `poverty mode: farming` gives area 2 at 02:48:47 with `no town portal`, which matches `leanHero`, but I did not trace each Blood Moor minute).
- Dead end: the load/restart cost looked like the likely sink in the brief; it is 3.5 percent of the wall time.
- Not checked: whether Akara sells Light potions at clvl 15+ (the diagnosis' open question); the shop reader lists Minor only.
