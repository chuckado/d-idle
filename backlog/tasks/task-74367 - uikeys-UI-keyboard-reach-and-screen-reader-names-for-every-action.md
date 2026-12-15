---
id: TASK-74367
title: 'uifocus: UI keyboard reach and screen-reader names for every action'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-13T05:41:00Z'
updated_date: '2026-12-15T21:24:00Z'
labels:
  - docs
  - chore
dependencies: []
priority: medium
ordinal: 68736000
result: "Live, Quests, Settings, Vault and Video buttons now share PanelButton (focusable, Enter and Space, ring, named); tests in ui/test/a11y_test.dart fail on the old GestureDetector buttons. Widget tests only; not heard with VoiceOver (see ui-tripwires doc)."
card: "uifocus"
no_milestone: "owner decided Flutter 2026-12-10; native app UI, parallel to release work"
branch: agent/uifinal
lane: next
verified: U
evidence: "merged via queue #3167 (commit 4dca27c, 2026-12-13); not verified live"
owns:
  - "ui/lib/panels/"
  - "ui/test/a11y_test.dart"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 one PanelButton for all action buttons: Tab, Enter, Space, focus ring, named, disabled state
- [x] #2 widget tests for tab order, activation, sidebar names
<!-- AC:END -->
