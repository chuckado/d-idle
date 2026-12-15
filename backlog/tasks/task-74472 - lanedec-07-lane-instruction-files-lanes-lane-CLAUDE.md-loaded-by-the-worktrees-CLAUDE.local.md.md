---
id: TASK-74472
title: 'lanedec-07: lane instruction files: lanes/<lane>/CLAUDE.md, loaded by the worktree''s CLAUDE.local.md'
status: Done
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
verified: offline
result: "DECIDED. One committed lane file at lanes/<lane>/CLAUDE.md, imported by the lane worktree's gitignored CLAUDE.local.md; sessions start at the worktree root; ui/CLAUDE.md is one import line. Reason: a lane is many directories and CLAUDE.local.md is the one per-worktree file. Owner answered 2026-12-14 (popup, relayed by the coordinator): accepted the recommendation. Owner reviewed 2026-12-14 (one by one, relayed by the coordinator): KEPT: lanes/<lane>/CLAUDE.md imported through the worktree's CLAUDE.local.md. The docs/decisions.md line is drafted in docs/research/lanes-decisions-lines-draft-2026-12-14.md for the owner to check; the coordinator files it (agents may not edit that file); box 2 stays open until it is filed. FILED 2026-12-14 by card lanesfile (TASK-74506): docs/decisions.md index line, approved by the owner as written."
evidence: "Claude Code 2.1.328, throwaway repo, headless runs: root start loads CLAUDE.md and the CLAUDE.local.md import; a subdirectory start does not load the import; nested ui/CLAUDE.md loads when a file under ui/ is read."
owns:
  - "docs/research/lanes-proposal-2026-12-14.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: structural decision 07 of the lane split (answered by the owner on 2026-12-14, see result:). Question and recommendation: Where does a lane's CLAUDE.md live and how does a session load it? Recommendation: one committed file per lane at lanes/<lane>/CLAUDE.md (80 lines at most), imported by the gitignored CLAUDE.local.md of that lane's worktree (tools/ops.sh link --lane <lane> writes the line). Sessions start at the worktree root. ui/CLAUDE.md is one import line so any session that opens a file under ui/ gets the ui rules too. Evidence: Run on Claude Code 2.1.328 in a throwaway repo: from the root, CLAUDE.md and the CLAUDE.local.md import both load; from a subdirectory the root CLAUDE.local.md import did NOT load; a nested ui/CLAUDE.md loads when a file under ui/ is read; a .claude/rules file with paths: loads only when a matching file is read. /.claude/ is gitignored here, so rules files cannot be committed without changing .gitignore. Consumer: the lane pilot cards (see docs/research/lanes-proposal-2026-12-14.md, section 14, item 7). Done when: the owner answered and the coordinator wrote the answer into result: with the date. Agents may not edit docs/decisions.md: the coordinator files the index line there after the answer.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The owner's answer is written in result: with its date and source (chat or popup)
- [x] #2 The coordinator filed the one-line entry in docs/decisions.md, or result: says why no entry is needed
<!-- AC:END -->
