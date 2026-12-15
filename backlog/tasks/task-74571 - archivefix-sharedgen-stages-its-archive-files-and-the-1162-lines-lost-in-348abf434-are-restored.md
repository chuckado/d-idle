---
id: TASK-74571
title: >-
  archivefix: sharedgen stages its archive files, and the 1,162 lines lost in
  348abf434 are restored
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-15T19:43:00Z'
updated_date: '2026-12-15T20:12:00Z'
labels:
  - ops
  - bug
  - lane-ops
dependencies: []
priority: high
ordinal: 68835000
card: "archivefix"
no_milestone: "ops lane fix of a merged change"
branch: agent/archivefix
lane: next
fixes: main-red
verified: U
result: "Fixed and restored; verified offline only (unit tests plus a scratch-clone rehearsal of merge.sh sequence apply, git add -u, commit); not verified on a real merge."
evidence: "Rehearsal commit contained BACKLOG-merged-2026-11.md (+643) and -2026-11-02.md (+526) and BACKLOG -1162. Recovery: prune of 348abf434~1:docs/BACKLOG.md at 2026-12-15 moved 1161 sg lines; 1161 of 1161 removed markers found in archives, 0 missing, 0 archive lines still in current BACKLOG. Sizes: 2026-11.md 199904 B, 2026-11-02.md 157484 B, both under 262144 (asserted)."
owns:
  - "tools/sharedgen/sharedgen.py"
  - "tools/sharedgen/test_sharedgen.py"
  - "docs/archive/BACKLOG-merged-2026-11.md"
  - "docs/archive/BACKLOG-merged-2026-11-02.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Bug in TASK-74567 backlogprune (#3348): merge.sh runs sharedgen apply then git add -u, which stages only tracked files, so the new archive files were discarded with the merge worktree and 1,162 lines of docs/BACKLOG.md exist only in history (348abf434~1). The rehearsal ran the prune standalone, not through merge.sh, so it missed this. Hold the CHANGELOG prune card until this is merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 sharedgen git-adds every archive file it writes (before it replaces docs/BACKLOG.md; if the add fails the prune leaves BACKLOG.md untouched) so merge.sh's git add -u commits them; a test with a temp git repo runs the prune, then git add -u and a commit, and asserts the archive files are in the commit
- [x] #2 docs/archive/BACKLOG-merged-*.md are regenerated from git show 348abf434~1:docs/BACKLOG.md with the same prune function and the same rule (14 days relative to 2026-12-15) and committed as normal files, each under the 256 KB guard
- [x] #3 Every sg marker removed by 348abf434 is findable in the committed archives (script output in the evidence: line)
<!-- AC:END -->
