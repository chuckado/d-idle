---
id: TASK-1304
title: 'skp-druid-tornado: proof druid tornado: Twister, Arctic Blast, ...'
status: Proposed
assignee:
  - live-agent
created_date: '2026-11-29T18:50:00Z'
labels:
  - bot
  - drill
  - lane-bot
milestone: m-26
dependencies:
  - TASK-1292
priority: medium
ordinal: 609000
card: "skp-druid-tornado"
branch: agent/skillmatrix
lane: next
ship: on
evidence: "scenario rows for druid/tornado; GREEN in 2 of 3 zero-write runs"
verify: live
owns:
  - "tools/provingground/scenarios/loadout.json"
  - "data/capabilities/proven.json"
  - "docs/probes/"
exclusive:
  - "d2d-lab-binary"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: L

Why: user direction 2026-11-29, every skill a build uses is proven in the lab or blocked. docs/skill-proof-matrix.md lists druid/tornado skills with no proven.json row: Tornado [unsupported], Twister [experimental], Arctic Blast [experimental], Cyclone Armor [experimental], Hurricane [unsupported], Oak Sage [experimental], Heart of Wolverine [experimental], Spirit of Barbs [experimental], Summon Grizzly [experimental], Summon Fenris [experimental], Summon Spirit Wolf [experimental], Raven [experimental]. Our own build (no friend is known to play it). Route: one Proving Ground scenario row per skill group, like loadout.paladin-example-fresh (zero setup writes, EARNED hero); skills above the clvl a fresh hero reaches in a lab window start from a staged earned save with `pre.from_save` (merged, docs/process/proving-ground.md section 11) or a longer zero-write row. Driver none, not provable here (see skb-unsupported): Tornado, Hurricane. No promotion rows here; the promote card writes them after GREEN in 2 of 3 runs. Lab window 23:00 to 07:00 EST, hidden slots.

Done when: every castable skill above is GREEN (2 of 3 zero-write seeds) or has a written reason it cannot be proven today, and the matrix is regenerated.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 scenario row(s) for the castable skills of druid/tornado written and `d2scenario validate` passes
- [ ] #2 zero-write runs: writes after start 0 in every counted run, skill line present in 2 of 3 seeds
- [ ] #3 docs/skill-proof-matrix.md regenerated (python3 -I tools/skillmatrix/gen.py --write)
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Tests run and named in result: (the exact commands)
- [ ] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [ ] #3 Docs of the area updated (or: no doc change needed, say why)
- [ ] #4 result: line filled
- [ ] #5 evidence: line names the log line, scenario or drill
- [ ] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
