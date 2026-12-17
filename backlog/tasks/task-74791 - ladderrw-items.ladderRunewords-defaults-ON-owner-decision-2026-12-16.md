---
id: TASK-74791
title: 'ladderrw: items.ladderRunewords defaults ON (owner decision 2026-12-16)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-17T03:28:00Z'
updated_date: '2026-12-17T04:56:00Z'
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
  - "cmd/d2bot/playertuning_test.go"
exclusive: []
contracts: []
result: "knob default 1 everywhere (all d2d starts), darklaunch row default-on (owner go 2026-12-16); merged, not verified live; earned runs after this merge differ from the 12-16 baseline"
evidence: "go test -p 1 env advisor effcfg plandata cmd/d2bot; tools/ci/check.sh --hygiene-only"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner decision 2026-12-16 (popup, relayed by the coordinator): items.ladderRunewords goes ON. Today the knob default is 0 (internal/env/tuning_items.go) while the app preset (apppreset.DIdleTuning) already sets 1 for d.idle.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 knob items.ladderRunewords default 1 (was 0), [dark-launch] tag removed from its description where it applies, data/darklaunch/items.ladderRunewords.json status enabled with note 'owner go 2026-12-16'; tools/ci/check.sh --hygiene-only green
- [x] #2 what the knob changes in play is stated in the card result (which runewords get planned for which class, which code reads the knob: advisor ladder rows, plandata.LadderRunewords, effcfg --ladder-runewords) and a test on two builds (Sorceress and Paladin) proves the planned/advised set with the knob on; result says merged, not verified live; NOT queued before the 23:30 pin (changes play), queued with potpack
<!-- AC:END -->

## Result
What it changes (V: code read): readers are advisor (cmd/d2bot/funwire.go passes Ladder from the knob: Spirit, Insight advice rows for every class with a plandata row), plandata.LadderRunewords (paladin and sorceress: Spirit, Insight; unknown class errors) used by town Socket via data.DB.LadderRunewords (d2dbackend.go:276), Return screen rule line, and d2dConfig adds d2d --ladder-runewords whenever the knob is 1 (d2dbackend.go:193): now EVERY d2d start, not only the d.idle overlay (effcfg.AppArgv already used DIdleTuning=1). Off for vanilla needs an explicit 0.
Owns widened (cmd/d2bot/playertuning_test.go, two want values 0 to 1), approved by the coordinator 2026-12-16. Owner decision: default 1 everywhere. Earned runs after this merge differ from the 12-16 baseline (the 23:30 pin predates the change). Measured-run guards that would need vanilla (0): none exist today for this knob (no D2BOT_RUN guard reads it); see the report list.
