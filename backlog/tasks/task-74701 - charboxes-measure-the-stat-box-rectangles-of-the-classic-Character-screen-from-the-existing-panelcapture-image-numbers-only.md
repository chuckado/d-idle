---
id: TASK-74701
title: >-
  charboxes: measure the stat box rectangles of the classic Character screen
  from the existing panelcapture image (numbers only)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-16T23:16:00Z'
updated_date: '2026-12-16T23:41:00Z'
labels:
  - docs
  - research
  - lane-lab
milestone: m-19
dependencies: []
priority: high
ordinal: 68925000
card: "charboxes"
branch: agent/charboxes
lane: next
verified: U
owns:
  - "docs/probes/charboxes-2026-12-17.md"
exclusive: []
contracts: []
result: "Docs only, measured offline from the existing panelcapture image panel_c.png (not re-captured, no game start). Rectangles of the name, class, level, experience, next-level, four attribute, damage, attack rating, defense, stamina, life, mana and four resist boxes in screen (frame) and picture coordinates, V +-1 px; picture offset in frame (80, 50): x V, y U. No gold or stash box exists on the classic screen. Not verified live."
evidence: "PIL/numpy border-line and text-bbox reading of panel_c.png against town.png; docs/probes/charboxes-2026-12-17.md"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Consumer: uiarthero3 (lane-ui): lay out the Hero stat text on the game's own boxes so the screen reads like the game (owner principle 2026-12-16). Why: the first live real-art look (uiarthero2) showed panel-char drawn small under the stat columns with poor readability. Method: PIL/numpy edge reading on ~/.cache/d2lab/2026-12-16/panelcapture/panel_c.png (and town.png as the panel-free reference), as in docs/probes/panelcapture-2026-12-16.md. Doc written by a worker the coordinator briefs.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/probes/charboxes-2026-12-17.md lists, for the classic 1.14d Character screen at 800x600 (read from the existing panelcapture image panel_c.png outside the repo; NO new game start), the rectangle of each stat box (Strength, Dexterity, Vitality, Energy, Defense, Damage/attack rating, Life, Mana, Stamina, resists, Experience, Next Level, Gold, Stash if shown), the class/name/level header and the panel title, in pixels relative to the 400x537 panel frame and relative to the 320x432 panel-char picture, each V with the method and the +-px accuracy
- [x] #2 no image, crop or Blizzard asset is committed or pasted: numbers only; the image stays under the results directory outside the repo
<!-- AC:END -->
