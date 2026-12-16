---
id: TASK-74595
title: >-
  backlogexempt: remove the 1 MB exemption for docs/BACKLOG.md in
  tools/ci/check.sh
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-16T04:06:00Z'
updated_date: '2026-12-16T05:43:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: low
ordinal: 68851000
card: "backlogexempt"
no_milestone: "ops follow-up"
branch: agent/backlogexempt
lane: next
verified: U
owns:
  - "tools/ci/check.sh"
  - "tools/ci/test_checksize.sh"
exclusive: []
contracts: []
result: "2026-12-15: size_exempt block and its use removed from tools/ci/check.sh; docs/BACKLOG.md is now held to the 1 MB rule like every file. test_checksize.sh now runs the real check.sh --hygiene-only in a scratch repo and asserts a 1.1 MB docs/BACKLOG.md (also docs/other.md, nested BACKLOG.md) FAILS. Margins on fresh origin/main (2adb2b636): docs/BACKLOG.md 703,040 B (< 800,000; prune at PRUNE_BYTES = 900000, 1 MB limit 345 KB away); CHANGELOG.md 312,996 B (CHANGELOG_PRUNE_BYTES = 400000). Not verified live."
evidence: "bash tools/ci/test_checksize.sh -> ok: checksize; shellcheck on test_checksize.sh clean (check.sh warnings SC2164/SC2221/SC2046 pre-exist); bash tools/ci/check.sh --hygiene-only; tools/preflight-local.sh"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Numbers 2026-12-15 on origin/main: 702,697 bytes now (prune at 900,000: 197 KB margin; 1 MB limit: 345 KB). Before the prune work it grew about 17-28 KB per day (993,934 / 1,021,582 / 1,038,770 on the last three days), so about 8 days to the next prune and about 13 days to 1 MB if pruning broke. tools/ci/check.sh is a protected path (only added checks allowed): the coordinator must confirm removing an exemption counts as allowed.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 size_exempt block removed; check.sh test passes; docs/BACKLOG.md under 1 MB on fresh main at merge time
- [x] #2 preflight clean; result and evidence filled
<!-- AC:END -->
