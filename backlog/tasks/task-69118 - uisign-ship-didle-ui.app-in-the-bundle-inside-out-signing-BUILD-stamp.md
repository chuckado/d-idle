---
id: TASK-69118
title: 'uisign: ship didle-ui.app in the bundle, inside-out signing, BUILD stamp'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-12T00:22:00Z'
updated_date: '2026-12-15T21:13:00Z'
labels:
  - ops
  - feature
dependencies:
  - TASK-69110
  - TASK-69108
priority: medium
ordinal: 68712000
card: "uisign"
no_milestone: "owner decided Flutter 2026-12-10; native app UI week one, parallel to release work"
branch: agent/uisign
lane: next
verified: U
evidence: "merged via queue #3050 (commit 5a2a351, 2026-12-12); not verified live"
owns:
  - "tools/macapp.sh"
  - "tools/macsign.sh"
  - "cmd/didlepack/"
  - "docs/ui-build.md"
exclusive: []
contracts: []
result: "uisign: didlepack --ui-dir (tar keeps checked in-bundle symlinks), macsign --stamp-ui/--app/--verify-app (inside-out, ad hoc), optional macapp --ui-app/--build-ui (off by default, default plan unchanged, config hash bfaf8094fdc6 unchanged). Verified on the lab Mac mini: stamped+signed Flutter app packs, extracts through the card-3 extractor, codesign --strict --deep exits 0, a touched file fails; UI-only change changes BUILD (Go test with fakes). NOT verified: notarisation, Gatekeeper, launch, owner update drill. Owner notarisation commands in docs/ui-build.md."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Week-one card 10 of 10. Collides with release work in tools/macapp.sh and cmd/didlebundle: the coordinator sequences merges. Mac work only through tools/labmac.sh on the lab Mac mini (load about 1.0 on 2026-12-11); GUI isolation: never on the owner's desktop, the worker host or the owner's Neo; capture only your own window. Plan: docs/research/flutter-app-week-one-plan-2026-12-11.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 didlepack --ui-dir packs the app tree and keeps symlink entries; extract through the card-3 extractor then codesign --verify --strict --deep exits 0 on the lab Mac; a deliberately touched file makes it fail
- [x] #2 signing runs inside-out (frameworks, App.framework, FlutterMacOS.framework, then the app); a UI-only change at an equal VERSION changes the BUILD stamp (test)
- [x] #3 notarization stays the owner's click: result lists exactly what the owner must run
<!-- AC:END -->
