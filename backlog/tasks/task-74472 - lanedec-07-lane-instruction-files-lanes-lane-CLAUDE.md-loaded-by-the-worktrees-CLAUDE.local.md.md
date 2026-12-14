---
id: TASK-74472
title: 'lanedec-07: lane instruction files: lanes/<lane>/CLAUDE.md, loaded by the worktree''s CLAUDE.local.md'
status: Proposed
assignee:
  - user
created_date: '2026-12-14T19:43:00Z'
labels:
  - docs
  - research
  - lane-ops
milestone: m-10
dependencies: []
priority: high
ordinal: 68772000
card: "lanedec-07"
branch: agent/lanedec-07
lane: waiting-owner
lane_note: "owner decision 07: lane instruction files: lanes/<lane>/CLAUDE.md, loaded by the worktree's CLAUDE.local.md"
verified: U
owns:
  - "docs/research/lanes-proposal-2026-12-14.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: structural decision 07 of the lane split, waiting for the owner. Question and recommendation: Where does a lane's CLAUDE.md live and how does a session load it? Recommendation: one committed file per lane at lanes/<lane>/CLAUDE.md (80 lines at most), imported by the gitignored CLAUDE.local.md of that lane's worktree (tools/ops.sh link --lane <lane> writes the line). Sessions start at the worktree root. ui/CLAUDE.md is one import line so any session that opens a file under ui/ gets the ui rules too. Evidence: Run on Claude Code 2.1.328 in a throwaway repo: from the root, CLAUDE.md and the CLAUDE.local.md import both load; from a subdirectory the root CLAUDE.local.md import did NOT load; a nested ui/CLAUDE.md loads when a file under ui/ is read; a .claude/rules file with paths: loads only when a matching file is read. /.claude/ is gitignored here, so rules files cannot be committed without changing .gitignore. Consumer: the lane pilot cards (see docs/research/lanes-proposal-2026-12-14.md, section OPEN QUESTIONS FOR THE OWNER, item 7). Done when: the owner answered and the coordinator wrote the answer into result: with the date. Agents may not edit docs/decisions.md: the coordinator files the index line there after the answer.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The owner's answer is written in result: with its date and source (chat or popup)
- [ ] #2 The coordinator filed the one-line entry in docs/decisions.md, or result: says why no entry is needed
<!-- AC:END -->
