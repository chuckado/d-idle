---
id: TASK-74697
title: 'uiarthero2: the live Hero screen (HeroSection/HeroSheet) draws the game''s character frame and class art'
status: In Progress
assignee:
  - credit-runner
created_date: '2026-12-16T22:45:00Z'
labels:
  - bot
  - feature
  - lane-ui
milestone: m-19
dependencies:
  - TASK-74691
priority: high
ordinal: 68921000
card: "uiarthero2"
branch: agent/uiarthero2
lane: next
verified: U
owns:
  - "ui/lib/panels/hero_section.dart"
  - "ui/lib/app.dart"
  - "ui/test"
exclusive: []
contracts: []
updated_date: '2026-12-16 23:27'
partial: true
partial_reason: "real-art look done on the lab Mac (text verdict in result): art loads, class art fine, panel-char backdrop overlaps the stat text at 0.55 so the layout needs a follow-up; classtab not used or seen; real window not part of the gates"
result: "merged-ready, not verified live: the live Hero sheet (HeroSection/HeroSheet) draws panel-char behind the identity card and class-<code> beside it through the shared Services.art ArtCache, drawn badge placeholders on a miss or unknown class; art IS in the live tree of the real DidleApp (fake-source tests), real-art look (palette, 0.55 opacity readability, anchoring, classtab) stays U: lab-Mac run by the lead, AC #1 lab-Mac part not ticked REAL-ART LOOK on the lab Mac (2026-12-16, own window, release build of tip 3cb2fa061, a throwaway Paladin hero from a hidden bot serving /watch/art from the owner's install; shots taken at 1000x800 and 1300x800 under ~/.cache, deleted afterwards, nothing committed; text verdict only): class-pal art LOADS and draws beside the identity lines, colours plausible (dark steel, no wrong-palette tint seen); the panel-char backdrop LOADS but is drawn small (about the card height, roughly 150x210 px, top-centre of the card) and at 0.55 opacity it sits UNDER the stat columns: numbers and labels overlap the frame boxes (Next Level, Dexterity, Damage, Mana, Cold, Poison rows at 1000; also Level 1 / normal and the location line at 1300), so readability is poor; it does not read as the game character sheet. Verdict: the building block works and real art arrives; the layout needs a follow-up (put the frame picture beside or under the stats at a size/opacity that leaves text clear, or lay the stat text out on the frame boxes as the game does); classtab Menu0 not used so not seen; the class art anchoring (left of the lines, 64x108 box) looks right. Art IS visible in the app."
evidence: "flutter test test/uiarthero2_test.dart (3 tests through DidleApp initialSection hero), hero_*, uiarthero, art_guard, art_test, shell, uiresp3_widths, uiscrollcompact, tripwire_source, panels, wire: 88 pass; flutter analyze clean"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Follow-up of uiarthero (TASK-74691), which only built the art into HeroPanel; the shell does not mount HeroPanel (it mounts HeroSection/HeroSheet in ui/lib/panels/hero_section.dart, wired in ui/lib/app.dart), so the art is NOT visible in the app yet (building block only). This card is the owner's original ask: the Hero screen looks like the game (docs/ui-rc.md game-look principle; art rule: art read at runtime from the user's own data, never in the repo/fixtures/goldens). Dimensions (V, real install test): panel-char 320x432 (the panel BACKGROUND picture: anchor it inside the half-screen ~400x537 frame, never stretch), class-<code> sor 89x166, pal 82x179, nec 58x183, bar 86x183, ass 51x189, dru 87x199, ama 118x198 (trimmed, no DC6 offset), classtab-<code> 36x29. Real-art look approved by the coordinator under the owner's art rule: lab Mac only, own window, stop and report if the console is locked or Screen Recording is missing; needs a bot on the worker host serving /watch/art from the game files (ask lane-lab through the coordinator if no hidden bot is available). HOT file app.dart: this card runs alone.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The live Hero screen (HeroSection/HeroSheet, the one the shell mounts) draws panel-char as its frame and class-<code> as the header art through the existing ArtCache, with the drawn placeholders when art is unavailable; app.dart changes by ONE line handing the existing ArtCache to it (HOT file, lead integrates; no other open branch owns it); tests with a fake ArtSource and synthetic PNG bytes, ui/test/art_guard_test.dart green; the result says plainly whether the art is visible in the app; lab-Mac window run with REAL art (own window only, art read at runtime by a bot from the owner's local game files on the worker host; screens under ~/.cache outside any repo, deleted afterwards, nothing committed, no art in the card) and a TEXT verdict on readability at the current 0.55 backdrop opacity, the class-art palette, classtab Menu0 (U until seen) and the anchoring of the 320x432 picture inside the ~400x537 frame
<!-- AC:END -->
