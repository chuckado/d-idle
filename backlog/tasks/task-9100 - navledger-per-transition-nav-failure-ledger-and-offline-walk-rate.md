---
id: TASK-9100
title: 'navledger: per-transition nav failure ledger and offline walk rate'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-07T18:00:00Z'
updated_date: '2026-12-07T18:00:00Z'
labels:
  - bot
  - chore
  - merged-not-verified
  - lane-bot
dependencies: []
priority: high
ordinal: 734000
card: "navledger"
no_milestone: "nav rebuild plan step 1 (docs/research/nav-root-cause-2026-12-07.md)"
branch: agent/navledger
lane: next
verified: U
ship: on
owns:
  - "cmd/navledger/"
  - "docs/probes/nav-ledger-2026-12-07.md"
evidence: "navledger ledger over the bot logs under ~/.cache (see the probe doc for counts); navledger walk over the navinfer raw dumps of 31 seeds with truth.json"
result: "Measurement tool and probe doc: cmd/navledger ledger groups nav failures of the bot logs by transition, error class (the %v wrapping undone in the parser only) and counts incidents and game minutes; navledger walk floods the recorded engine grids per transition class and lists the unwalkable (entry, exit) pairs. Ranked tables and the conclusion for steps 2 to 5 in docs/probes/nav-ledger-2026-12-07.md. Offline only, no bot code changed, no live run."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the nav root-cause review (docs/research/nav-root-cause-2026-12-07.md, step 1 of the owner-approved rebuild) counted log LINES, not incidents, and had no number for Acts 2 to 5. Done when: a stdlib Go tool ranks transition failures by incident and game minutes from the logs, an offline walk rate per transition class is computed over the recorded maps with the unwalkable pairs listed, and the probe doc orders steps 2 to 5 by the evidence.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 cmd/navledger ledger: failures grouped by transition, kind, error class; incidents and game minutes; unit tests
- [x] #2 cmd/navledger walk: walk rate per transition class over the raw map corpus, unwalkable list
- [x] #3 docs/probes/nav-ledger-2026-12-07.md: ranked tables and conclusion
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
