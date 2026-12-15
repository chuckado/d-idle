---
id: TASK-48300
title: >-
  bake-flutter: UI bake-off, the Flutter entry (Live, Vault, Quest board
  pictures)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-11T00:30:00Z'
updated_date: '2026-12-15T20:47:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 25640100
card: "bake-flutter"
no_milestone: "research picture set for the native UI decision"
branch: agent/bake-flutter
lane: next
verified: U
evidence: "merged via queue #2804 (commit b1dc013, 2026-12-11); not verified live"
owns:
  - "docs/research/bake-off-flutter-2026-12-10.md"
  - "docs/research/data/bake-flutter/"
exclusive: []
contracts: []
result: "Offline scratch Flutter 3.50 app; three 1280x800 golden PNGs (deterministic, sha256 equal over two runs), release Linux build measured on Xvfb (23 MB bundle, cold start 0.7-1.0 s, software-GL scroll). Not verified on Mac or a real GPU. docs/research/bake-off-flutter-2026-12-10.md"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Bake-off entry for the native UI choice (owner decision 2026-12-10): Flutter draws the same slice as the Slint and Gio entries. Done when the three pictures, the source, the fixture and the measurement doc are committed.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Live, Vault (2000-cell virtualised grid with hover tooltip) and Quest board PNGs at 1280x800 with bundled OFL fonts
- [x] #2 render determinism checked (two runs, sha256)
- [x] #3 measurements: agent time, lines, widgets, grid frame time, bundle size, cold start, hot reload, a11y, honest verdict
<!-- AC:END -->
