---
id: TASK-74803
title: >-
  nightdoc: write the per-seed table of the 2026-12-17 earned drain
  (docs/probes/night-2026-12-17.md)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-17T09:51:00Z'
updated_date: '2026-12-17T10:16:00Z'
labels:
  - docs
  - research
  - lane-lab
dependencies: []
priority: medium
ordinal: 68950000
card: "nightdoc"
no_milestone: "probe doc of one night"
branch: agent/nightdoc
lane: next
verified: U
result: "docs/probes/night-2026-12-17.md written: per-seed table of the 2026-12-17 drain; deaths, boss-run and escape-blocked counts for all five seeds re-counted from the bot logs and ledgers on the worker host (read only); not verified live (docs only)"
owns:
  - "docs/probes/night-2026-12-17.md"
evidence: "grep counts over out/*.bot.log, ledger.jsonl and results.json of the night run dir; tools/preflight-local.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator order 2026-12-17. Data: per-seed numbers are in lane-lab's handoff message of 04:50 (run dir ~/.cache/andyrecert/night-2026-12-17, labels via andyrecert.py report --ledger each out/ledger.jsonl; deaths = count of msg 'character died' in out/*.bot.log). Doc written by a Sonnet worker the coordinator briefs once this card is on main. No game, no code.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/probes/night-2026-12-17.md carries the per-seed table of the 2026-12-17 drain (tip a3f2e9006 = main with portalearly #3490 and escapelog, config 1e90e0b9c450; ladderrw NOT in the pin): seed, class, state, run_label, writes after start, virtual min, deaths (msg character died), boss-run lines, combat escape blocked lines by guard, wall time and why it ended; says 6118 is the only Earned MISS, 0 Andariel kills, 6116 and 6117 VOID by campaign stall after a failsafe pause at 00:50, 6120 VOID by the Fighter.ignores map race (fixed by ignorerace d4e580cd1), 6121 stopped at 00:28 by the load rule; says the host was shared (5 slots at load 21-34 until 00:28, the owner's d2-pg-nightly job until about 03:00) and makes NO comparison claim to the 2026-12-16 baseline beyond that
<!-- AC:END -->
