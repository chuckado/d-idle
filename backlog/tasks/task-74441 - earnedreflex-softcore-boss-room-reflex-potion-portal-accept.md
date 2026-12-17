---
id: TASK-74441
title: 'earnedreflex: softcore boss-room reflex (potion, portal, accept)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-14T03:22:00Z'
updated_date: '2026-12-15T22:33:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-21
dependencies: []
priority: medium
ordinal: 68757000
card: "earnedreflex"
branch: agent/earned-reflex
lane: next
verified: U
evidence: "merged via queue #3246 (commit fc02b85, 2026-12-14); not verified live"
owns:
  - "internal/combat/safety.go"
  - "internal/combat/fighter.go"
  - "internal/combat/softcorereflex_test.go"
  - "internal/combat/portal_test.go"
  - "internal/combat/dangerwire_test.go"
  - "internal/combat/sim_test.go"
  - "internal/boss/run.go"
  - "internal/boss/fake_test.go"
  - "internal/boss/boss_test.go"
  - "internal/boss/wire_test.go"
exclusive: []
contracts: []
result: "Softcore reflex in combat.decideBase and boss runner: potion, portal, accept; exit only with neither; hardcore keeps the exit. Offline unit tests only, not verified live; lab arena confirmation advised."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Softcore at the chicken line: potion, else town portal, else fight on; leave only with neither; hardcore unchanged
- [x] #2 Boss runner follows the same ladder
<!-- AC:END -->
