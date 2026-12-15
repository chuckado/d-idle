---
id: TASK-74552
title: 'mercfeed: why the merc is not fed at the Andariel stage (diagnosis doc)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-15T14:32:00Z'
labels:
  - bot
  - probe
  - lane-bot
dependencies: []
priority: medium
ordinal: 68826000
card: "mercfeed"
no_milestone: "diagnosis before a fix card"
branch: agent/stagediag
lane: next
verified: U
controls: TODO
owns:
  - "docs/probes/andariel-merc-feed-2026-12.md"
result: "diagnosis doc written from code and the recert bot logs; offline, nothing run live; claims tagged V or U"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the recert doc: 'merc not fed (no antidote or no verb)' on 12 notes of 6102 (3 on 6101); antidote logic exists but the feed verb is missing. Offline diagnosis from logs and code (read-only); fix is a follow-up card. Done when the boxes hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/probes/andariel-merc-feed-2026-12.md names the code path that logs 'merc not fed', which verb is missing and why, with log lines as evidence, each claim VERIFIED or UNVERIFIED
- [x] #2 the doc lists the exact files and tests a fix card must own
<!-- AC:END -->
