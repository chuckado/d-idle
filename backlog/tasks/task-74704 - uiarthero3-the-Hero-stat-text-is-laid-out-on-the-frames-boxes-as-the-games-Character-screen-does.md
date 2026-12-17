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
result: "merged, not verified live for the labels. Real-art look on the lab Mac 2026-12-16 (own window, artserve Paladin, shots deleted): frame crisp at the right scale and the values land in the right cells (verified). The art has NO label text, so heroSheetDrawLabels now lists every box with a label rect and the UI draws the game words (Level, Experience, Next Level, Strength, Dexterity, Vitality, Energy, Damage, Attack Rating, Defense, Stamina, Life, Mana, Fire/Cold/Lightning/Poison Resist; two-line splits Attack/Rating and Cold/Resist etc.). Fixes applied: A labels drawn; B all texts are placed by cap height (baseline at box centre + glyph/2) so name and class sit vertically centred in their 171x14 / 117x14 areas; C heroFrameZoomSteps is [1, 1.25] (sheet at most 400x540). STILL U: the label splits and sizes, the font ratio 0.698, Damage/AR row identity, and the labels were not looked at again with real art. THIRD real-art look done 2026-12-16 (labels and values seen, vertical placement reported about 5-8 px low, bottoms of glyphs and descenders cut). Fix: the Text inside the cap-height box used the default TextOverflow.clip, so its paragraph (line box 10 px at height 1) was clipped at its box: the bottom of every glyph and all descenders (g, y) were cut (V: pixel scan with the real bundled Plex Sans, y of Simmy cut at the baseline-1; negative control fails the new tests). Now overflow visible, no text scaling, and a text with descenders shrinks by the ratio that keeps its measured descent inside the box (name 0.87). Font metrics read from the TTF: cap 698, hhea ascent 1025, descent 275 per 1000 (V). NOT reproduced with the real font on Linux: the baseline and ink agree within 1 px and the cap band is centred within 1.5 px at 1x and 1.25x, so a 5-8 px low shift was not found here (maybe the clip made the text look low). STILL U: the label sizes and splits, the descender shrink ratio, and that the fixed placement has not been seen with real art."
evidence: "cd ui; PATH=~/flutter-3.50.3/bin:$PATH flutter test test/uiarthero3_test.dart test/uiarthero2_test.dart test/art_guard_test.dart test/tripwire_source_test.dart test/shell_test.dart test/uiresp3_widths_test.dart test/uiscrollcompact_test.dart test/hero_*_test.dart (52 passed); flutter analyze and dart format clean on changed files; third look: real-font tests (FontLoader, 4x pixel scan) added to test/uiarthero3_test.dart, 61 passed in the acceptance set"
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
