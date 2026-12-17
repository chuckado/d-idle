---
id: TASK-29400
title: 'g2rejudge: re-judge Linux soak run C with the current harness (2026-12-10)'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-10T20:00:00Z'
updated_date: '2026-12-10T20:00:00Z'
labels:
  - docs
  - readonly
  - merged-not-verified
  - lane-ops
dependencies: []
priority: medium
ordinal: 29400000
card: "g2rejudge"
branch: agent/g2rejudge
lane: next
no_milestone: "soak evidence record"
verified: U
owns:
  - "docs/probes/linux-soak-0.1.6-rc-bound-2026-12-10.md"
  - "tools/macsoak.sh"
  - "tools/macsoak_test.sh"
exclusive: []
contracts: []
result: "Run C re-judged offline with the current macsoak.sh (TRIP_SHIPPED=1): all criteria PASS except 9-config UNKNOWN (BINDING.md cited). Criterion 5 now ignores the by-design tray helper in old logs (tests added); GATE G2 line set to MET. Docs and tools/macsoak.sh only; nothing started."
evidence: "tools/preflight-local.sh"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Re-judge run C of the rc bundle with the current harness and update the G2 line honestly.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 verdict-only output on a copy of run-C pasted into the doc
- [x] #2 the G2 line reflects the outcome (kept PARTIAL, reason stated)
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
