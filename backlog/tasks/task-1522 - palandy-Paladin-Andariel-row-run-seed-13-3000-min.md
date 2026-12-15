---
id: TASK-1522
title: 'palandy: Paladin Andariel row run (seed 13, 3000 min)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-03T02:13:00Z'
updated_date: '2026-12-03T05:32:00Z'
labels:
  - bot
  - probe
  - merged-not-verified
milestone: m-26
dependencies: []
priority: medium
ordinal: 709000
card: "palandy"
branch: agent/palandy
lane: next
owns:
  - "docs/probes/paladin-andariel-2026-12-02.md"
  - "tools/provingground/scenarios/"
exclusive: []
contracts: []
result: "Not verified live (no game instance; scenario run on the worker host). Seed 13, 3000 min, 0 writes after start: RED. Andariel attempted 12 times at clvl 21 (minute about 1480), never killed, 2 deaths in total (none at Andariel), never entered Lut Gholein; clvl 17/20/21/22/22/22 at min 500..3000. Asserts left as they are (the bot missed, not the assert)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: the evidence row for Paladin Andariel (card palact2) had not run. Done when: one uncheated seed-13 run of loadout.paladin-act1-andariel is recorded in docs/probes/paladin-andariel-2026-12-02.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Row run uncheated, result recorded in the probe doc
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

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
