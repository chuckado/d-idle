---
id: TASK-49500
title: 'flutmac: Flutter in the Mac bundle, symlink and BUILD stamp options'
status: Done
assignee:
  - live-agent
created_date: '2026-12-11T02:00:00Z'
updated_date: '2026-12-11T02:00:00Z'
labels:
  - research
  - docs
dependencies: []
priority: medium
ordinal: 4950000
card: "flutmac"
no_milestone: "one-off research follow-up to macbundle for the native UI toolkit decision (2026-12-10)"
branch: agent/flutmac
lane: next
verified: U
owns:
  - "docs/research/flutter-mac-bundle-options-2026-12-10.md"
exclusive: []
contracts: []
evidence: "read of internal/didleupdate/extract.go and tests, cmd/didleapp/install.go, tools/macapp.sh, tools/macsign.sh; Flutter docs page not fetchable, so Flutter layout facts are S/U; no Mac used"
result: "Doc: update extractor refuses symlinks at extract.go:269-274 while the launcher copy already keeps relative links; recommends teaching the extractor safe in-bundle relative links (rejects separate zip, flattening, first-run download); extractor and test plan; BUILD stamp fix hashing the whole payload; arm64 only is enough. Not run on a Mac."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Research doc on shipping a Flutter UI in the Mac app without symlink trouble.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria

<!-- AC:BEGIN -->
- [x] #1 Options (a) to (d) compared with a pick and the security rule
- [x] #2 Extractor effort and tests, BUILD stamp fix, universal question, Slint and Gio effect
<!-- AC:END -->
