---
id: TASK-74376
title: 'tyraellinux: Tyrael door patch on Linux, root cause and line-20261209 build'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-13T18:38:00Z'
labels:
  - d2d
  - probe
milestone: m-8
dependencies: []
priority: medium
ordinal: 68740000
card: "tyraellinux"
branch: agent/tyrael-linux
lane: next
verified: U
controls: TODO
owns:
  - "docs/probes/act2-tyrael-linux-2026-12-13.md"
exclusive: []
contracts: []
result: "Root cause: the earlier Linux RED did not run the patched binary (control with the default engine reproduces it); the patch works on Linux. New binary on line-20261209 built (sha256 788d47d1...), stepexec 2/3, sail and resupply GREEN. Verified live on local lab slots, CHEATED setups, d2d.current not flipped."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the Tyrael door patch was GREEN on the Mac lab but reported RED on Linux. Done when: root cause known and a Linux binary on the current line passes the drills.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Root cause of the Linux RED found
- [x] #2 Patch on line-20261209, pushed to the fork remote, Linux binary built
- [x] #3 stepexec 2/3 (gate 2; the red rep never killed Duriel), sail and resupply GREEN
<!-- AC:END -->
