---
id: TASK-74492
title: >-
  areavault-file: the area file lanes/bot/vault/CLAUDE.md and a test that keeps
  it true
status: Done
assignee:
  - credit-runner
created_date: '2026-12-14T20:23:00Z'
updated_date: '2026-12-15T02:48:00Z'
labels:
  - docs
  - chore
  - lane-bot
milestone: m-10
dependencies:
  - TASK-74490
  - TASK-74491
priority: medium
ordinal: 68792000
card: "areavault-file"
branch: agent/areavault-file
lane: next
verified: offline
result: "Done offline, nothing live. lanes/bot/vault/CLAUDE.md (28 lines): what to read, the slice in the other lanes, the import rules, money and writes, the two gate commands, the hot files. tools/areas/areafile_test.go fails when a closed area has no file, when the file passes 60 lines, or when a repository path it names does not exist (mutation checks run: a missing path and a 68-line file each fail). Both gate commands were run as written: area.py test bot/vault 12 s ok; the -run command for the big packages ok. Nothing loads the file yet (U): a brief names it or CLAUDE.local.md imports it. D2_TABLES_DIR=/nonexistent go test -short -count=1 -p 1 ./tools/areas ok."
evidence: "go test ./tools/areas ok; mutation M6 'lanes/bot/vault/CLAUDE.md names internal/vaultgone/x.go, which does not exist' and 'has 68 lines, the limit is 60'; area bot/vault: 12 packages, 12 s, largest process 183 MB, ok"
owns:
  - "lanes/bot/vault/CLAUDE.md"
  - "tools/areas/areafile_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: a session that works on the vault should read 161 files, not the 2,898 of the bot lane, and should know its edges, its gates and its hot files without reading the proposal. Step (one instruction file and its test): lanes/bot/vault/CLAUDE.md under the lanes/<lane>/ layout of lanedec-07 (what to read, the slice in the other lanes, the import rules, money and writes, gates, hot files). Nothing loads it yet: a brief names it, or the worktree's CLAUDE.local.md imports it (card lanelink does that for lanes; the same switch can take an area). Green checks: go vet and D2_TABLES_DIR=/nonexistent go test -short -count=1 -p 1 on the packages named; tools/preflight-local.sh. Rollback: git revert of the merge commit. Packages: ./tools/areas. Done when: the boxes hold on main.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestClosedAreasHaveATrueAreaFile passes: every closed area of rules.tsv has lanes/<lane>/<name>/CLAUDE.md, at most 60 lines, and every repository path it names exists
- [x] #2 Renaming a path the file names (or deleting the file) makes the test fail and name the path
- [x] #3 Both gate commands of the file run green as written (python3 -I tools/areas/area.py test bot/vault; the -run command for the big packages)
<!-- AC:END -->
