---
id: TASK-74508
title: 'uialsa: volume_controller must not abort the Linux UI without audio'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-15T00:59:00Z'
updated_date: '2026-12-15T22:37:00Z'
labels:
  - docs
  - bug
milestone: m-19
dependencies: []
priority: medium
ordinal: 68764000
card: "uialsa"
branch: agent/uialsa
lane: next
verified: U
evidence: "merged via queue #3284 (commit e056f25, 2026-12-15); not verified live"
owns:
  - "ui/pubspec.yaml"
  - "ui/pubspec.lock"
  - "ui/third_party/volume_controller"
  - "ui/DEPENDENCIES.md"
  - "docs/ui-linux-build.md"
exclusive: []
contracts: []
result: "Vendored volume_controller 3.7.1 with a Linux no-throw patch (ui/third_party); Linux release build runs under guirun without ALSA_CONFIG_PATH, verified on the worker host; Mac check not run."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Linux release build starts and stays up under guirun without ALSA_CONFIG_PATH
- [x] #2 pubspec.lock consistent with enforce-lockfile
<!-- AC:END -->
