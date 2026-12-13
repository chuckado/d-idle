# drill.act2.cube and drill.act2.amulet RED, triage 2026-12-13

> status: current. Offline read of stored lab runs (the lab Mac, Paladin seed 11, main 2a2fcb727, setups CHEATED, mechanics only). No live run was made for this note.

## Verdict
Both: REGRESSION of the drill's question (not of the quest step code), one cause: the crowd-on-arrival rule (admission.json "arrival", `internal/combat/arrival.go`), added by act2temple on 2026-11-26 (commits 9258ed36a, 7199f93ec), AFTER the last cube GREEN (2026-11-25, run 20261125-141010). The rule is intended product behaviour; the drill rows never switched it off. The knob that does exists since 21a2b5020 (combat.arrivalRowOff, TASK-74357) but landed 20:25 on 12-12, after the sweep, and only `stepexec-act2chunks.json` rows used it. This branch adds it to the three `questdrill.json` rows.

## Evidence (V: read from the stored run logs and result json)
- cube, run 20261212-193951-2d285a: assert `item_in_pack box` 0 (only failing assert, no death). Bot log: Halls of the Dead 2 (area 57), `safety decision action=crowd-abandon life 1434/1446 crowd 17`, `combat crowd: abandoning the walk`, `area skipped 600 s reason route`, town trip; the board then refuses the step. The arrival row fires at 99 percent life, so it is the arrival row, not CrowdAbandonN (crowd knobs at 0 do not change it: fa3791).
- amulet, run 20261212-200834-339028-fa3791: assert `item_in_pack vip` 0, no death. Claw Viper Temple 1 (area 58): `crowd-abandon crowd 20, life 92 percent`, area skipped 600 s, the hero then wanders Lost City, Ancient Tunnels, Far Oasis, Dry Hills until the budget.
- The same finding was made on the stepexec rows in TASK-74357 (runs 20261212-194622, 182812).

## Amulet history (what the "green 11-23" hides)
The verdicts file (data/stepgrounds/verdicts/drill.act2.json) has amulet RED 0/3 on 2026-11-25 (run 20261125-212343, hero died in the temple, strong stand-in also RED), BEFORE the arrival rule. So amulet was never fixed since 11-23: before 11-26 it died in the temple (cause U, see matrix row 9), since 11-26 the arrival rule turns it into a bounce. With the knob the amulet drill may go back to the old death; that would be a survival finding (task 1023 live check #3, still open), not a harness one.

## Not looked at
cube.stepexec 11-28 had two refused-step hits (potion-not-drunk, fixed) and the "area banned after repeated deaths" board refusal (matrix row 7 says GREEN): U which of those stands; a live rerun settles it.

## Live re-run checklist (U, needs the lab)
1. `drill.act2.cube` Paladin seed 11 repeat 3: expect `box` in pack and no `crowd-abandon` with `area:57`; log `combat.arrivalRowOff` in effcfg as 1.
2. `drill.act2.amulet` Paladin seed 11 repeat 3: expect `vip`; a death in the temple means the old 11-25 survival finding (do not count as the knob failing).
3. Confirm default runs (no knob) still bounce: the product rule is unchanged.
