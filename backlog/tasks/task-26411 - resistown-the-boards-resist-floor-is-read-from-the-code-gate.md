---
id: TASK-26411
title: 'resistown: the board''s resist floor is read from the code gate'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-10T13:12:00Z'
updated_date: '2026-12-15T20:41:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-16
dependencies: []
priority: medium
ordinal: 25641000
card: "resistown"
branch: agent/resistown
lane: next
verified: U
evidence: "merged via queue #2633 (commit 09ae84c, 2026-12-10); not verified live"
result: "kit_resist now asks leveler.ResistGate (20 Nightmare / 25 Hell after the difficulty penalty, same raw-resist assumption) instead of readiness.json kit.minResist 10/30 (removed); owners.json row 1 closed. Board wording change: the reason reads \"have a weak resist (fire resist 15 after the Nightmare penalty, need 20)\"; the threshold moves from lowest-read 10/30 to read-minus-penalty >= 20/25, so Nightmare flags below 60 read, Hell below 125 read; Normal never flags (was below 0). Tested with Sorceress and Paladin heroes. Not verified live."
owns:
  - "internal/questboard"
  - "data/questboard"
  - "data/gates"
  - "docs/questboard.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 kit.minResist removed from readiness.json; kit_resist asks leveler.ResistGate
- [x] #2 gate owner registry row 1 closed
- [x] #3 test with Sorceress and Paladin
<!-- AC:END -->
