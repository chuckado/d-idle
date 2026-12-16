---
id: TASK-74586
title: >-
  machorpath: machocheck resolves @rpath links through the binary's LC_RPATH and
  accepts them when the target is inside the bundle
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-16T01:43:00Z'
updated_date: '2026-12-16T02:19:00Z'
labels:
  - ops
  - bug
  - lane-ops
dependencies: []
priority: high
ordinal: 68843000
card: "machorpath"
no_milestone: "dry run 9 finding (run 49693877792), 0.1.10 UI in the downloads"
branch: agent/machorpath
lane: now
verified: U
owns:
  - "release/machocheck/main.go"
  - "release/machocheck/main_test.go"
exclusive: []
contracts: []
evidence: "go test -count=1 ./release/machocheck (TestRpath, 8 cases); GOOS=windows go vet ./release/machocheck; gofmt clean; offline only"
result: "merged-ready, not verified on the real Mac app (dry run 10 will show). machocheck resolves @rpath via the binary's LC_RPATH (@loader_path, @executable_path, absolute), accepts only a regular file inside the bundle root after symlink resolution; reasons: no LC_RPATH, not found, outside the bundle. @executable_path: the file's own dir for an executable, else Contents/MacOS of the nearest enclosing .app, else unresolved."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: dry run 9 job mac failed in 'Assemble, check and pack the macOS bundle': machocheck reports for bundle-mac/didle-0.1.9/bin/didle-ui.app/Contents/MacOS/didle_ui 16 links such as '@rpath/FlutterMacOS.framework/Versions/A/FlutterMacOS (not a system library, not inside the bundle)' (also Mpv, Mbedtls, Png16, Xml2, media_kit_video...). The frameworks are inside the app; Flutter apps link them via @rpath with LC_RPATH @executable_path/../Frameworks. release/machocheck/main.go checkFile only accepts imports that start with an allowed prefix, so it never resolves @rpath. Done when the boxes hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 release/machocheck/main.go resolves an @rpath/<x> import by trying each LC_RPATH of the binary (macho.Rpath loads; @executable_path/ and @loader_path/ expanded relative to the file, @rpath itself never expanded recursively) and accepts it only when the resolved file exists INSIDE the bundle root being checked (after symlink resolution, no path escaping the bundle); anything unresolved, outside the bundle, or with no LC_RPATH stays a problem with the old wording plus the reason
- [x] #2 tests in release/machocheck/main_test.go cover: app binary with @rpath to a framework present in the bundle (ok), missing framework file (problem), rpath pointing outside the bundle or via .. escape (problem), no LC_RPATH (problem), loader_path relative, a symlinked framework Versions/Current resolving inside; the existing 'rpath' negative case is kept but now means no resolvable rpath; go test -count=1 ./release/machocheck and GOOS=windows go vet ./release/machocheck pass
<!-- AC:END -->
