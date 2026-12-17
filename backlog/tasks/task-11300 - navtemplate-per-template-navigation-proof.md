---
id: TASK-11300
title: 'navtemplate: per-template navigation proof over the level templates'
status: Verify
assignee:
  - pro-runner
created_date: '2026-12-07T20:40:00Z'
updated_date: '2026-12-07T21:47:00Z'
labels:
  - bot
  - feature
  - merged-not-verified
  - lane-bot
dependencies: []
priority: medium
ordinal: 734200
card: "navtemplate"
no_milestone: "nav proof plan of docs/research/d2-level-generation-chunks-2026-12-07.md"
branch: agent/navtemplate
lane: next
verified: U
owns:
  - "cmd/navtemplate/"
  - "docs/nav-template-coverage.md"
  - "data/navtemplate/"
evidence: "navtemplate run on the 1.14d MPQs with the fork drlg-dump (20 seeds maze map, 2 calib, 10 generator check, 10 outdoor): renderer agrees with drlg-dump on 99.72-100 % of interior subtiles per act; 700/700 generated maze levels join all warps; go vet/test ./cmd/navtemplate on the worker host"
result: "cmd/navtemplate walks 83 preset DS1 variants (39 levels), 1142 maze templates in 21 tilesets and 38197 link-compatible room pairs; door needed 14/204/13955, split rooms 18, hard fails only in shape-maker tilesets (lava, Arcane, Spider, Act 5 temples) plus presets 120/121; tile variants differ in walk collision on 16 of 494 multi-variant keys and never change an outcome; openings line up in 97 % of pairs (one shape per side in the ordinary tilesets); all 164 maze transition rows have template evidence. Tables in docs/nav-template-coverage.md, ids-only baseline data/navtemplate/failing.json with a check mode. Offline only, not verified live; outdoor walks over the sampled corpus not done."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the levelgen research (TASK-11070) showed every level is built from LvlPrest DS1 templates, so nav can be proven per template and per template pair instead of by sampling random maps. Done when: cmd/navtemplate reads the player's MPQs at runtime and walks every preset DS1, every maze template between its openings and every compatible maze room pair; the committed table docs/nav-template-coverage.md and the failing-ids summary exist; a check mode fails on a new failure; the transition rows are cross-checked against template evidence.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 cmd/navtemplate: DS1/DT1 collision from the MPQs at runtime, preset walks, maze template walks, room pair alignment, tile variant collision comparison, outdoor library report
- [x] #2 docs/nav-template-coverage.md with per-act pass/fail counts, failing templates with reason codes and answers to the open questions
- [x] #3 CI-friendly check mode against a committed ids-only summary (data/navtemplate/failing.json) that fails on a new failure
- [x] #4 Transition rows cross-checked: rows with no template evidence listed
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
