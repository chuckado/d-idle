---
id: TASK-21400
title: 'gateconf: list where our gate sources disagree, fix the sorc-c row note'
status: Done
assignee:
  - live-agent
created_date: '2026-12-08T18:00:00Z'
updated_date: '2026-12-08T18:00:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 735600
card: "gateconf"
no_milestone: "follows gatesyn (user directive 2026-12-08)"
branch: agent/gateconf
lane: next
verified: U
owns:
  - "docs/research/gates-conflicts-2026-12-08.md"
  - "tools/provingground/scenarios/levelfresh.json"
evidence: "docs plus one note string; loaders read at file:line (V), no run launched"
result: "docs/research/gates-conflicts-2026-12-08.md: 8 conflicts with file:line, the runtime reader of each (V by reading the loader) and a proposed single owner; no duplicate register id or card id found. levelfresh.json: the level.fresh-andariel-sorc-c note now names sorceress_leveling_vitfirst (text only, seeds untouched). Not verified live."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: gatesyn flags 13 and 14. Done when: the conflicts doc exists and the sorc-c note matches its build.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Conflicts doc with file:line, runtime reader and proposed owner
- [x] #2 sorc-c note names the vitfirst variant
<!-- AC:END -->
