---
id: TASK-1702
title: 'doorsverb: consume the fork debug doors verb, reply limit for big levels'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-04T21:00:00Z'
updated_date: '2026-12-04T22:00:00Z'
labels:
  - bot
  - probe
  - unverified-live
dependencies: []
priority: high
ordinal: 738000
card: "doorsverb"
no_milestone: "follows the navbot card"
branch: agent/doorsverb
lane: next
verified: live
result: "Fork verb debug doors (private branch didle/navtruth-20261204, private remote only): doors of the level and its neighbours with owner, footprint, mode, room up, pairing; tests/doors_d2d.py green. Live (Cathedral seed 238, near (14.2,32.5)): the Inner Cloister's door (class 25, 9x1, owner 32, npc 0 once its room is up, mode NU) cannot be opened from the Cathedral: a walk stops at y 33.7, a click leaves it NU, the door is in the owner's object list only; from the Inner Cloister cmd interact opens it (ON). Bot: d2dctl.Doors, MaxReplyLine 1 MiB (the 64 KiB limit is for requests), d2dworld takes the neighbour's doors, stamps the exact footprint, sets FarSideDoor; nav ends ExitTo with door_far_side when no gate is usable. Walk Cathedral to Inner Cloister over 23 seeds (SETUP placement, hero life cheat before the start, not the Proving Ground runner): see the probe doc."
evidence: "go test -p 1 ./internal/d2dctl ./internal/d2dworld ./internal/nav ./internal/d2map ./internal/gclock; tests/doors_d2d.py on the lab engine; d2dwalk -route 32 -layoutread -setup 'debug goto 33;debug warp 14.2 32.0' -life 3000 on 23 seeds, new engine vs older engine, one hero per run; docs/probes/doors-verb-2026-12-04.md"
controls: "claim: the engine names the neighbour's shut door and the bot ends ExitTo(32) from the Cathedral with the typed door_far_side cause; exploratory, SETUP-labelled (hero placed by debug goto and warp, life raised before the start), no gate; event: ExitTo ends with an error or the level changes; hero: throwaway lab Paladin from d2d --start-class 3, clvl 30 and life 3000 set before the start (CHEATED/IMPOSSIBLE stats, mechanics only), no clone, no kit; seeds: 204 207 216 223 224 228 230..243 245 246 247 (23 of the navbot sweep seeds, same map each); engine: after = fork didle/navtruth-20261204 3ec202873 (built on the worker host), before = lab d2d rebase-20261130-d7e6d776, bot commit of this branch, same binary of d2dwalk; host: worker host nice 19, load about 40, virtual time per leg capped at 120 s, wall time recorded only; judge: d2dwalk leg result (not the Proving Ground runner, not run); can fail: the before arm fails untyped after 106 to 126 s virtual and the nav test TestExitToFarSideDoorFromTheVerbWithoutAGate fails with the check removed; decision rule: none (exploratory), the owner reads the table"
owns:
  - "backlog/tasks/task-1702 - doorsverb-consume-the-fork-debug-doors-verb-MaxLine-for-big-levels.md"
  - "docs/probes/doors-verb-2026-12-04.md"
  - "docs/probes/test-characters.md"
  - "internal/d2dctl/doors.go"
  - "internal/d2dctl/doors_test.go"
  - "internal/d2dctl/client.go"
  - "internal/d2dctl/client_test.go"
  - "internal/d2dctl/levelmonsters_test.go"
  - "internal/d2dctl/fake/fake.go"
  - "internal/d2dctl/testdata/doors"
  - "internal/d2dworld/doorsverb.go"
  - "internal/d2dworld/doorsverb_test.go"
  - "internal/d2dworld/world.go"
  - "internal/d2map/static.go"
  - "internal/d2map/tracker.go"
  - "internal/nav/exit.go"
  - "internal/nav/farside_test.go"
  - "cmd/doorsprobe/main.go"
  - "cmd/d2dwalk/main.go"
exclusive:
  - "d2d-lab-binary"
  - "fork-branch:didle/navtruth-20261204"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the review and the navbot measurement found that the real gap in the bot's nav inference is the door and object state over time, and that a neighbour's door is in the neighbour's object list, so the bot cannot see it. The owner approved ONE narrow fork verb (2026-12-04). Done when: the verb exists on the private fork branch, the open engine question is answered live, the bot consumes the verb with the old inference as the fallback, and the 64 KiB reply limit no longer drops the door presets.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Fork verb debug doors on didle/navtruth-20261204, pushed to the private remote only, with tests/doors_d2d.py
- [x] #2 Live answer: can the hero open the Inner Cloister's door from the Cathedral (verb output before and after)
- [x] #3 d2dctl reply limit raised so debug levelmonsters on a big level is not dropped (test fails first on a 100 KiB reply)
- [x] #4 d2dworld takes neighbour doors with owner and mode, exact footprint stamp, fallback kept (tests on recorded Cathedral replies, two seeds)
- [x] #5 nav: ExitTo ends with door_far_side when no gate is usable and the engine names the neighbour's shut door (test fails first)
- [x] #6 Verify: Cathedral to Inner Cloister walk, before and after, 23 seeds
<!-- AC:END -->

Verify sweep 2026-12-14: merged, live check still open (label unverified-live).
