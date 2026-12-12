---
id: TASK-53100
title: 'runfabort: Mac soak run-F abort diagnosis and run-G plan'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-11T03:00:00Z'
labels:
  - docs
  - research
milestone: m-24
dependencies: []
priority: medium
ordinal: 50304000
card: "runfabort"
result: "Run F aborted at 4 h by tripwire 8 (merc): bot never logged the free-rogue claim after Blood Raven (gate unknown, U); harness tripwire stale vs owner merc decision; recommends run G with TRIP_MERC_GRACE_S env waiver. Read-only diagnosis, nothing live changed."
branch: agent/runfabort
lane: next
verified: U
owns:
  - "docs/probes/mac-soak-runF-abort-2026-12-10.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Root cause of the merc tripwire abort stated with tags
- [x] #2 Relaunch options with exact command
<!-- AC:END -->
