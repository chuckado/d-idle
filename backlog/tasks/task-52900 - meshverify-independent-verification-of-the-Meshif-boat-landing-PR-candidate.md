---
id: TASK-52900
title: 'meshverify: independent verification of the Meshif boat landing PR candidate'
status: Verify
assignee:
  - pro-runner
created_date: '2026-12-11T02:50:00Z'
updated_date: '2026-12-15T20:50:00Z'
labels:
  - docs
  - readonly
  - lane-lab
dependencies: []
priority: medium
ordinal: 52900000
card: "meshverify"
no_milestone: "verification of an upstream PR candidate"
branch: agent/meshverify
result: "PASS WITH CHANGES: the act-change arm FUN_0053acc0 run natively keeps index 5 and lands (208,58) on 16 seeds; d2d before 16/48, after 0/48, Warriv controls equal. Changes: oracle must run the real arm (it hand-set +0x1ac), re-author fork commits with the Agent trailer, name the env vars in the re-check. Offline (emulator and d2d unit test), not verified live."
lane: next
verified: U
evidence: "merged via queue #2840 (commit 103fbf3, 2026-12-11); not verified live"
owns:
  - "docs/probes/meshif-pr-verification-2026-12-10.md"
  - "tools/emu/mv_actarm.py"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Opus verifier for prnext (task-52500): PASS / PASS WITH CHANGES / FAIL. Done when the verification doc is merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 act-change arm FUN_0053acc0 run in the emulator
- [x] #2 every oracle stub checked against the real path
- [x] #3 before/after differential re-run on fresh builds, plus 8 more seeds
- [x] #4 diff scope, wording, identity and other act hops checked; verdict with evidence lines
<!-- AC:END -->
