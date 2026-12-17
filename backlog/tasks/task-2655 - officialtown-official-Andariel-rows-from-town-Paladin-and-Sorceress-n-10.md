---
id: TASK-2655
title: 'officialtown: official.* Andariel rows from town, Paladin and Sorceress, n = 10'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-06T15:30:00Z'
updated_date: '2026-12-06T15:30:00Z'
labels:
  - d2d
  - chore
  - lane-lab
dependencies: []
priority: medium
ordinal: 740000
card: "officialtown"
no_milestone: "follow-up of officialrows (TASK-1630) and solidstatus (TASK-2641)"
branch: agent/officialtown
lane: next
verified: live
owns:
  - "internal/scenario/official.go"
  - "cmd/d2scenario/official.go"
  - "internal/scenario/official_test.go"
  - "tools/provingground/scenarios/official.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/setup-played.tsv"
  - "data/seeds/heldout.d/officialtown.json"
  - "docs/probes/official-town-2026-12-06.md"
  - "docs/probes/official-town-2026-12-06/"
evidence: "docs/probes/official-town-2026-12-06.md"
result: "From-town official rows added for Paladin and Sorceress (clvl 18, T18). n = 10 each on the M4 Mac lab: Paladin 10 of 10 GREEN (seeds 9500-9509), Sorceress 10 of 10 GREEN (9600-9609), writes after start 0, kit read back at start 10 of 10 each; verified live. Label is EXPLORATORY (Mac tree has no git, rows not yet on main): the certifying OFFICIAL run still needs a clean checkout at a main commit with these rows."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the two official rows of officialrows stage a corpus clone (official-<class>-andariel) that is not in the lab corpus, so no `official.*` row could ever run; solidstatus (TASK-2641) listed that as the first gap against the release gate. Done when: from-town official rows exist for Paladin and Sorceress at clvl 18 / T18, 10 fresh registered seeds each were run on the Mac lab, and the kills, ledgers and label are written down.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 official rows accept the from-town played-hero form (validation + test), two rows added, seeds registered before any run
- [x] #2 n = 10 per class run on the Mac lab; kills, writes after start and kit read-back recorded
<!-- AC:END -->
