---
id: TASK-74433
title: 'uipubclean: clean verified pub cache for release builds'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-14T01:44:00Z'
updated_date: '2026-12-15T22:32:00Z'
labels:
  - docs
  - feature
milestone: m-19
dependencies: []
priority: medium
ordinal: 68754000
card: "uipubclean"
branch: agent/uipubclean
lane: next
verified: U
evidence: "merged via queue #3239 (commit e2f34e2, 2026-12-14); not verified live"
owns:
  - "ui/tools/mac.sh"
  - "ui/tools/verify_pubcache.py"
  - "ui/tools/test_verify_pubcache.py"
  - "docs/ui-build.md"
exclusive: []
contracts: []
result: "Release app/dmg builds use a wiped private PUB_CACHE verified against pubspec.lock (archive hashes plus byte compare); SDK version and dirty refusal; manifest in dist. Verified on the lab Mac, tampered file fails; h264prod-app not landed, not merged."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 app and dmg build with a private PUB_CACHE verified against pubspec.lock; a tampered file fails the build
- [x] #2 SDK dirty/version refusal and manifest in dist
<!-- AC:END -->
