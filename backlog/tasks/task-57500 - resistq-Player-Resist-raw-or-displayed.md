---
id: TASK-57500
title: 'resistq: Player.Resist raw or displayed (docs)'
status: Done
assignee:
  - live-agent
created_date: '2026-12-11T00:00:00Z'
labels:
  - docs
  - research
milestone: m-21
dependencies: []
priority: low
card: "resistq"
owns:
  - "docs/research/player-resist-raw-vs-displayed-2026-12-11.md"
exclusive: []
branch: "agent/resistq"
agent: "resistq"
result: "Docs only, no run: memory backend Player.Resist is raw (S), d2d backend is displayed (V-d2d); bot gates assume raw everywhere (B1-B4); SME floors are displayed. Not verified live."
live: ""
merge_hash: ""
overlap: ""
contracts: []
---

## Description
Answer whether Player.Resist is raw or displayed, with floors recommendation and a test.

## Acceptance Criteria
- [x] #1 Trace doc written with conversion, recommendation and test
