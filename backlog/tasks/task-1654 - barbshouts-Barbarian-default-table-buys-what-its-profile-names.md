---
id: TASK-1654
title: 'barbshouts: Barbarian default table buys what its profile names'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-04T19:49:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-6
dependencies: []
priority: low
ordinal: 740000
card: "barbshouts"
branch: agent/barbshouts
lane: next
ship: on
evidence: docs/research/skill-usage-review-2026-12-04.md
verified: live
controls: "free: offline table, profile and unit-test change, no run started and no measurement claimed; lab run on the Mac M1: CHEATED setup (level, gold, items, spawn, position), no skill write, writes after start 0 in all 10 runs; exploratory seeds 900 to 904, mechanics only"
result: "Default Barbarian table now buys Howl 12, Shout 13, Double Throw 14, Battle Orders 24, Frenzy 25 to 30 (taken from Bash and Double Swing rows), legal by CheckTable; default profile marks Battle Orders vital; generic test over all seven classes (table buys what its profile names, known gaps of other classes listed, not fixed). Lab run on the Mac M1, seeds 900 to 904, no skill write, writes after start 0: BEFORE 0 buff casts and 5 RED, AFTER 4 to 5 buff casts per run (Battle Orders, Shout) and 5 GREEN, state uptime median 0.13 whole run, 0.38 in fights (CHEATED setup, exploratory, equipment not asserted). Offline: go test combat, plandata, leveler, buildfile, agency, bot."
owns:
  - "internal/plandata/build-barbarian_melee_normal30.json"
  - "internal/combat/classdata/profiles.json"
  - "internal/plandata/guidefix_palbar_test.go"
  - "docs/classes/barbarian.md"
  - "docs/probes/barbshouts-buff-uptime-2026-12-04.md"
  - "internal/combat/barbshouts_test.go"
  - "internal/buildfile/barbshouts_test.go"
  - "internal/agency/testdata/agreement.json"
  - "tools/provingground/golden/setup-played.tsv"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner approved finishing this one (2026-12-04) although the Necromancer is the next class. Review gap 1, drafted Card A in docs/research/skill-usage-review-2026-12-04.md. Done on branch agent/barbshouts. Build-specific part: the Barbarian table rows and the vital word, both data. The generic consistency test is small; the full card tablecover stays open and may take over its known-gap list.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Default table buys Howl and Shout by clvl 21, Double Throw, Battle Orders and Frenzy at 24, legal by buildfile.CheckTable; guidefix_palbar_test (Singer route, no Frenzy/BO) is updated on purpose
- [x] #2 Profile upkeep.vital names Battle Orders; no setup write of shouts is needed any more
- [x] #3 Consistency test (small version in internal/combat/barbshouts_test.go) passes for the Barbarian and one other class
- [x] #4 Readiness row with the hero's own points reports buff uptime (done as BEFORE table against AFTER table on seeds 900 to 904, not vital on against off; docs/probes/barbshouts-buff-uptime-2026-12-04.md)
<!-- AC:END -->
