---
id: TASK-74633
title: 'uiartsrc: spike which game files hold the character screen art and how the app reads them at runtime'
status: Queued
assignee:
  - credit-runner
created_date: '2026-12-16T16:53:00Z'
labels:
  - docs
  - research
  - lane-ui
milestone: m-19
dependencies: []
priority: medium
ordinal: 68871000
card: "uiartsrc"
branch: agent/uiartsrc
lane: next
verified: U
owns:
  - "docs/research/ui-game-art-source-2026-12-16.md"
exclusive: []
contracts: []
updated_date: '2026-12-16 21:48'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner 2026-12-16: art from the game files may be used but never shipped in the repo. This is the first, short spike; read-only on game data. Game data lives on the worker host; any read there follows the private lab rules. Nothing extracted enters the repo, fixtures or goldens. Consumer: the runtime art cards cut from this note.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Lists which game files (MPQ archive, path, format DC6/DCC/DAT palette) hold the character screen art: class portraits, panel frames, orbs, belt, item sprites, with V (read from the files with the repo's own tools) or U tags
- [ ] #2 Names what in the repo already reads the game archives (e.g. cmd/mpqcat, internal packages) and how the Flutter app could read art at runtime into a local cache (decode in Go via the loopback API, or in Dart), with licence, leakcheck and release-download implications; no extracted asset committed anywhere
- [ ] #3 Proposes the card list for a runtime art path, hero portrait and class art first; placeholders when game data is missing
<!-- AC:END -->
