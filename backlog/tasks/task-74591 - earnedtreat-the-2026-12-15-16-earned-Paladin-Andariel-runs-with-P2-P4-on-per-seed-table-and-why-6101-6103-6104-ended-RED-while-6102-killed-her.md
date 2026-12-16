---
id: TASK-74591
title: >-
  earnedtreat: the 2026-12-15/16 earned Paladin Andariel runs with P2-P4 on:
  per-seed table and why 6101, 6103, 6104 ended RED while 6102 killed her
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-16T04:05:00Z'
updated_date: '2026-12-16T04:40:00Z'
labels:
  - bot
  - probe
  - lane-bot
dependencies: []
priority: high
ordinal: 68848000
card: "earnedtreat"
no_milestone: "earned Act 1 first (owner decision 2026-12-14); results of the overnight run"
branch: agent/earnedtreat
lane: now
verified: U
controls: "free: offline analysis of finished runs, no run started here. 1 claim: 1 of 4 judged seeds GREEN on the treatment arm, no knob attribution, label Earned. 2 event: Andariel kill line, VOID if no boss decision. 3 hero: fresh Paladin EARNED chain, seeds 6100 to 6104 read. 4 gear: earned, nothing declared. 5 seeds: andyrecert register 6100 to 6104, 6105 and 6106 unfinished and not counted. 6 code: bot 6279428cb, engine e882f88b, config e838f2b7ba7a, equal across seeds. 7 clock: 4000 virtual minutes, wall is a VOID cap only. 8 judge: runner verdicts in results.json. 9 can fail: 3 RED rows in this set. 10 rule: no new threshold; G1 stays 8 of 10."
owns:
  - "docs/probes/earned-andariel-treatment-2026-12-16.md"
exclusive: []
contracts: []
result: "docs/probes/earned-andariel-treatment-2026-12-16.md: judged 1 GREEN (6102) of 4 (6101 RED, 6103 RED, 6104 RED); 6100 VOID (gate held 2000 game min, gold 0); 6105/6106 unfinished when read. Blank official.label is the non-official-row zero value, run label is Earned. Not verified live beyond the run logs (offline analysis)."
evidence: "offline read of the 5 finished run dirs (results.json, ledger.jsonl, bot logs) and runlabel.go/official.go; docs only, no live run"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the earned run 2026-12-15 (agentrun andyrecert, out ~/.cache/andyrecert/night-2026-12-16, treatment arm D2SCEN_KNOBS town.tripMaxPerHour=6, boss.andarielGateFromPlan=1, route.catacombsMinHealing=3, config hash e838f2b7ba7a, engine e882f88b, code 6279428cb with the stage-portal and merc-feed fixes) produced: 6100 VOID, 6101 RED, 6102 GREEN (Andariel killed, writes 0), 6103 RED, 6104 RED, 6105 unfinished at the window end. No results doc exists on main for it. Done when the boxes hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/probes/earned-andariel-treatment-2026-12-16.md has a per-seed table read from results.json, ledger.jsonl, RUN.txt and the bot logs (seed, status, reason, clvl at the end, game minutes, wall hours, deaths, potions, town trips and why, gold, merc state, Andariel boss runs and her best life percentage, run label per docs/process/run-labels.md and why official.label is blank, writes after start from the ledger), compares with the 12-14 baseline and the 12-15 P1-only run, and says plainly what counts (judged GREEN/RED only, VOID excluded) and what does not prove which knob helped
- [x] #2 the doc explains from the bot logs what distinguished 6102 (GREEN) from 6101, 6103 and 6104 (RED: no Andariel kill in 4000 game minutes) and from 6100 (VOID: the bot never fought), with the top 3 failure patterns each backed by log lines, whether the stage-portal and merc-feed fixes fired live (log lines for 'staging portal skipped', 'gave antidote', 'nearestPortal'), and a ranked list of what to fix next as card proposals with files; every claim tagged VERIFIED (file and line or log) or NOT VERIFIED
<!-- AC:END -->
