---
id: TASK-1622
title: >-
  whymvp1: decision journal log lines, d2why report and the absence watchdog
  rows
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-04T14:21:00Z'
updated_date: '2026-12-04T15:10:00Z'
labels:
  - bot
  - feature
  - unverified-live
  - lane-bot
dependencies: []
priority: medium
ordinal: 733000
card: "whymvp1"
no_milestone: "follows whyreview (TASK-1620), same initiative"
branch: agent/whymvp1
lane: next
ship: on
evidence: journal log lines in the bot log; d2why output on a lab log; invariant boss-gate-unevaluated|boss-killed-outside-chunk|gate-flapping lines
verified: offline
result: "Journal lines (msg journal, ev decision|refusal|run|hold) on changes only; internal/journal reducer + cmd/d2why (file, pipe or -f tail, -why NAME, -json; degraded mode for pre-journal logs says so); invariant rows boss-gate-unevaluated, boss-killed-outside-chunk, gate-flapping (soft, GapSec 1800/120/600). Log only, default behaviour unchanged, ships ON. Verified offline: package tests with two heroes/bosses, golden d2why outputs, whole-repo vet and short tests on the worker host. NOT verified live: no lab run (no free instance owned by this card); testdata are reconstructions that follow the real line shapes, not a raw lab log."
owns:
  - "cmd/d2why/main.go"
  - "cmd/d2why/main_test.go"
  - "internal/journal/journal.go"
  - "internal/journal/reduce.go"
  - "internal/journal/report.go"
  - "internal/journal/journal_test.go"
  - "internal/journal/testdata/degraded.jsonl"
  - "internal/journal/testdata/journal.jsonl"
  - "internal/journal/testdata/degraded.report.golden"
  - "internal/journal/testdata/degraded.whynot.golden"
  - "internal/journal/testdata/journal.report.golden"
  - "internal/bot/journal.go"
  - "internal/bot/journal_test.go"
  - "internal/bot/invwatchdog.go"
  - "internal/bot/explain.go"
  - "internal/bot/invariants.go"
  - "internal/bot/runner.go"
  - "internal/bot/observe.go"
  - "internal/bot/actgate.go"
  - "internal/questboard/journal.go"
  - "internal/questboard/journal_test.go"
  - "internal/questboard/auto.go"
  - "docs/journal.md"
  - "docs/invariants.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: most of the week's 30 defects were found by grepping logs after the run; the reason was often never written down (docs/research/bot-troubleshooting-tools-2026-12-04.md). Done when: the journal lines, the d2why reducer and the three absence-watchdog rows exist, are tested offline and documented (docs/journal.md). Ships ON: log lines and soft invariant rows only, no behaviour change.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Journal log lines at the four events (decision, refusal, board run, auto-start hold), changes only, schema in docs/journal.md
- [x] #2 cmd/d2why reduces a file or a live tail: final state, held-back timeline, game-time profile, why-not answer; degraded mode on pre-journal logs says so
- [x] #3 Watchdog invariant rows boss-gate-unevaluated, boss-killed-outside-chunk, gate-flapping with GapSec and rows in docs/invariants.md
- [x] #4 Tests for two heroes/bosses, golden d2why outputs, go vet and package tests pass
- [ ] #5 One short accelerated lab run shown through d2why (live check, may stay open)
<!-- AC:END -->

Verify sweep 2026-12-14: merged, live check still open (label unverified-live).
