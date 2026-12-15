---
id: TASK-74573
title: >-
  ffpin: pin the Mac ffmpeg binary sha256 from the first green CI build (dry run
  2, run 49634849132)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-15T20:29:00Z'
updated_date: '2026-12-15T22:00:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: high
ordinal: 68837000
card: "ffpin"
no_milestone: "0.1.10 UI in the downloads; owner decision 2026-12-15 CI build stays"
branch: agent/ffpin
lane: now
verified: U
owns:
  - "release/macos/ffmpeg.manifest"
  - "tools/ffmpeg-pin-check_test.sh"
exclusive: []
contracts: []
result: "Pin set to 27fe5328a51d5826a6c946b9005154f1b989d3a6da0b21dd0c0c010eecc8e246 from ONE CI run (didle-release dry run 2, GitHub run 49634849132). Reproducibility across runs not yet checked. Not verified in a notarized app. The pin test uses a placeholder fixture for the refusal case plus one pass case on the real manifest. Offline checks pass (verified offline, not live)."
evidence: "offline: bash tools/ffmpeg-pin-check.sh and bash tools/ffmpeg-pin-check_test.sh pass on the committed manifest; the hash is the one CI run 49634849132 printed; no live or notarized check"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the ffmpeg-mac job of the didle-release dry run 2 (GitHub run 49634849132, 2026-12-15 20:03Z, tag didle-v0.1.9, ref main at 2706642c8) built ffmpeg 9.1 from the pinned source (LGPL 2.1 or later, h264_videotoolbox, arm64, system links only) and printed ffmpeg binary sha256 27fe5328a51d5826a6c946b9005154f1b989d3a6da0b21dd0c0c010eecc8e246; release/macos/ffmpeg.manifest still holds the placeholder sha256=. Done when the boxes hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 release/macos/ffmpeg.manifest sha256= is 27fe5328a51d5826a6c946b9005154f1b989d3a6da0b21dd0c0c010eecc8e246 (the hash printed by that run), with a comment line citing the run id and date; no other key changes; bash tools/ffmpeg-pin-check.sh and bash tools/ffmpeg-pin-check_test.sh pass
- [x] #2 result says the pin is from ONE CI run (reproducibility across runs not yet checked) and not verified in a notarized app
<!-- AC:END -->
