---
id: TASK-74479
title: 'laneui-claude: the ui lane file lanes/ui/CLAUDE.md, loaded and checked for size'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-14T19:46:00Z'
labels:
  - docs
  - chore
  - lane-ui
milestone: m-10
dependencies:
  - TASK-74478
  - TASK-74477
priority: medium
ordinal: 68779000
card: "laneui-claude"
branch: agent/laneui-claude
lane: next
verified: U
owns:
  - "lanes/"
  - "ui/CLAUDE.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the pilot lane needs its own short instruction file. Step: lanes/README.md (what a lane file is, 80 lines at most, what belongs in AGENTS.md instead), lanes/ui/CLAUDE.md from docs/research/lane-drafts/ui-CLAUDE.md, and ui/CLAUDE.md with the single line @../lanes/ui/CLAUDE.md so a session that opens a file under ui/ gets the same rules. No rule is copied from AGENTS.md: the lane file adds what is special to ui (paths, gates, the wire rule, hot files). Rollback: git revert of the merge commit; nothing else depends on it. Green checks: tools/ci/check.sh --hygiene-only (doc links); wc -l lanes/ui/CLAUDE.md is 80 or less; in a ui lane worktree after tools/ops.sh link --lane ui, a session started at the worktree root lists lanes/ui/CLAUDE.md under /memory. Done when: the boxes below hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 lanes/ui/CLAUDE.md exists, is 80 lines or fewer, and names the ui paths by pointing at tools/lanes/lanes.tsv instead of copying them
- [ ] #2 A session started at the root of a worktree linked with --lane ui shows lanes/ui/CLAUDE.md in /memory (paste the line into result:)
- [ ] #3 A session started elsewhere that reads ui/lib/app.dart loads ui/CLAUDE.md (checked once with claude -p in the worktree; paste the answer into result:)
<!-- AC:END -->
