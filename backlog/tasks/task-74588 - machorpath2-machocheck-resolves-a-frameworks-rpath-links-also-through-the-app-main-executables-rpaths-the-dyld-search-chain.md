---
id: TASK-74588
title: >-
  machorpath2: machocheck resolves a framework's @rpath links also through the
  app main executable's rpaths (the dyld search chain)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-16T02:52:00Z'
updated_date: '2026-12-16T03:22:00Z'
labels:
  - ops
  - bug
  - lane-ops
dependencies: []
priority: high
ordinal: 68845000
card: "machorpath2"
no_milestone: "dry run 11 finding (run 49703364779), 0.1.10 UI in the downloads"
branch: agent/machorpath2
lane: now
verified: U
result: "resolveRpath also tries the LC_RPATH entries of the enclosing app main executable(s), cached per app; synthetic-bundle tests pass; not verified on the real Mac app (dry run 12 will show)"
evidence: "go test -count=1 ./release/machocheck; GOOS=windows go vet; not verified on the real Mac app"
owns:
  - "release/machocheck/main.go"
  - "release/machocheck/main_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: dry run 11 job mac: with machorpath (#3367) and machofat (#3368) the app binary and the architecture checks pass, but ~30 inter-framework imports fail, e.g. Frameworks/Avformat.framework/Versions/A/Avformat links @rpath/Swresample.framework/Versions/A/Swresample (not found: 'no LC_RPATH'), Avcodec -> Avutil, Ass -> Freetype, Freetype -> Png16, Mbedtls -> Mbedx509 ('not found through any LC_RPATH'). dyld resolves @rpath for a dependent image through the image's own LC_RPATH entries AND those of the images that loaded it, up to the main executable (Contents/MacOS/<exe>, LC_RPATH @executable_path/../Frameworks), so these resolve at runtime; release/machocheck/main.go resolveRpath only tries the file's own rpaths. Done when the boxes hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 release/machocheck/main.go: for a binary inside an *.app bundle, resolveRpath also tries the LC_RPATH entries of the app's main executable (read the Mach-O files in Contents/MacOS of the nearest enclosing .app: the one executable; if several, all of them), expanding @executable_path as that Contents/MacOS directory and @loader_path relative to the MAIN EXECUTABLE for those entries; the target still must be a regular file inside the bundle root after symlink resolution; no main executable or no rpath there: still a problem with the reason; the file's own rpaths are tried first
- [x] #2 tests in release/machocheck/main_test.go: framework without LC_RPATH importing a sibling framework present in the bundle with the app executable carrying @executable_path/../Frameworks (ok); same with the sibling missing (problem); the main executable's rpath resolving outside the bundle (problem); a framework NOT inside an app (a bare tree) keeps the old behaviour (problem 'no LC_RPATH'); the framework's own failing rpath plus a working main-executable rpath (ok); existing tests incl. machorpath's TestRpath and machofat's TestFat still pass; go test -count=1 ./release/machocheck and GOOS=windows go vet ./release/machocheck pass
<!-- AC:END -->
