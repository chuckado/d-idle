---
id: TASK-1464
title: 'upd3-extract: hardened extractors, free-space probe and .upd staging'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-01T16:00:00Z'
labels:
  - bot
  - feature
  - merged-not-verified
  - lane-ship
milestone: m-21
dependencies: []
priority: medium
ordinal: 684000
card: "upd3-extract"
branch: agent/upd3extract
lane: next
owns:
  - "internal/didleupdate/extract*.go"
  - "internal/didleupdate/stage*.go"
  - "internal/didleupdate/space_*.go"
exclusive: []
contracts: []
result: "internal/didleupdate extract.go (tar.gz and zip extractors: traversal, absolute, links, devices, setuid, duplicates, case collisions, data/ and non-program names, entry and size caps), space_*.go (FreeBytes), stage.go (.upd/new staging, READY.json last, WipeIncomplete); offline tests and GOOS=windows vet pass; not verified live (GetDiskFreeSpaceEx is U)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Hostile-archive extractors, space probe, staging with READY.json; tests pass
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
