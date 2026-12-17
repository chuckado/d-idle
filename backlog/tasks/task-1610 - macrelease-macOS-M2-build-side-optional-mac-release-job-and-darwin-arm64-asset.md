---
id: TASK-1610
title: 'macrelease: macOS M2 build side, optional mac release job and darwin-arm64 asset'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-04T04:28:00Z'
labels:
  - ops
  - feature
  - merged-not-verified
  - lane-ship
dependencies: []
priority: medium
ordinal: 731000
card: "macrelease"
no_milestone: "follows m-8 macos work"
branch: agent/macrelease
lane: next
verified: offline
owns:
  - ".github/workflows/didle-release.yml"
  - "release/fork-pins.json"
  - "release/README.md"
  - "release/machocheck/main.go"
  - "release/machocheck/main_test.go"
  - "internal/didleupdate/manifest.go"
  - "internal/didleupdate/darwin_test.go"
  - "cmd/didlepack/pack.go"
  - "cmd/didlepack/main.go"
  - "cmd/didlepack/pack_test.go"
  - "docs/research/macos-release-2026-12-03.md"
  - "docs/self-update-didle.md"
exclusive: []
contracts: []
result: "Optional mac job (macos-15) in didle-release.yml builds, ad-hoc signs and packs didle-<ver>-darwin-arm64.tar.gz from the fork's macOS run 47254441117; build adds it to the manifest (darwin/arm64) and SHA256SUMS, draft uploads 7 files; OFF unless DIDLE_MAC_ENABLED or the mac input. updater, didlepack --os darwin and release/machocheck tested offline. The workflow has never run and nothing ran on a Mac (not verified live). Older clients cannot parse a manifest with a darwin asset: read docs/research/macos-release-2026-12-03.md section 3 before flipping the switch."
evidence: "go test -p 1 ./internal/didleupdate ./cmd/didlepack ./release/machocheck; machocheck on GOOS=darwin GOARCH=arm64 cross-builds; YAML parse and bash -n of all run blocks"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: milestone M2 of the macOS plan (build side): the release line can produce a macOS arm64 bundle without publishing anything. Done when: the mac job exists, is off by default, and the updater selects darwin/arm64.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 mac job builds darwin-arm64 tar.gz, off by default
- [x] #2 updater picks darwin/arm64 (offline fixtures)
- [x] #3 machocheck and didlepack darwin tests pass
- [x] #4 docs: notarization slot and compatibility hazard
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
