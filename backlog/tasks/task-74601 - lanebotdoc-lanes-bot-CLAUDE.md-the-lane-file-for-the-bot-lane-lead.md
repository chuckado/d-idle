---
id: TASK-74601
title: 'lanebotdoc: lanes/bot/CLAUDE.md, the lane file for the bot lane lead'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-16T15:02:00Z'
labels:
  - docs
  - chore
dependencies: []
priority: high
ordinal: 68855000
card: "lanebotdoc"
no_milestone: "lane pilot, third lane after ui and ops (owner request 2026-12-16)"
branch: agent/lanebotdoc
lane: next
verified: U
owns:
  - "lanes/bot/CLAUDE.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the owner approved a bot lane session on 2026-12-16 because ui and ops lanes worked and the coordinator is the bottleneck. Done when a lane-bot session can start from this file.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 lanes/bot/CLAUDE.md exists, at most 80 lines (lanes/check-size.sh), same shape as lanes/ops/CLAUDE.md: owns, cards, gates, hot file goal.go, earned-run handoff to the lab lane, safety, handoff file
- [ ] #2 tools/ops.sh link --lane bot works with it (check tools/ops.sh) and tools/preflight-local.sh is clean
<!-- AC:END -->
