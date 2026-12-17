---
id: TASK-9901
title: 'choiceui: item choice sheet, Live card and Journey entry in the player page'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-07T19:00:00Z'
updated_date: '2026-12-07T19:30:00Z'
labels:
  - bot
  - feature
  - unverified-live
  - lane-api
dependencies: []
priority: medium
ordinal: 951100
card: "choiceui"
no_milestone: "imbue and socket choice UI, card C3 of docs/design/imbue-socket-ui-2026-12-07.md"
branch: agent/choiceui
lane: next
verified: offline
owns:
  - "internal/watch/web/panels/quest-board/"
  - "internal/watch/web/panels/quest-strip/"
  - "internal/watch/web/panels/quest-list/"
  - "internal/watch/choiceui_test.go"
  - "internal/watch/testdata/choiceui/"
  - "internal/watch/assetbudget_test.go"
  - "docs/watch.md"
  - "docs/ui-design-system.md"
evidence: "go vet ./internal/watch ./internal/charsel; go test -p 1 -count=1 -run 'TestChoiceUIJS|TestChoiceModuleFollowsTheContract|TestQuestUIJS|TestAssetBudget' ./internal/watch: all PASS (TestChoiceUIJS runs testdata/choiceui/choice_ui.mjs against web/panels)"
result: "Offline-proven on main 2026-12-17 (api-verify-20261217d): all three criteria hold in code and stub-DOM tests. choice.js is the one place that posts choose with confirm:true (nonce); Decide later posts choose/skip; roles radiogroup/alertdialog, aria-modal, aria-live, Escape and Tab/Shift+Tab focus trap, default focus Back; the sheet is ctx.tileSheet; the ch-* controls carry min-block-size 44px in panel.css. Not seen in a real browser (rendering is source and stub-DOM only). Original result: Quest strip tile and quest board card show the waiting choice; typed refusals, stale list and queued pick have words. NOT done: done-state line (needs a board view field)."
exclusive: []
wireframe: n/a
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the player picks the item for the imbue, sockets and personalize rewards in the page (design docs/design/imbue-socket-ui-2026-12-07.md section 4). Done when: the Live tile and card, the Journey entry and the sheet with its confirm dialog call the C1 routes correctly and are accessible, tested offline.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Live tile and card, Journey entry, sheet with candidates, informational hint and Decide later: stub-DOM test
- [x] #2 choose is posted only after the dialog confirm, with nonce and confirm:true; Decide later posts skip; stale nonce, moved item and each typed refusal have words
- [x] #3 radiogroup, alertdialog with focus trap and Escape, live region, 44 px targets, shell tile sheet; contract test
<!-- AC:END -->

Verify sweep 2026-12-14: merged, live check still open (label unverified-live).
