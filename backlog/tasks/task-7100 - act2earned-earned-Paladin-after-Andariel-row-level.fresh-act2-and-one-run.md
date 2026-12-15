---
id: TASK-7100
title: 'act2earned: earned Paladin after Andariel, row level.fresh-act2 and one run'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-07T13:00:00Z'
updated_date: '2026-12-07T13:00:00Z'
labels:
  - ops
  - chore
  - merged-not-verified
dependencies: []
priority: medium
ordinal: 735000
card: "act2earned"
no_milestone: "probe row, no line"
branch: agent/act2earned
lane: next
verified: U
owns:
  - "tools/provingground/scenarios/levelfresh.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/setup-banked.tsv"
  - "data/seeds/heldout.d/act2earned.json"
  - "docs/probes/act2-earned-2026-12-07.md"
evidence: "tools/preflight-local.sh; run job id in ~/.cache/act2run/jobs.txt (not read by this card)"
result: "Row level.fresh-act2 (Paladin, sololeveling_paladin_start, gearScore 1, no stop_on, 6000 game minute cap, seed 2800 registered before the run), tiers and golden regenerated, reading guide in docs/probes/act2-earned-2026-12-07.md. The run itself is read by the coordinator; not verified live by this card."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: find where the earned bot stops after Andariel. Done when: the row exists, one run is launched, the reading guide is written.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 row level.fresh-act2 with a registered seed, tiers and golden regenerated
- [x] #2 probe doc with the read commands and the stuck signs
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
