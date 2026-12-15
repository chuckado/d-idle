---
id: TASK-46500
title: 'nativeuiplan: feasibility plan for a Go-native GPU-drawn UI'
status: Done
assignee:
  - live-agent
created_date: '2026-12-10T23:30:00Z'
updated_date: '2026-12-10T23:30:00Z'
labels:
  - research
  - docs
dependencies: []
priority: medium
ordinal: 4650000
card: "nativeuiplan"
no_milestone: "one-off feasibility research for an owner decision on the app window (ADR 0032 D5), follow-up to standaloneplan"
branch: agent/native-ui-plan
lane: next
verified: U
owns:
  - "docs/research/standalone-native-ui-plan-2026-12-10.md"
  - "docs/research/data/nativeui-*"
exclusive: []
contracts: []
evidence: "docs plus scratch spikes outside the repo: Gio v0.10.3, Fyne v2.8.4 and Ebitengine v2.10.7 item grid and tooltip built and run on the worker host (headless PNG, private virtual display, software GL, cross builds, Windows builds under Wine) and Gio headless on the lab Mac; results in docs/research/data/nativeui-results.tsv; web UI inventory by script in docs/research/data/nativeui-surfaces.tsv; toolkit survey fetched by a research subagent (S); no repo code changed, no real Windows, no real Mac window"
result: "Second feasibility plan for the owner's choice of a Go-native GPU-drawn UI: feasible (spikes pass; Gio Linux against Mac differs in 3.4% of pixels by at most 13 of 255, so identical to the eye, not in bytes) but 19 to 30 agent-weeks to parity and a permanent second UI beside the web one; with window chrome excluded from 'identical' the same web UI in each system webview with bundled fonts probably meets the requirement at about a quarter of the cost; recommends a staged path (four spikes, then a native Live window in Gio in its own nested Go module, stop rules K1 to K6), eleven owner decisions. Verified by scratch runs on Linux and headless on the lab Mac only; real Windows, a real Mac window and the webview difference are not verified."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The owner chose a Go-native GPU-drawn UI (Gio or Fyne style) so that all platforms look identical and the app is not Electron. Write the deeper, adversarial feasibility plan for that path: toolkit survey, what identical can mean and how to test it, architecture and API gaps, scope and effort, the standard-library-only conflict, platform reality, cheaper alternatives, spikes, and the decisions needed. Owner clarification the same day: window chrome may differ per system; identical means the content inside the window.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria

<!-- AC:BEGIN -->
- [x] #1 One-page executive summary with verdict, recommended path, the three biggest risks, effort range and decisions
- [x] #2 Toolkit survey, a testable definition of identical, architecture with API and logic gaps, scope table with agent-week ranges, the go.mod question and platform reality, each tagged V, S or U
- [x] #3 Alternatives compared under the relaxed definition, spikes of at most one agent-day with pass or fail criteria, kill criteria and the cost to the release gates
- [x] #4 Safe parts of the toolkit spike run in scratch and recorded under docs/research/data/
<!-- AC:END -->
