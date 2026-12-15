---
id: TASK-74543
title: 'amazondead: delete the dead Valkyrie and Jab rows from the Amazon profile'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-15T05:14:00Z'
labels:
  - bot
  - chore
  - lane-bot
milestone: m-6
dependencies: []
priority: medium
ordinal: 68818000
card: "amazondead"
branch: agent/amazondead
lane: next
verified: U
owns:
  - "internal/combat/classdata/profiles.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: research T4: dead rows the default table never reaches. Proposed to the owner in the research doc question 3 (no objection recorded yet; the owner answered the other four). Done when the boxes hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 the Amazon profile has no buff row for Valkyrie (6 prerequisites at reqLevel 30) and no Jab fallback row the table cannot reach
- [ ] #2 tablecover test passes
<!-- AC:END -->
