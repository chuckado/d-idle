---
id: TASK-62613
title: >-
  drillfix: update-drill paste block keeps its Enter pause without bracketed
  paste
status: Done
assignee:
  - credit-runner
created_date: '2026-12-11T17:58:00Z'
updated_date: '2026-12-15T21:02:00Z'
labels:
  - docs
  - chore
milestone: m-23
dependencies: []
priority: medium
ordinal: 62604000
card: "drillfix"
branch: agent/drillfix
lane: next
verified: U
evidence: "merged via queue #2947 (commit 6fbb04a, 2026-12-11); not verified live"
owns:
  - "docs/process/update-drill-neo.md"
exclusive: []
contracts: []
result: "Block ran in a sandbox on the lab Mac mini (stub didle, throwaway HOME, zsh and bash, pty): no syntax or BSD problems; pasting without bracketed paste let the pause read swallow the trailing echo line, fixed by moving it inside the group. Not run on the Neo or a real feed."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Final echo moved inside the tee group so no pasted line follows the pause
- [x] #2 Sandbox run of the block on the lab Mac mini under zsh and bash with a stub didle
<!-- AC:END -->
