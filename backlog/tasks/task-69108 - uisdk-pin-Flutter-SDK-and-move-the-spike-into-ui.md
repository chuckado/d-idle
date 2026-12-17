---
id: TASK-69108
title: 'uisdk: pin Flutter SDK and move the spike into ui/'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-12T00:20:00Z'
labels:
  - watch
  - feature
  - lane-ui
dependencies: []
priority: high
ordinal: 68703000
card: "uisdk"
no_milestone: "owner decided Flutter 2026-12-10; native app UI week one, parallel to release work"
branch: agent/flutterslice1
lane: next
verified: U
partial: true
partial_reason: "AC 4 (three bake-off reference pictures regenerated from goldens) not done; first slice built a new skeleton with one panel golden"
result: "Partly done, verified on the lab Mac (not live game; fake data from the fixture viewer): ui/ skeleton (client for config/hero/glance/uptime + SSE with contract check, hero panel with placeholder art, tokens.json, in-app shot harness, measure.py), flutter check + 8 tests + release build pass. Release build idle CPU 0.27 percent focused, 0.23 unfocused, RSS 137 MB (gates 10 percent, 250 MB). Not done: #4 (the three bake-off reference pictures from goldens); the skeleton is new code, not a copy of the spike views. Shot: docs/research/data/flutter-slice1/hero-panel-mac.png"
owns:
  - "ui/"
  - "docs/ui-build.md"
  - "docs/research/data/flutter-slice1/"
  - "CHANGELOG.md"
  - "backlog/tasks/task-69108 - uisdk-pin-Flutter-SDK-and-move-the-spike-into-ui.md"
  - "backlog/tasks/task-69109 - apicontract-api-config-contract-handshake-and-API-goldens.md"
  - "backlog/tasks/task-69110 - uiextract-update-extractor-admits-safe-in-bundle-symlinks-darwin.md"
  - "backlog/tasks/task-69111 - uiclient-Dart-JSON-and-SSE-client-with-token-handling.md"
  - "backlog/tasks/task-69112 - uishell-window-shell-sidebar-and-effects-budget.md"
  - "backlog/tasks/task-69113 - uigates-UI-gate-scripts-idle-CPU-RSS-analyzer-pixel-diff.md"
  - "backlog/tasks/task-69114 - uilive-Live-view-with-quest-strip.md"
  - "backlog/tasks/task-69116 - fwvault-Vault-grid-with-tooltip-and-rarity-glow.md"
  - "backlog/tasks/task-69117 - apisse-SSE-topics-on-change-and-engine-state-field.md"
  - "backlog/tasks/task-69118 - uisign-ship-didle-ui.app-in-the-bundle-inside-out-signing-BUILD-stamp.md"
  - "backlog/tasks/task-69119 - flutterweek1-Flutter-app-week-one-plan-cards-gates-ADR-text.md"
  - "docs/research/flutter-app-week-one-plan-2026-12-11.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Week-one card 1 of 10. Mac work only through tools/labmac.sh on the lab Mac mini (load about 1.0 on 2026-12-11); GUI isolation: never on the owner's desktop, the worker host or the owner's Neo; capture only your own window. Plan: docs/research/flutter-app-week-one-plan-2026-12-11.md. Say in the result how the Mac build is driven (tools/labmac.sh has the kinds run, bossarena, staged today; a ui kind may be needed in the ops repo, report it, do not edit the ops repo from here). ui/ stays outside the Go module (no .go files inside). Done when the criteria hold on the lab Mac.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 df -h on the lab Mac printed before the SDK install (the Mac disk was 97 to 98 percent full, flutter-decision-pack risk 8); one shared SDK path; ui/.flutter-version equals 'flutter --version' on the Mac
- [x] #2 ui/ created from experiments/flutter-mac (pubspec.lock committed); 'cd ui && flutter pub get --enforce-lockfile && flutter analyze && dart format --set-exit-if-changed . && flutter test' exit 0 on the lab Mac
- [x] #3 'flutter build macos --release' exits 0 on the lab Mac; design tokens (colours, spacing, radii, type, motion durations) live in a data file loaded at start, not Dart constants
- [ ] #4 the three bake-off reference pictures (docs/research/data/bake-flutter/bake-flutter-{live,vault,quests}.png) regenerate from the scaffold's golden tests and the run is repeated twice with identical sha256
<!-- AC:END -->
