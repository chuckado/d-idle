---
id: TASK-74618
title: 'zonepick: recovery farm set prefers Catacombs 1-2 at clvl 15+ for a hero that passes the kit gate (U, conditional on deathlog data)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-16T16:36:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-16
dependencies:
  - TASK-74611
priority: medium
ordinal: 68868000
card: "zonepick"
branch: agent/zonepick
lane: next
verified: U
owns:
  - "internal/bot/recoveryxp.go"
  - "internal/bot/recoveryxp_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: docs/probes/levelwall-2026-12-16.md (agent/levelwall, a019670c2): Cathedral and Catacombs 1-3 give 64 percent of clvl 17 XP in 11 percent of the time; recovery mode fires 20 to 26 times per seed at clvl 17 and its farm set in recoveryxp.go cannot pick a Catacombs level. Proposal is U (offline analysis only). CONDITIONS (coordinator 2026-12-16): the Catacombs recovery pick applies ONLY to a hero that passes the kit gate; do not send a kit-less hero into Catacombs 1-3 for recovery until deathlog (TASK-74611) data shows the death cost there. Precedence: route.catacombsMinHealing (3) wins; the gatekitwait wall relaxation (TASK-74604) never makes a hero eligible for a recovery Catacombs pick. Zone order is data (plan table or class data), not a Go literal. Done when the boxes hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 recovery farm set at clvl 15+ puts Catacombs 1-2 (areas 34, 33) ahead of {4,3,2,9} only for a hero that passes the kit gate; kit-less heroes keep today's set (data, not a Go literal)
- [ ] #2 test on two builds (Paladin, Sorceress) for kit-ok and kit-less, and a case where route.catacombsMinHealing blocks; card result states which rule wins and says merged, not verified live
<!-- AC:END -->
