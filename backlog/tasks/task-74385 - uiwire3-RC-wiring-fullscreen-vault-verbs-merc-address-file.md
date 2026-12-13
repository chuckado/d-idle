---
id: TASK-74385
title: 'uiwire3: RC wiring (fullscreen, vault verbs, merc, address file)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-13T19:15:00Z'
labels:
  - bot
  - feature
milestone: m-19
dependencies: []
priority: medium
ordinal: 68741000
card: "uiwire3"
branch: agent/uiwire
lane: next
verified: U
owns:
  - "ui/lib/app.dart"
  - "ui/lib/panels/shell.dart"
  - "ui/lib/panels/vault.dart"
  - "ui/lib/panels/vault_actions.dart"
  - "ui/lib/panels/hero_panel.dart"
  - "ui/lib/panels/merc_bar.dart"
  - "ui/lib/data/token.dart"
  - "ui/lib/data/addr_file.dart"
  - "ui/lib/data/client.dart"
  - "ui/lib/main.dart"
  - "ui/lib/live/live_api.dart"
  - "ui/lib/live/action_api.dart"
  - "ui/test/fullscreen_nav_test.dart"
  - "ui/test/vault_actions_test.dart"
  - "ui/test/merc_bar_test.dart"
  - "ui/test/addr_file_test.dart"
  - "ui/test/rc_test.dart"
  - "ui/test/hero_panel_golden_test.dart"
  - "ui/test/goldens/macos"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Shell sits under a Navigator; video Fullscreen works (widget test)
- [ ] #2 Vault Sell (quote then confirm), Equip, Identify with gold confirm, keyboard-reachable, bot words shown
- [ ] #3 Hero panel merc Claim and Revive buttons
- [ ] #4 ui-addr file fallback read on each connect; Go side written as a request
- [ ] #5 goldens regenerated on the Mac and flutter test passes
<!-- AC:END -->
