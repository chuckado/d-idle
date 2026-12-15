---
id: TASK-74402
title: 'uimarionette: Marionette MCP install and trial for the Flutter app'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-13T22:15:00Z'
updated_date: '2026-12-15T21:27:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 68746000
card: "uimarionette"
no_milestone: "owner order 2026-12-13, tooling trial"
branch: agent/uimarionette
result: "marionette_flutter 1.0.0 dev dep + debug entrypoint, absent from release (V); MCP server user-scope over ssh stdio to the lab Mac (V); works on custom-painted UI via keys and text, not vault-place keys (V). Verified live on the lab Mac fixture app; docs/research/marionette-trial-2026-12-13.md"
lane: next
verified: U
evidence: "merged via queue #3209 (commit fa938fa, 2026-12-13); verified live"
owns:
  - "ui/pubspec.yaml"
  - "ui/pubspec.lock"
  - "ui/lib/main_marionette.dart"
  - "ui/DEPENDENCIES.md"
  - "docs/research/marionette-trial-2026-12-13.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 marionette_flutter is a dev dependency with a debug-only entrypoint and is absent from the release bundle
- [x] #2 MCP server registered user scope and driven against the app on the lab Mac
- [x] #3 Trial doc records capabilities on the custom-painted UI, limits and removal steps
<!-- AC:END -->
