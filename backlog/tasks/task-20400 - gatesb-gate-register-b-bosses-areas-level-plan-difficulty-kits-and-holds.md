---
id: TASK-20400
title: 'gatesb: gate register B (bosses, areas, level plan, difficulty, kits, holds)'
status: Done
assignee:
  - live-agent
created_date: '2026-12-08T12:00:00Z'
updated_date: '2026-12-08T12:00:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 820400
card: "gatesb"
no_milestone: "user directive 2026-12-08 (re-evaluate all progression gates against prior art); the coordinator picks the milestone"
branch: agent/gatesB
lane: next
verified: U
owns:
  - "docs/research/gates-B-bosses-plan-2026-12-08.md"
evidence: "read-only inventory of the worktree at origin/main 6239664d4; every row cites file and line; tools/preflight-local.sh last line in the report"
exclusive: []
contracts: []
result: "docs/research/gates-B-bosses-plan-2026-12-08.md: 47 gates tabled (22 origin U, 15 of them never evidenced), five most suspicious named, a test per row family. Docs only, nothing run live, prior-art column left empty for the SoloLeveling and SoloPlay readers."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Register B of four gate inventories: boss and encounter gates, area entry gates, the level plan, difficulty gates, kit tiers and goal-manager holds. Origin and evidence per gate; verdict KEEP, REMOVE, REPLACE or UNKNOWN with the test that would prove it false. Consumer: the prior-art comparison cards.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Every gate of scope B has one row with where, value, effect, origin, evidence and a first-guess verdict
- [x] #2 Summary at the top: count, U-without-evidence count, five most suspicious
<!-- AC:END -->
