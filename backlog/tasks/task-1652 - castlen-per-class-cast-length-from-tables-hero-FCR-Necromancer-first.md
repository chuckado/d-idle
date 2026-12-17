---
id: TASK-1652
title: 'castlen: per-class cast length from tables, hero FCR (Necromancer first)'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-04T19:46:00Z'
labels:
  - bot
  - feature
  - lane-bot
milestone: m-6
dependencies: []
priority: high
ordinal: 738000
card: "castlen"
branch: agent/skillcards
lane: next
ship: on
evidence: docs/research/skill-usage-review-2026-12-04.md
verified: U
owns:
  - "internal/combat/castgap.go"
  - "internal/combat/castgap_test.go"
  - "internal/combat/classdata/basic.json"
  - "docs/fixcastgap.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Necromancer-first card (owner: the next class is the Necromancer). Review section 1.3, gap 5, drafted Card C in docs/research/skill-usage-review-2026-12-04.md. Today scSkills/seqSkills in castgap.go is a Go map of 21 Sorceress names; every other class gets combat.castGapMs (650), shorter than Druid/Amazon/Necromancer casts (S). Build-flexibility rules of AGENTS.md apply. Done when the criteria are ticked.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Base cast frames per class are data with a source tag; cast or sequence kind comes from Skills.txt, no name map in Go (replaces the 21 Sorceress names and the flat 650 ms)
- [ ] #2 Gap uses the hero's Faster Cast Rate when a stat read exists (stat id to verify), else combat.castFCR stays as is and the card says so; knob stays an override
- [ ] #3 Tests fail first, run on Sorceress (table unchanged at 0 FCR) and Necromancer plus Druid; unknown class is an error
- [ ] #4 Lab pair per class reports share of cut and no_effect casts before and after (needs a lab slot)
- [ ] #5 Melee attack speed is out of scope (fidelity A1)
<!-- AC:END -->
