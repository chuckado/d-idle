---
id: TASK-74410
title: 'uipolish3: UI follow-ups (format, Vault fit, Hero two columns, QA P3)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-13T23:15:00Z'
updated_date: '2026-12-15T22:29:00Z'
labels:
  - watch
  - bug
  - lane-ui
dependencies: []
priority: medium
ordinal: 68749000
card: "uipolish3"
no_milestone: "UI follow-up"
branch: agent/uipolish3
lane: next
verified: U
evidence: "merged via queue #3216 (commit 70fc0f4, 2026-12-13); not verified live"
result: "Format fixed; Vault cell fits width and height (24..48); Hero two columns from 900 px; P3: whole-word cell names, Dismiss on ended orders, items-in-this-tab label, Live card uses narrow width. mac.sh check green (6 live and 3 vault goldens regenerated, explained); real-window screenshots checked on the lab Mac; not verified against a real bot"
owns:
  - "ui/lib/panels/vault.dart"
  - "ui/lib/panels/vault_actions.dart"
  - "ui/test/video_words_test.dart"
  - "ui/lib/panels/hero_section.dart"
  - "ui/lib/panels/section_bits.dart"
  - "ui/lib/panels/live.dart"
  - "ui/lib/panels/orders.dart"
  - "ui/assets/tokens.json"
  - "ui/test/uipolish3_test.dart"
  - "ui/test/goldens/macos/*.png"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 dart format clean; mac.sh check passes
- [x] #2 Vault grid fits or scrolls at 800 high
- [x] #3 Hero two columns from 900 px
- [x] #4 QA P3 items fixed
<!-- AC:END -->
