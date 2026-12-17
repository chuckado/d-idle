---
id: TASK-1830
title: 'monfid2a: Act 2 outdoor desert monster fidelity, game.exe vs d2d (part A of 4)'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-05T16:50:00Z'
updated_date: '2026-12-05T17:30:00Z'
labels:
  - research
  - docs
  - lane-lab
dependencies: []
priority: medium
ordinal: 735000
card: "monfid2a"
no_milestone: "fidelity audit act 2"
branch: agent/monfid2a
lane: next
verified: U
owns:
  - "docs/research/act2-monster-fidelity-a-desert-2026-12-05.md"
  - "docs/research/data/act2-a-fidelity-chart.json"
  - "tools/emu/mf2a_classes.py"
  - "tools/emu/mf2a_killmix.py"
  - "tools/emu/mf2a_chart.py"
  - "backlog/tasks/task-1830 - monfid2a-Act-2-desert-monster-fidelity-game.exe-vs-d2d-part-A-of-4.md"
evidence: "docs only; class list from the patched tables (D), counts quoted from the cited traces (V run in those), fork head c8e3eeeab read (V read); no emulator job (daytime), night commands in section 12"
result: "Trace with 16 family rows (4 MATCH, 1 DEVIATES nest label, 11 UNTESTED), 13 deviation rows, ranked top 10 with closing steps, bot findings B1..B4, chart JSON, night commands. Static only: no emulator run, nothing verified live, no PR candidate."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Consumer: monfid2 (Act 2 fidelity matrix integrator). Why: the owner asked whether d2d behaves like game.exe 1.14d for every Act 2 monster family (part A: outdoor desert, levels 41 to 46). Done when: class list from data, per-family rows, ranked deviations and the chart data are written, with tags.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 trace doc with class list, family rows, layers, deviations, top 10, bot findings, matrix texts
- [x] #2 chart data JSON and the tools/emu/mf2a_* scripts
- [ ] #3 night run of the head replay (section 12), live check not needed
<!-- AC:END -->
