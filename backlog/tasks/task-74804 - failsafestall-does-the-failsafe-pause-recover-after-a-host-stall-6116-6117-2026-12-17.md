---
id: TASK-74804
title: >-
  failsafestall: does the failsafe pause recover after a host stall (6116/6117
  2026-12-17)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-17T09:51:00Z'
updated_date: '2026-12-17T10:25:00Z'
labels:
  - bot
  - research
  - lane-bot
dependencies: []
priority: medium
ordinal: 68951000
card: "failsafestall"
no_milestone: "investigation of a stall seen on the 2026-12-17 drain"
branch: agent/failsafestall
lane: next
verified: U
result: "investigated, not verified live (read-only, no code change). 6116 and 6117 are the same scenario: Sorceress level run at clvl 12 with gold 1 to 8 (economy-stall invariant, 210 lines in 6116), no town portal scroll and no tome, standing in Tristram after the Cain rescue; travel to Black Marsh or Cave Level 1 has no walk and no portal (log: wp: no walk and no waypoint route, town: no town portal available), so the 72 s no-progress rung fires. 6118 and 6120 are Paladin Andariel seeds on another path and never reached it. The cause is bot-side (broke hero without a portal), not a host event (U: host system log not read; the d2d socket-gone lines are the normal Save and Exit leave). The 40 min pause recovers: pause time is virtual and the lockstep clock runs about 60x while paused, so 5, 10, 20 and 40 min ended after 5, 10, 20 and 45 s of wall time, and the ladder re-ran 4 times in 50 s; a load stall only slows it. Pause plus the 60 min campaign stall is not a trap: campaignStall resets its window while paused (stall.go: not active -> campaignAt = now). The VOID at 03:51 (6117) came from the economy trap, not from the pause: after the pauses the hero went on at gold under 60 (recovery: gold 57 < kit 500, cycle 13) and sat in Quest: fighting (Level up to 17) with no kill or xp gain for 60 virtual min. Proposed (needs its own card, play change, held): a broke-hero rule so a hero with no town portal and gold below the kit is not sent to a waypoint-only area, and the pause ladder should not re-run the same failing travel 4 times in 50 s."
evidence: "run dir night-2026-12-17 level.fresh-andariel-sorc-b-recert-6116 and 6117 out bot.log: failsafe ladder lines 00:46:48 (no route from Tristram), failsafe: paused backoff=300/600/1200/2400 with self pause ended by timeout 5, 10, 20, 45 s later, invariant economy-stall gold=1..8, campaign stalled 03:51:27 sinceProgress 1h0m0s; code internal/bot/stall.go, loop.go pauseBackoff and autoResumeIn"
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
- [x] #1 a short answer in the card result with the log evidence: why 6116 (8 lines) and 6117 (16 lines) logged 'Failsafe: no progress in state clearing for 72s ... paused itself, retrying in 40m' within the same minute (00:50:31-00:50:54 EST) while 6118 and 6120 never did, whether the 40 min pause recovers after a load or IO stall, and whether 40 min pause plus the 60 virtual min campaign-stall exit (internal/bot/stall.go) is a trap that turns a short host stall into a VOID run 3 h later; a proposed change only if the evidence shows a bot-side cause
<!-- AC:END -->
