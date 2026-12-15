---
id: TASK-2000
title: 'priorartaudit: audit of prior art we found and what we read; register, reading queue, sweep process'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-05T12:00:00Z'
updated_date: '2026-12-05T12:00:00Z'
labels:
  - docs
  - research
dependencies: []
priority: high
ordinal: 1807500
card: "priorartaudit"
no_milestone: "from the prior art audit (priorartaudit)"
branch: agent/priorartaudit
lane: next
verified: U
owns:
  - "docs/research/priorart/REGISTER.md"
  - "docs/research/priorart/reading-queue-2026-12-05.md"
  - "docs/process/prior-art-sweep.md"
  - "backlog/tasks/task-2001 - priorartprocess-monthly-prior-art-sweep-and-register-upkeep.md"
  - "backlog/tasks/task-2002 - spbuilds-read-kolbot-soloplay-per-class-builds-for-sorceress-and-necr.md"
  - "backlog/tasks/task-2003 - spgear-read-kolbot-soloplay-gear-scoring-dynamictiers-charmequip-ti.md"
  - "backlog/tasks/task-2004 - bossscripts-read-kolbot-and-soloplay-boss-scripts-andariel-blood-raven-c.md"
  - "backlog/tasks/task-2005 - kolbotclass-read-kolbot-per-class-attack-files-for-necromancer-barbarian.md"
  - "backlog/tasks/task-2006 - spissues-read-the-kolbot-soloplay-issue-tracker-for-leveling-stalls-a.md"
  - "backlog/tasks/task-2007 - kooloroutes-read-koolo-leveling-routes-and-paladin-leveling-go-d2r-go.md"
  - "backlog/tasks/task-2008 - phrozenkb-read-phrozen-keep-knowledge-base-for-monster-ai-hit-recovery.md"
  - "backlog/tasks/task-2009 - codexchecks-read-the-d2-114d-codex-behaviour-check-corpus-and-trace-reco.md"
exclusive: []
contracts: []
evidence: "tools/preflight-local.sh (see report); register built from the repo docs and gh api metadata on 2026-12-05"
result: "Register of 71 rows (35 V, 21 S, 7 M, 8 N); 9 High rows unread or thin (4 MISSED: SoloLeveling, kolbot class attack files, SoloPlay issues, Phrozen Keep); reading queue by problem; cards 2001 to 2009; sweep checklist. Docs only, nothing run live; source classification taken from what each prior doc says it read."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Docs only. Audit of every external bot, tool, guide and write-up noted in the repo and memory; register with read status and relevance; reading queue; cards for the unread High rows; monthly sweep process.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 REGISTER.md lists every external source with read status and relevance; High rows at M or N flagged MISSED
- [x] #2 Reading queue ordered by current problems; one To Do card per unread High row (TASK-2002 to 2009) and the process card TASK-2001
- [x] #3 docs/process/prior-art-sweep.md documents the monthly checklist and the closing rule
<!-- AC:END -->
