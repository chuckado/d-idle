---
id: TASK-45401
title: 'm4relaunch: scenario runs tap the play-time cap''s Resume'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-10T22:55:00Z'
updated_date: '2026-12-15T20:46:00Z'
labels:
  - ops
  - chore
  - lane-lab
dependencies: []
priority: medium
ordinal: 25638000
card: "m4relaunch"
no_milestone: "tooling fix for the M4 earned runs"
result: "Tapper POSTs /api/playcap/resume every D2SCEN_PLAYCAP_RESUME_S virtual s (default 600); TestRunResumeTapsOnTheVirtualCadence fails without RunResume. go vet and go test cmd/d2scenario pass. Not verified live until the M4 relaunch logs show resumes."
branch: agent/m4relaunch
lane: next
verified: U
evidence: "merged via queue #2780 (commit 2faef30, 2026-12-10); not verified live"
owns:
  - "cmd/d2scenario/tap.go"
  - "cmd/d2scenario/tap_test.go"
  - "cmd/d2scenario/run.go"
  - "docs/probes/m4-act2-arming-fix.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Earned runs park at the 60 min play-time cap (lockstep clock, no player); the runner stands in for the player like macsoak SOAK_TAP_S.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 scenario tapper POSTs /api/playcap/resume every D2SCEN_PLAYCAP_RESUME_S virtual seconds (default 600)
- [x] #2 unit test fails without the tap
<!-- AC:END -->
