---
id: TASK-74340
title: 'uiqueryfix: getJson keeps the query string (Vault and Journal 404)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-12T22:02:00Z'
labels:
  - watch
  - bug
  - lane-ui
dependencies: []
priority: medium
ordinal: 68730000
card: "uiqueryfix"
no_milestone: "bug found by the live smoke 2026-12-12; Flutter UI track"
branch: agent/uigates
lane: next
verified: live
evidence: "merged via queue #3138 (commit 2b9d103, 2026-12-12); verified live"
result: "ApiClient.getJson now splits the query from the path (Uri.replace(path:) had encoded the ? and the bot answered 404). Unit test added; mac.sh check green (175 tests). Verified live on the M4 lab engine, Paladin seed 3633: Vault shows the empty-vault note, Journal lists the bot lines (it showed a 404 and Journal unavailable before)."
owns:
  - "ui/lib/data/client.dart"
  - "ui/test/api_client_test.dart"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
ApiClient.getJson passed '/api/journal?limit=200' as the URI path, so the '?' was percent-encoded and the bot answered 404: Vault showed a 404 error and Journal 'Journal unavailable'. Fixed by parsing the query. Done when both sections load on a live bot.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 getJson sends a query string as a query, not as a path (unit test)
- [x] #2 Vault and Journal load against a live bot (V, M4 run seed 3633)
<!-- AC:END -->
