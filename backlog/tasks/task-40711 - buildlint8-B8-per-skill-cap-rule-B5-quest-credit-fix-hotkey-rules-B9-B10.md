---
id: TASK-40711
title: 'buildlint8: B8 per-skill cap rule, B5 quest-credit fix, hotkey rules B9 B10'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T20:27:00Z'
updated_date: '2026-12-15T20:46:00Z'
labels:
  - bot
  - bot-fix
dependencies: []
priority: medium
ordinal: 36901000
card: "buildlint8"
no_milestone: "follow-up of buildlint, decomp71 finding"
branch: agent/buildlint8
lane: next
verified: U
evidence: "merged via queue #2744 (commit 976785b, 2026-12-10); not verified live"
result: "B8, B9, B10 added, B5 hardened; findings allowlisted; offline, not live"
owns:
  - "internal/buildlint/"
  - "cmd/buildlint/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 B8 cap rule, allowlist of today's breaks
- [x] #2 B5 stat quest credit only from the level it is reachable
- [x] #3 B9 hotkey/main attack never bought, B10 used before first point
<!-- AC:END -->
