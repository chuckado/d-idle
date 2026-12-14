# Earned Act 1 baseline, 2026-12-14 (fresh Paladin and Sorceress to Andariel)

Card: task-74445 (`earned-baseline`). Source: the overnight window 00:00 to 08:15 EST, run dir `out/<row>-<seed>/` (RUN.txt, results.json, ledger.jsonl, bot log), collected with `collect.py`. All numbers below were read from those files (VERIFIED) unless tagged.

## Setup (VERIFIED, RUN.txt and ledger)
- Bot commit `d7bce58f6` (origin/main, clean tree), shipping engine `e882f88b` (line 20261209), default shipping config, no treatment knob. Seeds from the `andyrecert_g1` register (`paladin-b-recert` 6100 to 6104, `sorc-b-recert` 6117), none run before.
- Rows: `level.fresh-andariel-b-recert` (Paladin) and `level.fresh-andariel-sorc-b-recert`. Every run ended at the 4000 virtual-minute budget (`vmin` 4000, rc 3), wall 3.9 h (Paladin 6100), 4.0 h (6101), 2.9 h (Sorceress).
- Only 3 of the 6 planned runs happened. The Paladin drain stopped after 6101: "REFUSED to start seed 6102: needs 96 min, 19 min left before the window end" (drain-pal.log). 6102 to 6104 were not run (not failures, no result exists). Sorceress had one seed (6117) planned.

## Per-seed table (VERIFIED)
| class | seed | result | why it ended | clvl | deaths | exits / save-exits | potions | gold | town trips | merchire | label | writes after start |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| Paladin | 6100 | RED, Andariel not killed | 4000 virtual-min cap; run stopped in Rogue Encampment | 19 | 60 | 48 / 218 | 2223 | 0 | 425 | 0 | Earned | 0 |
| Paladin | 6101 | RED, Andariel not killed | 4000 virtual-min cap; quest step "Level up to 20" in Cold Plains | 19 | 42 | 32 / 216 | 2234 | 19 | 484 | 0 | Earned | 0 |
| Sorceress | 6117 | RED, Andariel not killed | 4000 virtual-min cap; run stopped in Rogue Encampment | 16 | 55 | 42 / 270 | 1746 | 0 | 473 | 0 | Earned | 0 |

Notes. "exits / save-exits" are the ledger fields `exits` and `saveexit`; "town trips" counts `town trip` lines in the bot log. Label per docs/process/run-labels.md section 1: the basis block shows `gear_decisions`, `gear_score`, `seed_registered`, `tree_clean`, `on_main` all true and `writes_after_start` 0 in the ledger, so all three are clean Earned runs. They count as valid misses, not VOID: each used its full budget.

## k of n versus the old baseline
- Paladin: 0 of 2 (old baseline 0 of 11). Same result, tiny sample; this run adds no evidence that the shipping engine changed the outcome.
- Sorceress: 0 of 1 (no old baseline given in the brief).
- Gate G1 needs 8 of 10 per class; nothing here moves it.

## Merchire 0 and earned-rogue 24f384fea (VERIFIED)
- `git merge-base --is-ancestor 24f384fea d7bce58f6` returns true: the run tip CONTAINS the earnedrogue commit. Merchire 0 is not explained by a missing fix.
- Both Paladins did claim the free rogue: log line `merc: claiming the free rogue` at Blood Raven kill (6100 at 00:11, 6101 at 04:17 EST), merc class 271 seen alive afterwards. The ledger field `merchire` counts paid hires, and the log says "no hire window reader wired, so no paid hire can happen". So 0 is expected for a free claim and tells us nothing.
- The merc kept dying and was not revived: `zone revive: merc_left_dead: the kit comes first and the purse cannot cover` (83 times in 6100, 126 in 6101), with gold 0 and 19 at the end. Most late Andariel attempts therefore ran with a dead or absent merc (merc "alive=false" lines: 1,241 in 6100 across levels 13 to 15, 1,756 in 6101).
- The Sorceress never fought Blood Raven (no Blood Raven boss run; the gate line stays "quest word below cleared" until the end, 194 blocked lines), so she never had a merc (`merc: none at clvl 14..16 ... free rogue pending`). Why she never attempted Blood Raven is UNVERIFIED (the log shows route guards "0 or 1 healing potions < 2 or 3" and "no town portal" blocking routes, a likely cause but not proven).

