---
id: TASK-69113
title: 'uigates: UI gate scripts (idle CPU, RSS, analyzer, pixel diff)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-12T00:21:00Z'
labels:
  - ops
  - feature
  - lane-ui
dependencies:
  - TASK-69108
priority: medium
ordinal: 68708000
card: "uigates"
no_milestone: "owner decided Flutter 2026-12-10; native app UI week one, parallel to release work"
branch: agent/uigates
lane: next
verified: U
partial: true
partial_reason: "Not run on the lab Mac in this branch (re-queue recovery); docs/ui-build.md entry and the Mac numbers (AC 4) and live runs of measure/pixel diff not confirmed here"
result: "Gate scripts (ui/tools/gates.sh, gates_lib.py, gates_cli.py, gates.conf, test_gates.py, tools/ci/ui-gates.sh) committed after re-queue; python unit tests pass offline; Mac measurement not repeated by the recovery run, so not verified live. Tolerance left unset (owner decision pending)."
owns:
  - "ui/tools/"
  - "tools/ci/ui-gates.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Week-one card 6 of 10. Mac work only through tools/labmac.sh on the lab Mac mini (load about 1.0 on 2026-12-11); GUI isolation: never on the owner's desktop, the worker host or the owner's Neo; capture only your own window. Plan: docs/research/flutter-app-week-one-plan-2026-12-11.md. Do not set the tolerance number yourself (owner decision pending).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 ui/tools/measure.sh APP prints idle (focused), unfocused and active-use CPU and RSS as one JSON line, ps based, 60 s settle then 30 s sample; exits 1 when idle or unfocused CPU is above 10 percent or RSS above 250 MB; active use never fails
- [ ] #2 tools/ci/ui-gates.sh runs pub get --enforce-lockfile, dart format --set-exit-if-changed, flutter analyze, flutter test; exit codes tested with a seeded failure
- [ ] #3 pixel diff script compares a real-window capture (RepaintBoundary.toImage) to docs/research/data/bake-flutter/*.png and prints percent of pixels differing at all, over 2 levels and over 10; the tolerance value is read from one config line and is unset until the owner sets it
- [ ] #4 documented in docs/ui-build.md; ran once on the lab Mac and the numbers are in the result
<!-- AC:END -->
