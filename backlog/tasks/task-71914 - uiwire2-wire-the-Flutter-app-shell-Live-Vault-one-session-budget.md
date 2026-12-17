---
id: TASK-71914
title: 'uiwire2: wire the Flutter app (shell, Live, Vault, one session, budget)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-12T04:43:00Z'
updated_date: '2026-12-15T20:38:00Z'
labels:
  - bot
  - feature
  - lane-ui
dependencies: []
priority: medium
ordinal: 68717000
card: "uiwire2"
no_milestone: "Flutter week-one integration step"
branch: agent/uiwire
lane: next
verified: U
evidence: "merged via queue #3191 (commit 62cbf67, 2026-12-13); not verified live"
owns:
  - "ui/lib/app.dart"
  - "ui/lib/main.dart"
  - "ui/lib/data/session.dart"
  - "ui/lib/data/client.dart"
  - "ui/lib/data/sse.dart"
  - "ui/lib/data/token.dart"
  - "ui/lib/effects/budget.dart"
  - "ui/lib/effects/glow.dart"
  - "ui/lib/live/live_api.dart"
  - "ui/lib/panels/shell.dart"
  - "ui/lib/panels/vault.dart"
  - "ui/lib/state/live_model.dart"
  - "ui/test/wire_test.dart"
  - "ui/test/wire_support.dart"
  - "ui/test/shell_test.dart"
  - "ui/test/shell_golden_test.dart"
  - "ui/test/effects_budget_test.dart"
  - "ui/test/goldens/macos/shell_collapsed_1280.png"
  - "ui/test/goldens/macos/shell_expanded_1280.png"
  - "ui/test/goldens/macos/shell_focus_ring.png"
  - "ui/test/goldens/macos/shell_narrow_1000.png"
  - "ui/test/goldens/macos/shell_wide_1600.png"
  - "ui/tools/mac.sh"
  - "ui/tools/measure.py"
exclusive: []
contracts: []
result: "Verified on the lab Mac mini against the fake-data viewer (no live game): mac.sh check green (analyze clean, 108 tests); gates.sh fake data: unfocused CPU 0.30 percent of one core, focused idle 0.27, RSS peak 142.9 MB (gates 10 and 250), foreground active 0.27 percent, 142.8 MB (not gated). Shell goldens regenerated (macOS). Screenshot of the wired window kept by the coordinator run, not committed. Not verified: a real bot, token auth against the real API, Quests and Settings are placeholders."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Integration step of the Flutter week one: one app over the finished pieces. Shell hosts Live (default), Vault (model started on first open) and placeholder Quests/Settings; one ApiClient and one Session (contract check, one SSE stream, 1.4 hello: resumed means no re-read, gap or no key re-reads) feed LiveModel and VaultModel; LinkBanner shows offline/contract mismatch over every section; the app-wide effects budget also gates the vault rarity glow (glowAllowed/budgetPoke bridge in glow.dart). Fixed on main: live_api.dart used a removed ApiClient.token getter (analyze failed); ApiClient now has hasToken/secret. clientContract stays 1.2 (a 1.4 server is accepted as newer; resumed/gap are read when present). D2_API/D2_TOKEN still work with a one-line note.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 main.dart builds the client from ClientEnv with a D2_API/D2_TOKEN fallback and a deprecation note
- [x] #2 shell hosts Live, Vault, placeholder Quests/Settings from existing widgets
- [x] #3 one client and one SSE session shared, 1.4 hello resumed/gap handled, disconnect banner
- [x] #4 effects budget app-wide incl. vault glow
- [x] #5 tests pass; mac.sh check green; idle/unfocused CPU and RSS measured
<!-- AC:END -->
