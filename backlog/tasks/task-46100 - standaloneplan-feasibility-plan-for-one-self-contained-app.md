---
id: TASK-46100
title: 'standaloneplan: feasibility plan for one self-contained app'
status: Done
assignee:
  - live-agent
created_date: '2026-12-10T22:00:00Z'
updated_date: '2026-12-10T22:00:00Z'
labels:
  - research
  - docs
dependencies: []
priority: medium
ordinal: 4610000
card: "standaloneplan"
no_milestone: "one-off feasibility research for an owner decision on the app shell (ADR 0032 D5)"
branch: agent/standalone-plan
lane: next
verified: U
owns:
  - "docs/research/standalone-app-feasibility-2026-12-10.md"
exclusive: []
contracts: []
evidence: "docs only: read of ADR 0032, the standalone, tray, macOS, update and release docs, the probes, cmd/didlebundle, cmd/didleapp, release/macos and the fork's main.cpp line count; vendor pages fetched for WebView2, Electron and Tauri; nothing built or run on a desktop"
result: "Feasibility plan for the owner: recommends a small native window helper around the existing local dashboard (Swift helper on macOS, Edge app mode first on Windows, browser on Linux) on top of the current bundle; recommends refusing a one-process build, Electron and a native UI rewrite; staged milestones M0 to M5, five one-day spikes, eleven owner questions, risks with kill criteria and the cost to the release gates. Not verified live: every platform claim about webviews is S or U until the spikes."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The owner asked what it really takes to roll d.idle into one self-contained app instead of a service plus a web page. Write the feasibility plan: architectures, effort, risks, what breaks, a staged plan, spikes and the decisions needed.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria

<!-- AC:BEGIN -->
- [x] #1 One-page executive summary with verdict, recommended architecture, top three risks, timeline and decisions
- [x] #2 Each architecture with player experience, code changes, effort, dependency and licence consequences, and a verdict, with V/S/U tags
- [x] #3 Staged plan with exit criteria, kill criteria, cost to the release gates, and three to five spikes of at most one agent-day each
<!-- AC:END -->
