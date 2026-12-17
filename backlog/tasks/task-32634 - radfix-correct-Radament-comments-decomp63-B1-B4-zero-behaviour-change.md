---
id: TASK-32634
title: 'radfix: correct Radament comments (decomp63 B1-B4), zero behaviour change'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-10T17:34:00Z'
updated_date: '2026-12-15T20:44:00Z'
labels:
  - bot
  - chore
  - lane-bot
dependencies: []
priority: medium
ordinal: 31291000
card: "radfix"
no_milestone: "follow-up of decomp63"
branch: agent/radfix
lane: next
verified: U
evidence: "merged via queue #2915 (commit 15334a0, 2026-12-11); not verified live"
owns:
  - "internal/boss/act2.go"
  - "internal/quest/act2.go"
  - "internal/quest/state.go"
exclusive: []
contracts: []
result: "Comments only (decomp63 B1-B4), no behaviour change (effcfg bfaf8094fdc6 before/after, boss+quest tests pass). Not verified live. Measured-change candidates: B1 floors 16/45/70 vs spawn 19/52/86 (arm: Radament runs at floor vs floor+3, deaths and time); B3 RaisedAdds(5,12,10s) (measure corpse raises per fight with and without killing the minions first)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 comments only; effcfg --app --check stays bfaf8094fdc6
<!-- AC:END -->
