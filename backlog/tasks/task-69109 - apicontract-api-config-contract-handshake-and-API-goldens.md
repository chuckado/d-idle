---
id: TASK-69109
title: 'apicontract: /api/config contract handshake and API goldens'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-12T00:20:00Z'
updated_date: '2026-12-15T21:11:00Z'
labels:
  - watch
  - feature
  - lane-api
dependencies: []
priority: high
ordinal: 68704000
card: "apicontract"
no_milestone: "owner decided Flutter 2026-12-10; native app UI week one, parallel to release work"
branch: agent/apicontract
lane: next
verified: U
evidence: "merged via queue #3020 (commit 780f1a1, 2026-12-12); not verified live"
owns:
  - "internal/watch/views.go"
  - "internal/watch/views_test.go"
  - "internal/watch/contract_test.go"
  - "internal/watch/testdata/contract/"
  - "docs/contracts/watch-api/"
exclusive: []
result: "Offline, not verified live. A1 (contract 1.2, contractMin 1.0 on /api/config), the shape goldens (config, hero, vault tabs on and off, vault item, events) and the vault query table (docs/watch-api.md) were already on main via apiadd2; this card adds TestOldConfigFixtureStillParses and docs/contracts/watch-api/vault-query.md pointing at them. Additive, no code change: ship digest 346502f1cfee before and after, config hash bfaf8094fdc6 (effcfg --app --check ok)."
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Week-one card 2 of 10 (API additions A1 and A2 of docs/research/flutter-client-api-gaps-2026-12-10.md). Go only: no Mac, no the worker host, per-package tests on the small box with -p 1. Additive and versioned per the UI compatibility promise. Plan: docs/research/flutter-app-week-one-plan-2026-12-11.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 GET /api/config gains optional contract and contractMin (additive, omitempty; a test fixes the strings and a test shows an old fixture still parses)
- [x] #2 goldens under internal/watch/testdata/contract/ for /api/vault (tabs on and off), /api/vault/item/<id>, /api/hero, /api/config and an /api/events transcript; go test ./internal/watch -p 1 passes; a test fails when a required field is dropped
- [x] #3 docs/contracts/watch-api/vault-query.md lists every parameter of parseVaultQuery with default and range, each cited to code
- [x] #4 result says whether the change moves the ship digest (go run ./cmd/effcfg --digest --short before and after) and that it is additive
<!-- AC:END -->
