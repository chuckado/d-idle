---
id: TASK-2690
title: 'barbsmefin: Mac-lab paired Barbarian lever measurement for TASK-2472 (A/A pair, levers arm, probe note)'
status: In Progress
assignee:
  - live-agent
created_date: '2026-12-06T16:00:00Z'
labels:
  - bot
  - feature
dependencies: []
priority: medium
ordinal: 2690000
card: "barbsmefin"
no_milestone: "follows barbsme review"
branch: agent/barbsmefin
lane: next
verified: live
evidence: "merged via queue #2304 (commit 6528d93, 2026-12-06); verified live"
result: "Mac-lab rerun of the Barbarian lever cell (clvl 22, seeds 7400 to 7411): A/A 1 0 of 6 kills, A/A 2 2 of 10 (1 death), levers + tpTomeTarget 1 of 9 (0 deaths); chickens per attempt 2.5 / 1.7 / 1.7, crowd-retreat per attempt 0.8 / 2.0 / 4.0, writes after start 0 on every judged seed. Levers are inert on the outcome at this power and the crowd rule fires as designed; the arms ran on three hosts (Windows lab, M4, M1), so noise is larger than the A/A pair alone shows. Verified live on the Mac lab, CHEATED setup, mechanics only. Probe note updated; no code change."
owns:
  - "docs/probes/barbarian-levers-2026-12-06.md"
updated_date: '2026-12-15 20:38'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: finish criterion 3 of TASK-2472 (merged as #2294): the Windows-lab measurement was killed by the owner-activity watchdog. Done when: the A/A pair and the levers arm have a Mac-lab result in the probe note.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A/A pair read first (noise), then the levers arm: kills, chickens, deaths, Andariel life, writes after start 0
- [x] #2 Numbers written into docs/probes/barbarian-levers-2026-12-06.md
<!-- AC:END -->
