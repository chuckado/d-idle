---
id: TASK-1573
title: >-
  splits: quest-triggered run splits (data table, split log line, comparison
  tool)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-03T19:35:00Z'
updated_date: '2026-12-03T20:06:00Z'
labels:
  - bot
  - feature
  - merged-not-verified
milestone: m-14
dependencies: []
priority: medium
ordinal: 719000
card: "splits"
branch: agent/splits
lane: next
ship: on
evidence: bot log line msg=split
owns:
  - "internal/splits/"
  - "cmd/d2splits/"
  - "docs/splits.md"
  - "internal/bot/splitlog.go"
  - "internal/bot/splitlog_test.go"
  - "internal/bot/observe.go"
exclusive: []
contracts: []
result: "internal/splits table (Act 1: den, cain, blood_raven, countess optional, smith, andariel; acts 2-5 empty); bot logs msg split from the quest reader (ships ON, pure logging); cmd/d2splits compare/snapshot/restore/prune; docs/splits.md. Snapshots reuse the hero corpus (pre.from_save); a clean mid-game save needs the next save point (the .d2s is written only on Save and Exit), lag recorded; forced-save-point knob and fork verb not done. Unit tests only, not verified live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 data table of splits per act (Act 1 populated), quest ids in data, no quest literals in Go
- [x] #2 bot logs a split line when a table quest reads done (game minutes, deltas, clvl, kills, deaths, potions, gold, restarts), ships ON
- [x] #3 d2splits prints a comparison across runs: median over seeds, delta vs baseline, CHEATED marked
- [x] #4 docs/splits.md describes table, log format and tool
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill
- [x] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
