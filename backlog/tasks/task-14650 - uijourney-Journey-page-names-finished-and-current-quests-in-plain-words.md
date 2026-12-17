---
id: TASK-14650
title: 'uijourney: the Journey page names finished and current quests in plain words'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-07T18:00:00Z'
updated_date: '2026-12-07T18:30:00Z'
labels:
  - watch
  - feature
  - merged-not-verified
  - lane-api
dependencies: []
priority: medium
ordinal: 748000
card: "uijourney"
wireframe: n/a
no_milestone: "card 5 of the wireframe build order (docs/research/ui-audit-2026-12-07.md, finding 12)"
branch: agent/uijourney
lane: next
verified: U
owns:
  - "internal/watch/web/panels/journey/**"
  - "internal/watch/web/panels/quest-list/**"
  - "internal/watch/web/panels/quest-board/panel.js"
  - "internal/watch/web/panels/quest-board/panel.css"
  - "internal/watch/web/panels/quest-board/panel.json"
  - "internal/watch/testdata/questui/quest_ui.mjs"
  - "internal/watch/questui_test.go"
  - "internal/watch/assetbudget_test.go"
  - "tools/uishots/**"
  - "tools/uishots.sh"
evidence: "go vet ./internal/watch ./tools/uishots; go test -p 1 -count=1 ./tools/uishots: ok; go test -p 1 -count=1 -run 'TestQuestUIJS|TestChoiceUIJS|TestAssetBudget|TestQuestPanels' ./internal/watch: PASS; uishots --fit not run (needs a browser)"
result: "Offline-proven part (2026-12-17): journey/panel.js is the body of quest-list and quest-board (mountJourney import; Finished, Still ahead as a count); TestQuestUIJS (quest_ui.mjs), TestChoiceUIJS, TestAssetBudget (watch.html ceiling 184000 with reason), go vet and go test of internal/watch and tools/uishots pass. Still needs (AC2): rendered page check, 'tools/uishots.sh --fit --only journey*' on the worker host at 390x844 and 1280x800 (10 pages ok, journeydefect-small must fail)."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: docs/research/ui-audit-2026-12-07.md finding 12 (quests live in two places, no page that tells the run's story) and decision 3 of docs/design/ui-inspiration-decisions-2026-12-06.md (the Journey names finished and current quests only; the rest are empty boxes with a count). Done when: the quest-list tab and the quest-board drawer show one Journey page (the act, the current quest and why it runs, waits or is parked and what wakes it, finished quests by name with their reward in words, a count of the rest, a standing Choose button that survives Decide later), with no question text, controls of 44 px and the shared header; choice.js is unchanged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 panels/journey (model and mount) is the body of quest-list and quest-board; unreached quests are never named
- [ ] #2 tools/uishots.sh --fit journey* passes at 390 px (Quests tab) and 1280 px (drawer): header, Now, Finished, Still ahead, 44 px, no question; the j-small defect fails
- [x] #3 node quest_ui.mjs and choice_ui.mjs, go vet and go test for internal/watch and tools/uishots pass; asset budget raised only with the recorded reason
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
