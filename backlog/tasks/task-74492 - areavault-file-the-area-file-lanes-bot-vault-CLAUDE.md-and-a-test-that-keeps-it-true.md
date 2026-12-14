---
id: TASK-74492
title: 'areavault-file: the area file lanes/bot/vault/CLAUDE.md and a test that keeps it true'
status: In Progress
assignee:
  - credit-runner
created_date: '2026-12-14T20:23:00Z'
labels:
  - docs
  - chore
  - lane-bot
milestone: m-10
dependencies:
  - TASK-74489
priority: medium
ordinal: 68792000
card: "areavault-file"
branch: agent/areavault-file
lane: next
verified: U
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
- [ ] #1 TestClosedAreasHaveATrueAreaFile passes: every closed area of rules.tsv has lanes/<lane>/<name>/CLAUDE.md, at most 60 lines, and every repository path it names exists
- [ ] #2 Renaming a path the file names (or deleting the file) makes the test fail and name the path
- [ ] #3 Both gate commands of the file run green as written (python3 -I tools/areas/area.py test bot/vault; the -run command for the big packages)
<!-- AC:END -->
