---
id: TASK-1314
title: 'skb-unsupported: block skills with no driver that profiles still name'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-11-29T18:50:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-26
dependencies: []
priority: medium
ordinal: 619000
card: "skb-unsupported"
branch: agent/skillmatrix
lane: next
ship: on
evidence: "capgen -tiers reads unsupported for each; no band depends on one"
owns:
  - "internal/combat/classdata/profiles.json"
  - "data/capabilities/capabilities.json"
  - "docs/probes/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Evidence: docs/probes/paladin-proof-2026-11-29.md section 4 (Charge: driver none, the gap row runs only with combat.deliveryUpkeep above 0, default 0); `python3 -I tools/skillmatrix/gen.py` lists the other unsupported names (Leap Attack and Whirlwind: Barbarian; Tornado and Hurricane: Druid tornado). Hurts: the friends' Paladin via Charge, the rest are our builds.

Done when: each unsupported skill a build names is blocked in data or has its driver card.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 decide per skill: remove from the profile bands and layout, keep as dormant data, or give a driver (a proof card follows)
- [ ] #2 a test fails when an unsupported-tier skill is the only attack of a band
- [ ] #3 docs/skill-proof-matrix.md regenerated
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
