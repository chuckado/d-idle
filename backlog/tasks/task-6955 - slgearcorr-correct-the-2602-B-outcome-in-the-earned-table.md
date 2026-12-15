---
id: TASK-6955
title: 'slgearcorr: correct the seed 2602 arm B outcome in the earned table'
status: Done
assignee:
  - live-agent
created_date: '2026-12-07T08:30:00Z'
updated_date: '2026-12-07T13:13:00Z'
labels:
  - bot
  - chore
dependencies: []
priority: medium
ordinal: 737100
card: "slgearcorr"
no_milestone: "owner experiment 2026-12-06"
branch: agent/slgearfix
lane: next
verified: U
owns:
  - "docs/probes/slgear-earned-2026-12-07.md"
evidence: "bot log of job 20261207-030925-3a3cf4-064b9a: boss run Andariel killed:true loot:6 at 03:40:59 EST (coordinator reading)"
result: "Seed 2602 arm B is a KILL (the job was cancelled later at about game minute 1344 and shows VOID); arm B is now 5 kills in 5 runs, arm A 3 kills and one no-kill (2602 at the 4000 minute cap, tapper give-up, fixed). Not verified by me: the kill line itself (taken from the coordinator's reading), worn gear and chickens of that run."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the first table called 2602 B a no-result VOID; the log shows the kill. Done when: the doc counts it as a kill with the cause of the VOID status.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 the 2602 B row and the counts in the doc are corrected
<!-- AC:END -->
