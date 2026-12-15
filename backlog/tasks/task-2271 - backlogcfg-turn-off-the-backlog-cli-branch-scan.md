---
id: TASK-2271
title: 'backlogcfg: turn off the backlog CLI branch scan (new cards in 6 s)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-05T16:40:00Z'
updated_date: '2026-12-05T16:40:00Z'
labels:
  - ops
  - chore
dependencies: []
priority: low
ordinal: 2271000
card: "backlogcfg"
milestone: m-10
branch: agent/backlogcfg
lane: now
verified: offline
owns:
  - "backlog/config.yml"
evidence: "backlog/config.yml: check_active_branches false; agent ciflow measured backlog task create at 6 s with it off against minutes with it on (362 branches scanned); owner decision 2026-12-05 in chat"
controls: "free, offline config change: no game, no measured run, no behaviour of the bot changes"
result: "check_active_branches is false, so the backlog CLI no longer runs git log over every agent branch when it creates or edits a task. Duplicate ids are still caught by tools/backlog/check.py and the reserved id ranges. Not verified live (config only)."
exclusive: []
---

## Description

`backlog task create` scanned 362 branches (`check_active_branches: true`), so `tools/backlog/new_task.py` took minutes and agents hand-wrote cards. Owner approved turning the scan off on 2026-12-05.

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 check_active_branches is false in backlog/config.yml
<!-- AC:END -->
