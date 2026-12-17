---
id: TASK-28171
title: 'g7synth: synthetic Baal-unlock detection test (gate G7)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-10T15:15:00Z'
updated_date: '2026-12-15T20:42:00Z'
labels:
  - bot
  - chore
  - lane-bot
dependencies: []
priority: medium
ordinal: 27911000
card: "g7synth"
no_milestone: "owner-decided gate evidence 2026-12-10"
branch: agent/g7synth
lane: next
verified: U
evidence: "merged via queue #2676 (commit f5ac567, 2026-12-10); not verified live"
owns:
  - "cmd/d2bot/automation_baal_synth_test.go"
  - "docs/probes/baal-unlock-synthetic-2026-12-10.md"
exclusive: []
contracts: []
result: "SYNTHETIC SAVE, mechanics only (owner decision 2026-12-10): go test -run SyntheticBaal ./cmd/d2bot passes; GATE G7 MET (synthetic). Not verified live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Synthetic save test passes
- [x] #2 Probe doc with G7 line
<!-- AC:END -->
