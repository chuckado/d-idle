---
id: TASK-2050
title: >-
  enginehaz: stock engine hazards (clock rollover, belt pickup and drink in one
  tick) for oracle runs
status: Done
assignee:
  - credit-runner
created_date: '2026-12-05T18:30:00Z'
updated_date: '2026-12-15T21:19:00Z'
labels:
  - ops
  - research
dependencies: []
priority: medium
ordinal: 802050
card: "enginehaz"
no_milestone: "prior art follow-up from priorartother; the coordinator picks the milestone"
branch: agent/enginehaz
lane: next
verified: U
evidence: "merged via queue #3114 (commit cbe3d27, 2026-12-12); not verified live"
result: "tools/enginehaz/clockcheck.sh (host uptime vs 2^31 ms, --selftest with fake values) and docs/research/enginehaz-2026-12-05.md (hazards tagged S or U for d2d and Wine). Offline; nothing run on a game, d2d and Wine questions stay U."
owns:
  - "tools/enginehaz/clockcheck.sh"
  - "docs/research/enginehaz-2026-12-05.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: d2bsng documents that the stock 1.14d single player clock stops the simulation after 2^31 ms and that a belt drink and a pickup into the same column in one server frame halts the client (prior art doc 3.7). Done when: a short check reads the host clock value before an oracle run on the stock game and warns near the boundary, the doc says whether Wine's timeGetTime starts at wineserver start (U today), and a note says whether d2d reproduces the belt race (U today).
Consumer: enginehaz itself (the data file it writes is read by the bot).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Clock check script and test with fake values
- [x] #2 Doc with V or U for each hazard on d2d
- [x] #3 No private hostnames
<!-- AC:END -->
