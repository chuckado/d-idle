---
id: TASK-74632
title: >-
  uigamelook: record the owner's game-look principle and art rule in
  docs/ui-rc.md
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-16T16:52:00Z'
updated_date: '2026-12-16T19:21:00Z'
labels:
  - docs
  - chore
  - lane-ui
milestone: m-19
dependencies: []
priority: high
ordinal: 68870000
card: "uigamelook"
branch: agent/uigamelook
lane: next
verified: U
owns:
  - "docs/ui-rc.md"
exclusive: []
contracts: []
result: "docs only: section Design principle: game look added to docs/ui-rc.md; not verified live"
evidence: "git diff of docs/ui-rc.md; tools/preflight-local.sh last line in the report"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner decisions relayed by the coordinator 2026-12-16 (record them in docs/decisions.md is the coordinator's job; this card writes the UI-side section). Public repo: leakcheck and AGENTS.md rules apply. Related: uiartsrc (art source research), uiwords, uibuilds, uichars, uiherofit.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/ui-rc.md has a section 'Design principle: game look' with the owner's words (2026-12-16): the hero panel should display very similar to how it displays in game; for most displays with an in-game counterpart, that is the default look; deviate only where our function needs it
- [x] #2 Same section records the art rule: art and textures extractable from the game files MAY be used but NEVER shipped in the repo; the app reads them from the user's own local game data at runtime into a local cache; none in the repo, test fixtures or goldens; coordinator reading (not the owner's words, marked so): nothing extracted in release downloads either, placeholders when game data is missing, the extractor is code only
- [x] #3 Surfaces with an in-game counterpart are listed (hero/character screen, inventory and stash, skills, belt, merc, quest log, waypoints, automap, life/mana orbs) and docs/ui-rc.md names the card that follows each
<!-- AC:END -->
