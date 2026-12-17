---
id: TASK-1463
title: 'upd2-fetch: didle update fetch client (allow-list, channel, ETag, capped verified download)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-01T15:59:00Z'
labels:
  - bot
  - feature
  - merged-not-verified
  - lane-ship
dependencies:
  - TASK-1462
priority: medium
ordinal: 684000
card: "upd2-fetch"
no_milestone: "slice 2 of the standalone self-update design"
branch: agent/upd2fetch
lane: next
result: "internal/didleupdate/fetch.go: Client.Check (allow-list, didle-v* filter, rc channel, ETag, rate-limit messages, signature verified before parse) and Client.Download (size-capped, streaming SHA-256); httptest tests pass; no live GitHub, not verified live."
evidence: "go test -p 1 ./internal/didleupdate (fetch_test.go)"
owns:
  - "internal/didleupdate/fetch*.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Slice 2 of docs/design/standalone-selfupdate-2026-12-01.md section 13. Done when tests pass.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Fetch client: allow-list, didle-v* filter, channel, ETag, rate-limit, capped verified download, tests pass
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill
- [x] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
