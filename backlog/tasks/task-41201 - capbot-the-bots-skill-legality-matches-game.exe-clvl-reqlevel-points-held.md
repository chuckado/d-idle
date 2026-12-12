---
id: TASK-41201
title: 'capbot: the bot''s skill legality matches game.exe (clvl >= reqlevel + points held)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-10T20:33:00Z'
labels:
  - bot
  - bot-fix
dependencies: []
priority: medium
ordinal: 36901000
card: "capbotrule"
no_milestone: "follow-up of decomp71 finding, hold for 0.1.8"
branch: agent/capbotrule
lane: waiting-owner
lane_note: "held for 0.1.8: changes runtime behaviour (leveler plan banks a point until clvl >= reqlevel + held); stable 0.1.7 = rc contents. Not queued."
verified: U
result: "skilltree.CanAdd/lockedBy, agency Validate/CanAdd, leveler DBRule (the plan) and points docs/tests now use game.exe's rule clvl >= reqlevel + points held (V run decomp71), tests for Paladin (Blessed Hammer) and Sorceress (Fire Ball). Runtime: the leveler verifies every point by read-back (refusal is counted, rejected for that level, verbs switch off), so a refusal was never silent. Not verified live. buildfile/expand.go still uses the old rule (changing it rewrites 5 generated tables), legit/budget Open is first-point only."
owns:
  - "internal/points/"
  - "internal/skilltree/"
  - "internal/agency/"
  - "internal/leveler/autoalloc.go"
  - "docs/points.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 skilltree, agency, leveler DBRule and points docs/tests enforce the per-skill cap
- [x] #2 Paladin and Sorceress tests
<!-- AC:END -->
