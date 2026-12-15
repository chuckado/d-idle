---
id: TASK-43400
title: 'sealcheck: does agent/w-seals match the game Diablo release rule'
status: Done
assignee:
  - pro-runner
created_date: '2026-12-10T22:30:00Z'
updated_date: '2026-12-15T20:46:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
card: "sealcheck"
branch: agent/sealcheck
lane: next
no_milestone: "0.1.8 Group 1 rule check of W-ACT4SEALS"
verified: U
evidence: "merged via queue #2763 (commit ce1ec9d, 2026-12-10); not verified live"
owns:
  - "docs/research/wseals-rule-check-2026-12-10.md"
exclusive: []
contracts: []
result: "Docs only, not run live. Verdict: needs change in internal/boss/seals.go (presumed-dead resume shortcut defeats the retry; no Diablo check before ErrSealBossAlive). Rule from decomp73 Q13 to Q18 (V run): five seals plus the three seal bosses dead."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Rule check of the held branch agent/w-seals against decomp69/73.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 doc answers the three questions with a verdict
<!-- AC:END -->
