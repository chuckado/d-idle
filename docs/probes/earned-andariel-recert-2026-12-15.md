# Earned Paladin Andariel check, 2026-12-15 (seeds 6100 to 6103, Andariel fixes P1 to P4)

Card: task-74550 (`andyrecert2`). Source: the overnight drain 00:04 to 08:30 EST, run dir `night-2026-12-15/level.fresh-andariel-b-recert-<seed>/` (RUN.txt, run.log, `out/results.json`, `out/ledger.jsonl`, `out/*.bot.log`, `out/*.effcfg.json`), collected with the earnedbase `collect.py` plus direct greps of the bot logs. Every number is VERIFIED (read from those files) unless tagged. Compare: [earned-act1-baseline-2026-12-14.md](earned-act1-baseline-2026-12-14.md).

## Setup (VERIFIED, RUN.txt and ledger)
- Bot commit `91bba9d58` (origin/main), engine `e882f88b` (line 20261209), release config hash `d7bdc011c09b`, same bot binary hash on all four rows. Row `level.fresh-andariel-b-recert`, Paladin, seeds 6100 to 6103 (6100 and 6101 also ran in the 12-14 baseline on the older bot `d7bce58f6`, so those two are same-seed comparisons).
- The andfix commits are in the tip (`git merge-base --is-ancestor` true for P1 `b74e8936c`, P2 `e83bd018e`, P3 `36397f1fe`, P4 `626253015`).
- Which fixes were ACTIVE: P1 (drink at 60, retreat at 45 or with no potions) is encounter-row data, so it is live by default. P2 `town.tripMaxPerHour`, P3 `boss.andarielGateFromPlan` and P4 `route.catacombsMinHealing` are dark knobs, default 0 per docs/knobs.md; the run's effcfg (`*.effcfg.json`, seed 6101) lists `boss.andarielGateFromPlan` as 0 (source default) and has no entry for the other two, so they were off. So this run tested P1 only; P2 to P4 were NOT exercised (VERIFIED from the effcfg; the other two being default 0 is S, from knobs.md).
- Run ends: 6100 and 6101 and 6102 each used the 4000 virtual-minute budget (rc 3); 6103 was killed by the window end (`ttl window end, not a try`, exit status 143, no result written, last bot-log minute at age 3400 of 4000).

## Per-seed table (VERIFIED)
| seed | result | why it ended | clvl | deaths | exits / save-exits | potions used | gold | town budget lines | Andariel boss runs (killed) | Andariel life % at the end | label | writes after start |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| 6100 | VOID | 4000 vmin cap, "no boss decision for Andariel ... the bot never fought" | 17 | 56 | 11 / 158 | 1342 | 57 | 690 | 0 (0) | none, never reached her | Unverified (VOID is not judged) | 0 |
| 6101 | RED | 4000 vmin cap; step "Going to town (kit: healing potions 0/4)" in Rogue Encampment | 19 | 27 | 27 / 187 | 1930 | 32 | 901 | 43 (0) | last logged 100 (best 37, 49 decisions with a reading) | Earned | 0 |
| 6102 | RED | 4000 vmin cap; step "Walking to Stony Field" | 19 | 42 | 17 / 242 | 2388 | 26 | 1116 | 47 (0) | last logged 100 (best 7, 39 readings) | Earned | 0 |
| 6103 | BLOCKED | window end killed the run at vmin age 3400, no result | 18 | 46 | 13 / 193 | 1828 | 41 | 866 | 3 (0) | 100 (5 readings, never below 100) | Unverified (no result) | not in the ledger (null) |

Notes. "exits / save-exits" are the `left the game to survive` and `Save and Exit requested` log counts; "town budget lines" are `town budget` log lines (the baseline doc counted `town trip` lines, so the two columns are not comparable). Life % is the `bossLife` field of the Andariel `boss decision` lines (-1 means unknown and was dropped); it is a reading at each retreat decision, not the final hit. clvl, deaths, potions and gold for 6103 are from its last `minute` line (age 3400), not a result. Wall time: 3.6 h (6100), 5.1 h (6101), 4.8 h (6102). Labels and writes come from each `ledger.jsonl` (`run_label`, `writes_after_start`); for 6101 and 6102 the result basis has gear_decisions, gear_score, seed_registered, tree_clean and on_main all true, so they are clean Earned runs (docs/process/run-labels.md section 1). `writes after start: 0` on 6100, 6101, 6102 (no run is CHEATED); 6103 has no result, so its writes are unknown and it is Unverified by rule.

## k of n versus the 12-14 baseline
- This run, Paladin: 0 of 2 clean Earned runs killed Andariel (6101, 6102). 6100 is VOID (never fought) and 6103 is BLOCKED (window end); neither is a judged run. Counting them as misses anyway gives 0 of 4. Either way k = 0.
- 12-14 baseline, Paladin: 0 of 2 (6100, 6101); 0 of 11 in the older baseline the baseline doc cites. Combined Earned Paladin on the engine line: 0 of 4 judged runs (UNVERIFIED as a pooled claim; the two bot commits differ).
- Gate G1 needs 8 of 10 per class; nothing here moves it.

