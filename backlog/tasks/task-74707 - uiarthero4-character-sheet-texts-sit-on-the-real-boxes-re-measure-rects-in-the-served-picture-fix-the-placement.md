---
id: TASK-74707
title: >-
  uiarthero4: character-sheet texts sit on the real boxes (re-measure rects in
  the served picture, fix the placement)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-17T00:53:00Z'
updated_date: '2026-12-17T01:17:00Z'
labels:
  - bot
  - bug
  - lane-ui
milestone: m-19
dependencies:
  - TASK-74704
priority: high
ordinal: 68929000
card: "uiarthero4"
branch: agent/uiarthero4
lane: next
verified: U
owns:
  - "ui/lib/panels/hero_section.dart"
  - "ui/test"
exclusive: []
contracts: []
partial: true
partial_reason: "only a level-1 Paladin looked at (long numbers, other classes not seen); no gates run"
result: "Cause found: the text layer was placed correctly (real-tree test, 1x and 1.25x, within 1.5 px) but on rectangles derived from the 800x600 capture with a guessed picture y offset of 50, so every row was too low by 10 px (name), 8 to 9 (Level/Experience/Next Level values), 7 (Strength), 6 (Dexterity), 4 to 5 (Vitality), 3 (Energy, Mana), 4 (Life), 3 to 0 (resists, top to bottom); x was right. Box rectangles re-measured in the served picture itself (V, 2026-12-16, numbers only) replace them in hero_section.dart. Merged, not verified live: the lead's real-art look is open. LOOK #5 (lab Mac 2026-12-16, own window, artserve Paladin ArtPal, tip a6dfe6f09, release build, shots hero-1300x800-v2.png and hero-1000x800-v2.png under ~/.cache/d2lab-owner/ outside any repo, not committed; text verdict only): the texts now sit in their boxes: name and class centred in their boxes (no longer on the bottom border), Level/Experience/Next Level labels on the upper line and values on the lower line, every stat label and value centred in its cell, Life/Mana/Stamina/resists and the two-line labels (Attack Rating, Cold/Lightning/Poison Resist) fit; Gold/Stash and the plain rows are visible under the frame at 1000x800; class art left of the frame is unchanged. Nothing visibly off at 1300x800 and 1000x800. Still U: only a level-1 Paladin seen (longer numbers, three-digit values, other classes not seen), the second Damage and the two Attack Rating rows are empty because the API has no value."
evidence: "throwaway read-only probe built from a copy of internal/art + internal/data/mpq, run nice 19 on the worker host over ssh, printed only border run coordinates, temp dirs deleted; cd ui && flutter test test/uiarthero4_test.dart (real tree DidleApp hero at 480/1000/1300 px) + uiarthero2/3, art_guard, art, tripwire_source, shell, uiresp3_widths, uiscrollcompact, hero_*; flutter analyze lib test"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner 2026-12-16 after looking at the real-art screenshots: 'looks good in general but the text is very misaligned'. Measured on the lab Mac (four looks): upper boxes (name, class, Level/Experience/Next Level values, Strength/Damage rows) sit 4 to 8 px low (1x), name and class touch the bottom border; lower boxes (Life, Mana, resists) within 2 px. A border scan shows the charboxes doc rects match at the top (name, Strength, Dexterity within 1 px) and are 3 to 5 px higher than the drawn borders for Vitality, Energy and the resists. The Linux real-font probe (bare widget) could NOT reproduce the offset, so suspect something the bare test lacks: the app's typography (DefaultTextStyle height, token fonts), a text scaler clamp (ResponsiveScope), padding/Stack offsets in the identity card, or the Positioned layer being offset. This card runs alone (hero_section.dart is the integrator's; app.dart not needed). Highest UI priority; artserve teardown before the 23:30 re-pin.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The box rectangles of the Character sheet are re-measured directly in the SERVED 320x432 panel-char picture (numbers only, V, method stated; no pixel, image or hash enters the repo or the card) and hero_section.dart uses them; the texts sit inside their cells at both 1x and 1.25x in the REAL app tree (a widget test that pumps the app's Hero section with the app's typography/tokens and the bundled Plex font, not a bare widget) within 1.5 px of the cell centre; the cause of the Mac-only 4 to 8 px low placement in the upper boxes is found and stated; a real-art look on the lab Mac (own window, artserve) confirms or says what is still off; shots in ~/.cache/d2lab-owner/ with a -v2 suffix, not committed
<!-- AC:END -->
