---
id: TASK-74574
title: >-
  runnerlabels: CI check that only the ui-mac job of didle-release may name the
  labmac or self-hosted runner label
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-15T21:36:00Z'
updated_date: '2026-12-15T21:39:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: high
ordinal: 68837000
card: "runnerlabels"
no_milestone: "owner order 2026-12-15 labmac runner"
branch: agent/runnerlabels
lane: next
verified: U
owns:
  - "tools/ci/runner_labels.py"
  - "tools/ci/test_runner_labels.py"
  - "tools/ci/scripts.sh"
  - "tools/ci/check.sh"
exclusive: []
contracts: []
result: "tools/ci/runner_labels.py forbids labmac/self-hosted outside job ui-mac of didle-release.yml and non-matrix.os runs-on expressions, runs-on mapping form and fromJSON/vars/secrets in strategy or runs-on outside ui-mac; wired into check.sh --hygiene-only and scripts.sh; verified offline, not live"
evidence: "python3 -I tools/ci/test_runner_labels.py (18 tests OK, incl. runs-on mapping and fromJSON/vars/secrets matrix bypasses); python3 -I tools/ci/runner_labels.py on real workflows: ok; verified: offline"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner order 2026-12-15 (harden and setup labmac). The repo is public and four workflows run on pull_request: a self-hosted the lab Mac runner must never be reachable from them. Only the ui-mac job of didle-release.yml may use runs-on: [self-hosted, macOS, ARM64, labmac].
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 tools/ci/runner_labels.py fails when any workflow other than didle-release.yml names the label labmac or self-hosted (runs-on, matrix values, any non-comment text), and when didle-release.yml names it anywhere except the job ui-mac; passes on today's .github/workflows
- [x] #2 tools/ci/test_runner_labels.py covers: clean tree, labmac in ci.yml, labmac in a matrix, self-hosted in desktop-app.yml, labmac in another didle-release job, labmac only in ui-mac (pass), a comment mentioning labmac (ignored); it runs from tools/ci/scripts.sh
- [x] #3 tools/ci/check.sh --hygiene-only runs the check (stdlib only, no PyYAML)
<!-- AC:END -->
