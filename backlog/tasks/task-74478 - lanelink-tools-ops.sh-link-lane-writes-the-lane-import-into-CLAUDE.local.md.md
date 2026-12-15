---
id: TASK-74478
title: 'lanelink: tools/ops.sh link --lane writes the lane import into CLAUDE.local.md'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-14T19:45:00Z'
updated_date: '2026-12-15T22:36:00Z'
labels:
  - ops
  - chore
  - lane-ops
milestone: m-10
dependencies:
  - TASK-74472
  - TASK-74477
priority: medium
ordinal: 68778000
card: "lanelink"
branch: agent/lanelink
lane: next
verified: U
evidence: "merged via queue #3273 (commit 6fe0550, 2026-12-14); not verified live"
result: "ops.sh link --lane L validates lanes/L/CLAUDE.md first (exit 2, one line, file untouched), then writes the private import plus @lanes/L/CLAUDE.md; status prints lane L. tools/ops-link-test.sh passes (fake ops dir, red on old ops.sh). Not verified live; not wired into tools/ci/scripts.sh (not in owns)."
owns:
  - "tools/ops.sh"
  - "tools/ops-link-test.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: a lane session must load its lane file at start, and the only file that is per worktree and not committed is CLAUDE.local.md, which tools/ops.sh link rewrites today with one import line. Step: link takes an optional --lane <name>; with it the file gets a second line @lanes/<name>/CLAUDE.md (relative to the worktree root), without it the output is byte for byte today's. An unknown lane (no lanes/<name>/CLAUDE.md) stops with one line and exit 2. tools/ops.sh status prints the lane of the worktree. Rollback: git revert of the merge commit; nothing else depends on it. Green checks: sh tools/ops-link-test.sh (fake ops dir in a temp directory, no private path); tools/ci/scripts.sh; tools/preflight-local.sh. ORDER (owner, 2026-12-14): the tooling cards run one at a time, each merged before the next starts: main green first, then lanemanifest, lanelink, uici, wirepin. Done when: the boxes below hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 ops.sh link with no --lane writes exactly the one import line it writes today (test compares the bytes)
- [x] #2 ops.sh link --lane ui writes two lines and ops.sh status prints lane ui; --lane nosuch exits 2 and leaves CLAUDE.local.md unchanged (test)
- [x] #3 The test runs with a fake ops checkout from a temp directory and names no private path
<!-- AC:END -->
