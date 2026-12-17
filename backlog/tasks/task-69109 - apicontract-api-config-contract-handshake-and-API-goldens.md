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
verified: "offline"
evidence: "go vet ./internal/watch; go test -p 1 -count=1 -run 'TestContract|TestOldConfig|TestDocVaultQueryParams' ./internal/watch: ok"
owns:
  - "internal/watch/views.go"
  - "internal/watch/views_test.go"
  - "internal/watch/contract_test.go"
  - "internal/watch/testdata/contract/"
  - "docs/contracts/watch-api/"
exclusive: []
result: "2026-12-17 offline check from main (worktree api-verify-b2): Contract and ContractMin are set on /api/config (views.go; Contract is 1.7 now, 1.2 when merged, ContractMin 1.0); contract goldens exist for config, hero, vault tabs on/off, vault item and events (testdata/contract/*.shape); TestContractShapes*, TestOldConfigFixtureStillParses and TestDocVaultQueryParams pass. AC3: the doc was renamed, the parameter table is in docs/watch-api.md and docs/contracts/watch-api/vq.md points at it (no vault-query.md any more); the doc test fails on drift. AC4 is the original result text (ship digest unchanged, additive); not re-run. Not verified live."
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
