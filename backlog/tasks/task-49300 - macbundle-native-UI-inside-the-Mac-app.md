---
id: TASK-49300
title: 'macbundle: native UI inside the Mac app'
status: Done
assignee:
  - live-agent
created_date: '2026-12-11T01:00:00Z'
updated_date: '2026-12-11T01:00:00Z'
labels:
  - research
  - docs
dependencies: []
priority: medium
ordinal: 4930000
card: "macbundle"
no_milestone: "one-off research for the native UI toolkit decision (2026-12-10): how a UI binary enters the signed Mac app"
branch: agent/macbundle
lane: next
verified: U
owns:
  - "docs/research/native-ui-mac-bundle-2026-12-10.md"
exclusive: []
contracts: []
evidence: "read of tools/macapp.sh, tools/macsign.sh, release/macos, cmd/didleapp, cmd/didlebundle, internal/didleupdate and the three bake-off docs; no Mac or game used"
result: "Doc on the current .app layout and signing, what each toolkit (Flutter, Slint, Gio) changes in bundle, signing, update, size and handoff, the Swift helper change, no-GUI tests and the Mac window gap, and a milestone plan. Findings: manifest covers whole archives so a new binary needs no manifest change; the update extractor refuses symlinks (hurts Flutter frameworks); the BUILD stamp ignores a UI-only change. Read-only research, nothing run on a Mac."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Research doc: embedding the winning native UI in the 0.1.6 Mac app.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria

<!-- AC:BEGIN -->
- [x] #1 Current layout, signing and launch chain described with file:line
- [x] #2 Per-toolkit bundle, signing, update, size and handoff effects
- [x] #3 Test options without a GUI, the Mac window gap, and a milestone plan with effort
<!-- AC:END -->
