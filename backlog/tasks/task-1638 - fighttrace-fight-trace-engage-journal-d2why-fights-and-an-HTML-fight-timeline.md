---
id: TASK-1638
title: >-
  fighttrace: fight trace, engage journal, d2why -fights and an HTML fight
  timeline
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-04T18:34:00Z'
updated_date: '2026-12-04T22:07:00Z'
labels:
  - bot
  - feature
  - merged-not-verified
  - lane-bot
dependencies: []
priority: medium
ordinal: 737000
card: "fighttrace"
no_milestone: "follows the whymvp1 journal work"
branch: agent/fighttrace
lane: next
ship: on
evidence: journal lines ev=engage and ev=fight in the next canary log; d2why -fights reads them
verified: U
result: "Engage and fight journal lines in the fight loop (closed code set, rate limited, capped) plus bot-level preempted_by lines; d2why -fights (metrics, json, degraded mode) and -html (self-contained scrubbable timeline, -f rewrite, -clip note). Verified offline (unit tests with a Paladin and a Sorceress sim, golden report, headless render of the page); NOT verified live: no lab log has engage lines yet. First numbers from the older fight.tick lines: the Paladin attacks at least as often as the Sorceress, so the 'not aggressive' hypothesis is not supported by attack rate; see docs/probes/fight-trace-2026-12-04.md."
controls: "1 claim: tooling works offline, no claim about hero behaviour beyond the stated direction; 2 event: a fight with envelope lines; 3 entry: fresh-character loadout logs (loadout runs of the lab dir) for the numbers, sim fights for the tests; 4 gear: free (not read); 5 seeds: free (log reading, no seeds); 6 code: older bot builds wrote the logs read here, this branch writes the engage lines; 7 clock: free (read only); 8 judge: go test of internal/journal and internal/combat plus the golden report; 9 can fail: the thrash, idle and cap asserts were written against fixtures that contain them; 10 rule: a live run of each class with this build decides the Paladin question (checklist in the probe doc)"
owns:
  - "internal/combat/engagelog.go"
  - "internal/combat/engagelog_test.go"
  - "internal/combat/fight.go"
  - "internal/combat/castfirst.go"
  - "internal/combat/reach.go"
  - "internal/bot/journal.go"
  - "internal/bot/journal_test.go"
  - "internal/bot/explain.go"
  - "internal/journal/engage.go"
  - "internal/journal/fights.go"
  - "internal/journal/fightshtml.go"
  - "internal/journal/fights_test.go"
  - "internal/journal/reduce.go"
  - "internal/journal/testdata/fights.jsonl"
  - "internal/journal/testdata/fights_degraded.jsonl"
  - "internal/journal/testdata/fights.report.golden"
  - "cmd/d2why/main.go"
  - "cmd/d2bot/adapters.go"
  - "docs/journal.md"
  - "docs/probes/fight-trace-2026-12-04.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner use case: see why the Paladin is distracted mid-combat. Record then scrub, not a live flowchart.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 engage and fight journal lines in the fight loop and the bot, rate limited, tests for two heroes
- [x] #2 d2why -fights metrics, -json, degraded mode on older logs
- [x] #3 d2why -fights -html: self-contained scrubbable timeline, -f rewrite, -clip note
- [x] #4 measured on real lab logs, Paladin vs Sorceress, in the probe doc
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
