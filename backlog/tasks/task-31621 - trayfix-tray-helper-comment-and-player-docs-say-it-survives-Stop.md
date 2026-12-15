---
id: TASK-31621
title: 'trayfix: tray helper comment and player docs say it survives Stop'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T17:00:00Z'
updated_date: '2026-12-15T20:44:00Z'
labels:
  - docs
  - chore
dependencies: []
priority: medium
ordinal: 30801000
card: "trayfix"
no_milestone: "small doc fix"
branch: agent/trayfix
lane: next
verified: U
evidence: "merged via queue #2704 (commit db0fc68, 2026-12-10); not verified live"
owns:
  - "cmd/didlebundle/main.go"
  - "docs/standalone-quickstart.md"
  - "docs/releases/0.1.7-draft.md"
exclusive: []
contracts: []
result: "Comment in main.go and the player guide plus 0.1.7 draft now say the tray helper outlives Stop until Quit d.idle; comments and docs only, effcfg hash unchanged (bfaf8094fdc6). Not run on Windows."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Comment and docs say the tray helper survives Stop until Quit
<!-- AC:END -->
