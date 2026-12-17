---
id: TASK-1601
title: 'readyarb: are the arbiter control switches ready to graduate'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-04T02:39:00Z'
updated_date: '2026-12-04T06:34:00Z'
labels:
  - bot
  - probe
  - merged-not-verified
  - lane-lab
dependencies: []
priority: medium
ordinal: 730000
card: "readyarb"
no_milestone: "probe for the arbiter dark-launch graduation"
branch: agent/readyarb
lane: now
verified: U
result: "Keep dark. Offline replay passes for 7 families; lockstep A/B (seed 320, clvl 11-12 of a 200 min budget, EARNED, writes after start 0): survive/player NOT PROVEN, chores+claim FAIL on Sorceress (3 deaths, 2 with undrunk potions), higher bits NOT TESTABLE and identical to 15, time to clvl 20 NOT TESTABLE. Not verified live."
evidence: docs/probes/darklaunch-ready-arbiter-2026-12-03.md
owns:
  - "docs/probes/darklaunch-ready-arbiter-2026-12-03.md"
  - "tools/provingground/readyarb/ready.json"
  - "tools/provingground/readyarb/readyinc.json"
  - "tools/provingground/readyarb/summ.py"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: owner asked whether bot.arbiterControl and bot.arbiterFamilies can go default-on. Done when: the probe doc gives a verdict per family and a recommended mask.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 per family verdict from arbiter-replay and incident rows
- [x] #2 A/B accelerated earned runs, off vs on, Paladin and Sorceress, one seed (320), shortened budget
- [x] #3 report with recommended mask and risks
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
