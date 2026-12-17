# Earned Paladin Andariel seeds, stageretreat and gatekitwait, 12-16 drain (part 1 of 2)

> status: part 1 of 2 (card earnedfixes, TASK-74614). Reads the 12-16 drain only; tonight's runs (Paladin spares 6120-6123, Sorceress 6116-6118) are in "Tonight (to fill)". The card stays open; AC 1 is not ticked.

Tags: V = read from the run files on the worker host or from the repo at the tip named (no URL: local evidence), U = unverified or inferred. Classic 1.14d bot runs, not D2R. Evidence dir: the night's `andyrecert` cache (`night-2026-12-16`, per-seed `level.fresh-andariel-b-recert-61xx/out/`), read only; the logs are not copied here.

## 1. A correction first (V)
The brief for this doc said 6105, 6106, 6108 and 6109 all ran on the fixed tip `0a1ffffab`. The run files say otherwise:

| seeds | tip (RUN.txt, ledger `bot_commit`) | has stageretreat (74f563c70) and gatekitwait (09bc8a2eb)? |
|---|---|---|
| 6105, 6106, 6107 | `428d771e5` | no. Both merges are dated 2026-12-16 10:57 EST; these runs started 14:40Z (09:40 EST). `git merge-base --is-ancestor` of both merges against `428d771e` fails, against `0a1ffffab` succeeds (V). |
| 6108, 6109 | `0a1ffffab` | yes |

So only 6108 and 6109 test the two fixes. 6105 to 6107 are a before-the-fix baseline on the same row (same engine `e882f88b`). The 12-16 earlier night (`night-2026-12-16.run1`, seeds 6100-6106, tip `6279428cb`) is older still and is not used here.

## 2. Per-seed table (V)
Labels from the per-seed `ledger.jsonl` (`run_label`, `writes_after_start`); the report command with the 6105 ledger only knows 6105's line, so the other seeds were read from their own ledgers. `python3 -I tools/provingground/andyrecert.py report --out ~/.cache/andyrecert/night-2026-12-16 ...` says `GATE G1: PARTIAL`, Paladin kills 0 of 10 (valid 4, VOID 1, not yet run 5).

| seed | tip | has fixes | verdict | run_label | writes after start | Andariel kills | deaths (`character died`) | `boss run` lines (all / outcome) | virtual min |
|---|---|---|---|---|---|---|---|---|---|
| 6105 | 428d771e5 | no | RED | Earned | 0 | 0 | 37 | 10 / 10 | 4000 |
| 6106 | 428d771e5 | no | RED | Earned | 0 | 0 | 52 | 13 / 13 | 4000 |
| 6107 | 428d771e5 | no | VOID | Unverified (no runner judgment; label_basis all true) | not recorded | 0 | 21 | 8 / 8 | 0 (cut before budget) |
| 6108 | 0a1ffffab | yes | RED | Earned | 0 | 0 | 41 | 44 / 21 | 4000 |
| 6109 | 0a1ffffab | yes | RED | Earned | 0 | 0 | 37 | 36 / 19 | 4000 |

Notes (V): `label_basis` of all five has gear_decisions, gear_score, seed_registered, tree_clean, on_main true, source git. The two column counts of `boss run`: the first counts every line containing the words (the outcome line plus `boss run cancelled from outside`; 44 and 36 match the brief), the second counts only the `"msg":"boss run"` outcome lines. Andariel is 13 and 12 of those outcome lines in 6108 and 6109, all `killed:false`; Blood Raven and the Countess were killed in each seed (the rows, not the gate, are the miss). Andariel kills are 0 in all five (ledger reason `boss_killed: wanted boss killed: Andariel, got 0 lines`). Deaths are all deaths of the run, not Andariel deaths only (U for the split).

## 3. The three log signatures (V, greps on `*.bot.log`)
The bot log is JSON lines; the message text and the key-values are separate fields. A literal `grep 'boss phase heroLife'` or `'boss decision kind=hold'` matches NOTHING in any seed, even where the line exists, because the text is `"msg":"boss phase"` plus `"heroLife":N`. Counts below use the msg and the field. `act gate wall` is part of the message text and greps literally.

