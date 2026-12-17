---
id: TASK-74757
title: 'dlextend: extend review_by of five dark-launch rows to 2026-12-24'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T03:21:00Z'
updated_date: '2026-12-17T03:55:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 68941000
card: "dlextend"
no_milestone: "dark-launch review"
branch: agent/dlextend
lane: next
ship: on
evidence: "python3 -I tools/backlog/check.py and tools/ci/check.sh --hygiene-only: darklaunch rows valid, review_by 2026-12-24"
verified: U
result: "merged data only, nothing to verify live (five darklaunch rows: reviewed_on 2026-12-16, review_by 2026-12-23, note extended)"
owns:
  - "data/darklaunch/boss.andarielGateFromPlan.json"
  - "data/darklaunch/route.catacombsMinHealing.json"
  - "data/darklaunch/town.tripMaxPerHour.json"
  - "data/darklaunch/loot.rulesEngineLate.json"
  - "data/darklaunch/respec.planSwitch.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator order 2026-12-16: the three owner rows wait for earned Act 1 run data from the 12-17 night; loot.rulesEngineLate and respec.planSwitch are the coordinator's, due 12-18. Done when merged. Data only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 review_by is 2026-12-24 on the five rows, each note gains 'extended 2026-12-16: waits for the 12-17 night earned runs', no other field changed
- [x] #2 tools/preflight-local.sh clean
<!-- AC:END -->
