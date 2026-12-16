---
id: TASK-74690
title: 'artkeyshero: art keys for the character-stats panel and class art (internal/art)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-16T21:41:00Z'
labels:
  - bot
  - feature
  - lane-bot
milestone: m-19
dependencies: []
priority: high
ordinal: 68914000
card: "artkeyshero"
branch: agent/artkeyshero
lane: next
verified: U
owns:
  - "internal/art"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From docs/research/ui-game-art-source-2026-12-16.md (uiartsrc, AC3 card 1). Path rule: internal/art is the bot lane in tools/lanes/lanes.tsv (the coordinator labelled this api; the owns decide). Game data is read read-only from the user's own install on the worker host; nothing extracted goes into the repo, fixtures, goldens or the card. Consumer: uiarthero.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 internal/art serves keys panel-char (the character-stats half of invchar/invchar6, frames 0 to 3 composed like the inventory half), class-<code> (front-end NU1 idle frame 0) and classtab-<code> (BIGMENU class tab banner), through the existing /api/art and /watch/art/<key>.png route without a wire change (or an additive one named in the card); a real-install test (skips without the install) asserts existence and dimensions only, never bytes or hashes; internal/art/guard_test.go stays green (no art file, no go:embed in the package); the palette used by each front-end file is settled and recorded as a NAME, not an image
<!-- AC:END -->
