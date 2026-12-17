---
id: TASK-2270
title: 'hookfix: tools scripts find the repo root from their own path (hook broke in worktrees)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-05T16:00:00Z'
updated_date: '2026-12-05T16:00:00Z'
labels:
  - ops
  - chore
  - merged-not-verified
  - lane-ops
dependencies: []
priority: high
ordinal: 2270000
card: "hookfix"
milestone: m-10
branch: agent/hookfix
lane: now
verified: offline
owns:
  - "tools/precommit-cards.sh"
  - "tools/install-hooks.sh"
  - "tools/preflight-local.sh"
  - "tools/ci/gowhole-early.sh"
evidence: "bash -n on the four scripts; the pre-commit run with GIT_DIR set from a worktree (the hook environment) printed ok for backlog check, ownscheck and leakcheck; before the fix the same call resolved the root to tools/ and failed with a tools/tools path"
controls: "free, offline tooling change: no game, no measured run, no behaviour of the bot changes"
result: "The scripts take the repo root from their own path (dirname of $0) instead of git rev-parse --show-toplevel run from the script directory, which resolves to the wrong directory when git sets GIT_DIR (hooks, worktrees). The installed pre-commit hook works in worktrees again, so agents no longer need SKIP_CARD_CHECKS=1. Not verified live (offline tooling)."
exclusive: []
---

## Description

The pre-commit hook installed by tools/install-hooks.sh failed inside worktrees: the scripts ran `git -C <script dir> rev-parse --show-toplevel`, which under the hook's GIT_DIR returns the script directory, so every later `tools/...` path became `tools/tools/...`. Two agents committed with SKIP_CARD_CHECKS=1 because of it.

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The four scripts find the repo root from dirname of $0
- [x] #2 The hook run with GIT_DIR set from a worktree passes the checks
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
