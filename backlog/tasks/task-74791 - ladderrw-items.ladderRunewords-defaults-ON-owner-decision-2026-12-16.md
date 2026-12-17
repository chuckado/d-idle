---
id: TASK-74791
title: 'ladderrw: items.ladderRunewords defaults ON (owner decision 2026-12-16)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-17T03:28:00Z'
labels:
  - bot
  - feature
  - lane-bot
milestone: m-19
dependencies: []
priority: medium
ordinal: 68941000
card: "ladderrw"
branch: agent/ladderrw
lane: next
verified: U
owns:
  - "internal/env/tuning_items.go"
  - "data/darklaunch/items.ladderRunewords.json"
  - "internal/plandata"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner decision 2026-12-16 (popup, relayed by the coordinator): items.ladderRunewords goes ON. Today the knob default is 0 (internal/env/tuning_items.go) while the app preset (apppreset.DIdleTuning) already sets 1 for d.idle.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 knob items.ladderRunewords default 1 (was 0), [dark-launch] tag removed from its description where it applies, data/darklaunch/items.ladderRunewords.json status enabled with note 'owner go 2026-12-16'; tools/ci/check.sh --hygiene-only green
- [ ] #2 what the knob changes in play is stated in the card result (which runewords get planned for which class, which code reads the knob: advisor ladder rows, plandata.LadderRunewords, effcfg --ladder-runewords) and a test on two builds (Sorceress and Paladin) proves the planned/advised set with the knob on; result says merged, not verified live; NOT queued before the 23:30 pin (changes play), queued with potpack
<!-- AC:END -->

## Result (WIP, blocked on one test outside owns)
result: knob default 1 (struct and table), darklaunch row status default-on, note 'owner go 2026-12-16'; merged, not verified live; not before the 23:30 pin.
What it changes (V: code read): readers are advisor (cmd/d2bot/funwire.go passes Ladder from the knob: Spirit, Insight advice rows for every class with a plandata row), plandata.LadderRunewords (paladin and sorceress: Spirit, Insight; unknown class errors) used by town Socket via data.DB.LadderRunewords (d2dbackend.go:276), Return screen rule line, and d2dConfig adds d2d --ladder-runewords whenever the knob is 1 (d2dbackend.go:193): now EVERY d2d start, not only the d.idle overlay (effcfg.AppArgv already used DIdleTuning=1). Off for vanilla needs an explicit 0.
Blocker: cmd/d2bot/playertuning_test.go TestDIdleTuningLadderRunewords expects 0 for the no-overlay and no-ladder cases (outside owns).
