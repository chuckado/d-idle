---
id: TASK-27360
title: 'soakwrite: record the bound Linux soaks of the 0.1.6 rc bundle (2026-12-10)'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-10T13:30:00Z'
updated_date: '2026-12-10T13:30:00Z'
labels:
  - docs
  - readonly
  - unverified-live
dependencies: []
priority: medium
ordinal: 27360000
card: "soakwrite"
branch: agent/soakwrite
lane: next
no_milestone: "soak evidence record"
verified: U
owns:
  - "docs/probes/linux-soak-0.1.6-rc-bound-2026-12-10.md"
exclusive: []
contracts: []
result: "docs/probes/linux-soak-0.1.6-rc-bound-2026-12-10.md judges runs C (shipped config) and D (stand-in) of the exact rc bundle under the owner rule 2026-12-10. Docs only, nothing build-specific. Not verified live by this card: read from run files in the soak cache; nothing started."
evidence: "tools/preflight-local.sh"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Probe record of the two bound Linux soaks of the 0.1.6 rc bundle. Done when the file is merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 the doc binds bundle sha256, commit, config hash and d2d, and judges C and D with V/U tags
- [x] #2 the doc states what is met and not met for the Linux 8 h soak gate and recommends the next run
<!-- AC:END -->

Verify sweep 2026-12-14: merged, live check still open (label unverified-live).
