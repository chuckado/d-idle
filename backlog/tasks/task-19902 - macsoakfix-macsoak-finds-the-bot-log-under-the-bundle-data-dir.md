---
id: TASK-19902
title: 'macsoakfix: macsoak finds the bot log under the bundle data dir'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-08T14:40:00Z'
labels:
  - ops
  - chore
  - lane-ops
milestone: m-23
dependencies: []
priority: medium
ordinal: 18202000
card: "macsoakfix"
branch: agent/macsoakfix
lane: next
verified: U
owns:
  - "tools/macsoak.sh"
  - "backlog/tasks/task-19902 - macsoakfix-macsoak-finds-the-bot-log-under-the-bundle-data-dir.md"
exclusive: []
result: "tools/macsoak.sh: finds the newest <bundle>/data/instances/*/logs/bot.log* (falls back to status log_dir/d2bot.log), parses the JSON minute line (clvl area kills deaths xp), relaunch counts by reason, logkb; each sample also records status level and attention (no token). Old sample lines unchanged. Tested offline with a fake bundle (real run with a fake didle, dry-run, --verdict-only). NOT run on the Mac; layout verified live on the M4 2026-12-08."
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the soak progress lines read unavailable and logkb=unknown because status --json has no log_dir; the bot writes JSON lines to data/instances/main/logs/bot.log. Done when: progress, deaths and disk verdicts come from that log.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 macsoak.sh finds the bot log by search, parses the JSON minute line, records level and attention, and judges progress, deaths and disk from it
<!-- AC:END -->
