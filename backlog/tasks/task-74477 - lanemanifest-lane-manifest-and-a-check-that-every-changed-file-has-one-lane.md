---
id: TASK-74477
title: 'lanemanifest: lane manifest and a check that every changed file has one lane'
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
  - TASK-74465
  - TASK-74466
priority: medium
ordinal: 68777000
card: "lanemanifest"
branch: agent/lanemanifest
lane: next
verified: U
evidence: "merged via queue #3271 (commit 69b4b25, 2026-12-14); not verified live"
owns:
  - "tools/lanes/"
  - "tools/ci/check.sh"
exclusive: []
contracts: []
result: "tools/lanes/lanes.tsv (draft manifest + optional area field), check.py (--lane-of, --list, FAIL on unmatched/malformed/duplicate, WARN on two code lanes and card label mismatch), test_check.py (12 tests), wired into tools/ci/check.sh hygiene. Offline; not verified live (no game involved)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: lanes are path ownership, so one file must say which lane every path belongs to, and a branch must be told when it leaves its lane. Step (tooling only, no code moves): tools/lanes/lanes.tsv (start from docs/research/lane-drafts/lanes-draft.tsv, longest prefix wins) and tools/lanes/check.py with tests, called from tools/ci/check.sh in the hygiene part. FAIL: a tracked or changed file that no rule matches, a malformed line, two lines with the same prefix. WARN only for now: a branch whose diff touches two code lanes besides core, and a card whose lane-* label differs from the lane of its owns: paths (the pilot report decides when the WARN becomes a FAIL). ROOM FOR AREAS (owner note 2026-12-14): another agent may add an AREAS level under the lanes (branch agent/areas). The manifest format therefore accepts an optional third tab-separated field area on any line (a lowercase name, letters, digits and dashes); the lane checks ignore it; a malformed area fails like any malformed line. Nothing in this card assigns areas. Rollback: git revert of the merge commit; nothing else depends on it. Green checks: python3 -I tools/lanes/test_check.py; tools/ci/check.sh --hygiene-only; tools/preflight-local.sh. ORDER (owner, 2026-12-14): the tooling cards run one at a time, each merged before the next starts: main green first, then lanemanifest, lanelink, uici, wirepin. Start only when the CI of main is green. Done when: the boxes below hold on main.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 python3 -I tools/lanes/check.py exits 0 on main and prints the lane of every changed file of the branch
- [x] #2 Adding a new top-level file that no rule matches makes tools/ci/check.sh --hygiene-only exit 1 and name the file (test in tools/lanes/test_check.py)
- [x] #3 A branch that changes ui/ and internal/bot/ gets a WARN line naming both lanes; a branch that changes ui/ only gets none (test)
- [x] #4 tools/lanes/check.py --lane-of <path> and --list <lane> work, so a lane session can ask what it owns
- [x] #5 The manifest accepts an optional third field area per path and ignores it for lane checks: a sample line with an area (ui/lib/panels/<TAB>ui<TAB>panels) gives the same lane answers as without it, and a line with a malformed area (upper case, a space or a fourth field) makes check.py exit 1 and name the line (both cases in tools/lanes/test_check.py)
<!-- AC:END -->
