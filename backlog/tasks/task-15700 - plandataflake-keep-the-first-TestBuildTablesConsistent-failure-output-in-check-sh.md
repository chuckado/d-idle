---
id: TASK-15700
title: 'plandataflake: keep the first TestBuildTablesConsistent failure output in check.sh'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-07T22:40:00Z'
updated_date: '2026-12-07T22:40:00Z'
labels:
  - ops
  - chore
  - merged-not-verified
dependencies: []
priority: low
ordinal: 735000
card: "plandataflake"
no_milestone: "flake investigation of the macdmg preflight"
branch: agent/plandataflake
lane: next
verified: U
owns:
  - "tools/ci/check.sh"
  - "internal/plandata/consistency_test.go"
evidence: "go test -count=50, -race -count=10 and -cpu 1,4 -count=10 of TestBuildTablesConsistent on the worker host: all pass, no repro"
result: "Not reproduced (70 runs). The test has no map-order, parallel or goroutine dependence (findings are deduped and sorted). check.sh ran the test with output discarded and then reran it, so the first failure was lost; it now prints the first run. The test logs its input counts on failure. Cause of the one failure unknown. NOT verified: the cause."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: one preflight failure of TestBuildTablesConsistent passed on rerun and the first output was discarded. Done when: check.sh keeps it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 check.sh prints the first failing run of the consistency test
- [x] #2 the test logs its inputs on failure
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
