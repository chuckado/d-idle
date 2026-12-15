---
id: TASK-74564
title: >-
  backlogsize: the 1 MB file rule in the hygiene check exempts the generated
  docs/BACKLOG.md
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-15T18:39:00Z'
updated_date: '2026-12-15T22:42:00Z'
labels:
  - ops
  - bug
  - lane-ops
dependencies: []
priority: high
ordinal: 68832000
card: "backlogsize"
no_milestone: "blocks every merge: main docs/BACKLOG.md is 1048480 bytes, limit 1048576"
branch: agent/backlogsize
lane: now
verified: U
evidence: "merged via queue #3344 (commit 2a2c834, 2026-12-15); not verified live"
result: "check.sh exempts only docs/BACKLOG.md via size_exempt(); test_checksize.sh proves it. Not verified live: no real >1 MB merge exercised. test_checksize.sh is not wired into tools/ci/scripts.sh (not in owns)."
owns:
  - "tools/ci/check.sh"
  - "tools/ci/test_checksize.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: tools/ci/check.sh line 25 fails any tracked file over 1 MB outside testdata. The generated docs/BACKLOG.md is 1,048,480 bytes on main (96 bytes under) and every merge adds a generated line, so every next merge fails hygiene (queue #3342 packlinux failed on it 2026-12-15). Exempt the generated BACKLOG.md (its size follows the board) and keep the rule for everything else; a follow-up card may archive old BACKLOG lines. Done when the boxes hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 tools/ci/check.sh skips the 1 MB rule only for docs/BACKLOG.md (comment says why and that it is generated); any other file over 1 MB outside testdata still fails
- [x] #2 tools/ci/test_checksize.sh proves both: a 1.1 MB docs/BACKLOG.md passes, a 1.1 MB docs/other.md fails; tools/preflight-local.sh clean
<!-- AC:END -->
