---
id: TASK-69117
title: 'apisse: SSE topics on change and engine state field'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-12T00:22:00Z'
updated_date: '2026-12-15T21:11:00Z'
labels:
  - watch
  - feature
dependencies: []
priority: medium
ordinal: 68711000
card: "apisse"
no_milestone: "owner decided Flutter 2026-12-10; native app UI week one, parallel to release work"
branch: agent/apisse
lane: next
verified: U
evidence: "merged via queue #3028 (commit 096f84e, 2026-12-12); not verified live"
result: "Offline only, not live. Most of A3/A10 was already on main (apiadd2: topics hero/glance/orders/vault/quests/alerts, engine block); this card adds the missing piece, glance now fires when the pluggable needs rows change (probe), contract 1.3 (watch.md, config golden), and fixes duplicate topics in the past-the-ring gap list. Test TestNeedsChangeBumpsGlanceTopic (no sleeps). Ship digest unchanged: effcfg --app --check bfaf8094fdc6 before and after."
owns:
  - "internal/watch/http_view.go"
  - "internal/watch/hub.go"
  - "internal/watch/views.go"
  - "internal/watch/apiadd_test.go"
  - "internal/watch/testdata/config.json"
  - "docs/watch.md"
  - "internal/watch/charactersapi.go"
  - "internal/watch/http_view_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Week-one card 9 of 10 (A3 and A10 of the API gaps doc). Go only, the small box. Additive.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 event change gains optional topics (hero, glance, quests, vault, orders, alerts); seq unchanged; glance bumped when needs[] changes; transcript test; old clients ignore it
- [x] #2 optional engine block {restarting, reason, since} on /api/characters and /api/config during a switch or create; absent when running
- [x] #3 go test ./internal/watch -p 1 passes; result states ship-digest effect
<!-- AC:END -->
