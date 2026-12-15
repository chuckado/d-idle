---
id: TASK-74575
title: 'runnerdoc: design and threat model of the self-hosted lab Mac runner for the ui-mac job'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-15T21:50:00Z'
labels:
  - docs
  - research
  - lane-ops
dependencies: []
priority: high
ordinal: 68838000
card: "runnerdoc"
no_milestone: "owner order 2026-12-15 lab runner"
branch: agent/runnerdoc
lane: next
verified: U
owns:
  - "docs/process/lab-mac-runner.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner order 2026-12-15 (harden and setup the lab Mac as a GitHub Actions self-hosted runner used ONLY by the ui-mac job of .github/workflows/didle-release.yml; hosted macos-15 arm64 never gave ui-mac a runner). Deliverable 1 of 4 (the others: tools/ci label check TASK-74574, setup/remove scripts, YAML patch doc). Docs only, offline; nobody touches the machine.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 docs/process/lab-mac-runner.md has the design (why only ui-mac, labels self-hosted macOS ARM64 labmac, ephemeral vs persistent runner with a decision and why, dedicated standard macOS user, launchd service, work-dir cleanup, update and removal) and the threat model (public repo, who can trigger didle-release incl. tags and the ref dry-run input, fork PRs, token scope, LAN keys, secrets, blast radius, offline switch, what stays on hosted runners)
- [ ] #2 The doc lists the owner-only steps and the coordinator steps in order, names the scripts and YAML patch doc that the next cards deliver by path, and uses only the neutral label labmac and the words 'the lab Mac' (no real hostname, IP or home path; leakcheck 0 hits)
- [ ] #3 Every claim about GitHub behaviour carries its source (docs URL) and is tagged V (read) or U (not verified); no claim about the lab Mac itself is stated as fact
<!-- AC:END -->
