---
id: TASK-1595
title: 'recert: Paladin Andariel re-certification, fresh held-out seeds 104/105/106'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-04T01:38:00Z'
labels:
  - docs
  - probe
  - unverified-live
dependencies: []
priority: high
ordinal: 729000
card: "recert"
no_milestone: "one-off held-out check"
branch: agent/recert
lane: next
evidence: bot log lines boss run killed=true and split id=andariel, seeds 105, 106
verify: live
owns:
  - "docs/probes/andariel-recert-paladin-2026-12-03.md"
  - "data/seeds/heldout.json"
  - "docs/probes/test-characters.md"
exclusive: []
contracts: []
result: "PASS 2 of 3 (SETUP-EQUIPPED, T18 kit, lockstep lab d2d in Proving Ground slots, verified in the lab runs, not a driven live instance): seeds 105 and 106 killed Andariel with 0 deaths, writes after start 0; seed 104 never reached her (nav: Jail Level 2 to Jail Level 3 gate cut_off, board parked). No code change; docs/probes/andariel-recert-paladin-2026-12-03.md"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: re-certify the Paladin Andariel check on fresh seeds after navfix (owner approval 2026-12-03). Done when: the verdict is in the probe doc.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Seeds 104, 105, 106 fixed in the repo before the first run, run unchanged, SETUP-EQUIPPED, writes after start 0 each
- [x] #2 Verdict, split table, deaths, potions, kill times and the seed 104 failure cause are in the probe doc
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

Verify sweep 2026-12-14: merged, live check still open (label unverified-live).
