---
id: TASK-74548
title: >-
  sessioncap1: AGENTS.md session cap text says warn at 300 turns or 6 hours,
  hard stop at 450 or 9
status: Done
assignee:
  - credit-runner
created_date: '2026-12-15T13:00:00Z'
updated_date: '2026-12-15T22:39:00Z'
labels:
  - docs
  - chore
  - lane-ops
dependencies: []
priority: low
ordinal: 68823000
card: "sessioncap1"
no_milestone: "owner rule text change"
branch: agent/sessioncap
lane: next
verified: U
evidence: "merged via queue #3327 (commit b12e890, 2026-12-15); not verified live"
result: "AGENTS.md and lanes/coordinator/CLAUDE.md updated; text only, nothing to verify live"
owns:
  - "AGENTS.md"
  - "lanes/coordinator/CLAUDE.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner 2026-12-15 changed the session-cap hook to warn at 300 turns or 6 hours and refuse launches only at 450 turns or 9 hours (hook ~/.claude/hooks/session-cap.py). AGENTS.md line 'Coordinator sessions stop at 300 turns...' must say so. Done when the boxes hold. The same text is in lanes/coordinator/CLAUDE.md line 45 ('Cap: 300 turns or 6 hours').
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 AGENTS.md session line and lanes/coordinator/CLAUDE.md line 45 say: warn at 300 turns or 6 hours, hard stop (launch refused) at 450 turns or 9 hours; handoff stays the last act
<!-- AC:END -->
