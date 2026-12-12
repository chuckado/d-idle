---
id: TASK-69110
title: 'uiextract: update extractor admits safe in-bundle symlinks (darwin)'
status: In Progress
assignee:
  - credit-runner
created_date: '2026-12-12T00:20:00Z'
labels:
  - bot
  - feature
dependencies: []
priority: high
ordinal: 68705000
card: "uiextract"
no_milestone: "owner decided Flutter 2026-12-10; native app UI week one, parallel to release work"
branch: agent/uiextract
lane: next
verified: U
partial: true
partial_reason: "AC4 needs the lab Mac (codesign on the extracted spike archive); not run, Linux tests only"
result: "Tar symlinks admitted only with Limits.AllowLinks (stageLimits sets it on darwin only), MaxLinks 256, SafeLinkTarget (relative, leading .. only, stays below root, resolves into a program item; shared with the cmd/didleapp install copy); zip and hard links refused; admit Lstat-walks the real tree against write-through. Tests green on Linux (go test -p 1 ./internal/didleupdate ./cmd/didleapp); NOT verified on macOS; AC4 (codesign --verify on the extracted spike) NOT run. A second-agent security review is REQUIRED before merge (signed-update path). effcfg --app --check still prints bfaf8094fdc6; the package is not among the ship digest roots as far as that check shows."
owns:
  - "internal/didleupdate/"
  - "cmd/didleapp/install.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Week-one card 3 of 10 (pack card 54412, section 3b of docs/research/flutter-decision-pack-2026-12-10.md). Go on the small box with -p 1; the codesign proof goes through tools/labmac.sh only. Mac work only through tools/labmac.sh on the lab Mac mini (load about 1.0 on 2026-12-11); GUI isolation: never on the owner's desktop, the worker host or the owner's Neo; capture only your own window. Plan: docs/research/flutter-app-week-one-plan-2026-12-11.md. The installed updater must be able to extract symlinks BEFORE the release that carries didle-ui.app, so this ships in an earlier release than the first UI-carrying update (inference, U).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 tar.TypeSymlink admitted only when Limits.AllowLinks is set (darwin stage path); relative targets that stay inside the wrapper and start in programItems; hard links, devices, Linux and Windows archives and zip stay refused
- [x] #2 tests TestExtractSafeFrameworkLinks, TestExtractWriteThroughLinkRefused, TestExtractLinkLoopAndCount and the hostile fixtures (absolute, .., write-through, loop, hard link) pass: go test ./internal/didleupdate ./cmd/didleapp -p 1
- [x] #3 one shared safeLinkTarget helper is used by extract.go and install.go; swap journal replay with link entries is tested
- [ ] #4 on the lab Mac the extracted spike archive passes 'codesign --verify --strict --deep --verbose=2' exit 0, or the failure cause is reported (the coordinator saw an extracted copy fail with 'nested code is modified or invalid')
- [x] #5 result says a second-agent security review is required before merge (signed-update path) and whether the package is inside the ship digest roots
<!-- AC:END -->
