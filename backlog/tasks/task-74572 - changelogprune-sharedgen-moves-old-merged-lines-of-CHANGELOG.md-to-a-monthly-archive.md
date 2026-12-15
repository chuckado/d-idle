---
id: TASK-74572
title: >-
  changelogprune: sharedgen moves old merged lines of CHANGELOG.md to a monthly
  archive
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-15T19:59:00Z'
updated_date: '2026-12-15T20:37:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: low
ordinal: 68836000
card: "changelogprune"
no_milestone: "ops lane chore, board size"
branch: agent/changelogprune
lane: next
verified: U
result: "sharedgen prune_file() generalises prune_backlog(): CHANGELOG.md over 400,000 bytes moves sg lines older than 14 days (date taken from the BACKLOG line with the same marker, BACKLOG.md or its archives; lines without a date stay) into docs/archive/CHANGELOG-merged-YYYY-MM[-NN].md (cap 200,000 bytes), archives git-added before CHANGELOG.md is replaced, archive markers count as present in add_lines. Verified offline only (unit tests, scratch-clone rehearsal of the merge.sh sequence); not verified on a real merge."
evidence: "python3 -I tools/sharedgen/test_sharedgen.py (26 tests ok); scratch clone: SHAREDGEN_PRUNE_BYTES=200000 python3 -I tools/sharedgen/sharedgen.py apply ...; git add -u; git commit: commit holds docs/archive/CHANGELOG-merged-2026-11.md, CHANGELOG.md 311623 -> 219400 bytes, 1162 lines moved, archive 92412 bytes, second run changed nothing"
owns:
  - "tools/sharedgen/sharedgen.py"
  - "tools/sharedgen/test_sharedgen.py"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Second card of the size work (coordinator decision 2026-12-15, after backlogprune and archivefix). Reuse the prune code of TASK-74567/74571; do not duplicate it. Unlike BACKLOG, CHANGELOG lines are inserted newest-first at the top of ## Unreleased.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 sharedgen prunes CHANGELOG.md like docs/BACKLOG.md (threshold, 14 days, monthly capped archive parts under docs/archive/, archive markers count as present, fail safe, git add of the archive before CHANGELOG.md is replaced)
- [x] #2 Tests cover prune, idempotency, archive-marker skip, the git add path and the error path; a rehearsal runs merge.sh's exact sequence (sharedgen apply, git add -u, commit) in a scratch clone and the commit holds the archive files
- [x] #3 Every marker of today's real CHANGELOG.md stays findable after a forced prune on a copy; archives are each under 256 KB
<!-- AC:END -->
