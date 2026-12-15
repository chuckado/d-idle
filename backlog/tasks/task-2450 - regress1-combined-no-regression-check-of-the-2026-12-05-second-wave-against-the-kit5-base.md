---
id: TASK-2450
title: 'regress1: combined no-regression check of the second wave of 2026-12-05'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-05T21:30:00Z'
updated_date: '2026-12-05T21:30:00Z'
labels:
  - bot
  - probe
  - merged-not-verified
dependencies: []
priority: high
ordinal: 2450000
card: "regress1"
no_milestone: "owner policy 2026-12-05: ship proven changes ON, then one combined regression check"
branch: agent/regress1
lane: next
verified: offline
owns:
  - "docs/probes/regress1-2026-12-05.md"
  - "data/seeds/heldout.d/regress1.json"
evidence: "docs/probes/regress1-2026-12-05.md"
result: "One combined no-regression check, base 8ca7f71d3 against origin/main 362bf25a2, clvl 18 Andariel from town, 12 fresh seeds per arm, runner-judged, writes after start 0 (149 runs). Kills of 12: Paladin base 11, A/A 11, new 12 (PASS); Necromancer base 7, new 6 (PASS); Sorceress base 11, new 5 on the Windows lab and 8 on a Mac (REGRESSION: new class never starts the boss run, 7 of 12 seeds park on a mana-potion route guard). Lane named by bisect and a direct test: farmsched (knob leveler.farmSchedule): the tip with the knob 0 kills 12 of 12. Lab-engine arena runs on CHEATED setups, mechanics only; arms of the Paladin and Necromancer cells ran on different hosts (named in the probe). Nothing reverted. NOT done: stage2 and wiring (failed in the queue) are not in the tip; no fix."
controls: "claim: no class loses 3 or more kills of 12 from base 8ca7f71d3 to tip 362bf25a2 (direction only, CHEATED setup); measured event: boss_killed by the runner, a BLOCKED run is rerun; hero: fresh clone per seed, clvl 18, dressed T18 or auto kit, merc on, retreat on, from town; seeds 4000-4451 fresh, registered before the runs; code: bot_sha256 and d2d_sha256 per run in report.json, hosts differ per arm (named); clock: 20 vmin (45 Necromancer), lockstep, wall cap VOID only; judge: runner; can fail: RED seen in every cell; rule: data/seeds/heldout.d/regress1.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: about thirty lanes merged ON on 2026-12-05 without their own arena run (every lab host refused starts). Done when: one combined check of the notarized base commit 8ca7f71d3 against origin/main shows no class below the base by three kills of twelve, or the lane that caused it is named by bisect.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 seeds registered before any run (data/seeds/heldout.d/regress1.json)
- [x] #2 Paladin, Sorceress and Necromancer cells at clvl 18 run for the base and the new arm, 12 seeds each, A/A for the Paladin
- [x] #3 a verdict per class; a regression is bisected to a lane (docs/probes/regress1-2026-12-05.md)
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
