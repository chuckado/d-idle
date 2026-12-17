---
id: TASK-1292
title: 'skp-sorceress-cold: proof sorceress cold: Ice Blast, Glacial Spike, ...'
status: Proposed
assignee:
  - live-agent
created_date: '2026-11-29T18:50:00Z'
labels:
  - bot
  - drill
  - lane-bot
milestone: m-26
dependencies: []
priority: high
ordinal: 597000
card: "skp-sorceress-cold"
branch: agent/skp1292
lane: next
ship: on
evidence: "scenario rows for sorceress/cold; GREEN in 2 of 3 zero-write runs"
verify: live
owns:
  - "tools/provingground/scenarios/loadout.json"
  - "data/capabilities/proven.json"
  - "docs/probes/"
  - "tools/provingground/golden/"
  - "tools/provingground/scenarios/tiers.json"
exclusive:
  - "d2d-lab-binary"
contracts: []
result: "Rerun of loadout.sorceress-example-fresh seeds 11-13 on main (link-wait, points-not-spent): final clvl 16/16/17, writes after start 0, not GREEN; Teleport not reached (needs clvl 18), nothing new promoted; docs/probes/sorceress-proof-2026-11-29.md section 10. Verified live (lab, zero-write)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: L

Why: user direction 2026-11-29, every skill a build uses is proven in the lab or blocked. docs/skill-proof-matrix.md lists sorceress/cold skills with no proven.json row: Ice Blast [experimental], Glacial Spike [experimental], Ice Bolt [experimental], Charged Bolt [experimental], Frozen Armor [experimental], Shiver Armor [experimental], Chilling Armor [experimental], Energy Shield [experimental], Teleport [experimental]. Friends' build: first in line. Route: one Proving Ground scenario row per skill group, like loadout.paladin-example-fresh (zero setup writes, EARNED hero); skills above the clvl a fresh hero reaches in a lab window start from a staged earned save with `pre.from_save` (merged, docs/process/proving-ground.md section 11) or a longer zero-write row. Settle first (matrix evidence column): Glacial Spike (unprovable); Energy Shield (unprovable); Teleport (unprovable). No promotion rows here; the promote card writes them after GREEN in 2 of 3 runs. Lab window 23:00 to 07:00 EST, hidden slots.

Done when: every castable skill above is GREEN (2 of 3 zero-write seeds) or has a written reason it cannot be proven today, and the matrix is regenerated.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 scenario row(s) for the castable skills of sorceress/cold written and `d2scenario validate` passes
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
