# w-tapskip: does it cost XP? Sign, size and the morning read (2026-12-11)

> status: current, docs only (card tapsign, task 65220; the brief said 66800, `new_task.py` allocated the next free id). Nothing run, no game, no machine, no log opened by me: the night logs (seeds 6110 to 6115, engine pin `e882f88b`) live on the worker host and are read here only through the two probes that quote them. Classic 1.14d Normal. Tags: V = read this session in the named file, commit or git object, or a number quoted from a probe that itself tags it V (source named); S = derived by me from V numbers, method stated; ESTIMATE = my model on V inputs; U = unverified.

Sources: DIFF = `git show 6223c05b7` (cmd/d2scenario/tap.go, task card 50900); STALL = `docs/probes/recert-stall-diagnosis-2026-12-11.md` (agent/stall2 7b02d61a5); TB = `docs/probes/recert-time-budget-2026-12-11.md` (agent/timebudget 862c3cfe6); WP = `docs/probes/act1-waypoints-reachability-2026-12-11.md` (commit 31c828797); LEV = `docs/process/progression-levers-2026-12-11.md` (agent/levers 36c93fa15); ROAD = `docs/probes/road-guard-catacombs-2026-12-11.md` (cited through LEV).

## 0. Answer first

1. **V: tapskip is harness only.** The commit touches `cmd/d2scenario/tap.go`, `tap_test.go` and its task card, nothing under `internal/` (DIFF stat: 3 files). It changes the scenario stand-in for the player, not the bot a real player runs. A real player's bot is unchanged: that player decides which quests to press Start on. What changes is what a recert or soak row measures.
2. **V: the night under study did not contain tapskip.** Recert tip `f2da05a42` (21:53 EST 12-10, TB `RUN.txt`); `git merge-base --is-ancestor 6223c05b7 f2da05a42` says not contained; the merge of tapskip is `93408ca9e` at 22:00 EST. This settles STALL's open point (STALL item 71, "UNVERIFIED") and means last night's numbers are the "tapskip off" arm, tonight's the "on" arm.
3. **S: the sign is negative for the harness hero.** Both probes are V on their own counts; they do not actually conflict on facts, only on the unmeasured counterfactual. STALL's "+30 to +40 percent XP" is tagged UNVERIFIED by STALL and assumes the quest road minutes are dead time. TB's per-window numbers (section 2) show the Malus and Countess windows paid 94 and 128 XP per virtual minute against 68 to 82 for the minutes that would replace them, so removing them lowers XP unless the replacement field earns more than about 128. ESTIMATE: tapskip costs the harness hero about 15 to 40 percent of its XP over the 510 minute window (section 4), enough to turn a 14k-short seed into a 60k-short one.
4. **The "550 to 790 exits" and "3.5 percent of wall time" are the same fact counted two ways** (section 2.2): 284 exits in seed 6112, not 792; 18 wall minutes.
5. **S: tapskip would not stop all waypoint activation, but it removes some of the walks that did it** (section 3).
6. **Recommendation (section 5):** do not run all three Sorceress rows with tapskip on. Run at least one (6112, the seed with the best baseline) with `tapOptionalParks` raised in the harness, or accept tapskip knowing the night reads pessimistic for XP.

## 1. What tapskip changes (question 1)

V (DIFF, `cmd/d2scenario/tap.go`):