## Top 3 failure patterns (VERIFIED from bot logs unless tagged)
1. Andariel never gets past the stage-retreat loop. Andariel boss runs: 6100 six, 6101 forty-six, 6117 twelve, 0 killed, all `cause misfire`, `detail retreat`. Every attempt shows `retreat n/5 at 59 to 65% hero life: back to the staging portal`, then `stage goto: context canceled` (town trip due, or 3 `boss: left the game`, 1 stall, a hazard abort "Andariel needs 3 potions, have 1" in the Sorceress). Boss max life is recorded as 1024; Andariel's life % at each retreat is NOT logged in these lines (UNVERIFIED, the next run needs it logged). The first attempt came 1:38 (6100), 1:58 (6101) and 1:26 (6117) after the start, at clvl 17 to 18, then hours of repeats with no change.
2. Deaths pile up on the way to her, in Catacombs, not at her. 6100: 44 of 60 deaths in area 33, killers Dark One 14, Tainted 13; 6101: areas 37 (13), 36 (9), 33 (8), Dark One 15; 6117: area 33 (18), Wraith 13, Dark Stalker 7 (area ids per the death records; naming them Catacombs levels is S, from the autopsy "Catacombs Level 4"). The last deaths in all three are Dark One, Wraith and Champion/Possessed Arach at 0 life with 0 to 3 healing potions in the belt. Early on: the first Paladin death is clvl 5 in Cold Plains (Blade Widow the Dead) with no merc.
3. Potion and gold starvation drives a town-trip loop. About 420 to 480 town trips per run, reasons mostly `heal below the resume line` (53 to 92), `low on mana potions`, `kit: ... healing potions 0/4`; potions used 1,746 to 2,234; "potion: not drinking because no healing potion in the belt" 3,211 times in 6100; gold 0 at the end of two of three runs; 2,300 shop buys. The hero spends the budget re-buying and walking, never builds the margin for Andariel (clvl 19 of the 20 the board wants; quest step "Level up to 20" was still open in 6101; Sorceress at clvl 16 against a wanted 18, gate text `gate_level: are 3 under the level 18 ... gate_torso: have no body armour on`).

Also seen (VERIFIED): 6100 and 6101 save-exit 218 and 216 times (newgame 84/64, chicken 81/86, savepoint 53/66 in the log), i.e. a game restart roughly every 3 to 4 virtual minutes of the budget, which eats clock.

## What to fix next (proposals, U until tried)
1. Log Andariel's life % and the hero's potion count at each retreat and abort, then decide: retreat at 60 to 65% looks too eager when the restock visit happens each time anyway.
2. Give the merc revive priority over the "kit comes first" rule once gold allows, or skip Andariel while the merc is dead; the free rogue is wasted otherwise.
3. Sorceress: find why Blood Raven was never attempted (route guards on potions and town portal) and get the free rogue.
4. Reduce Catacombs deaths before the boss: the Dark One and Wraith losses at 0 healing potions point at the resupply threshold, not at Andariel.
5. Run the remaining Paladin seeds 6102 to 6104 and 9 more Sorceress seeds in the next window; only 2 and 1 samples exist.

## Not collected or UNVERIFIED
- Andariel's remaining life % per attempt (not in the log lines read).
- Names of area ids beyond the autopsy text.
- Whether the cap or the window ended the Sorceress run at 2.9 h wall (the ledger says 4000 virtual minutes, so the cap).
