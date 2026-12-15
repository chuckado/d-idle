---
id: TASK-74314
title: 'apifields: update status gains channel (contract 1.5)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-12T14:35:00Z'
updated_date: '2026-12-15T21:17:00Z'
labels:
  - watch
  - feature
milestone: m-19
dependencies: []
priority: medium
ordinal: 68720000
card: "apifields"
branch: agent/apifields
lane: next
verified: U
evidence: "merged via queue #3090 (commit 68b2529, 2026-12-12); not verified live"
result: "GET /api/update/status gains channel (stable or rc, bundle updater), contract 1.5, additive. dataDir deliberately NOT exposed (home path on a LAN endpoint). Offline tests only, not verified live."
owns:
  - "internal/selfupdate/engine.go"
  - "internal/didleupdate/adapter.go"
  - "internal/didleupdate/adapter_test.go"
  - "internal/watch/views.go"
  - "internal/watch/apiadd_test.go"
  - "internal/watch/events_resume_test.go"
  - "internal/watch/testdata/config.json"
  - "docs/watch.md"
  - "docs/watch-api.md"
  - "docs/contracts/watch-api/vq.md"
exclusive: []
contracts:
  - "watch-api/vq"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 GET /api/update/status carries channel (stable or rc); no data-dir path exposed
- [x] #2 contract bumped to 1.5, docs updated
<!-- AC:END -->
