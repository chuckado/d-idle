---
id: TASK-27330
title: 'updrillfix: updatedrill.sh runs one bounded start so assertion 3 sees the applied update'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-10T16:00:00Z'
updated_date: '2026-12-10T16:00:00Z'
labels:
  - ops
  - drill
  - merged-not-verified
  - lane-ops
milestone: m-14
dependencies: []
priority: low
ordinal: 27330000
card: "updrillfix"
component: bot
kind: chore
branch: agent/updfix
lane: next
ship: on
evidence: "tools/updatedrill_test.sh; findings in docs/probes/update-drill-standin-2026-12-10.md"
verified: U
owns:
  - "tools/updatedrill.sh"
  - "tools/updatedrill_test.sh"
  - "docs/bundle-drills.md"
exclusive: []
contracts: []
controls: 'free: offline shell tooling, no game, no measured run'
result: "tools/updatedrill.sh runs one bounded 'didle --console </dev/null' start (--start-timeout, default 20 s) after --update, because a non-interactive update only stages; the self-test fake now stages and applies only at that start, and a stage-only fake fails assertion 3. Not run against a real bundle."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the stand-in drill showed assertion 3 cannot pass without a start after a staged update. Done when the script does it and the self-test proves it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 bounded start added to tools/updatedrill.sh
- [x] #2 self-test fails a client that stages without applying
- [x] #3 documented in docs/bundle-drills.md
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
