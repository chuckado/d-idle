---
id: TASK-74587
title: >-
  machofat: machocheck accepts a universal container whose only slice is arm64
  and checks that slice
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-16T02:17:00Z'
updated_date: '2026-12-16T02:41:00Z'
labels:
  - ops
  - bug
  - lane-ops
dependencies: []
priority: high
ordinal: 68844000
card: "machofat"
no_milestone: "dry run 10 finding (run 49698942330), 0.1.10 UI in the downloads"
branch: agent/machofat
lane: now
verified: U
owns:
  - "release/machocheck/main.go"
  - "release/machocheck/main_test.go"
exclusive: []
contracts: []
evidence: "go test -count=1 ./release/machocheck (TestFat, 6 synthetic fat cases); go vet and GOOS=windows go vet clean"
result: "machocheck checks the single arm64 slice of a fat container (cpu, imports with rpath, minos); 2+ slices or non-arm64 stay problems, naming the slices. Unit tests only, not verified on the real Mac app; dry run 11 will show."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: dry run 10 job mac: machocheck passes the @rpath links now (machorpath #3367) but still reports 'universal binary (arm64 only expected)' for the app's Frameworks (Xml2, Mpv, Mbedtls, Mbedx509, Mbedcrypto, Harfbuzz, Fribidi, Freetype, Png16, Swscale, Swresample, Uchardet and more) while the ui-mac job's own check (lipo -archs on every Mach-O, step 'Assert arm64 only') printed arm64 for all of them: these are fat (universal) CONTAINERS holding a single arm64 slice (CocoaPods libmpv builds). release/machocheck/main.go checkFile: macho.Open fails with FormatError, macho.OpenFat succeeds, and it returns 'universal binary' without looking at the slices. Done when the boxes hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 release/machocheck/main.go: when a file is a fat container, open each slice (macho.FatFile arches): if it has EXACTLY ONE slice and that slice is arm64, run the existing per-binary checks (cpu, imports incl. the @rpath resolution of machorpath, minos) on that slice; two or more slices (any x86_64 or other arch), or a single non-arm64 slice, or an unreadable slice stays a problem with the existing 'universal binary (arm64 only expected)' wording (plus which slices); the rpath resolution still uses the fat file's path and the bundle root
- [x] #2 tests in release/machocheck/main_test.go with synthetic fat files: one arm64 slice (ok), arm64+x86_64 (problem), single x86_64 slice (problem), one arm64 slice whose import is outside the bundle (problem), one arm64 slice with a resolvable @rpath import (ok), one arm64 slice with a too-new minos (problem); the existing universal test still passes; go test -count=1 ./release/machocheck and GOOS=windows go vet ./release/machocheck pass
<!-- AC:END -->
