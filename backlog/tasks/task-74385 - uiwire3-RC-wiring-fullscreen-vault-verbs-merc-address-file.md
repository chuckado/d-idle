---
id: TASK-74385
title: 'uiwire3: RC wiring (fullscreen, vault verbs, merc, address file)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-13T19:15:00Z'
updated_date: '2026-12-15T20:38:00Z'
labels:
  - bot
  - feature
  - lane-ui
milestone: m-19
dependencies: []
priority: medium
ordinal: 68741000
card: "uiwire3"
branch: agent/uiwire
lane: next
verified: U
evidence: "merged via queue #3191 (commit 62cbf67, 2026-12-13); not verified live"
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
result: "Shell is the home route under a Navigator (video Fullscreen button now shows); Vault Sell (sellquote, then confirm with ack), Equip and Identify (gold, confirm) on the cursor item; mercenary Claim, Revive (confirm) and Cancel in the Hero section and HeroPanel; ui-addr file fallback re-read per request. flutter analyze clean and 323 tests pass on the lab Mac after merging origin/main. NOT verified against a live bot."
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the RC must do more than read and show a live view. Done when: the five criteria below hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Shell sits under a Navigator; video Fullscreen works (widget test)
- [x] #2 Vault Sell (quote then confirm), Equip, Identify with gold confirm, keyboard-reachable, bot words shown
- [x] #3 Hero panel merc Claim and Revive buttons
- [x] #4 ui-addr file fallback read on each connect; Go side written as a request
- [x] #5 goldens regenerated on the Mac and flutter test passes
<!-- AC:END -->
