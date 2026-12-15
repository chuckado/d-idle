---
id: TASK-62619
title: 'flakes2: pacing test strict cadence check always runs'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-11T18:15:00Z'
updated_date: '2026-12-15T21:03:00Z'
labels:
  - bot
  - bug
dependencies: []
priority: medium
ordinal: 59505000
card: "flakes2"
no_milestone: "test hardening follow-up"
branch: agent/flakes2
lane: next
verified: U
evidence: "merged via queue #2950 (commit 5a89107, 2026-12-11); not verified live"
owns:
  - "cmd/d2dview/pacing_test.go"
  - "backlog/tasks/task-61803 - flakes-harden-d2dview-pacing-and-sni-registration-tests.md"
  - "internal/dbusmini/sni/sni_test.go"
exclusive: []
contracts: []
result: "The pacing writer is driven in lockstep with the client, so the strict one-step cadence check runs every time: 20 of 20 runs on an idle test host and 20 of 20 under 16 busy loops (before: 0 of 20 loaded, skipped). A stamp one step late fails it 3 of 3. Not verified live (offline test)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the strict check skipped in 20 of 20 loaded runs. Done when: writer driven in lockstep, mutation fails.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 strict cadence check runs in every loaded run (20 of 20)
<!-- AC:END -->
