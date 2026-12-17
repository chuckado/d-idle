---
id: TASK-41301
title: >-
  capdata: legal per-skill cap for hammerdin x3 and sorceress_normal30_atk
  (0.1.8, do not queue)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-10T20:48:00Z'
updated_date: '2026-12-15T21:22:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 36902000
card: "capdata"
no_milestone: "owner cap fix for 0.1.8"
branch: agent/land019-p2
lane: later
verified: U
evidence: "merged via queue #3152 (commit 2785bcf, 2026-12-13); not verified live"
owns:
  - "internal/plandata/"
  - "internal/buildfile/"
  - "internal/buildlint/allowlist.json"
  - "internal/agency/testdata/agreement.json"
  - "internal/leveler/"
  - "internal/points/tables_test.go"
  - "internal/combat/testdata/"
  - "data/build-cap-ratchet.json"
  - "docs/plan/data/"
exclusive: []
contracts: []
result: "Hammerdin guide, endgame90, zeal_endgame90 and sorceress_normal30_atk no longer break the game cap (clvl >= reqlevel + points held, decomp71 V): overspend delayed to the first legal level, deferred points only (no pull-forward); guide regenerated from its goal file. B8 clean, 4 allowlist B8 entries and 53 ratchet lines removed. effcfg --app --check 00bf4acedb37 (was bfaf8094fdc6, plan tables changed). Not verified live. NOT TO BE QUEUED: for 0.1.8."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Data fix for decomp71 per-skill cap. Changes the effcfg hash: for 0.1.8, must NOT be queued.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 B8 clean for the four tables, allowlist entries removed
- [x] #2 per-package tests pass
<!-- AC:END -->
