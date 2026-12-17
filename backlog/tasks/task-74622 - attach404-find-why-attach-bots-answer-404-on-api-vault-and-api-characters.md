---
id: TASK-74622
title: 'attach404: find why --attach bots answer 404 on /api/vault and /api/characters'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-16T16:47:00Z'
updated_date: '2026-12-16T17:50:00Z'
labels:
  - watch
  - research
  - lane-api
milestone: m-19
dependencies: []
priority: medium
ordinal: 68868000
card: "attach404"
branch: agent/attach404
lane: next
verified: U
owns:
  - "docs/probes/attach-404-2026-12-16.md"
exclusive: []
contracts: []
result: "Cause: Game.exe backend never set ladderOptions.vaultRoot/.characters so Fun.Vault/Fun.Characters were nil and the routes unmounted; already fixed on main by vault404 (f19f92f03, 11 min after the probe). Not verified live."
evidence: "source read at b4df09ecf, git show f19f92f03; docs/probes/attach-404-2026-12-16.md; static read re-confirmed on main (funwire.go and ladder.go mounts, live.go wiring). OPEN live check: rebuild d2bot from main, start the --attach --ladder --watch line on i4, curl GET /api/vault and GET /api/characters with the watch token, expect 200 (Vault exists:false is fine)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: ui-real-bot 2026-12-13 finding 1 (docs/probes/ui-real-bot-2026-12-13.md): the app Vault and Characters sections show their error state against a real bot. Setup that 404s: tools/live.sh --bg livebot d2bot --attach --ladder --watch --watch-video --watch-addr 127.0.0.1:8891 --watch-answer-addr 127.0.0.1:8892 --watch-token-file <file> (instance i4, no goals). The Proving Ground bot served both with 200. Endpoints: GET /api/vault, GET /api/characters (internal/watch/vaultapi.go, charactersapi.go, funwire.go mounting). Hypothesis (U): routes mounted only by the managed or scenario launcher. Done when the cause is written down; the fix is a follow-on card. Read only: no live run needed if the wiring can be read from source; a live check needs the lab and its rules.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The cause of the 404 on GET /api/vault and GET /api/characters on a bot started with --attach is named, with the file and line that mounts (or fails to mount) the routes, tagged V or U
- [x] #2 The probe note says exactly which launch flags give 200 and which give 404, and proposes the fix as a card (owner lane, owns) without making it
<!-- AC:END -->
