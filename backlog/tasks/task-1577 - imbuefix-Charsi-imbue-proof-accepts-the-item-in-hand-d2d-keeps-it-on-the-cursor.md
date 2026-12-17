---
id: TASK-1577
title: >-
  imbuefix: Charsi imbue proof accepts the item in hand (d2d keeps it on the
  cursor)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-03T22:25:00Z'
updated_date: '2026-12-03T22:41:00Z'
labels:
  - bot
  - bot-fix
  - merged-not-verified
  - lane-bot
milestone: m-16
dependencies: []
priority: medium
ordinal: 722000
card: "imbuefix"
branch: agent/imbuefix
lane: next
owns:
  - "internal/town/imbue.go"
  - "internal/town/socket.go"
  - "internal/town/imbue_test.go"
  - "internal/town/sim/"
  - "docs/town.md"
exclusive: []
contracts: []
result: "Offline: Charsi imbue (and Larzuk socket) proof accepts the served item on the cursor, which is where d2d leaves it (V d2d source: ToCursor then Imbue, held item replaced); the flow then puts it back in the pack. Reproduced as the exact log error with the sim modelling d2d (must-fail checked), Sorceress and Paladin. NOT verified live: the lab Proving Ground rerun of the Smith tap row is the live check."
evidence: "docs/probes/andariel-setup-equipped-2026-12-03.md run 2 (agent/andysetup fb326c2ad): town: the item did not change after the pick: Chain Boots x3"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Imbue and socket proof accept the served item on the cursor and the flow puts it back in the pack
- [x] #2 Test with two classes, must-fail checked
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill
- [ ] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
