---
id: TASK-74554
title: 'mercfeedfix: GiveMercAntidotes moves pack antidotes to the belt and logs every early exit'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-15T14:42:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 68828000
card: "mercfeedfix"
no_milestone: "fix from docs/probes/andariel-merc-feed-2026-12.md"
branch: agent/stagefix
lane: next
verified: U
owns:
  - "internal/combat/mercfield.go"
  - "internal/combat/mercfield_test.go"
  - "internal/d2dcombat/rig.go"
  - "internal/d2dcombat/rig_test.go"
exclusive: []
contracts: []
result: "merged, not verified live (the feed verb and the belt put have never run live). GiveMercAntidotes puts a pack antidote into a free belt box when the input offers BeltPut(id uint32, box int), then feeds; every early exit logs. NEEDS WIRING (patch in the report): the d2d fighter input (d2dinput.Controller) has no BeltPut, so on d2d the log says input has no belt put until it is added. Build-specific: nothing; tests run Sorceress and Paladin."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: docs/probes/andariel-merc-feed-2026-12.md (merged): all 15 feed attempts exited before the feed verb because the antidotes sit in the pack, not the belt. Done when the boxes hold. If it needs cmd/d2bot/bossstage.go (the feed default), that file is owned by stageportalfix on the same branch.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 GiveMercAntidotes moves a pack antidote to a belt column (BeltPut) before feeding and logs a line for each early exit; tests: belt column present, pack-only antidote, no antidote, no semantic input; two builds (Sorceress and Paladin)
- [x] #2 go test -count=1 -short -p 1 passes for ./internal/combat/... and ./cmd/d2bot; result says merged, not verified live (the feed verb has never run live)
<!-- AC:END -->
