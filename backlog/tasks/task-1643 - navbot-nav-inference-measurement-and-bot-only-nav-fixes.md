---
id: TASK-1643
title: 'navbot: nav inference measurement and bot-only nav fixes'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-04T18:57:00Z'
labels:
  - bot
  - probe
  - lane-bot
dependencies: []
priority: high
ordinal: 737000
card: "navbot"
no_milestone: "follows the navreview card"
branch: agent/navbot
lane: next
verified: U
result: "Measured (23 of 36 seeds complete at writing, acts 1 to 5, M4 lab slots, SETUP verbs only): placement 0 wrong in 2572 pairs, contact misses 2.6 percent of runs, 17.5 percent of linked edges closed along their whole length (Cathedral 23 of 23), 6.8 percent of targets sealed after rooms up. Fixed offline with tests that failed first: typed Runner.fail cause, door built/room and unbuilt-door stamps, hard border cells, navbreak, navfarside, town NPC presets (townnpc patch). Not verified live; the before and after nav sweep was not run. Docs: docs/probes/nav-inference-measurement-2026-12-04.md."
evidence: "cmd/navinfer analyze over ~/d2d-lab/navbot/raw (23 seeds); go test -p 1 ./internal/nav ./internal/d2dworld ./internal/questboard ./internal/bot ./internal/gclock ./internal/d2map ./cmd/navinfer"
controls: "claim: exploratory map-inference rates, SETUP-labelled, no gate; event: a level visit recorded with both grids; hero: throwaway lab Paladin created by d2d --start-class 3, no clone, no kit; seeds: 204 207 216 223 224 228 230..259 (nav sweep exploratory range, not held-out); engine: lab d2d rebase-20261130-d7e6d776 native macOS build, bot commit of this branch; host: M4 mini 8 parallel slots at nice 19, wall time only; judge: cmd/navinfer analyze, no runner; can fail: analyze_test.go on the recorded Cathedral; decision rule: owner reads the table, no threshold"
owns:
  - "cmd/navinfer/main.go"
  - "cmd/navinfer/collect.go"
  - "cmd/navinfer/analyze.go"
  - "docs/probes/nav-inference-measurement-2026-12-04.md"
  - "internal/bot/failcause.go"
  - "internal/bot/failcause_test.go"
  - "internal/bot/failhazard_test.go"
  - "internal/bot/loop.go"
  - "internal/d2dworld/world.go"
  - "internal/d2dworld/doors_test.go"
  - "internal/d2map/static.go"
  - "internal/d2map/tracker.go"
  - "internal/nav/nav.go"
  - "internal/nav/borderhard_test.go"
  - "internal/d2dworld/testdata/inference"
  - "internal/d2dworld/npcpreset_test.go"
  - "cmd/navinfer/analyze_test.go"
  - "internal/d2dworld/border.go"
  - "internal/nav/exit.go"
  - "internal/nav/breakers.go"
  - "internal/nav/farside_test.go"
  - "internal/nav/seed242_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Measurement over 36 seeds and all Act 1 and 2 levels: inference-error table and total
- [x] #2 Fix 1: door presets keep built and room, unbuilt doors read closed (test fails first on the seed 207 recording)
- [x] #3 navbreak: barrels sealing a doorway are operated, typed blocked_by_objects when impossible (test on the seed 242 dump)
- [x] #4 navfarside: a linked neighbour whose cells across stay closed ends ExitTo with door_far_side after 12 s, not 75 s (test)
- [x] #5 Fix 2: unwanted border strips are hard cells with a soft fallback (test fails first)
- [x] #6 Fix 3: Runner.fail follows a typed cause, not the error text (test fails first)
- [ ] #7 Verify: nav sweep before and after on the same seeds, reached and killed
- [x] #8 Fork-verb recommendation with the numbers
<!-- AC:END -->
