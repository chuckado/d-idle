---
id: TASK-2043
title: >-
  tracekinds: log analyzers for potions wasted, boss not attacked, attacks
  hitting nothing, loot left, phase cause
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-05T18:30:00Z'
updated_date: '2026-12-05T21:33:00Z'
labels:
  - ops
  - feature
  - merged-not-verified
  - lane-bot
dependencies: []
priority: medium
ordinal: 802043
card: "tracekinds"
no_milestone: "prior art follow-up from priorartother; the coordinator picks the milestone"
branch: agent/tracedetect
lane: next
verified: U
evidence: "go test -p 1 ./internal/tracedetect ./cmd/d2why; d2why -detect over 26 Sorceress runs and the Neo Paladin run log (read-only, offline)"
result: "d2why -detect (internal/tracedetect, Go, replaces the planned Python script): 7 detectors with a verdict line each, phase table, -json, exit 0. Over the Neo Paladin log: nested 4, pinned 5 (65 s), loot left 8, a 36240 s stay in Returning to town; over 26 Sorceress runs: nested 36 episodes (depth up to 90), pinned 49 records (6377 s), casts with no effect 61. Findings and cards 2240 to 2243 in docs/probes/trace-detectors-2026-12-05.md. Not verified: boss_not_attacked on a real log (no boss in the logs read), mana potion waste. No bot log line was added."
owns:
  - "internal/tracedetect/"
  - "cmd/d2why/"
  - "docs/probes/trace-detectors-2026-12-05.md"
  - "backlog/tasks/task-224*"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the jcageman Trace tool names detectors that find waste in recorded games (prior art doc 3.6); combat review gap G6 says our fights are not measurable. Done when: a stdlib script reads d2bot.log and reports potions wasted (healing under 1.5 s apart, mana under 5 s, at full life or mana), boss alive within 30 with no attack for 8 s, attack rounds with no hit, loot dropped and never picked up, and time per phase with a cause line for the slowest games. Ideas only, no code from the GPL tool.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Detectors with one positive and one clean golden excerpt each
- [x] #2 Report over one real log, numbers pasted in the result
- [x] #3 No private hostnames or home paths in output
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
