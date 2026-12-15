---
id: TASK-74518
title: 'uibuilddoc: docs/ui-build.md says the ffmpeg manifest pins url; it now records a source pin'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-15T02:40:00Z'
labels:
  - docs
  - chore
  - lane-ui
dependencies: []
priority: medium
ordinal: 68804000
card: "uibuilddoc"
no_milestone: "0.1.10 packaging docs fix from the coordinator"
branch: agent/uibuilddoc
lane: next
verified: U
evidence: "merge of agent/uibuilddoc on origin/main (ba2042d32); checks as stated in result"
result: "docs/ui-build.md line 59 and the owner step (1) describe the source pin; checked against release/macos/ffmpeg.manifest on agent/ui110e (not yet on main). Docs only."
owns:
  - "docs/ui-build.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: line 59 still says the manifest pins url, sha256, license, arch as placeholders; ui110e changed it to a source pin built only in CI. Done when: the box holds.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/ui-build.md describes the ffmpeg manifest as a source pin (version, source_url, source_sha256, configure, license, expect_*), matching release/macos/ffmpeg.manifest on main
<!-- AC:END -->
