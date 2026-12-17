---
id: TASK-1720
title: 'respecword: quest word 41 after the free respec reads 0x2001, confirm menu is ok/cancel'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-04T18:00:00Z'
updated_date: '2026-12-04T18:00:00Z'
labels:
  - bot
  - bug
  - unverified-live
  - lane-bot
dependencies: []
priority: medium
ordinal: 735000
card: "respecword"
milestone: m-16
branch: agent/respecword
lane: next
verified: offline
owns:
  - "internal/quest/dialog.go"
  - "internal/d2/respectoken.go"
  - "internal/d2/respectoken_test.go"
  - "internal/bot/respec.go"
  - "docs/quest.md"
  - "docs/design/respec-2026-11-30.md"
evidence: "go test -p 1 ./internal/d2 ./internal/quest ./internal/bot; the live fact is cited from docs/probes/respec-verb-2026-12-04.md (card respecdriver, branch agent/respecdriver, lab d2d)"
result: "Comments and docs now say quest word 41 reads 0x2001 after the free respec is used (V live from the respecdriver probe, lab d2d, not game.exe) and the Akara confirm menu is header, ok, cancel. The reader already treated bit 0 as used, so behaviour is unchanged; the test now pins 0x2001 as used (normal slot used, nightmare open, hell closed). Verified offline only."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the respecdriver probe measured 0x2001 after use and an ok/cancel confirm menu; our comments and docs said 0x8002 and Yes/No. Done when: comments, docs and tests agree with the probe.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Comments and docs say 0x2001 after use, V live from the probe
- [x] #2 Test pins 0x2001 as used
<!-- AC:END -->

Verify sweep 2026-12-14: merged, live check still open (label unverified-live).
