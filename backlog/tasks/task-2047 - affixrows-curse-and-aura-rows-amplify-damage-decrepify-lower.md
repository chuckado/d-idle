---
id: TASK-2047
title: 'affixrows: curse and aura rows (Amplify Damage, Decrepify, Lower Resist, Holy Fire, Fanaticism, Conviction) as data per difficulty'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-05T18:30:00Z'
updated_date: '2026-12-05T18:30:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies: []
priority: medium
ordinal: 802047
card: "affixrows"
no_milestone: "prior art follow-up from priorartother; the coordinator picks the milestone"
branch: agent/affixrows
lane: next
verified: U
owns:
  - "internal/danger/affixrows.json"
  - "internal/danger/affixrows_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: Koolo chickens on four curses on the player and seven auras on monsters within 25 tiles (internal/chicken/chicken.go, prior art doc 3.2); ours is Hell only literals (combat review G11). Done when: rows per difficulty say avoid, keep range, kill first or leave, read by the danger code, empty in Normal, tested with two classes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 affixrows.json with tags
- [ ] #2 Test with Holy Fire and a hero with fire resist under 0
- [ ] #3 Hell literals removed or mapped to rows
<!-- AC:END -->
