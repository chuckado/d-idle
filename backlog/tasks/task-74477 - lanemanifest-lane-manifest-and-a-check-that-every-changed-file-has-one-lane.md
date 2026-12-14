---
id: TASK-74477
title: 'lanemanifest: lane manifest and a check that every changed file has one lane'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-14T19:45:00Z'
labels:
  - ops
  - chore
  - lane-ops
milestone: m-10
dependencies:
  - TASK-74465
  - TASK-74466
priority: medium
ordinal: 68777000
card: "lanemanifest"
branch: agent/lanemanifest
lane: next
verified: U
owns:
  - "tools/lanes/"
  - "tools/ci/check.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: lanes are path ownership, so one file must say which lane every path belongs to, and a branch must be told when it leaves its lane. Step (tooling only, no code moves): tools/lanes/lanes.tsv (start from docs/research/lane-drafts/lanes-draft.tsv, longest prefix wins) and tools/lanes/check.py with tests, called from tools/ci/check.sh in the hygiene part. FAIL: a tracked or changed file that no rule matches, a malformed line, two lines with the same prefix. WARN only for now: a branch whose diff touches two code lanes besides core, and a card whose lane-* label differs from the lane of its owns: paths (the pilot report decides when the WARN becomes a FAIL). Rollback: git revert of the merge commit; nothing else depends on it. Green checks: python3 -I tools/lanes/test_check.py; tools/ci/check.sh --hygiene-only; tools/preflight-local.sh. Done when: the boxes below hold on main.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 python3 -I tools/lanes/check.py exits 0 on main and prints the lane of every changed file of the branch
- [ ] #2 Adding a new top-level file that no rule matches makes tools/ci/check.sh --hygiene-only exit 1 and name the file (test in tools/lanes/test_check.py)
- [ ] #3 A branch that changes ui/ and internal/bot/ gets a WARN line naming both lanes; a branch that changes ui/ only gets none (test)
- [ ] #4 tools/lanes/check.py --lane-of <path> and --list <lane> work, so a lane session can ask what it owns
<!-- AC:END -->
