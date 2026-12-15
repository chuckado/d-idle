---
id: TASK-74341
title: 'flvideo: Video panel in the Live view'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-12T22:08:00Z'
updated_date: '2026-12-15T21:21:00Z'
labels:
  - watch
  - feature
dependencies: []
priority: medium
ordinal: 68730000
card: "flvideo"
no_milestone: "owner decided Flutter 2026-12-10; native UI week one"
branch: agent/uivideo
lane: next
verified: U
evidence: "merged via queue #3141 (commit 34d2152, 2026-12-12); not verified live"
result: "Video panel in the Live view (GET /stream MJPEG with bearer header, fps cap as ?fps=, opens only when visible+focused+recently active, 60 s idle stop as data, states connecting/live/no feed (404/503)/error+Retry, one decode in flight); 16 widget/unit tests, stub proof (focus rule broken -> unfocused test fails); mac.sh check exit 0 (191 tests, format 0 changed, No issues found); no golden changes. Live smoke against a recorded MJPEG fixture on the M4 (lab-engine runs have no video source): stream closes on unfocus and at 60 s idle, focused streaming 7.3 percent CPU / 141 MB, unfocused 0.13 percent. Not run against the real bot video; no app-window screenshot with frames (Screen Recording missing on the Mac)."
owns:
  - "ui/lib/panels/video_panel.dart"
  - "ui/lib/state/video_model.dart"
  - "ui/test/video_panel_test.dart"
  - "ui/lib/panels/live.dart"
  - "ui/lib/app.dart"
  - "ui/test/goldens/macos"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner decision 2026-12-12, the Video panel is the next UI slice. Done when: the panel streams only while wanted and the Mac gates hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Video panel starts only visible and focused, stops hidden, unfocused or idle
- [x] #2 states connecting, live, no feed, error with retry
- [x] #3 widget tests fail on a stub
- [x] #4 mac.sh check green; smoke and RSS/CPU measured
<!-- AC:END -->