- New const `tapOptionalParks = 2`. In `stopParked` (the stand-in player's answer to a parked chunk: tap Stop, wait `tapParkSkipS` = 600 tapper seconds, Start again), after the second park of a quest whose board definition has `kind: "optional"`, the key `quest/chunk` goes into `t.dropped`; `skipped()` returns true for it for the rest of the run. The log line is `tap: skipped optional quest <Title> after N parks`.
- `rearm` (the level-up or long-wait re-arm of the Stop budget, card tapperrearm) deletes `spentAt`, `skipUntil` and re-bases `stopBase`, but does not touch `dropped` (V: read in `tap.go:186-216` on this branch). So the drop is permanent for the run, not paused until the next level.
- Required (`story`) quests keep the old behaviour: re-Start after each park, up to `tapRetryMax` 8 stops per budget, `tapStopHardMax` 40.
- A failed `questboard.Load()` leaves every quest required (the old behaviour).

Which quests this touches. V (`data/questboard/act1.json`, read with a script on this branch): `den_of_evil`, `sisters_burial_grounds`, `search_for_cain`, `forgotten_tower` (the Countess) and `tools_of_the_trade` (Malus, the Smith/imbue quest) are `optional`; `sisters_to_the_slaughter` (Andariel) is `story`. The recert row taps exactly these six (V, TB section 2: `tap_quest den_of_evil,sisters_burial_grounds,search_for_cain,forgotten_tower,tools_of_the_trade,sisters_to_the_slaughter`, `driver board-taps`). So in the recert row tapskip hits Malus and Countess, and nothing else matters in practice: Den, Burial Grounds and Cain complete (no parks reported in STALL's park table), and Andariel is untouched.

Harness vs bot: V (TB section 3): "the recert hero IS the shipped bot (default config, engine pin); only the quest Starts come from the stand-in tapper." The bot never starts an optional quest itself in this row; the board offers `start` and the tapper presses it. So tapskip is hash-neutral and changes no shipped behaviour. The task card says the same ("Harness only (cmd/d2scenario)", `verified: U`, not verified live).

Why it was written (V, DIFF comment): `docs/research/earned-hero-broke-2026-12-10.md` found a Smith loop (51 and 35 attempts, 24k gold) in an earned hero. That is a gold problem on a different row. It was not written from the recert XP data.

## 2. What the quest Starts earned and cost last night (question 2)

### 2.1 Per-seed numbers that exist

V from TB section 1d, seed 6112 only (Start-to-Stop windows in the taps log; they overlap the step table):

| chunk | attempts | vmin | XP | XP per vmin |
|---|---|---|---|---|
| Malus (tools_of_the_trade) | 27 | 749 | 70,373 | 94 (S: 70,373 / 749) |
| Countess (forgotten_tower) | 18 | 1,057 | 135,856 | 128 (S) |
| Andariel (story, not touched by tapskip) | 13 | 172 | 23,174 | 135 (S) |
| Sum | 58 | 1,978 | 229,403 | |

The seed's run: 2,496 `minute` lines, `age` 2,554, 508.5 wall minutes (4.91 virtual per wall minute), 329,416 XP, mean 132 XP per virtual minute (TB). So the three windows cover 77 percent of the virtual time (TB says 79) and 70 percent of the XP. Malus and Countess alone: 1,806 vmin (71 percent), 206,229 XP (63 percent, S).

Step view (V, TB 1a, overlapping): "Quest: travelling" 487 vmin, 147,093 XP, 302 XP per vmin (19.5 percent of minutes, 45 percent of XP). "Quest: fighting (Level up to N)" 792 vmin at 67.5. Farm picker / poverty farm 618 vmin at 81.8. Tower Cellar 1 to 5: 249 vmin at 340 (TC1) up to 800 (TC2), small n, clvl 15-16 (V, TB 1b).

Other seeds: STALL gives only the last 600 minutes of 6110, 6112, 6113, 6114: "Quest travelling" 152, 131, 102, 122 vmin; parks per seed (V, STALL section 3): Malus 18, 8, 27, 23, 20, 14 and Countess 18, 4, 18, 19, 14, 10 for 6110 to 6115. No per-seed XP in quest windows exists outside 6112 (U: not computed for the other five). Deaths in the quest walks: V, TB: seed 6112 had 1 hero death all night (02:49, Outer Cloister, clvl 13, Black Rogue) and 21 merc deaths; V, ROAD via LEV: 10 Barracks and 2 Tamoe deaths at clvl 14+ across five seeds, all during quest-chunk walks (about 2.4 a seed, S). Neither probe measured the XP cost of a death.

### 2.2 Reconciling the two probes

- **Exit count.** STALL: "about 550 to 790 left the game to survive lines per seed" (V grep counts 780, 377, 792, 741, 564, 547; STALL's own text says 377 for 6111, which was killed early). TB: those are the same 284 events logged by several layers (combat move failed, nav trace, boss run, quest board), not 792 exits (V, `Save and Exit requested`: 284 chicken, 130 savepoint, 36 newgame = 450 in 6112). Use TB's count. The sign claim of STALL rests on "each Start walks the Monastery road and the hero chickens out" (V for the parks) and "that is lost time and deaths" (the second half is inference).
- **Cost of exits.** V/S (TB 1c): 18 wall minutes, 3.5 percent of 510; virtual age advances only about one minute per exit; the town stays after an exit earn 164 to 482 XP per vmin, above the 132 mean. Exits are not where the time goes.
- **Quest windows vs the substitute.** The only measured replacement for the quest road is "Level up to N" (67.5 XP per vmin) and the farm picker (81.8); STALL's own last-600-minutes sum puts the picker's closed-on-potions minutes at 37 XP per vmin (V, ROAD via LEV: 3,033 of 5,100 leveling minutes at clvl 14+ closed on potions at 37 against 77 open). STALL's +30 to +40 percent would need the freed minutes to earn more than the 128 they replace; no observed field row does (Black Marsh 99.7 over the run and 31 at clvl 17, Stony Field 135 over the run but 32 at clvl 17, V, TB 1b).
- **Why the road pays.** V (STALL section 2): the picker's guards read `route=1 healing potions < 5; forgotten=1 healing potions < 5` while the board's quest-walk guard reads `0 healing potions < 2 for a quest walk`. S: the quest Start is a back door past the potion floor of 5 into Tower Cellar 1 to 2 (340 to 800 XP per vmin) and the Monastery road for a hero the picker has closed. That is consistent with TB's 302 XP per vmin and is the mechanism by which removing the Countess walk can lose XP.
- **What is not settled.** U: how much of the window XP would have come anyway from the fighting the hero does while the quest is held ("Level up to N" is a step the bot shows inside a Started quest, so the window overlaps it, TB 1a note). The window rates 94 and 128 therefore overstate what the road itself pays and the true gap to the substitute is smaller than 128 vs 80. The step view (302 for the travelling step proper, 487 vmin) is the better read of the pure road and says the opposite of STALL.

## 3. Waypoints (question 3)

V (WP section 2.2, six seeds): Cold Plains 3, Stony Field 4, Dark Wood 5 and Black Marsh 6 were all active by clvl 13 to 15 in every seed that has lines (6110 all four by clvl 13; 6111 and 6113 had 3 and 4 late, at clvl 14 to 15; 6111 has no line for Dark Wood). Outer Cloister 27: clvl 13 (6112), 14 (6113, 6114), 15 (6115); never in 6110, 6111. Inner Cloister 32: clvl 13 (6112), 16 (6113), 15 (6115); never in 6110, 6111, 6114. Jail 1 29 and Catacombs 2 35: never.

How they were activated. V (WP section 3): only Cold Plains, Dark Wood and Black Marsh have a quest "Activate waypoint" step (`internal/task/act1.go:180-332`, in the Den, Cain, Countess and Andariel nodes; Stony Field is not in that list and was activated by other means, U which). 27 and 32 had no design step and were touched "in passing" ("how":"in passing") while a quest chunk walked the road; needs the waypoint within 70 subtiles and no hostile within 30 (`waypoints.go:33,139`).

Which chunk did the passing. U: neither probe says whether the 27 and 32 touches happened on a Malus or an Andariel walk. Both walk Monastery Gate to Outer Cloister: Malus (Tools of the Trade, the Smith, Barracks) and Andariel (Catacombs 4). The Countess walk goes through the Black Marsh and the Forgotten Tower, not the Cloister. S, from the clvl of the touches (13 to 16) and the Start rules (Malus startable from clvl 11, Andariel from clvl 12, TB and STALL tables): both were possible.

What tapskip would do in a rerun. S: Malus is dropped after its second park (it parked 8 to 27 times a seed, so reliably), Andariel keeps walking (story). The Cloister touches that came from Andariel walks stay; those that came from Malus walks go. The Countess drop removes no Cloister touch at all, but it removes the Tower Cellar road. The Black Marsh and Dark Wood waypoints come from the Countess and Cain node steps (V act1.go), and Cain and Den are not parked, so those stay. Net: tapskip leaves 3, 4, 5, 6 alone, may delay 27 and 32 in the seeds where Malus was the first to pass, and cannot make 32 more likely. LEV's phrase "the only thing that activated waypoints" is right for 27 and 32 only, and "removes" is too strong: it removes the Malus share of them (U size). Since the Catacombs row is not in tonight's scope (LEV: L4 not before 0.1.9 with a Barracks answer) this has no effect on tonight's clvl 18 goal; it matters for L4 planning only.

## 4. Net sign and size for tonight (question 4)

ESTIMATE, one seed (6112) as the base because it is the only one with window XP. Replacement rate X is the XP per virtual minute the hero earns in the minutes the Malus and Countess windows no longer fill; the removed windows are 1,806 vmin and 206k XP.

| X (XP per vmin of replacement) | basis | XP change over the run | share of 329k |
|---|---|---|---|
| 128 or more | window rate; STALL's implicit assumption | 0 or better | 0 |
| 80 | picker / level-up rate (TB 1a: 67.5 to 81.8) | -62k | -19 percent |
| 37 | picker closed on potions (ROAD via LEV) | -139k | -42 percent |

Adjustments in tapskip's favour (S): 18 wall minutes of exits are the whole exit tax, and tapskip removes at most a share of it; some freed minutes go to open fields at clvl 15 to 17, which the lean fix (`leanloop`, merged) may lift above 80. In its disfavour: the window rate includes the "Level up to N" fighting, so the true road advantage is smaller than 128 vs 80 (section 2.2), which pulls the loss toward the lower end; but the dropped chunks also take away the only route past the floor of 5 potions, which pulls toward the higher end. So the range is wide, the sign is not: ESTIMATE -15 to -40 percent of XP, central -20 percent, with no data point that gives a plus. The kill gap for 6112 was 14.6k to clvl 18 (LEV section 0, V from TB) and 6113 12.8k: a 20 percent XP cut on a hero that ended clvl 17 with 331k moves it to about 265k, one level short. So tapskip alone would stop the best seeds reaching clvl 18 in the window even if every other lever works.

What tapskip does gain (S): fewer chickens and Barracks deaths (12 deaths in five seeds, all on quest walks), and the Smith gold loop it was written for is a different row. These do not show up as XP at a size that offsets the loss in this row.

## 5. Recommendation and the morning read

Tonight's three Sorceress rows (6110 to 6112, LEV section 4) test the clvl 18 and Andariel question for the shipped bot. The harness should do what a player would. A player who gets to Tower Cellar by pressing Start keeps pressing it; this is the 12-10 behaviour, and the baseline curves the night is compared against were measured without tapskip. Recommend:

1. Run the slots as a pair if a spare slot exists: 6112 with tapskip off (raise `tapOptionalParks` for that slot) and 6110 or 6111 as merged, each compared with its own 12-10 curve. If only one config can run, run it off: it matches the baseline, so a null difference reads as no change and not as a harness effect. U: there is no knob for this; `tapOptionalParks` is a const, so it is a one-line harness edit in `cmd/d2scenario/tap.go`, hash-neutral. I did not make it (docs only).
2. If the night runs as merged (tapskip on in all three), read it as a pessimistic XP arm and use the checks below to separate the tapskip effect from the others (roamloop, leanloop, brcount).

Morning read, each against the 12-10 value of the same seed (V numbers from TB and STALL):

| check | where | tapskip cost looks like | tapskip harmless looks like |
|---|---|---|---|
| `tap: skipped optional quest ... after 2 parks` lines | `taps.log` (count and clvl of the line) | present for Malus and Countess before clvl 14 | never printed (no parks) |
| `tap start malus` / `tap start countess` counts | `taps.log` (baseline Malus 18 to 27, Countess 18 per 8.5 h in the three comparable seeds) | 2 each | unchanged |
| XP per vmin at clvl 15 to 17 | `minute` lines, 15 to 17 (baseline 79) | below 79 while Countess walks fall to zero | at or above 79 |
| minutes in Tower Cellar 1 to 5 (areas 21 to 25) and their XP | `minute` `area` (baseline 249 vmin in 6112, 340 to 800 per vmin) | near zero | like baseline |
| minutes closed on potions in the picker | `farm picker` guard text (baseline 59 percent of clvl 14+ minutes, 37 XP per vmin) | higher | same or lower |
| clvl and XP at 08:30 | last `minute` line (baseline 6112 clvl 17 329k, 6113 331k, 6110 about 292k) | 15 to 40 percent lower XP | within 5 percent |
| chickens and deaths on quest walks | `Save and Exit requested ... chicken` and `death autopsy` by step | fewer than 284 and fewer than 2 road deaths | same |
| `wp: activated` 27 / 32 and the step at that moment | `bot.log` (baseline 27 in 4 of 6, 32 in 3 of 6) | 27 and 32 later or never | same |

Decision rule (ESTIMATE): if XP per vmin at clvl 15 to 17 is below the 79 baseline with the Countess row at zero, tapskip is the reason and the harness cap should be raised before the next recert (and LEV's warning in section 2.4 is confirmed). If XP is flat and chickens fall, tapskip is a free win for the measurement and STALL's sign was right in effect. Either way tapskip changes only the stand-in player, so it cannot be the reason for any change in the shipped bot's gates.

## Open

- U: seed 6110, 6113 to 6115 per-window XP (not computed by either probe; a throwaway script over `taps.log` and `minute` lines on the worker host, as TB did, would turn section 4 from ESTIMATE into S).
- U: which chunk (Malus or Andariel) touched Outer Cloister 27 and Inner Cloister 32 in the three seeds that got them.
- U: whether a hero without the Countess road would reach the picker's Black Marsh and Stony Field at open rates; leanloop's effect on that is exactly what tonight measures.
- Leak check: no names, hosts or private paths of the owner appear here.
