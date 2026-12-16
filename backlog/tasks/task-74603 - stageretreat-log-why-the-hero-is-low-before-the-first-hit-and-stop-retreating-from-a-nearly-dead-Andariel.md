---
id: TASK-74603
title: 'stageretreat: log why the hero is low before the first hit and stop retreating from a nearly dead Andariel'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-16T15:27:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-16
dependencies: []
priority: high
ordinal: 68857000
card: "stageretreat"
branch: agent/stageretreat
lane: next
verified: U
owns:
  - "internal/boss/run.go"
  - "internal/boss/encounter.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: Source: docs/probes/earned-andariel-treatment-2026-12-16.md (ranked proposals; all U until tried). Proposal 2: 25 of 25 known RED retreat readings have her at 92 to 100 percent. Offline tests only; earned run requested through the coordinator after merge. No goal.go change.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 a per-phase hero-life log line before the first hit
- [ ] #2 no retreat when Andariel is nearly dead (evidence: retreats at her 12 and 1 percent with the hero at 37 percent, 6102), test on two builds, not verified live unless an earned run says so
<!-- AC:END -->
