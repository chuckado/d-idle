---
id: TASK-74709
title: >-
  skilltabpalapi: docs/watch-api.md and the /api/skills tests say the Paladin
  tab 1 name is served (no longer withheld)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-17T00:58:00Z'
updated_date: '2026-12-17T02:20:00Z'
labels:
  - watch
  - chore
  - lane-api
milestone: m-19
dependencies:
  - TASK-74708
priority: medium
ordinal: 68931000
card: "skilltabpalapi"
branch: agent/skilltabpalapi
lane: next
verified: offline
owns:
  - "docs/watch-api.md"
  - "internal/watch"
exclusive: []
contracts: []
result: "merged, not verified live. watch-api.md says trees[].name is served for every page the tables or override rows name; TestSkillsTabCarriesOverrideName proves the Paladin page 1 override name (and sor table name) through /api/skills; no wire change."
evidence: "go test -p 1 ./internal/watch ./internal/skilltree; python3 -I ui/tools/wirecheck.py (14 pinned, 0 unpinned) ; re-checked on main 923986dcb (api-verify): go vet and go test -p 1 -count=1 ./internal/watch ./tools/uishots ./internal/skilltree ./internal/merc ok, D2_TABLES_DIR=/nonexistent go test -short ./internal/watch ok, wirecheck 14 pinned 0 unpinned; ACs read against code, goldens, docs"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Follows skilltabpal (bot lane): after the Paladin tab 1 name becomes data in internal/skilltree, the api doc and tests must stop saying it is withheld. Owner decision 2026-12-16 (docs/probes/skilltabsrc-2026-12-16.md).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/watch-api.md drops the 'Paladin page 1 is withheld by design' sentence and says trees[].name is served for every class page the tables or the override data can name; a test in internal/watch (the existing /api/skills golden test with fake tables, V TestSkillsViewGolden) proves a tab carries the override name when the tables hold an override row for that class and page; no new field, no wire change (additive-only rule); shape goldens stay valid and python3 -I ui/tools/wirecheck.py stays green; ships ON by default
<!-- AC:END -->
