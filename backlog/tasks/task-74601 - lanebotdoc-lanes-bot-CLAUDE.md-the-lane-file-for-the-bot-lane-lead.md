---
id: TASK-74601
title: 'lanebotdoc: lanes/bot/CLAUDE.md, the lane file for the bot lane lead'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-16T15:02:00Z'
updated_date: '2026-12-16T15:22:00Z'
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
result: "lanes/bot/CLAUDE.md written (39 lines); docs only, not verified live"
evidence: "lanes/check-size.sh clean; tools/ops.sh link --lane bot reads lanes/bot/CLAUDE.md (file-exists check, ops.sh lines 30-38); tools/preflight-local.sh"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the owner approved a bot lane session on 2026-12-16 because ui and ops lanes worked and the coordinator is the bottleneck. Done when a lane-bot session can start from this file.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 lanes/bot/CLAUDE.md exists, at most 80 lines (lanes/check-size.sh), same shape as lanes/ops/CLAUDE.md: owns, cards, gates, hot file goal.go, earned-run handoff to the lab lane, safety, handoff file
- [x] #2 tools/ops.sh link --lane bot works with it (check tools/ops.sh) and tools/preflight-local.sh is clean
<!-- AC:END -->