## Same-seed comparison (VERIFIED, both docs)
| seed | 12-14 (`d7bce58f6`) | 12-15 (`91bba9d58`, P1 live) |
|---|---|---|
| 6100 | clvl 19, 60 deaths, 6 Andariel runs, RED | clvl 17, 56 deaths, 0 Andariel runs, VOID: the hero never got past the wall |
| 6101 | clvl 19, 42 deaths, 46 Andariel runs, RED | clvl 19, 27 deaths, 43 Andariel runs, RED |
Deaths on 6101 fell from 42 to 27; 6100 got worse (it stayed under the level wall). One seed each: no claim about the fix beyond "not a kill" (UNVERIFIED as an effect).

## Top 3 failure patterns (VERIFIED from bot logs unless tagged)
1. The Andariel stage loop still ends in retreats, now at a lower hero life line. Boss runs on 6101, 6102, 6103: 43, 47, 3, all `killed false`; 38, 42 and 2 of them `misfire / retreat`, the rest `harness` or `stall`. Why they ended (`boss run cancelled from outside`): town trip due 24 / 29 / 2, safety chicken 7 / 7 / 0, character died 3 / 4 / 0. Retreat decisions now fire at 45 and 60 percent "stage line" (`stage line 45% (forced true|false), trip n/5`), and the hero life in the retreat notes is mostly 30 to 49 percent (6101: 28 of 62 retreats in the 40s, 14 in the 30s; baseline notes read 59 to 65 percent), which is P1 doing what it says (S: the exact P1 intent was read from the commit title only). It did not turn into kills: the best Andariel reading is 37 percent left (6101) and 7 percent left (6102), once each; 3 and 2 decisions at or below 50 percent. The hero reaches her (30 of 43 and 34 of 47 runs hit the attack phase) and then loses the potion race: potions 0 to 5 of 6 at each retreat, 12 (6101) and 7 (6102) stage trips failed with `town: no town portal available`, and 3 and 12 notes say `merc not fed` (no antidote or verb). Andariel's lair (area 37, S: Catacombs level 4 per the baseline's autopsy naming) also accounts for 7 (6101) and 9 (6102) deaths.
2. Catacombs deaths before and around her with an empty belt, P4 off. Deaths by area: 6100 area 33 42 of 56 (Tainted 15, Dark One 9, Wraith 8); 6102 area 33 20 of 42 (Dark One 12); 6101 spread over 37, 35, 36, 33; 6103 area 36 26 of 46 (The Banished 14, Dark One 7). `route guard: ... healing potions < N` fires 1294 to 2714 times per run and `potion: not drinking because no healing potion in the belt` 4591 to 7323 times, so the hero keeps entering with too few potions. `route.catacombsMinHealing` (P4) would target exactly this and was not turned on, so this run says nothing about whether P4 works.
3. Potion and gold starvation drives a restock loop, and the level wall stops the unlucky seed. Gold at the end is 26 to 57 on every run; town budget lines 690 to 1116; potions used 1342 to 2388; 6101 ended on a "healing potions 0/4" kit trip and 6102 on a walk to Stony Field. Seed 6100 shows the other half: `act gate unmet` listed `gate_level: are 1 under the level 18 the bot wants to attempt the boss alone`, `gate_potions: carry 2 of the 6 the boss wants` and `gate_torso: have no body armour on` up to the last minute, so the hero sat at clvl 17 from 01:48 (vmin 1856) for 2 h of wall and 56 deaths. That wall is the old class row (18); `boss.andarielGateFromPlan` (P3) was 0, and the free-rogue claim was blocked 225 times (`a merc is already known`) plus 23 (`Blood Raven quest word below cleared`).

Also seen: all three played seeds hit clvl 18 to 19 only at vmin 1212 to 3695, i.e. late; the 12-14 doc noted the same. Save-exits are still 158 to 242 per run (baseline 216 and 218).

## What to fix next (proposals, U until tried)
1. Run the same four seeds with the three dark knobs on (P2 `town.tripMaxPerHour`, P3 `boss.andarielGateFromPlan`, P4 `route.catacombsMinHealing`) through a treatment effcfg, so the run tests the whole fix set; this run tested only P1.
2. Fix the town-portal gap at the stage: 12 of 43 stage trips on 6101 and 7 of 47 on 6102 failed with `no town portal available`; why the portal is missing is not in the lines read (UNVERIFIED), but each such trip ended the attempt.
3. Feed the merc: `merc not fed (no antidote or no verb)` on 12 notes of 6102; antidote logic (`antidotes 3 to 8` in the decisions) is there but the feed verb is missing.
4. Seed 6100: decide whether the 18 level wall plus the 6-potion kit gate is right when the hero has been at 17 for hours; a VOID row burns 3.6 h. Proposal: let P3 read the plan row, then re-run 6100.
5. Log the final Andariel life % at the end of a run (the last reading is the last retreat decision, not the last hit) and add `ledger` fields for "attempts" and "best Andariel life %" so the next doc needs no log greps.
6. Re-run 6103 (BLOCKED): same seed, same code, one slot, outside the window end.

## Not collected or UNVERIFIED
- Why 6100 stalled at clvl 17 (xp per minute not compared); the gate text only says it was one level short.
- Whether the `harness` and `stall` boss-run causes (5, 3 in total on 6101 and 6102) are bot or engine faults.
- Whether P1 helped or hurt: no same-code control, one seed per arm.
- Area names for ids 33 to 37 (taken as Catacombs 1 to 4 from the baseline's autopsy naming, S).
