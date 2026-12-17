---
id: TASK-74391
title: 'vault404: Vault and Characters routes on the Game.exe backend'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-13T19:46:00Z'
updated_date: '2026-12-15T21:25:00Z'
labels:
  - bot
  - bug
  - lane-bot
milestone: m-19
dependencies: []
priority: medium
ordinal: 68742000
card: "vault404"
branch: agent/vault404
lane: next
verified: U
evidence: "merged via queue #3193 (commit 9efff45, 2026-12-13); not verified live"
owns:
  - "cmd/d2bot/charwire.go"
  - "cmd/d2bot/live.go"
  - "cmd/d2bot/charwire_gameexe_test.go"
exclusive: []
contracts: []
result: "Game.exe backend (live.go) never set ladderOptions.vaultRoot or .characters, so Fun.Vault and Fun.Characters stayed nil and the routes were never mounted (404); the d2d backend set both. Now wireGameExeDesks sets them; additive, no contract change. Offline tests only, not verified live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 wireGameExeDesks sets vaultRoot and a Characters desk on the Game.exe backend (--attach, --managed)
- [x] #2 go test -p 1 ./cmd/d2bot ./internal/watch passes
<!-- AC:END -->
