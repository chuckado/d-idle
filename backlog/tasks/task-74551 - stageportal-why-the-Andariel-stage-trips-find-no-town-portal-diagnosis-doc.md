---
id: TASK-74551
title: 'stageportal: why the Andariel stage trips find no town portal (diagnosis doc)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-15T14:32:00Z'
labels:
  - bot
  - probe
  - lane-bot
dependencies: []
priority: high
ordinal: 68825000
card: "stageportal"
no_milestone: "diagnosis before a fix card"
branch: agent/stagediag
lane: next
verified: U
controls: TODO
owns:
  - "docs/probes/andariel-stage-portal-2026-12.md"
result: "diagnosis doc written from code and the recert bot logs; offline, nothing run live; claims tagged V or U"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: docs/probes/earned-andariel-recert-2026-12-15.md: 12 of 43 stage trips (6101) and 7 of 47 (6102) failed with 'town: no town portal available'; each ended the attempt. Offline diagnosis from the bot logs and code (read-only); the fix is a follow-up card with exact owns. Done when the boxes hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/probes/andariel-stage-portal-2026-12.md names the code path that raises 'no town portal available' at the stage, why the portal is missing (tome empty, scroll count, cast failure), with log lines as evidence, each claim VERIFIED or UNVERIFIED
- [x] #2 the doc lists the exact files and tests a fix card must own
<!-- AC:END -->
