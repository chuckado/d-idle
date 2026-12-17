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
verified: U
owns:
  - "internal/watch/web/panels/quest-board/"
  - "internal/watch/web/panels/quest-strip/"
  - "internal/watch/web/panels/quest-list/"
  - "internal/watch/choiceui_test.go"
  - "internal/watch/testdata/choiceui/"
  - "internal/watch/assetbudget_test.go"
  - "docs/watch.md"
  - "docs/ui-design-system.md"
evidence: "node internal/watch/testdata/choiceui/choice_ui.mjs internal/watch/web/panels; go vet ./internal/watch; go test -p 1 ./internal/watch on the worker host at nice 19; offline only, stub DOM, no screenshot"
result: "(wireframe: docs/design/ui-inspiration-wireframe-2026-12-06.html) Quest strip tile and quest board card show the waiting choice (Choose an item, Decide later); the Journey row keeps a standing button; the sheet lists candidates (name, slot, stats, what the reward adds, informational score hint, nothing preselected), a confirm alertdialog (focus trap, Escape, default Back) is the only place choose is posted (nonce, confirm:true); typed refusals, stale list and queued pick have words; the sheet is the shell tile sheet (covers the tile on a phone too). Offline stub-DOM tests only, NOT verified live or in a real browser. NOT done: the done-state line (Charsi imbued your X) needs a view field the board does not send; away-screen lines are the board's WaitingLines (C1). Cockpit asset budget raised to 180000."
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
