---
id: TASK-74704
title: 'uiarthero3: the Hero stat text is laid out on the frame''s boxes as the game''s Character screen does'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-16T23:16:00Z'
labels:
  - bot
  - feature
  - lane-ui
milestone: m-19
dependencies:
  - TASK-74702
priority: high
ordinal: 68926000
card: "uiarthero3"
branch: agent/uiarthero3
lane: next
verified: U
owns:
  - "ui/lib/panels/hero_section.dart"
  - "ui/test"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner's original ask: the Hero screen looks like the game (docs/ui-rc.md). Needs the measured box geometry of the Character screen from the coordinator (a charboxes probe doc, numbers only: each stat box rect relative to the 320x432 picture and to the 400x537 frame, text alignment and height); do not start before that doc is on main. Depends on uiarthero3a. Parked: card 4 to 8 of the art note.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The live Hero screen draws panel-char at a stable scale as the character-sheet frame and places Strength, Dexterity, Vitality, Energy, Defense, Damage, Life, Mana, the resists, Experience, Next level, Gold and the name/class/level header on the frame's boxes using the measured box rectangles (docs/probes/charboxes-*.md, dimensions only, V), keeping labels, order and terms; below a width where the frame does not fit, the existing plain layout is used; placeholders when art is unavailable; fake-source tests with synthetic PNG bytes; art_guard green; the result says whether it was looked at on the lab Mac with real art (own window, text verdict only, nothing committed)
<!-- AC:END -->
