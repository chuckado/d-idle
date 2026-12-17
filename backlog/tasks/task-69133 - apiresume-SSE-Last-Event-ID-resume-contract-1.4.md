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
result: "2026-12-17 offline check from main (worktree api-verify-b2): cursor read from Last-Event-ID header or ?since= (eventCursor in http_view.go); TestEventsResume covers in-ring replay (resumed flag), query spelling, at head; TestEventsResumeOlderThanRing the gap flag; TestEventsOldContractClientStillParses the old client; contract section 'Event stream resume (contract 1.4)' in docs/contracts/watch-api/vq.md. Contract constant is 1.7 now. Not verified live."
branch: agent/apiresume
lane: next
verified: "offline"
evidence: "go vet ./internal/watch; go test -p 1 -count=1 -run 'TestEventsResume|TestEventsOld' ./internal/watch: ok"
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
