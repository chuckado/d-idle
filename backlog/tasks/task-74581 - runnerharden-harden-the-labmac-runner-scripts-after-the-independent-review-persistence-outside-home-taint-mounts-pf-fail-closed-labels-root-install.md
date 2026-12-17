---
id: TASK-74581
title: >-
  runnerharden: harden the labmac runner scripts after the independent review
  (persistence outside home, taint, mounts, pf fail-closed, labels, root
  install)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-15T23:06:00Z'
updated_date: '2026-12-15T23:14:00Z'
labels:
  - ops
  - bug
  - lane-ops
dependencies: []
priority: high
ordinal: 68841000
card: "runnerharden"
no_milestone: "owner order 2026-12-15 lab runner"
branch: agent/runnerharden
lane: next
verified: U
owns:
  - "tools/lab-mac-runner-setup.sh"
  - "tools/lab-mac-runner-setup_test.sh"
  - "tools/lab-mac-runner-remove.sh"
  - "tools/lab-mac-runner-remove_test.sh"
  - "docs/process/lab-mac-runner.md"
  - "docs/process/lab-mac-runner-yaml-patch.md"
  - "tools/ci/runner_labels.py"
  - "tools/ci/test_runner_labels.py"
exclusive: []
contracts: []
result: "Hardened after the independent review. Per-job cleanup now also runs launchctl bootout user/UID, crontab -u USER -r, empties the DARWIN_USER_DIR parent (keeps 0 C T) and deletes the runner uid's files in /private/tmp, /private/var/tmp and the shared users folder through guarded find -delete functions; install adds the user to cron.deny. Kill or wipe failure writes a taint file; wrapper and arm refuse until 'clear-taint --yes' succeeds. Wipe refuses a mount under the home and uses rm -rfx. pf_required=1 stored; wrapper refuses the job when pf does not load (--pf-optional is the explicit fallback); 100.64.0.0/10 added, gaps listed in the doc. Runner minted with labmac and self-hosted only; YAML patch uses [self-hosted, labmac] and passes git apply --check on the current didle-release.yml; runner_labels.py rejects bare macOS/ARM64 outside ui-mac. Gems install as the unprivileged user into a staging dir, then chown root and mv; root modes set a fixed PATH (arm keeps the caller PATH). Minors: GH_DEBUG unset, boot-keyed lock, stale stop cleared by arm, orphan temp swept, uid floor 501 with sudo -u #uid, ulimit -u/-f and a disk floor. Verified: offline only, NOT run on the lab Mac; every macOS step stays U."
evidence: "bash tools/lab-mac-runner-setup_test.sh and bash tools/lab-mac-runner-remove_test.sh: ok (shellcheck not installed, skipped); python3 -I tools/ci/test_runner_labels.py: 23 tests ok; python3 -I tools/ci/runner_labels.py: ok; git apply --check of the doc diff: ok; leakcheck and preflight: see report."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Findings of the independent single-Opus review of runnerscripts @ff0cd4de2 (relayed by the coordinator 2026-12-15; the line numbers refer to that tip). The labmac runner is now the main path for ui-mac (hosted macOS arm64 runners are unavailable, dry run 3). Do not weaken any existing guard.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Blocker: the per-job wipe also removes persistence outside the home (cron entry, launchd user jobs, the user's DARWIN_USER_DIR dirs, files owned by the runner user in the system temp dirs and the shared users folder) and install keeps the user out of cron (cron.deny); the doc claims 'cannot survive' and 'no cache to poison' are corrected; hostile-job fixture tests cover each
- [x] #2 Serious 2 to 6 fixed with tests: kill failure writes a taint file that the wrapper and arm refuse until the owner clears it; the wipe refuses when a mount sits under the home and uses rm -rfx; pf is fail-closed (pf_required in the config, job refused when the pf load fails) and the gaps are listed; the runner is minted with labmac and self-hosted only, the YAML patch doc uses runs-on [self-hosted, labmac], and tools/ci/runner_labels.py also rejects a bare macOS or ARM64 label outside ui-mac; install sets a fixed PATH, uses /usr/bin/gem and installs the gems as an unprivileged user into a staging dir that is then chowned to root
- [x] #3 Minors fixed or documented with reason: unset GH_DEBUG in arm, the env-var hiding claim corrected, stale lock keyed on boot time, a leftover stop file cannot silently cancel the next arm, orphan spool temp file cleaned, uid floor 501 in kill_user_procs, ulimit -u set; all tests pass offline; leakcheck 0 hits; nothing run on the lab Mac
<!-- AC:END -->
