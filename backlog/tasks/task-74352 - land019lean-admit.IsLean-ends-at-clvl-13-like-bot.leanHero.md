---
id: TASK-74352
title: 'land019lean: admit.IsLean ends at clvl 13 like bot.leanHero'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-13T01:00:00Z'
updated_date: '2026-12-15T21:23:00Z'
labels:
  - bot
  - bug
  - lane-bot
dependencies: []
priority: medium
ordinal: 68732000
card: "land019lean"
no_milestone: "0.1.9 stack landing (land019, owner go 2026-12-12)"
branch: agent/land019-p5
lane: next
verified: U
evidence: "merged via queue #3158 (commit fe79d32, 2026-12-13); not verified live"
owns:
  - "internal/admit/admit.go"
exclusive: []
contracts: []
result: "admit.IsLean ends at clvl 13 like bot.leanHero (deathrules R3, f53dd16c9). internal/bot TestAdmissionDifferentialExhaustive fails without it on the stack merged with main (new-only lean row, 702 cases for Necromancer; V on the worker host per held diag note) and passes with it. Offline only, not verified live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 piece tests green on the worker host
<!-- AC:END -->
