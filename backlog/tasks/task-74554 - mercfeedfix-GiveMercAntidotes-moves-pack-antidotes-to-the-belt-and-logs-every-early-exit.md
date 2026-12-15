---
id: TASK-74554
title: >-
  mercfeedfix: GiveMercAntidotes moves pack antidotes to the belt and logs every
  early exit
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-15T14:42:00Z'
updated_date: '2026-12-15T22:41:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 68828000
card: "mercfeedfix"
no_milestone: "fix from docs/probes/andariel-merc-feed-2026-12.md"
branch: agent/stagefix2
lane: next
verified: U
evidence: "merged via queue #3339 (commit 78012ef, 2026-12-15); not verified live"
owns:
  - "internal/combat/mercfield.go"
  - "internal/combat/mercfield_test.go"
  - "internal/d2dcombat/rig.go"
  - "internal/d2dcombat/rig_test.go"
exclusive: []
contracts: []
result: "merged, NOT verified live: the belt put and the feed verb have never run in a real game. GiveMercAntidotes puts a pack antidote into a free belt box (BeltPut, wired on the d2dcombat Input), then feeds; every early exit logs. Build-specific: nothing; tests run Sorceress and Paladin."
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
