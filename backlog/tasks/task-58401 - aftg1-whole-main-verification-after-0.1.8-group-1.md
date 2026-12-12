---
id: TASK-58401
title: 'aftg1: whole-main verification after 0.1.8 group 1'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-11T13:46:00Z'
labels:
  - docs
  - probe
milestone: m-23
dependencies: []
priority: medium
ordinal: 58302000
card: "aftg1"
branch: agent/aftg1
lane: next
verified: U
controls: TODO
owns:
  - "docs/probes/main-after-group1-2026-12-11.md"
exclusive: []
contracts: []
result: "Whole main 42089179a: vet, race, effcfg (bfaf8094fdc6), hygiene PASS; go test FAIL in cmd/didlebundle (9 tests) and deploy/d2d-container TestBundle, likely host temp-path length; ship digest 6dc72a03bfc4. Not live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 whole-main vet, test, race, effcfg, digest, hygiene recorded
<!-- AC:END -->
