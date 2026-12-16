---
id: TASK-74598
title: >-
  portalprobe: why seed 6101 logged 4484 'no town portal scroll or tome' lines
  and a walk-home storm, and the smallest fix
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-16T06:24:00Z'
updated_date: '2026-12-16T06:41:00Z'
labels:
  - bot
  - probe
  - lane-bot
dependencies: []
priority: medium
ordinal: 68853000
card: "portalprobe"
no_milestone: "earned Act 1 first (owner 2026-12-14); fix 3 of docs/probes/earned-andariel-treatment-2026-12-16.md (owner accepted the list 2026-12-16)"
branch: agent/portalprobe
lane: now
verified: U
controls: "offline log and code read of two finished runs (6101, 6102); nothing run or measured; counts are one pass over the logs, claims tagged VERIFIED or NOT VERIFIED"
owns:
  - "docs/probes/portal-supply-2026-12-16.md"
result: "docs-only probe, not verified live (offline log and code read): seed 6101 ran out from poverty plus a standoff in area 33 (listed as walkable home but its way out is a shut far-side door; back-to-field enters with 0 scrolls; no retry backoff until the 30-minute stall exit); refused casts are the fight guard, 99 percent with a scroll in hand; smallest fix = chainHome data row plus a BackToField guard, size S, lane-bot, not goal.go"
evidence: "python passes over the 6101 and 6102 bot logs; code read of internal/town, internal/resource, internal/bot, internal/combat; docs/probes/portal-supply-2026-12-16.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: in the earned run 2026-12-15/16 seed 6101 logged 4484 'combat: no town portal scroll or tome', a 4088-line 'from 33' walk storm and 'portal cast refused' up to 5316 lines; scrolls were about half of shop spend. Docs-only root-cause probe so the fix card gets exact owns and an acceptance test. Build-specific: none.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/probes/portal-supply-2026-12-16.md names, from the 6101 bot log and the code (internal/town, internal/combat, cmd/d2bot as found; every claim VERIFIED with file:line or log line, or NOT VERIFIED): when the scroll or tome is bought, why the bot runs out or never buys one, what the loop does while out (the walk-home storm and refused casts), and the smallest fix as a card proposal (title, exact files for owns, acceptance test with two kits, size, lane)
- [x] #2 the doc says whether the fix touches a hot file (internal/bot/goal.go) and lists 'what I could not determine'; no code changed; preflight last line pasted
<!-- AC:END -->
