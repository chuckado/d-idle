---
id: TASK-44700
title: 'baaldrill: can the baal-restart drill setup set the progression byte (research)'
status: Done
assignee:
  - live-agent
created_date: '2026-12-10T23:00:00Z'
updated_date: '2026-12-10T23:00:00Z'
labels:
  - ops
  - drill
dependencies: []
priority: medium
ordinal: 4470000
card: "baaldrill"
no_milestone: "one-off research note"
branch: agent/baaldrill
lane: next
verified: U
owns:
  - "docs/research/baal-restart-drill-setup-2026-12-10.md"
exclusive: []
contracts: []
controls: "docs only; no game, no code"
evidence: "docs/research/baal-restart-drill-setup-2026-12-10.md"
result: "No setup verb writes header 0x25 or 0xA8; the d2s editor and d2cheat unlock-difficulty can, offline before launch (Route A, needs a new scenario field). Docs only, not run live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Find out whether Proving Ground setup can set the progression byte for drill.act5.baal-restart and name the minimal addition.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria

<!-- AC:BEGIN -->
- [x] #1 Note names the verbs that do and do not write 0x25 and 0xA8 with file:line
- [x] #2 Minimal addition and CHEATED scope stated
<!-- AC:END -->
