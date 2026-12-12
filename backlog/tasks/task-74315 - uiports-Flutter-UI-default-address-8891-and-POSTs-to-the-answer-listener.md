---
id: TASK-74315
title: 'uiports: Flutter UI default address 8891 and POSTs to the answer listener'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-12T14:39:00Z'
labels:
  - watch
  - bug
dependencies: []
priority: medium
ordinal: 68720000
card: "uiports"
no_milestone: "fix of a merged slice"
branch: agent/uiports
lane: next
verified: U
owns:
  - "ui/lib/data/token.dart"
  - "ui/lib/live/live_api.dart"
  - "ui/lib/live/live_main.dart"
  - "ui/test/live_test.dart"
  - "ui/test/wire_test.dart"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Default API address is 8891 (watch API); verified in code
- [x] #2 Needs-you POSTs use the answer listener (DIDLE_UI_ANSWER_ADDR or /api/config answerBase/answerPort); two-port tests
- [x] #3 ui/tools/mac.sh check green
<!-- AC:END -->
