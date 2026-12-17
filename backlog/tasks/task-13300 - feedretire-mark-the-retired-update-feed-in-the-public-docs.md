---
id: TASK-13300
title: 'feedretire: mark the retired update feed in the public docs'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-07T18:00:00Z'
updated_date: '2026-12-07T18:00:00Z'
labels:
  - ops
  - chore
  - merged-not-verified
  - lane-ship
dependencies: []
priority: medium
ordinal: 735000
card: "feedretire"
no_milestone: "docs only"
branch: agent/feedretire
lane: next
verified: offline
owns:
  - "docs/friend-feed.md"
  - "docs/archive/friend-feed.md"
  - "docs/friend-guide.md"
  - "docs/self-update-release.md"
  - "README.md"
  - "tools/release/feed-publish.sh"
evidence: "tools/preflight-local.sh"
result: "Update feed retired 2026-12-07: friend-feed.md archived with RETIRED banner and stub, friend-guide and README say no feed is running and a new update path is planned, retired comment in feed-publish.sh. standalone-update, self-update-didle, self-update-drill and arch describe no feed, left unchanged. Docs only, no behaviour change."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the update feed was removed by the owner on 2026-12-07. Done when: docs say so.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 feed docs bannered or archived, README and friend guide accurate
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
