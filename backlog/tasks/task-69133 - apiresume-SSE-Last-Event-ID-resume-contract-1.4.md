---
id: TASK-69133
title: 'apiresume: SSE Last-Event-ID resume, contract 1.4'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-12T02:36:00Z'
updated_date: '2026-12-15T21:13:00Z'
labels:
  - watch
  - feature
  - lane-api
milestone: m-19
dependencies: []
priority: medium
ordinal: 68714000
card: "apiresume"
result: "SSE honours Last-Event-ID or ?since= (replay, resumed or gap flag on hello), contract 1.4; /api/log seq already existed since 1.2 (per-tab space, documented). Offline tests only, not verified live."
branch: agent/apiresume
lane: next
verified: U
evidence: "merged via queue #3045 (commit cea17a3, 2026-12-12); not verified live"
owns:
  - "internal/watch/hub.go"
  - "internal/watch/http_view.go"
  - "internal/watch/views.go"
  - "internal/watch/events_resume_test.go"
  - "internal/watch/apiadd_test.go"
  - "internal/watch/testdata/config.json"
  - "docs/watch.md"
  - "docs/contracts/watch-api/vq.md"
exclusive: []
contracts:
  - "watch-api"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 SSE replays retained bumps after Last-Event-ID, gap marker otherwise
- [x] #2 contract 1.4 documented, old-contract client parses
<!-- AC:END -->
