---
id: TASK-69136
title: 'tripprobe: Flutter tripwire probes (text input, 2x scaling, glow under load)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-12T03:25:00Z'
labels:
  - docs
  - probe
  - lane-ui
dependencies: []
priority: medium
ordinal: 68714000
card: "tripprobe"
no_milestone: "owner-offered tripwire measurements, no decision"
branch: agent/tripprobe
lane: next
verified: U
controls: TODO
result: "Verified live on the lab Mac mini with fake data: T1 text input only via simulated channel tests (real keyboard/IME not driveable, U); T2 scaling run at ratios 1/1.5/2 on a 1x display (no retina, U); T3 glow budget stops 4.95 s after input, idle CPU 1.0 %, but 4 loops on 10 cores is a weak load test. No tripwire hit; nothing decided."
owns:
  - "docs/research/flutter-tripwire-probes-2026-12-11.md"
  - "docs/research/data/flutter-tripwire/glow_summary.json"
  - "docs/research/data/flutter-tripwire/scale.json"
  - "docs/research/data/flutter-tripwire/win_1000x640_2x.png"
  - "docs/research/data/flutter-tripwire/win_1280x800_2x.png"
  - "ui/lib/probe/probe_app.dart"
  - "ui/lib/probe/probe_main.dart"
  - "ui/test/probe_text_test.dart"
  - "ui/test/probe_scale_test.dart"
  - "ui/tools/probe_run.py"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Measurements only; the tripwire list is not yet approved.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 three probes run on the lab Mac mini, results in the doc
- [x] #2 probe code is off by default (own entry point)
<!-- AC:END -->
