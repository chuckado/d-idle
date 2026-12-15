---
id: TASK-74572
title: 'changelogprune: sharedgen moves old merged lines of CHANGELOG.md to a monthly archive'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-15T19:59:00Z'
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
- [ ] #1 sharedgen prunes CHANGELOG.md like docs/BACKLOG.md (threshold, 14 days, monthly capped archive parts under docs/archive/, archive markers count as present, fail safe, git add of the archive before CHANGELOG.md is replaced)
- [ ] #2 Tests cover prune, idempotency, archive-marker skip, the git add path and the error path; a rehearsal runs merge.sh's exact sequence (sharedgen apply, git add -u, commit) in a scratch clone and the commit holds the archive files
- [ ] #3 Every marker of today's real CHANGELOG.md stays findable after a forced prune on a copy; archives are each under 256 KB
<!-- AC:END -->
