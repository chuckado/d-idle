---
id: TASK-1890
title: 'neoincident: Neo incident 2026-12-05, a surrounded Paladin that did not swing'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-05T18:00:00Z'
updated_date: '2026-12-05T18:00:00Z'
labels:
  - bot
  - research
dependencies: []
priority: high
ordinal: 740000
card: "neoincident"
no_milestone: "neo incident follow-up"
branch: agent/neoincident
lane: next
verified: offline
owns:
  - "docs/probes/neo-incident-2026-12-05.md"
  - "backlog/tasks/task-1891 - nestfight-no-fight-inside-a-retreat-walk.md"
  - "backlog/tasks/task-1892 - pinfirst-count-a-failed-retreat-at-once.md"
  - "backlog/tasks/task-1893 - stallwatch-scheduling-gap-and-nested-depth-lines.md"
  - "backlog/tasks/task-1894 - arrivalcrowd-return-portal-into-the-same-pack.md"
exclusive: []
contracts: []
evidence: "docs/probes/neo-incident-2026-12-05.md: d2bot.log lines 9296 to 9402 (seven fight.tick records within 0.3 s with sec 3 to 13 and ticks 0 = nested fights unwinding at the 15 s safety context), same signature at 23:03, 09:35, 10:00; Neo read-only pmset and ps"
result: "Cause (V from the log, S from the code): a crowd-retreat walk stuck against 8 monsters yields into Fighter.Clear, whose fight retreats again, six levels deep inside one 15 s safety action; attacks stay 0 until the context dies and the pins are set at the unwind. Not App Nap or starvation (no log gap, viewer fps normal). Main still has the nesting. Proposals: TASK-1891 to 1894 (To Do). No Mac change justified. Not reproduced offline or live yet."
controls: "read-only: logs copied from the laptop, ssh to the laptop read-only (pmset, ps, top), no run, no cheat"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner report 2026-12-05 12:30, hero sat against a wall surrounded and did not attack. Done when: timeline, cause with tags, what main does differently, proposed cards.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Timeline and cause with V/S/I/U tags in docs/probes/neo-incident-2026-12-05.md
- [x] #2 Verdict on App Nap, power assertion and QoS with read-only Neo evidence
- [x] #3 Proposed cards TASK-1891 to 1894 written (To Do, not pulled)
<!-- AC:END -->
