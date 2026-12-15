---
id: TASK-74567
title: >-
  backlogprune: sharedgen moves old merged lines of docs/BACKLOG.md to a monthly
  archive
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-15T19:13:00Z'
updated_date: '2026-12-15T19:47:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 68834000
card: "backlogprune"
no_milestone: "ops lane chore, board size"
branch: agent/backlogprune
lane: next
verified: U
evidence: "merged via queue #3348 (commit b6ff016, 2026-12-15); not verified live"
owns:
  - "tools/sharedgen/sharedgen.py"
  - "tools/sharedgen/test_sharedgen.py"
  - "tools/ci/check.sh"
exclusive: []
contracts: []
result: "merged, rehearsed on copies and on a real prune in the worktree (reverted), not verified on a real merge. BACKLOG.md 1049936 to 692820 bytes, 1161 lines moved into 2 archive parts capped at 200000 bytes (BACKLOG-merged-2026-11.md 199904, BACKLOG-merged-2026-11-02.md 157484), 2438 of 2438 markers findable, second run no-op; tools/ci/check.sh --hygiene-only ok and leakcheck 0 hits on the pruned tree; board.py validate 0 errors (all 5 backlog: names still present), tools/backlog/check.py 0 findings. Threshold 900000 bytes, 14 days; 1 MB exemption kept."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator decision 2026-12-15: no hand commit of docs/BACKLOG.md; the first merge after this lands does the one-time truncation by the normal generated commit. Monthly archive files. CHANGELOG.md is a second card after this one is on main. A sharedgen bug blocks every merge, so test on real copies and fail safe.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 sharedgen prunes inside the merge step: when docs/BACKLOG.md is over a threshold it moves sg lines older than N days to docs/archive/BACKLOG-merged-YYYY-MM.md, leaves every marker findable, and a second run is a no-op
- [x] #2 add_lines() treats a marker in an archive file as already present; on any error the file is left untouched
- [x] #3 test_sharedgen.py covers prune, idempotency, the archive-marker skip and the error path; a dry run on a copy of today's real BACKLOG.md and CHANGELOG.md prints what it would move and ends under the threshold
- [x] #4 tools/contrib/board.py (line ~114) and tools/backlog/check.py (line ~336) were run on the pruned copy and the outcome is in the card result; the 1 MB exemption in tools/ci/check.sh is NOT removed
<!-- AC:END -->
