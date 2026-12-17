---
id: TASK-54002
title: >-
  capdata2: reorder the remaining plan tables to the game.exe skill cap (0.1.9,
  hash-changing, held)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-11T03:43:00Z'
updated_date: '2026-12-15T21:22:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 36903000
card: "capdata2"
no_milestone: "owner cap fix for 0.1.9"
branch: agent/land019-p2
lane: later
verified: U
evidence: "merged via queue #3152 (commit 2785bcf, 2026-12-13); not verified live"
owns:
  - "internal/plandata/"
  - "internal/buildlint/allowlist.json"
  - "internal/buildfile/"
  - "data/build-cap-ratchet.json"
  - "docs/plan/data/"
  - "internal/agency/testdata/agreement.json"
  - "internal/leveler/"
  - "internal/points/tables_test.go"
  - "internal/combat/testdata/"
  - "backlog/tasks/task-41301 - capdata-legal-per-skill-cap-for-hammerdin-x3-and-sorceress_normal30_atk-0.1.8-do-not-queue.md"
exclusive: []
contracts: []
result: "7 tables (amazon javelin/multishot, assassin fireblast/sentry, druid fire guide/tornado, necro poison nova sme) obey clvl >= reqlevel + points held: overspend deferred to the first legal level; fireblast clvl 30 point goes to Fire Trauma (Wake of Fire caps at 19). Barbarian frenzy guide skipped (w-barb019 owns). B8 red on old data per table, green after; effcfg --app 00bf4acedb37 -> a8b1369c3e0e (stacked on agent/capdata, whose owns are listed too). Not verified live. HELD for 0.1.9, not for the 0.1.8 queue."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Stacked on agent/capdata (4 tables done there). Reorders the 7 other B8 tables by deferring overspend to the first legal level and drops their allowlist and ratchet entries.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 B8 clean for 7 tables, allowlist entries removed
- [x] #2 per-package tests pass
<!-- AC:END -->