| signature | 6105 | 6106 | 6107 | 6108 | 6109 |
|---|---|---|---|---|---|
| `boss phase` with `heroLife` | 0 | 0 | 0 | 106 (93 Andariel) | 96 (85 Andariel) |
| `boss decision` with `"kind":"hold"` | 0 | 0 | 0 | 0 | 0 |
| `act gate wall` | 0 | 0 | 0 | 5 | 5 |
| `boss decision` total (all `kind=retreat`; 6105 also one `escape`) | 7 | 6 | 5 | 10 | 9 |

1. `boss phase heroLife` (stageretreat, per-phase hero life before the first hit): fired in 6108 and 6109 only, absent in 6105-6107 as expected (log line did not exist at that tip). Every line carries `bossHit:false`; no line with `bossHit:true` exists in either seed, as the code intends (`internal/boss/run.go`, line emitted only before the boss is seen below full life).
2. `boss decision kind=hold` (stageretreat, no retreat from a nearly dead boss, `noRetreatBossPct` 25): did not fire in any seed. The cause is visible in the decisions: every Andariel retreat reads bossLife 82 to 100 (or -1 = not seen), never under 25, so the hold condition was never met. All 19 decisions of 6108 and 6109 are `retreat`, reason `stage line 45%` (or 60% in 6109, see section 5). The fix is therefore untested rather than disproved: this drain never put Andariel under 25 percent.
3. `act gate wall` (gatekitwait, "lowering the potion floor and dropping the body-armour item"): fired 5 times in each of 6108 and 6109, all for quest `sisters_to_the_slaughter`, `minutes:120`, `potions:3`, gold at the line 0 to 92 (6108: 92, 24, 0, 0, 9; 6109: 0, 0, 0, 29, 0). It is the only new-code signature that fired, and it is rate-limited by a logged-once-per-episode flag, so 5 is episodes, not ticks. Not to be confused with `act gate met over the margin wall` (39 in 6108, 33 in 6109), a different, older feature (`quests.gateOverWall`, `internal/bot/actgate.go`).

## 4. What the fixes did, as far as the logs show
- stageretreat, log half (U on usefulness, V that it fires): the Andariel phase lines give the hero life before the first hit. 6108 n=93, median 83, min 38, 10 lines at or under 50, 40 at 90 or more. 6109 n=85, median 80, min 6, 4 at or under 50, 32 at 90 or more. By phase (median heroLife): hold-ring 100 and 95.5, pull-hold 96 and 97, locate 94 and 97, attack 77 and 71.5, hazard 74 and 69, stage-heal 73 and 75, stage-retreat 42 and 28 (6108 / 6109). So the hero walks in healthy and loses life in the attack and hazard phases; the low-life retreats are the stage-retreat phase itself.
- stageretreat, behaviour half: no effect observable (no hold fired, section 3.2).
- gatekitwait: it fired, so the act gate for `sisters_to_the_slaughter` was waiting at the wall with almost no gold. Whether lowering the potion floor changed the outcome is not read here (U). Andariel was reached afterwards: the first Andariel `boss run` line in 6108 is at 15:41 EST, before the first wall line (15:59), and 6109's first is 16:34 after its first wall (16:21), so ordering alone shows nothing (V on the times, U on cause).

## 5. Surprising, in five lines
1. The brief's tip was wrong for 6105 and 6106: they ran before the fixes, so only two seeds (6108, 6109) test them, and neither killed Andariel.
2. Neither signature the brief named for stageretreat can be found by the literal greps; the two log lines are fine, the grep strings are not (use the msg and the field).
3. No `hold`: Andariel was never seen under 25 percent in these 26 Andariel runs; every retreat read her at 82 to 100 percent, which matches the 92-100 reading the card was built on.
4. 6109 shows `stage line 60%` on five retreats (trips 3 to 5 of one run, three at 97 percent boss life, hero 54 to 59 percent) where all other retreats are 45%; where the 60 comes from is not read (U, a later retreat trip raising the line is a guess).
5. 6109's last Andariel decision is a retreat at hero 6 percent (min of the heroLife column); 6105 has an `escape` at hero 8 percent, boss 100. Very low hero life at the retreat decision is not rare.

## Tonight (to fill)
Spares 6120-6123 (Paladin) and Sorceress 6116-6118 once run: same table (seed, tip, label, writes after start, kills/deaths) and the three signatures counted with the msg-and-field greps of section 3, plus whether any `hold` fired and whether any Andariel was under 25 percent when a retreat was decided. Do not tick AC 1 until then.
