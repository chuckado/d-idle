---
id: TASK-29950
title: 'hopreview: offline review of the Act 1-2 and 2-3 hops, failure tests, kill-to-sail drill row'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-10T17:00:00Z'
updated_date: '2026-12-10T17:00:00Z'
labels:
  - bot
  - chore
  - merged-not-verified
  - lane-bot
dependencies: []
priority: medium
ordinal: 29950000
no_milestone: "ad hoc review"
branch: "agent/hopreview"
card: "hopreview"
owns:
  - "internal/task/hop_failure_test.go"
  - "docs/probes/act-hop-review-2026-12-10.md"
  - "tools/provingground/scenarios/questdrill.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/setup-banked.tsv"
exclusive: []
contracts: []
verified: offline
evidence: "go test -count=1 -p 1 ./internal/task ./internal/talk ./cmd/d2scenario; go run ./cmd/effcfg --app --check"
result: "Traced the hop dialog pick (label to row index, forced travel row), done = live act read, failure = retry then block. New tests for missing boatman, stuck dialog, early talk, go-home-first (Paladin and Sorceress worlds). New data row drill.act1.kill-to-sail for the night window. No code fix, effective config unchanged (bfaf8094fdc6). Act 3 portal idles after a town trip (U finding). Not verified live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The Act 1 to 2 hop is the next unproven step; review it offline and harden the tests. Done when: tests pass, the doc lists the night checks.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Failure-mode tests for the Act 1 and Act 2 hops pass
- [x] #2 docs/probes/act-hop-review-2026-12-10.md names the night-window drill
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
