---
id: TASK-74708
title: >-
  skilltabpal: the Paladin skill tab 1 is named Combat Skills from a data
  override table (owner decision), no longer withheld
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-17T00:57:00Z'
updated_date: '2026-12-17T02:10:00Z'
labels:
  - bot
  - bug
  - lane-bot
milestone: m-19
dependencies: []
priority: medium
ordinal: 68930000
card: "skilltabpal"
branch: agent/skilltabpal
lane: next
verified: U
owns:
  - "internal/skilltree"
  - "docs/skilltrees.md"
  - "cmd/d2bot/skillswire_test.go"
  - "internal/watch/testdata/skills_paladin.json"
exclusive: []
contracts: []
result: "Paladin tab 1 = Combat Skills from one data row (tabOverrides, owner decision 2026-12-16); merged, not verified live (in-game wording U). Owns widened to cmd/d2bot/skillswire_test.go (one assertion), owns widened, approved by the coordinator 2026-12-16. Owns widened a 2nd time (internal/watch/testdata/skills_paladin.json, golden of the api lane, name field only), approved by the coordinator 2026-12-16."
evidence: "go test -p 1 ./internal/skilltree; go test -short ./cmd/d2bot ok (with the one-line d2bot pin patch in the report); tools/preflight-local.sh"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
OWNER DECISION 2026-12-16 (popup, relayed by the coordinator): the Paladin skill tab 1 is 'Combat Skills', tab 2 'Offensive Auras', tab 3 'Defensive Auras'. Evidence: docs/probes/skilltabsrc-2026-12-16.md (V for the table facts, the in-game wording U, no live capture, owner accepted that). Today tabWithheld in internal/skilltree/skilltree.go suppresses pal page 1 (card skilltabnames, TASK-74658). Data, not a literal in Go or Dart: tab names stay a data table keyed by class and page (AGENTS.md build flexibility: no class check in a function body). The api lane card skilltabpalapi follows (docs/watch-api.md sentence and a test pin); no ui change needed (Builds shows trees[].name, card uiskilltabs).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 skilltree.tabName returns the Paladin page 1 name 'Combat Skills' from ONE data row (class code pal, page 1, name, source) in an override table that replaces the tabWithheld suppression row (the name text lives only in that data row, not in a code branch or a class check; CheckTabs still errors on a row naming an unknown class or a page outside 1 to 3; no silent fallback); pages 2 and 3 of the Paladin and every other class keep reading their names from the tables; unit tests on two classes (the Paladin override and one other class unchanged); docs/skilltrees.md says the Paladin tab 1 name is the owner's decision 2026-12-16 (the in-game wording stays U: docs/probes/skilltabsrc-2026-12-16.md, no live capture) and removes the 'withheld' wording; ships ON by default (no dark knob)
<!-- AC:END -->
