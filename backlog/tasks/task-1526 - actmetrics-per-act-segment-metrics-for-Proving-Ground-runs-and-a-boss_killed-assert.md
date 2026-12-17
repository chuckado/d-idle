---
id: TASK-1526
title: >-
  actmetrics: per-act segment metrics for Proving Ground runs and a boss_killed
  assert
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-03T04:03:00Z'
updated_date: '2026-12-03T05:11:00Z'
labels:
  - bot
  - feature
  - merged-not-verified
  - lane-lab
milestone: m-14
dependencies: []
priority: medium
ordinal: 708000
card: "actmetrics"
branch: agent/actmetrics
lane: next
owns:
  - "cmd/d2scenario/"
  - "internal/scenario/"
  - "docs/probes/actmetrics.md"
exclusive: []
contracts: []
result: "d2scenario acts prints per-act segment rows from results.json plus bot log; boss_killed assert kind. Checked on the 3 palproof3 logs (single act 1, time_cap, deaths and clvl match the proof doc) and synthetic Paladin-like and Sorceress-like fixtures; not verified live (no real act-change or boss-kill log exists yet). vet and go test -short -p 1 of internal/scenario and cmd/d2scenario, tools/ci/check.sh ok."
evidence: "docs/probes/actmetrics.md"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 d2scenario acts reads a finished run (results.json plus bot log) and prints one row per act segment
- [x] #2 boss_killed assert kind (code: boss name) evaluated from the bot log
- [x] #3 tested on the real Paladin quests run logs and a second class
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill
- [x] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
