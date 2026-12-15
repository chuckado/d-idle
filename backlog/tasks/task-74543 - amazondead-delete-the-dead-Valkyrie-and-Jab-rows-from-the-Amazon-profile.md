---
id: TASK-74543
title: 'amazondead: delete the dead Valkyrie and Jab rows from the Amazon profile'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-15T05:14:00Z'
updated_date: '2026-12-15T22:40:00Z'
labels:
  - bot
  - chore
  - lane-bot
milestone: m-6
dependencies: []
priority: medium
ordinal: 68818000
card: "amazondead"
branch: agent/deadrows
lane: next
verified: U
evidence: "merged via queue #3330 (commit ff6beff, 2026-12-15); not verified live"
owns:
  - "internal/combat/classdata/profiles.json"
  - "internal/combat/barbshouts_test.go"
exclusive: []
contracts: []
result: "Valkyrie buff row and the three Jab band entries removed from the default amazon profile (data only); merged, not verified live"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: research T4: dead rows the default table never reaches. Proposed to the owner in the research doc question 3 (owner 2026-12-15: no objection). Done when the boxes hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 the Amazon profile has no buff row for Valkyrie (6 prerequisites at reqLevel 30) and no Jab fallback row the table cannot reach
- [x] #2 tablecover test passes
<!-- AC:END -->
