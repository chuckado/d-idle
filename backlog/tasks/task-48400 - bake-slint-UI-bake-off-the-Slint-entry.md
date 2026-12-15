---
id: TASK-48400
title: 'bake-slint: UI bake-off, the Slint entry'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-11T00:45:00Z'
updated_date: '2026-12-11T00:45:00Z'
labels:
  - research
  - docs
  - unverified-live
dependencies: []
priority: medium
ordinal: 4840000
card: "bake-slint"
no_milestone: "one-off bake-off entry for the owner's app toolkit decision (natively drawn UI, 2026-12-10), sibling of the Flutter and Gio entries"
branch: agent/bake-slint
lane: next
verified: U
owns:
  - "docs/research/bake-off-slint-2026-12-10.md"
  - "docs/research/data/bake-slint/**"
exclusive: []
contracts: []
evidence: "scratch Rust crate outside the repo (Slint 1.19.1, software renderer, headless PNG at 1280x800); the three views rendered twice each with equal sha256; the same crate built and rendered on the lab Mac; the winit window build started on a private Xvfb display; sources copied under docs/research/data/bake-slint/src; no repo code changed"
result: "Slint entry of the UI bake-off: Live, Vault (2000-item virtualised grid, real hover tooltip) and Quest board drawn in a dark gothic design of its own (Cinzel, Fira Sans, baked tabular figures, 33 vector icons) in about 14 agent-minutes, 1208 lines of .slint plus 383 of Rust; headless software-renderer PNGs deterministic; Linux and the lab Mac byte-identical for Live and Quest board, Vault differs in 20 icon-edge pixels by 1 level; the real software-rendered window on Xvfb matches the headless PNG exactly; grid first frame 11 to 17 ms, binary 15 MB (26 MB with window). Verified by scratch runs on Linux and the lab Mac; Windows and screen readers not verified."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The owner wants a natively drawn app window and compares Flutter, Slint and Gio by pictures of the same first slice: Live (hero card, quest strip with the training info row and the Den of Evil Start button, orders, activity log), Vault (tabs, virtualised 2000-item grid with rarity colours, Diablo-style tooltip, identify/sell/tidy) and the Quest board (state chips, Start, step progress). This card is the Slint entry: a polished design of its own, rendered headless, with honest measurements.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria

<!-- AC:BEGIN -->
- [x] #1 Three 1280x800 PNGs (Live, Vault with a real hover tooltip, Quest board) under docs/research/data/bake-slint/, each under 250 KB
- [x] #2 Determinism: each view rendered twice with equal sha256; Linux against the lab Mac compared and reported
- [x] #3 Measurements recorded: agent time, lines and files, grid render time, binary size, cold start, preview, hard parts, free parts, accessibility, Go core client sketch, licence, agent-friendliness
- [x] #4 Small source copy and bundled font licences in the repo; leakcheck and preflight clean
<!-- AC:END -->

Verify sweep 2026-12-14: merged, live check still open (label unverified-live).
