---
id: TASK-1752
title: 'langedit: apply the language audit edits (safe first, then the answer-route family)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-04T19:00:00Z'
updated_date: '2026-12-04T19:00:00Z'
labels:
  - docs
  - chore
  - merged-not-verified
dependencies: []
priority: medium
ordinal: 736000
card: "langedit"
no_milestone: "owner request 2026-12-04, applies the langaudit card"
branch: agent/langedit
lane: next
verified: offline
owns:
  - "README.md"
  - "data/onboarding/en.json"
  - "docs/START-HERE.md"
  - "docs/releases/0.1.4.md"
  - "docs/releases/next-draft.md"
  - "docs/standalone-quickstart.md"
  - "docs/standalone-windows.md"
  - "internal/watch/cardtext.go"
  - "internal/watch/gearjs_test.go"
  - "internal/watch/pactui.go"
  - "internal/watch/policysheet.go"
  - "internal/watch/returnscreen.go"
  - "internal/watch/testdata/onboarding_dom.txt"
  - "internal/watch/testdata/vault_tabs_off.golden.json"
  - "internal/watch/vaultapi.go"
  - "internal/watch/vaultapi_tabs.go"
  - "internal/watch/web/characters.json"
  - "internal/watch/web/gear.js"
  - "internal/watch/web/layoutedit.js"
  - "internal/watch/web/loadout.js"
  - "internal/watch/web/loadoutpanels.js"
  - "internal/watch/web/points.js"
  - "internal/watch/web/settings.js"
  - "internal/watch/web/shell.js"
  - "internal/watch/web/update.js"
  - "internal/watch/web/vault.json"
  - "web/setup.js"
evidence: "go test -p 1 of internal/watch, cmd/didleapp, cmd/didlebundle, internal/didleupdate and the other packages whose strings changed; grep -rn of every old string over tests, testdata, data and web files (offline)"
result: "Commit 1: safe edits and the Windows status fix (player guide cites the 0.1.4 soak, hands-on checks pending). Commit 2: the answer-route wording in 11 UI files now says d.idle did not answer, reload the page; Nothing was changed dropped from characters.json messages where no change ran; welcome card and player guide opener reworded; gearjs_test and onboarding_dom.txt updated. go test -p 1 passes for internal/watch, internal/setup, internal/didleupdate, cmd/didleapp, cmd/didlebundle, cmd/d2dview. Not looked at in a browser."
controls: "free: wording only, no knob, run or measurement is compared (docs/process/variable-control.md does not apply)"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the owner approved the edits of docs/research/language-audit-2026-12-04.md. Done when: commit 1 (safe edits and the Windows status fix) and commit 2 (answer-route family, repeated closers, welcome card) are on the branch with every matching test and golden updated.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Safe edits and the Windows status fix applied
- [x] #2 Risky string families reworded with every test and golden updated
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
