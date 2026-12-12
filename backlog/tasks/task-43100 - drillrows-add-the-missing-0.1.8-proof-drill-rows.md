---
id: TASK-43100
title: 'drillrows: add the six missing 0.1.8 proof drill rows (warriv-nobit, warriv-nightmare, act2.sail, orb-stairs, act4.hop, summit-stairs)'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-10T22:00:00Z'
updated_date: '2026-12-10T22:00:00Z'
labels:
  - ops
  - drill
dependencies: []
priority: medium
ordinal: 4310000
card: "drillrows"
no_milestone: "data rows for the 0.1.8 proof nights; one-off"
branch: agent/drillrows
lane: next
verified: U
owns:
  - "tools/provingground/scenarios/questdrill.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/setup-banked.tsv"
exclusive: []
contracts: []
controls: "not a measurement: scenario data only, never run; no game, no memory writes, rows are CHEATED by design and say so in provenance"
evidence: "docs/probes/night-plan-018-proof-2026-12-10.md section 1; docs/process/didle-0.1.8-group1-cards-2026-12-10.md (card drill ids and success lines)"
result: "Eight CHEATED mechanics rows added (the six, plus drill.act4.seals for agent/w-seals 1d93024aa and drill.act5.baal-restart for agent/w-baalrestart 769efe3be, seeds 11 and 3 and 11) to questdrill.json (Paladin and Sorceress, seeds 11 and 3; act4.hop seed 11 only), eight tiers.json entries, 16 setup-banked golden rows (additions only). Data only, no bot code, no knob: effcfg --app --check unchanged. Never run live; the log strings in the asserts are the cards' and are U until the first run. The earned proof of the Act 1 to 2 sail is the existing level.fresh-act2 rows."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The 0.1.8 proof nights name six drill rows that do not exist. Add them in the existing pattern of questdrill.json.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria

<!-- AC:BEGIN -->
- [x] #1 Six rows in questdrill.json with setup, class matrix, seeds, budget, assert lines from the cards, provenance CHEATED
- [x] #2 tiers.json entries and setup-banked golden rows regenerated, diff additions only
- [x] #3 effcfg --app --check unchanged, scenario and golden checks green
<!-- AC:END -->
