---
id: TASK-74633
title: >-
  uiartsrc: spike which game files hold the character screen art and how the app
  reads them at runtime
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-16T16:53:00Z'
updated_date: '2026-12-16T21:58:00Z'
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
result: "docs only: docs/research/ui-game-art-source-2026-12-16.md names the archive, path, format and palette per hero-screen surface, what in the repo already reads archives (internal/data/mpq, internal/art, /watch/art, ui/lib/art), option A (Go via loopback, exists) versus B (Dart, not proposed) and 8 proposed cards. Archive names and DC6 header counts read with the repo MPQ reader on the worker host (V); frame meanings, front-end palettes and DCC part lists are U. Not verified live (no game run)."
evidence: "throwaway program built from a copy of internal/data/mpq run read-only at nice 19 against the worker host game data directory (Has, ListFile, ReadFile, DC6 header counts only); temp files deleted; tools/preflight-local.sh last line in the report"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner 2026-12-16: art from the game files may be used but never shipped in the repo. This is the first, short spike; read-only on game data. Game data lives on the worker host; any read there follows the private lab rules. Nothing extracted enters the repo, fixtures or goldens. Consumer: the runtime art cards cut from this note.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Lists which game files (MPQ archive, path, format DC6/DCC/DAT palette) hold the character screen art: class portraits, panel frames, orbs, belt, item sprites, with V (read from the files with the repo's own tools) or U tags
- [x] #2 Names what in the repo already reads the game archives (e.g. cmd/mpqcat, internal packages) and how the Flutter app could read art at runtime into a local cache (decode in Go via the loopback API, or in Dart), with licence, leakcheck and release-download implications; no extracted asset committed anywhere
- [x] #3 Proposes the card list for a runtime art path, hero portrait and class art first; placeholders when game data is missing
<!-- AC:END -->
