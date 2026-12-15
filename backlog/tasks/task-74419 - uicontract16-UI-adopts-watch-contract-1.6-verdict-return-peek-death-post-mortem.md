---
id: TASK-74419
title: >-
  uicontract16: UI adopts watch contract 1.6 (verdict, return peek, death
  post-mortem)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-13T23:48:00Z'
updated_date: '2026-12-15T22:30:00Z'
labels:
  - watch
  - feature
dependencies: []
priority: medium
ordinal: 68751000
card: "uicontract16"
no_milestone: "follow-up to the watch contract 1.6 card"
branch: agent/uicontract16
lane: next
verified: U
evidence: "merged via queue #3222 (commit b89d713, 2026-12-14); not verified live"
result: "Contract 1.6 adopted: client 1.6, server verdict with 1.5 fallback, return peek, deathRecords post-mortem in Away. mac.sh check green (format, analyze, 372 tests); no live bot run."
owns:
  - "ui/lib/data/client.dart"
  - "ui/lib/data/models.dart"
  - "ui/lib/state/why_model.dart"
  - "ui/lib/state/away_model.dart"
  - "ui/lib/state/unlocks_model.dart"
  - "ui/lib/panels/whyline.dart"
  - "ui/lib/panels/away.dart"
  - "ui/lib/state/scoped_loader.dart"
  - "ui/test/uipanels_test.dart"
  - "ui/test/api_client_test.dart"
  - "ui/test/client_test.dart"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 clientContract 1.6 with table tests
- [x] #2 verdict from glance with 1.5 fallback; return topic and peek
- [x] #3 Away post-mortem from deathRecords
<!-- AC:END -->
