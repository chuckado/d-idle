---
id: TASK-53100
title: 'runfabort: Mac soak run-F abort diagnosis and run-G plan'
status: Done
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
result: "Closed by owner chat 'all of them' 2026-12-12 (all criteria evidenced on main): Run F aborted at 4 h by tripwire 8 (merc): bot never logged the free-rogue claim after Blood Raven (gate unknown, U); harness tripwire stale vs owner merc decision; recommends run G with TRIP_MERC_GRACE_S env waiver. Read-only diagnosis, nothing live changed."
branch: agent/runfabort
lane: next
owns:
  - "docs/probes/mac-soak-runF-abort-2026-12-10.md"
exclusive: []
contracts: []
evidence: "docs/probes/mac-soak-runF-abort-2026-12-10.md (74 lines, sections at lines 5,12,20,26); merge 3967fbd34 'Merge agent/runfabort'"
verified: offline
closed_by: owner 2026-12-12 chat 'all of them'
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
