---
id: TASK-74408
title: 'uiqafix: fix the UI QA findings (Vault mouse, contract floor, plain errors)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-13T22:58:00Z'
updated_date: '2026-12-15T22:28:00Z'
labels:
  - bot
  - bug
dependencies: []
priority: medium
ordinal: 68748000
card: "uiqafix"
no_milestone: "follow-up of the UI QA probe"
branch: agent/uiqafix
lane: next
verified: U
evidence: "merged via queue #3214 (commit 6d8ae10, 2026-12-13); not verified live"
result: "Fixed: P1 Vault mouse select (click selects, hover previews, Esc or empty ground clears); P2 contract floor 1.5, plain video errors, arrows work on open, token advice on Live; P3 readiness dupe, grid jump, plain action errors. Marionette on the lab Mac (V): arrows work right after opening Vault, a click selects, Settings has no newer-API hint; Live token text and video words by widget test only. Not done: cells mid-word, Live width at 800, Quests and Orders frames, failed-order dismiss, items count label."
owns:
  - "ui/lib/data/client.dart"
  - "ui/lib/live/action_api.dart"
  - "ui/lib/panels/health_strip.dart"
  - "ui/lib/panels/live.dart"
  - "ui/lib/panels/vault.dart"
  - "ui/lib/panels/vault_actions.dart"
  - "ui/lib/state/video_model.dart"
  - "ui/test/api_client_test.dart"
  - "ui/test/client_test.dart"
  - "ui/test/goldens/macos/live_data.png"
  - "ui/test/goldens/macos/live_disconnected.png"
  - "ui/test/goldens/macos/live_noquests.png"
  - "ui/test/goldens/macos/shell_collapsed_1280.png"
  - "ui/test/goldens/macos/shell_expanded_1280.png"
  - "ui/test/goldens/macos/shell_narrow_1000.png"
  - "ui/test/goldens/macos/shell_wide_1600.png"
  - "ui/test/live_test.dart"
  - "ui/test/vault_tabs_test.dart"
  - "ui/test/video_panel_test.dart"
  - "ui/test/video_words_test.dart"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Fixes of docs/probes/ui-qa-marionette-2026-12-13.md (agent/uiqa).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Vault: click selects, hover only previews
- [x] #2 Settings contract floor 1.5
- [x] #3 Plain words for video and action errors
- [x] #4 Vault focus, Live token advice, readiness dedupe, no layout jump
<!-- AC:END -->
