---
id: TASK-1580
title: 'pallheld: official held-out Andariel check, Paladin, seeds 101/102/103'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-03T22:54:00Z'
updated_date: '2026-12-03T23:39:00Z'
labels:
  - d2d
  - probe
  - unverified-live
dependencies: []
priority: high
ordinal: 724000
card: "pallheld"
no_milestone: "one-off held-out check"
branch: agent/pallheld
lane: next
verify: live
owns:
  - "docs/probes/andariel-heldout-paladin-2026-12-03.md"
  - "docs/probes/test-characters.md"
exclusive:
  - "d2d-lab-binary"
contracts: []
result: "PASS 2 of 3 (SETUP-EQUIPPED, T18 kit, lab d2d, verified in the lab runs, no live game): seeds 101 and 102 killed Andariel with 0 deaths and entered Lut Gholein, writes after start 0; seed 103 never reached her (nav: no exit Outer Cloister to Barracks, board parked). No code change; docs/probes/andariel-heldout-paladin-2026-12-03.md"
evidence: "bot log lines boss run killed=true and split id=andariel, seeds 101, 102"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: the user's official held-out Andariel check for the Paladin (2026-12-03). Done when: the verdict is in the probe doc.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Seeds 101, 102, 103 run unchanged (no code or data change between seeds), SETUP-EQUIPPED, writes after start 0 each
- [x] #2 Per seed pass/fail, split table, deaths, potions, time to kill, retreat triggers; fail causes diagnosed from logs
- [x] #3 Verdict 2 of 3 recorded in docs/probes/andariel-heldout-paladin-2026-12-03.md; characters registered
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

Verify sweep 2026-12-14: merged, live check still open (label unverified-live).
