---
id: TASK-47300
title: 'uitk: UI toolkit landscape, is Gio the best way forward'
status: Done
assignee:
  - live-agent
created_date: '2026-12-10T23:55:00Z'
updated_date: '2026-12-10T23:55:00Z'
labels:
  - research
  - docs
dependencies: []
priority: medium
ordinal: 4730000
card: "uitk"
no_milestone: "one-off research for an owner decision on the app window toolkit (ADR 0032 D5), follow-up to nativeuiplan"
branch: agent/uitk
lane: next
verified: U
owns:
  - "docs/research/ui-toolkit-landscape-2026-12-10.md"
  - "docs/research/data/uitk-*"
exclusive: []
contracts: []
evidence: "docs plus scratch spikes outside the repo: the Gio plan's vault-grid-and-tooltip scene rendered headless in Flutter 3.50 (flutter test golden, Linux and the lab Mac), Slint 1.19.1 software renderer (Linux and the lab Mac, byte-identical), Qt Quick 6.12.1 software scene graph (Linux), and as HTML in Chromium and WebKitGTK (bundled font, and today's Vault, cockpit and Gear pages from the uishots fixture viewer); results in docs/research/data/uitk-results.tsv; product and toolkit facts from a research subagent with URLs; no repo code changed, no real Windows, Compose and egui not run"
result: "Landscape and scoring matrix for the app window: Gio is the best choice only if the UI must be Go; with the UI as a separate client of the local API, Flutter (77/100) and Slint (73) beat Gio (60) among self-drawn toolkits; Slint's CPU renderer gave byte-identical PNGs on Linux and Mac, Flutter differs in 5.8% of pixels (Gio 3.4%); the webview with a bundled font (86) and CEF (85) still top the matrix on cost; recommends a Go core plus a versioned-API UI client, Flutter if native-drawn, Slint if strict pixel identity, after a one-week bake-off; seven owner decisions. Verified by scratch runs on Linux and the lab Mac; real Windows not verified."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The owner asked whether Gio is the best way forward and how other games and apps make beautiful cross-platform UIs. Research shipped products' UI stacks and patterns, test the observation that the native UI is a client of the local API and so not limited to Go, run cheap rendering spikes of the Gio plan's scene in other toolkits, and score the candidates for d.idle with an executive summary for the owner to decide.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria

<!-- AC:BEGIN -->
- [x] #1 One-page executive summary: verdict on Gio, recommended toolkit and architecture, top 3 risks, effort against the Gio plan, what shipped products do, decisions
- [x] #2 Shipped-product survey with sources and extracted patterns (stack class, design system, testing, accessibility)
- [x] #3 Scoring matrix of at least the fourteen named candidates with explained weights, plus effort ranges and the repo, toolchain and licence consequences
- [x] #4 Cheap spikes rendering the same scene in other toolkits, recorded under docs/research/data/ with pictures under 2 MB each
<!-- AC:END -->
