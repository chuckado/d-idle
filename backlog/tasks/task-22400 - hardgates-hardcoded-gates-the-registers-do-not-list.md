---
id: TASK-22400
title: 'hardgates: hardcoded Go gates the gate registers do not list (Den kit floor and 32 more)'
status: Done
assignee:
  - live-agent
created_date: '2026-12-08T19:00:00Z'
updated_date: '2026-12-08T19:00:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 735600
card: "hardgates"
no_milestone: "user directive 2026-12-08: re-evaluate all progression gates against prior art"
branch: agent/hardgates
lane: next
verified: U
owns:
  - "docs/research/gates-hardcoded-2026-12-08.md"
evidence: "docs only; grep sweep of 8 package families at 9f2b9db90, each row read at file:line (V), register coverage by grep of the six gate docs"
result: "docs/research/gates-hardcoded-2026-12-08.md: 33 hardcoded gates, 23 MISSING from the registers, 4 PARTIAL, 6 COVERED; NoKitMinLevel is listed (B47) but its REMOVE 'never fired' verdict is wrong; 10 early-game gates ranked; each row has override, register, prior art and a treatment. Not verified live: no run launched."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the Den of Evil check found a hardcoded kit-less floor that no register listed; sweep Go for the other hardcoded gates. Done when: every hit has file:line, value, override, register status, prior art and a treatment.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Every hardcoded progress gate in the named packages has a row with file:line, value, override (read) and register status
- [x] #2 Summary with counts, MISSING count and the 10 most consequential for clvl 1 to Andariel
- [x] #3 Prior-art equivalent and a proposed treatment per row (no behaviour change)
<!-- AC:END -->
