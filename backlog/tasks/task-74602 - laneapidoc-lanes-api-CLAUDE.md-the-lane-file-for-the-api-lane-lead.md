---
id: TASK-74602
title: 'laneapidoc: lanes/api/CLAUDE.md, the lane file for the api lane lead'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-16T15:18:00Z'
updated_date: '2026-12-16T15:44:00Z'
labels:
  - docs
  - chore
dependencies: []
priority: high
ordinal: 68856000
card: "laneapidoc"
no_milestone: "lane pilot, fourth lane after ui, ops, bot (owner request 2026-12-16)"
branch: agent/laneapidoc
lane: next
verified: U
owns:
  - "lanes/api/CLAUDE.md"
exclusive: []
contracts: []
result: "docs only; lanes/api/CLAUDE.md written (38 lines), not verified live (no live step)"
evidence: "lanes/check-size.sh ok; tools/ops.sh link --lane api ok; tools/preflight-local.sh clean"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the owner decided on 2026-12-16 to migrate fully to lane-based development; api is the next lane after bot and lab. Done when a lane-api session can start from this file.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 lanes/api/CLAUDE.md exists, at most 80 lines (lanes/check-size.sh), same shape as lanes/bot/CLAUDE.md: owns, cards, wire-contract rules, gates, handoff to ui lane through cards, handoff file
- [x] #2 tools/ops.sh link --lane api accepts it and tools/preflight-local.sh is clean
<!-- AC:END -->
