---
id: TASK-58302
title: 'h6diag: why the stand-in soaks E and G tripped h6 Blood Raven (0.1.6 rc)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-11T12:05:00Z'
updated_date: '2026-12-15T20:56:00Z'
labels:
  - docs
  - readonly
dependencies: []
priority: high
ordinal: 58301000
card: "h6diag"
no_milestone: "soak evidence diagnosis"
branch: agent/h6diag
lane: next
verified: U
evidence: "merged via queue #2902 (commit 1429af8, 2026-12-11); not verified live"
owns:
  - "docs/probes/soak-h6-blood-raven-2026-12-11.md"
exclusive: []
contracts: []
result: "docs/probes/soak-h6-blood-raven-2026-12-11.md: verdict (b) bot progression defects in the rc (Cave Level 1 chicken loop with no back-off; cancelled Blood Raven attempts count as 0/3 and drain gold into the 250 kit gate), not tapper or load (virtual clock = wall clock; unloaded Mac fails the same); h6 floor never had a live derivation. Docs only, nothing build-specific; not verified live (read from run files)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Read-only diagnosis of the h6 tripwire aborts of soaks E (Linux) and G (Mac). Done when the doc is merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 the doc reads runs E, G (and F, C) with V/U tags and quoted log lines
- [x] #2 the doc gives a verdict harness/pace vs bot defect and a recommendation for gates G2/G3
<!-- AC:END -->
