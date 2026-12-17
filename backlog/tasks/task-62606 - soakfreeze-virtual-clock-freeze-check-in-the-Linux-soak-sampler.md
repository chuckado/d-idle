---
id: TASK-62606
title: 'soakfreeze: virtual-clock freeze check in the Linux soak sampler'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-11T17:09:00Z'
updated_date: '2026-12-15T21:01:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 62602000
card: "soakfreeze"
no_milestone: "tooling follow-up"
branch: agent/soakfreeze
lane: next
verified: U
evidence: "merged via queue #2939 (commit 288e888, 2026-12-11); not verified live"
owns:
  - "tools/soakvclock.sh"
  - "tools/soakvclock_test.sh"
  - "tools/macsoak.sh"
  - "tools/linuxsoak-gate-evidence.sh"
  - "tools/linuxsoak-gate-evidence_test.sh"
exclusive: []
result: "tools/soakvclock.sh (reuses stallwatch eval) writes vclock and STALLED lines in samples.log; macsoak verdict criterion 10-vclock; linuxsoak-gate-evidence fails G2 on it; offline tests only, not verified live. Hash-neutral."
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Sampler writes vclock and STALLED lines; verdict criterion 10-vclock; evidence tool fails G2 on it; offline tests
<!-- AC:END -->
