---
id: TASK-51602
title: 'fluttermac: Flutter real Mac window spike, measured'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-11T02:04:00Z'
labels:
  - docs
  - probe
  - unverified-live
  - lane-ui
milestone: m-19
dependencies: []
priority: medium
ordinal: 50301000
card: "fluttermac"
branch: agent/fluttermac
lane: next
verified: U
controls: TODO
owns:
  - "docs/research/ui-mac-window-flutter-2026-12-10.md"
  - "experiments/flutter-mac"
  - "docs/research/data/ui-mac-flutter"
exclusive: []
contracts: []
result: "Flutter 3.50.3 arm64 macOS window (1280x800, real hero and vault API, SSE) built and run on the lab Mac: first frame 20-26 ms, exec to first frame about 180 ms, RSS 135-150 MB, idle CPU 0.03%, 20 MB .app with 6 symlinks, ad-hoc codesign verify ok, 91 fps scroll with 0 frames over 16.7 ms; the update extractor refuses the .app (symlink); Mac vs Linux render 74% pixels differ (23% by more than 2 levels, gradient banding on the software-GL Linux side); Linux build ran under guirun. Not verified: Retina (1x screen), a compositor screenshot (no Screen Recording grant), real click and Cmd-Q."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Flutter macOS arm64 window with Live (real API, SSE), Vault grid and quests built and run on the lab Mac
- [x] #2 Measurements, pixel diff, bundle facts and extractor refusal recorded in the doc
- [x] #3 Linux build confirmed under guirun with its library list
<!-- AC:END -->

Verify sweep 2026-12-14: merged, live check still open (label unverified-live).
