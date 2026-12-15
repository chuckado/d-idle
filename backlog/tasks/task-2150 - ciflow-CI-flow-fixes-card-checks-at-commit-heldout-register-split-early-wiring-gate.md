---
id: TASK-2150
title: 'ciflow: CI flow fixes (card checks at commit, heldout register split, early wiring gate)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-05T14:00:00Z'
updated_date: '2026-12-05T15:00:00Z'
labels:
  - ops
  - chore
  - merged-not-verified
dependencies: []
priority: high
ordinal: 2150000
card: "ciflow"
milestone: m-10
branch: agent/ciflow
lane: now
verified: offline
owns:
  - "tools/backlog/check.py"
  - "tools/backlog/test_check.py"
  - "tools/backlog/new_task.py"
  - "tools/preflight-local.sh"
  - "tools/precommit-cards.sh"
  - "tools/install-hooks.sh"
  - "tools/ci/gowhole-early.sh"
  - "tools/ci/check.sh"
  - "tools/fiddyn/analyze.py"
  - "data/seeds/"
  - "internal/scenario/register.go"
  - "internal/scenario/register_test.go"
  - "internal/scenario/officialguard.go"
  - "cmd/d2scenario/sweep.go"
  - "docs/official-rows.md"
  - "docs/process/ci-failures-2026-12-05.md"
evidence: "python3 -I tools/backlog/test_check.py (BaseTest: bad card on base warns, changed bad card fails); python3 -I data/seeds/test_check.py; go test -p 1 ./internal/scenario ./cmd/d2scenario; tools/precommit-cards.sh (2 s); tools/ci/gowhole-early.sh (25 s on the worker host); ops repo: python3 -m unittest tools.tests.test_mergeq (43 ok)"
controls: "free, offline tooling change: no game, no measured run, no behaviour of the bot changes"
result: "check.py --base/CHECK_BASE turns findings on cards the branch did not change into WARN (main's CI still fails); tools/precommit-cards.sh plus install-hooks.sh (pre-commit); seed register split into data/seeds/heldout.d/<branch>.json with Go and Python readers merged; tools/ci/gowhole-early.sh; new_task.py hang explained (backlog CLI scans 362 branches) and given a timeout; failure table in docs/process/ci-failures-2026-12-05.md. Ops-repo change (mergeq passes CHECK_BASE) is on ops branch agent/ciflow-ops, to be merged by the owner. Not verified live (offline tooling)."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: one bad card on main blocked every mergeq add; queue-only checks were found after the agent reported done; heldout.json was a shared-file conflict; go-whole caught adapter breaks per-package runs miss. Done when: the five fixes below exist with tests and docs/process/ci-failures-2026-12-05.md counts the failures.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 backlog check judges only changed cards for a branch (tests with a fixture repo); mergeq passes the base (ops branch)
- [x] #2 tools/precommit-cards.sh, tools/install-hooks.sh and preflight-local runs it first
- [x] #3 heldout.d register split with check, readers and tests
- [x] #4 tools/ci/gowhole-early.sh and the failure-count doc
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
