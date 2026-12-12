---
id: TASK-26100
title: 'parkstuck: a parked hero is not stuck, macsoak ignores the Linux tray'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T12:00:00Z'
labels:
  - bug
  - bot
dependencies: []
priority: medium
ordinal: 26100000
card: "parkstuck"
no_milestone: "release candidate"
branch: agent/parkstuck
lane: next
owns:
  - "cmd/d2bot/glancewire_reset.go"
  - "cmd/d2bot/resetwire_test.go"
  - "tools/macsoak.sh"
  - "tools/macsoak_test.sh"
  - "backlog/tasks/task-26100 - parkstuck-a-parked-hero-is-not-stuck-and-macsoak-ignores-the-tray.md"
exclusive: []
result: "Closed by owner popup 2026-12-12 (all criteria evidenced on main): While parked by the play-time cap (ADR 0036) the stuck row is suppressed; macsoak skips the by-design Linux tray in the clean-stop check and, for TRIP_SHIPPED runs, a parked hero passes no-stall and the h1..h8 checkpoints; unit and fixture tests only, not verified live."
contracts: []
evidence: "cmd/d2bot/glancewire_reset.go; cmd/d2bot/resetwire_test.go; tools/macsoak.sh:259-262 (tray run ignored); merge f586d5834"
verified: offline
closed_by: owner popup 2026-12-12
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the 8 h Linux soak of 0.1.6 showed a parked hero also raising "The bot is stuck", and verdict 5 failed because the Linux `didle tray run` helper stays by design. Done when: parked suppresses the stuck row (tests) and macsoak ignores the tray.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 parked state suppresses the stuck Needs row, with a test
- [x] #2 macsoak clean-stop check ignores `tray run`
<!-- AC:END -->
