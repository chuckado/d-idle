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
partial: true
partial_reason: "real art not looked at on the lab Mac; U: font mapping, drawLabel defaults, picture y offset, Damage/Attack row meaning"
result: "merged, not verified live; real art not seen. HeroSheet lays Name, Class, Level, Experience, Next Level, Strength, Dexterity, Vitality, Energy, Damage 1, Defense, Life, Mana (current+max) and the four resists on the boxes of the panel-char picture (CharacterSheetFrame in hero_section.dart, one zoom step 1/1.25/1.5, width rule heroFrameMinWidth 396). Empty (no API value): Stamina, both Attack Rating rows, Damage 2; Gold and Stash stay below the frame. U: font = glyph height / 0.698 (Plex cap height), heroSheetDrawLabels is empty (art assumed to carry labels), Damage 1 as the filled row, picture y offset unused."
evidence: "cd ui; PATH=~/flutter-3.50.3/bin:$PATH flutter test test/uiarthero3_test.dart test/uiarthero2_test.dart test/art_guard_test.dart test/tripwire_source_test.dart test/shell_test.dart test/uiresp3_widths_test.dart test/uiscrollcompact_test.dart test/hero_*_test.dart (51 passed); flutter analyze clean"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner's original ask: the Hero screen looks like the game (docs/ui-rc.md). Needs the measured box geometry of the Character screen from the coordinator (a charboxes probe doc, numbers only: each stat box rect relative to the 320x432 picture and to the 400x537 frame, text alignment and height); do not start before that doc is on main. Depends on uiarthero3a. Parked: card 4 to 8 of the art note.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The live Hero screen draws panel-char at a stable scale as the character-sheet frame and places Strength, Dexterity, Vitality, Energy, Defense, Damage, Life, Mana, the resists, Experience, Next level, Gold and the name/class/level header on the frame's boxes using the measured box rectangles (docs/probes/charboxes-*.md, dimensions only, V), keeping labels, order and terms; below a width where the frame does not fit, the existing plain layout is used; placeholders when art is unavailable; fake-source tests with synthetic PNG bytes; art_guard green; the result says whether it was looked at on the lab Mac with real art (own window, text verdict only, nothing committed)
<!-- AC:END -->
