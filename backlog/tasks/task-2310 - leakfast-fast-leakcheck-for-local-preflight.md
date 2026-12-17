---
id: TASK-2310
title: 'leakfast: fast leakcheck (-base mode, cached binary) for local preflight'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-05T12:00:00Z'
updated_date: '2026-12-05T12:00:00Z'
labels:
  - ops
  - chore
  - merged-not-verified
  - lane-ops
dependencies: []
priority: medium
ordinal: 735000
card: "leakfast"
no_milestone: "load relief on the worker host"
branch: agent/leakfast
lane: next
verified: offline
owns:
  - "cmd/leakcheck/"
  - "tools/leakcheck.sh"
  - "tools/preflight-local.sh"
  - "tools/precommit-cards.sh"
  - ".gitignore"
  - "backlog/tasks/task-2310 - leakfast-fast-leakcheck-for-local-preflight.md"
evidence: "go test ./cmd/leakcheck (TestBaseModeScansOnlyChangedFiles: changed leak found, unchanged pre-existing leak not scanned in -base but found in the full scan, staged mode ok); timings on this branch: before go run full 133 s wall / 103 s cpu, before go run range 0.16 s; after cached -base 0.06 s / 0.07 s cpu; the full scan is unchanged (about 104 s wall, 93 s cpu, the scan itself, not the build)"
result: "leakcheck -base REF scans only files changed against REF (REF...HEAD, index, worktree); tools/leakcheck.sh builds the command once into tools/leakcheck-bin (gitignored, keyed by source hash); preflight-local.sh and precommit-cards.sh use it; the full scan (-mode fail without -base) is unchanged for the merge queue. Ops follow-up (owner merges agent/leakfast-ops): mergeq preflight calls the cached binary instead of go run. Verified offline, no game."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: every agent preflight ran the full leakcheck (about 100 s of CPU) and `go run` rebuilt it per call; four at once loaded the worker host. Done when: local runs scan only the diff with a cached binary, the queue keeps the full scan.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 -base REF mode with tests (changed leak found, unchanged leak skipped, full scan still finds it, staged mode)
- [x] #2 tools/leakcheck.sh cached binary; preflight-local.sh and precommit-cards.sh use it
- [x] #3 Before/after time and CPU measured
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
