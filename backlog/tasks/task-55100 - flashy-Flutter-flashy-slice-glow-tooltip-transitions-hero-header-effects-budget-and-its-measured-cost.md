---
id: TASK-55100
title: 'flashy: Flutter flashy slice (glow tooltip, transitions, hero header, effects budget) and its measured cost'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-11T04:34:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 52904000
card: "flashy"
no_milestone: "spike for the owner's Flutter choice; proper build starts after 0.1.7"
branch: agent/flashy
lane: next
verified: U
owns:
  - "docs/research/flutter-flashy-slice-2026-12-10.md"
  - "docs/research/data/ui-flutter-flashy"
  - "experiments/flutter-flashy"
exclusive: []
contracts: []
evidence: "Mac runs via open -n on the lab mini, measure_flashy.py, BENCH=flashy x3, flutter test 11 pass"
result: "Flutter flashy slice built and measured on the lab Mac (V): shader glow tooltip in 4 rarities, slide+fade transitions with a carried hero header, smooth bars and level-up burst, one effects budget. RSS 145-176 MB (gate 250); idle/unfocused 1.1-1.3 % CPU and 2-3 frames per 5 s; active glow at 30 fps 19 % of a core (vsync 47 %), over the pack's 3 % gate while the pointer moves; frame p95 under 6 ms, 0 frames over 16.7 ms in 3 runs. powermetrics skipped (needs root), top power column used. Real-window frames, no compositor screenshot."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the owner chose Flutter for a flashy ui; show the effects and price them against the effects-budget gates. Done when: the doc has the cost table and pictures.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Dart slice: rarity glow tooltip, animated page transitions with a carried hero portrait, hero header with smooth bars and level-up burst, one effects budget (unfocused, 5 s idle, reduced-effects switch + OS flag)
- [x] #2 Offscreen renders of the tooltip in 4 rarities at 1x and a contact sheet in docs/research/data/ui-flutter-flashy
- [x] #3 Measured on the lab Mac: RSS effects on/off, idle CPU, power, frame time p50/p95, pause when unfocused
- [x] #4 Doc docs/research/flutter-flashy-slice-2026-12-10.md with the cost table
<!-- AC:END -->
