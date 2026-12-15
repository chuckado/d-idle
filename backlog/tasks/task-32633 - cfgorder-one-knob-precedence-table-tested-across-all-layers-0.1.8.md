---
id: TASK-32633
title: 'cfgorder: one knob precedence table, tested across all layers (0.1.8)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-10T17:26:00Z'
updated_date: '2026-12-10T19:30:00Z'
labels:
  - bot
  - chore
  - merged-not-verified
milestone: m-21
dependencies:
  - TASK-32632
priority: medium
ordinal: 31013000
card: "cfgorder"
branch: agent/cfgorder2
lane: next
ship: on
evidence: go test ./internal/bot -run TunerOrder passes; effcfg hash of --app, --lab and every scenario row equal before and after
verified: U
owns:
  - "cmd/d2bot/mergesites_test.go"
  - "internal/bot/tuner_order_test.go"
  - "internal/effcfg/"
  - "docs/knobs.md"
  - "docs/process/effective-config.md"
  - "cmd/d2bot/ladder.go"
  - "cmd/d2bot/effcfg_bind_test.go"
  - "cmd/d2bot/automation.go"
  - "cmd/d2bot/automation_test.go"
  - "cmd/d2bot/automation_dash_test.go"
  - "cmd/d2bot/d2dbackend.go"
  - "internal/bot/tuner.go"
  - "internal/automation/order_test.go"
exclusive: []
contracts: []
result: "Done. Tested order (internal/bot/tuner_order_test.go), docs/knobs.md section 1, effective-config Limits and the ladder.go comment state it; dashboard edit now beats an earned automation (owner decision 2026-12-10, intended behaviour change). AC2: docs/process/effective-config.md has the table effcfg versus the bot per way of getting a config; cmd/d2bot TestMergeSitesAgree feeds the same inputs to effcfg and the real d2bot path (withPlayerTuning, withGearPolicy, BuildTuning, NewTuner on a saved file) for app, lab, scenario row, env knobs, config file and saved tuning. It found ONE disagreement: effcfg applied row and D2SCEN_KNOBS before --config (config beat the row); the bot has the row knobs as saved tuning.json over the config file. Fixed in internal/effcfg (dump only; bot untouched); hashes of --app (bfaf8094fdc6), --lab and every scenario row without --config equal before and after. Not verified live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the tuner replaced the app preset twice; tunefix fixed and tested that, but the order is still written wrong in three places and implemented in three (withPlayerTuning, Tuner.build, effcfg applyLayers). Scope: docs/research/config-scope-2026-12-10.md section 2 item 3. Tests and text first; merge the three sites into one only if the table test shows they disagree. Done when the boxes hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 one table test builds a tuning through the real NewTuner path for every adjacent pair of the layers (code default, handicap profile, mode overlay, player preset, d.idle preset, config file, saved tuning.json per instance and per character, post hooks: ladder flag and earned automations) and asserts the later layer wins and Value names the source
- [x] #2 for --app, --lab and every scenario row the knob table effcfg prints equals the tuning the bot builds; profile and mode overlay are modelled or reported as a warning the test asserts
- [x] #3 docs/knobs.md section 1, docs/process/effective-config.md Limits and the comment at cmd/d2bot/ladder.go:646 state the tested order; a marker block makes the test fail when doc and table drift
- [x] #4 the automation-versus-dashboard order (an earned automation's knob overwrites a saved dashboard edit, a config-file key beats it) is tested as it is today and the owner question is in the result; no order changes without the owner's line
- [x] #5 (revised 2026-12-10, owner decision) the only intended behaviour change is dashboard beats earned automation; the config hash of --app, --lab and all 455 scenario rows is equal before and after the effcfg order fix (app bfaf8094fdc6)
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
