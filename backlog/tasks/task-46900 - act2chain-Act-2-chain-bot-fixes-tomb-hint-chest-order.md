---
id: TASK-46900
title: 'act2chain: Act 2 chain bot fixes (tomb hint, chest look-then-click)'
status: In Progress
assignee:
  - live-agent
created_date: '2026-12-10T12:00:00Z'
updated_date: '2026-12-10T12:00:00Z'
labels:
  - bot
  - bot-fix
milestone: m-14
dependencies: []
priority: medium
ordinal: 469000
card: "act2chain"
partial: true
partial_reason: "B1 journal portal is S only in decomp79; spec in result, needs a live look"
branch: "agent/w-act2chain"
owns:
  - "cmd/d2bot/tombscan.go"
  - "cmd/d2bot/tombscan_test.go"
  - "cmd/d2bot/objects.go"
  - "internal/task/act2.go"
  - "internal/task/openandtake_test.go"
exclusive: []
contracts: []
result: "B2 done: findTrueTomb takes a hint (objectAdapter.tombHint, d2.StaffTombLevel when the reader offers it) and enters that tomb first, the old 66..72 order behind it; unreadable hint = old scan. Test TestFindTrueTombStartsAtTheHintedTomb fails at runtime on the old order (explored tomb 66). B3 done: openAndTake picks up first, clicks only on KindNotFound, same text as agent/w-act3chain 48179c6c4 (openandtake_test.go identical, fails at runtime on click-first: clicked the opened chest again). B1 NOT done, spec: after the journal step add an Optional StepInteract on a class-60 portal (objLeave, objSpecs row like Tristram portal) in ArcaneSanctuary that must land in CanyonOfMagi (46); decomp79 gives the rule only as S (FUN_0059af50 string 396 makes the object-60 portal) with no V spot or timing for the portal relative to the journal, so it needs a live look first (drill U3). Not run live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

decomp79 (docs/research/decomp79-act2-chain-2026-12-10.md) bot risks B2 and B3; B1 specified only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Tomb scan starts at the hinted tomb, falls back to the old scan
- [x] #2 openAndTake looks before it clicks
- [ ] #3 Canyon journal portal step (spec only: needs a live look at the portal)
<!-- AC:END -->
