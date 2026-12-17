---
id: TASK-20200
title: 'sorcfaith: faithful SoloLeveling Sorceress table restored, vitality-first kept as our variant (sorc-c)'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-08T11:00:00Z'
updated_date: '2026-12-08T11:00:00Z'
labels:
  - bot
  - bot-fix
  - merged-not-verified
  - lane-bot
dependencies: []
priority: medium
ordinal: 737000
card: "sorcfaith"
no_milestone: "data restore after card sorcvit, user decision 2026-12-08"
branch: agent/sorcfaith
lane: next
verified: offline
partial: true
partial_reason: "reruns of sorc-b (faithful) and sorc-c (variant) are the coordinator live check"
owns:
  - "internal/plandata/build-sololeveling_sorceress_leveling.json"
  - "internal/plandata/build-sorceress_leveling_vitfirst.json"
  - "internal/plandata/build-catalog.json"
  - "internal/plandata/sorcvit_test.go"
  - "internal/reach/known_flags.txt"
  - "internal/reach/reach_test.go"
  - "internal/combat/testdata/tablerotations.golden.txt"
  - "tools/provingground/scenarios/levelfresh.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/setup-banked.tsv"
result: "Offline only. Faithful SoloLeveling Sorceress table restored byte for byte; vitality-first rows kept as OUR variant sorceress_leveling_vitfirst (opt-in); sorc-b on the faithful table, new row sorc-c on the variant (seeds as sorc-b, expect Earned); reach known_flags gets the 3 faithful-table flags. Not run live: the coordinator reruns."
evidence: "go test internal/plandata internal/reach internal/combat; go run ./cmd/d2scenario validate and setup-golden clean"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: build-sololeveling_sorceress_leveling.json must again mean exactly SoloLeveling's build (user decision 2026-12-08). Done when: the faithful table is byte-identical to the pre-sorcvit file, the reordered stat rows live in build-sorceress_leveling_vitfirst.json, sorc-b runs the faithful table and sorc-c the variant.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Faithful table restored byte for byte, hash test and provenance test
- [x] #2 Variant file registered, tested (life >= 100 at clvl 8, >= 190 at clvl 15)
- [x] #3 sorc-b back on the faithful table, new row sorc-c on the variant, d2scenario validate and setup golden green
- [x] #4 Faithful table's three underground_passage/act2 caster flags listed in known_flags.txt
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
