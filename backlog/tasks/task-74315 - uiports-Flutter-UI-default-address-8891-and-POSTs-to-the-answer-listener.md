---
id: TASK-74315
title: 'uiports: Flutter UI default address 8891 and POSTs to the answer listener'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-12T14:39:00Z'
updated_date: '2026-12-15T21:17:00Z'
labels:
  - watch
  - bug
  - lane-ui
dependencies: []
priority: medium
ordinal: 68720000
card: "uiports"
no_milestone: "fix of a merged slice"
branch: agent/uiports
lane: next
verified: U
evidence: "merged via queue #3089 (commit 8893d0a, 2026-12-12); not verified live"
owns:
  - "ui/lib/data/token.dart"
  - "ui/lib/live/live_api.dart"
  - "ui/lib/live/live_main.dart"
  - "ui/test/live_test.dart"
  - "ui/test/wire_test.dart"
exclusive: []
result: "Survey claims confirmed in code: d2bot --watch serves the API on 8891 and POSTs on the answer listener 8892 (8890 is the d2watch dashboard). UI default now 8891; posts go to DIDLE_UI_ANSWER_ADDR, else /api/config answerBase or answerPort, else the API address. mac.sh check green, 141 tests pass. Not verified against a live bot."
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
