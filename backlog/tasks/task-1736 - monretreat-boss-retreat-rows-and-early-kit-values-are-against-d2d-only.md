---
id: TASK-1736
title: 'monretreat: boss retreat rows and early kit values are against d2d only'
status: To Do
assignee:
  - pro-runner
created_date: '2026-12-04T19:40:00Z'
updated_date: '2026-12-04T19:40:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: low
ordinal: 738000
card: "monretreat"
no_milestone: "from monfid1 bot findings"
lane: next
owns:
  - "internal/boss/encounters.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Gate rows and retreat rows carry no 'against d2d' qualifier and assume the world pauses in town (boss-fidelity B1 to B3). Add the qualifier until fiddyn reports. Source: docs/research/act1-monster-fidelity-2026-12-04.md section 8. Build flexibility: the fix is data (a row or field in the monster table or combat profile), never a monster name or class check in Go; test against the default Sorceress and one other build.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The rule is implemented from data and a unit test covers it for two builds
- [ ] #2 The card result says what is verified live and what is not
<!-- AC:END -->
