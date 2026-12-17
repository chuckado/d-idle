---
id: TASK-74577
title: >-
  runneryaml: exact YAML patch text for the ui-mac job to run on the labmac
  runner, for the owner to apply
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-15T22:10:00Z'
updated_date: '2026-12-15T22:11:00Z'
labels:
  - docs
  - research
  - lane-ops
dependencies: []
priority: high
ordinal: 68839000
card: "runneryaml"
no_milestone: "owner order 2026-12-15 lab runner"
branch: agent/runneryaml
lane: next
verified: U
owns:
  - "docs/process/lab-mac-runner-yaml-patch.md"
exclusive: []
contracts: []
result: "docs/process/lab-mac-runner-yaml-patch.md: exact old/new pairs and unified diff for ui-mac only (labels, CocoaPods hard failure); verified offline on a scratch copy, not applied; no .github file touched"
evidence: "git apply --check of the doc's diff on the real workflow: ok; python3 -I tools/ci/runner_labels.py --root <patched copy>: ok: runner labels (labmac/self-hosted only in didle-release.yml job ui-mac); same with the label also in job build: 2 forbidden-label lines, exit 1; tools/ci/actionlint.sh: WARN binary not found, skipped. verified: offline"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Deliverable 3 of the lab-runner order. .github/workflows/*.yml is applied by the owner only (lanes/ops/CLAUDE.md). Design: docs/process/lab-mac-runner.md (branch agent/runnerdoc, TASK-74575; read it from its worktree until it merges).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/process/lab-mac-runner-yaml-patch.md gives the exact old/new text (a unified diff or old_str/new_str pairs copied from the current .github/workflows/didle-release.yml) for job ui-mac only: runs-on [self-hosted, macOS, ARM64, labmac], timeout-minutes and continue-on-error kept, the brew install cocoapods fallback replaced by a hard failure with a clear message, and nothing else changed
- [x] #2 The doc says how to apply it (a PR by the owner), what python3 -I tools/ci/runner_labels.py and actionlint print afterwards, and how to revert; the patch was applied to a scratch copy of the workflow and tools/ci/runner_labels.py printed ok on that copy
- [x] #3 No real hostname, IP or home path (leakcheck 0 hits); no .github/workflows file is edited in the branch
<!-- AC:END -->
