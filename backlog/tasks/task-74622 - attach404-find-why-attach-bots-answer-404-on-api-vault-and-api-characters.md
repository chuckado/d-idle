---
id: TASK-74622
title: 'attach404: find why --attach bots answer 404 on /api/vault and /api/characters'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-16T16:47:00Z'
labels:
  - watch
  - research
  - lane-api
milestone: m-19
dependencies: []
priority: medium
ordinal: 68868000
card: "attach404"
lane: next
verified: U
owns:
  - "docs/probes/attach-404-2026-12-16.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: ui-real-bot 2026-12-13 finding 1 (docs/probes/ui-real-bot-2026-12-13.md): the app Vault and Characters sections show their error state against a real bot. Setup that 404s: tools/live.sh --bg livebot d2bot --attach --ladder --watch --watch-video --watch-addr 127.0.0.1:8891 --watch-answer-addr 127.0.0.1:8892 --watch-token-file <file> (instance i4, no goals). The Proving Ground bot served both with 200. Endpoints: GET /api/vault, GET /api/characters (internal/watch/vaultapi.go, charactersapi.go, funwire.go mounting). Hypothesis (U): routes mounted only by the managed or scenario launcher. Done when the cause is written down; the fix is a follow-on card. Read only: no live run needed if the wiring can be read from source; a live check needs the lab and its rules.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The cause of the 404 on GET /api/vault and GET /api/characters on a bot started with --attach is named, with the file and line that mounts (or fails to mount) the routes, tagged V or U
- [ ] #2 The probe note says exactly which launch flags give 200 and which give 404, and proposes the fix as a card (owner lane, owns) without making it
<!-- AC:END -->
