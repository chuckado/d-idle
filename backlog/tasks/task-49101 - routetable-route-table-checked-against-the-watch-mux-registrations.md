---
id: TASK-49101
title: 'routetable: route table checked against the watch mux registrations'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-11T01:00:00Z'
updated_date: '2026-12-15T20:55:00Z'
labels:
  - watch
  - chore
  - lane-api
dependencies: []
priority: medium
ordinal: 47001000
card: "routetable"
no_milestone: "toolkit-independent server card C1 of the native client inventory"
branch: agent/w-routetable
lane: next
verified: U
evidence: "merged via queue #2890 (commit e7bc3db, 2026-12-11); not verified live"
owns:
  - "internal/watch/routetable_test.go"
  - "internal/watch/testdata/routes.tsv"
exclusive: []
contracts: []
result: "Not verified live (offline test). TestRouteTable walks the package source for every Handle/HandleFunc and *Routes slice (255 rows: view GET 151, answer POST 97, answer PUT 5, public login pages in the view gate) and compares with internal/watch/testdata/routes.tsv; red before: a route added to MercRoutes and one removed from MercPostRoutes each failed it. Server-only, no handler changed: effcfg hash bfaf8094fdc6 unchanged; ship digest moves (internal/watch is a digest root). -update-routes rewrites the table. Scope: internal/watch only; cmd/d2dview and internal/viewport not read."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 internal/watch/testdata/routes.tsv lists every watch route with listener, methods, path and auth class
- [x] #2 a test fails at runtime when a registration is added or removed without a table row
<!-- AC:END -->
