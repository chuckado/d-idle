---
id: TASK-74804
title: 'failsafestall: does the failsafe pause recover after a host stall (6116/6117 2026-12-17)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-17T09:51:00Z'
labels:
  - bot
  - research
  - lane-bot
dependencies: []
priority: medium
ordinal: 68951000
card: "failsafestall"
no_milestone: "investigation of a stall seen on the 2026-12-17 drain"
branch: agent/lab-cards-2026-12-17c
lane: next
verified: U
result: "card only: the work is not done yet (a worker the coordinator briefs for the doc; lane-bot for the investigation); filed by lane-lab from the 2026-12-17 earned drain, not verified live"
partial: true
partial_reason: "card filed by lane-lab; the box is open until the doc or the investigation answer exists"
owns:
  - "internal/bot/loop.go"
  - "internal/bot/stall.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Seen on the earned drain of 2026-12-17 (tip a3f2e9006, worker host, 5 slots then 4, the owner's d2-pg-nightly job sharing the host from about 00:20, load 21-34 at 00:00-00:28, 28-34 until about 00:30). Run dir ~/.cache/andyrecert/night-2026-12-17: level.fresh-andariel-sorc-b-recert-6116 and -6117 out/*.bot.log, grep 'Failsafe: no progress'; both ended VOID with 'campaign stalled, exiting for a restart: no progress for 60 virtual min' (6117 at 03:51, 6116 at about 04:00). Possible HOST EVENT (U): not two independent bot bugs; check the system log of the host at 00:50 if available. Investigation only: no code change unless the evidence shows a bot cause (then a separate card).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 a short answer in the card result with the log evidence: why 6116 (8 lines) and 6117 (16 lines) logged 'Failsafe: no progress in state clearing for 72s ... paused itself, retrying in 40m' within the same minute (00:50:31-00:50:54 EST) while 6118 and 6120 never did, whether the 40 min pause recovers after a load or IO stall, and whether 40 min pause plus the 60 virtual min campaign-stall exit (internal/bot/stall.go) is a trap that turns a short host stall into a VOID run 3 h later; a proposed change only if the evidence shows a bot-side cause
<!-- AC:END -->
