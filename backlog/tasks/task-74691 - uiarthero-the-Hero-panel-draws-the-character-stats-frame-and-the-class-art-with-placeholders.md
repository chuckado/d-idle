---
id: TASK-74691
title: >-
  uiarthero: the Hero panel draws the character-stats frame and the class art,
  with placeholders
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-16T21:41:00Z'
updated_date: '2026-12-16T22:58:00Z'
labels:
  - bot
  - feature
  - lane-ui
milestone: m-19
dependencies:
  - TASK-74623
  - TASK-74689
  - TASK-74690
priority: medium
ordinal: 68915000
card: "uiarthero"
branch: agent/uiarthero
lane: next
verified: U
owns:
  - "ui/lib/panels/hero_panel.dart"
  - "ui/test"
exclusive: []
contracts: []
result: "merged, not verified live; real art never viewed. HeroPanel gets an optional ArtCache (null default): panel-char backdrop (anchored top, 320x432 ratio, 0.55 opacity) and class-<code> header art, drawn badge when the source returns null or the class is unknown. Still U: palette of class art and classtab, how the real art looks, whether 0.55 opacity reads well. HeroPanel is not mounted by app.dart (the live sheet is HeroSection), so no app.dart patch exists to apply. The art is NOT visible in the app yet (building block only); card uiarthero2 wires it into the live HeroSection/HeroSheet."
evidence: "flutter test uiarthero_test hero_* art_guard art_test tripwire_source uiresp3_widths realbot (42 passed); flutter analyze clean; dart format"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From docs/research/ui-game-art-source-2026-12-16.md (uiartsrc, AC3 card 2): the hero portrait is the owner's original ask; game-look principle in docs/ui-rc.md. Depends on artkeyshero (art keys; add the dependency when it is on main) and uiartguard (should land first) and on uiherofit (TASK-74623) for layout so the two do not edit the Hero panel at once. Cards 4 to 8 of the note (HUD, orbs, belt, skill tabs, DCC hero, cache) are parked until the owner has seen the hero result.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Hero panel draws the panel-char art as its frame and the class art as the header through the existing ArtSource/art_cache, with drawn placeholders (frame and class glyph) when ArtSource returns null; tests use a fake ArtSource with synthetic PNG bytes, no real art in fixtures or goldens; labels, order and terms unchanged; hot files untouched; result says verified or not on the lab Mac with the real art (own window, art read at runtime from the owner's data)
<!-- AC:END -->
