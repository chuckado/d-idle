---
id: TASK-74555
title: 'sessioncap2: session cap text says hard stop at 450 turns or 24 hours'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-15T14:47:00Z'
updated_date: '2026-12-15T22:40:00Z'
labels:
  - docs
  - chore
  - lane-ops
dependencies: []
priority: low
ordinal: 68827000
card: "sessioncap2"
no_milestone: "owner rule text change"
branch: agent/sessioncap2
lane: next
verified: U
evidence: "merged via queue #3333 (commit c4577fe, 2026-12-15); not verified live"
result: "text only, nothing to verify live"
owns:
  - "AGENTS.md"
  - "lanes/coordinator/CLAUDE.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner 2026-12-15 raised the session-cap hard stop from 9 to 24 hours (turns stay 450); the hook default is already 24. The text from sessioncap1 still says 9 hours. Done when the box holds.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 AGENTS.md line 38 and lanes/coordinator/CLAUDE.md line 45 say hard stop at 450 turns or 24 hours; the warning stays at 300 turns or 6 hours
<!-- AC:END -->
