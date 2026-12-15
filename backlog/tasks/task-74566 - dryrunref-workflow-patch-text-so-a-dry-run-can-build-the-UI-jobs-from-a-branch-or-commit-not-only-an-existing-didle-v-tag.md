---
id: TASK-74566
title: >-
  dryrunref: workflow patch text so a dry run can build the UI jobs from a
  branch or commit, not only an existing didle-v tag
status: Done
assignee:
  - credit-runner
created_date: '2026-12-15T19:02:00Z'
updated_date: '2026-12-15T22:42:00Z'
labels:
  - docs
  - research
  - lane-ops
dependencies: []
priority: high
ordinal: 68833000
card: "dryrunref"
no_milestone: "0.1.10 dry run (plan card 7); owner applies the protected YAML"
branch: agent/dryrunref
lane: now
verified: U
evidence: "merged via queue #3346 (commit 0ea7a80, 2026-12-15); not verified live"
result: "docs only, no workflow edited: docs/research/dryrun-ref-workflow-patch-2026-12-15.md has the diff (new ref job, input ref honoured only on a manual dry run, sign and draft cannot use it), owner steps, risks, rollback. Patch checked with git apply --check, PyYAML parse and the ref step run under bash; actionlint not installed; never run in CI (U)."
owns:
  - "docs/research/dryrun-ref-workflow-patch-2026-12-15.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: workflow_dispatch dry_run builds refs/tags/<tag>. The only tag, didle-v0.1.9, lacks release/ui-pins.json, tools/ui-ci-check.sh and tools/ffmpeg-pin-check.sh, so ui-linux, ui-mac and ffmpeg-mac cannot run on it; pushing a new didle-v* tag triggers the real (non-dry) run. Owner asked for a dry run 2026-12-15. This card prepares the exact YAML patch; .github/workflows is protected, so the owner applies it. Done when the boxes hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/research/dryrun-ref-workflow-patch-2026-12-15.md has the exact diff for .github/workflows/didle-release.yml adding an optional dispatch input (branch or 40-hex commit, honoured ONLY when dry_run is true, validated, default empty = tag as today) used by every checkout step, a guard that a non-dry run and a push event never use it, and a note on what still needs a tag (the version string, MANIFEST)
- [x] #2 the doc lists the owner steps (apply, run gh workflow run didle-release.yml -f tag=didle-v0.1.9 -f dry_run=true -f ref=main, read the job list), the risks, and is checked with python3 -c yaml parse of the patched file in a scratch copy plus actionlint if present; no workflow file is edited
<!-- AC:END -->
