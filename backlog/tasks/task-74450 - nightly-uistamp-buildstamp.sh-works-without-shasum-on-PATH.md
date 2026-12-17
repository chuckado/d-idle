---
id: TASK-74450
title: 'nightly-uistamp: buildstamp.sh works without shasum on PATH'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-14T04:26:00Z'
updated_date: '2026-12-15T22:34:00Z'
labels:
  - ops
  - bug
  - lane-ops
milestone: m-10
dependencies: []
priority: medium
ordinal: 68759000
card: "nightly-uistamp"
branch: agent/nightly-uistamp
lane: next
verified: U
evidence: "merged via queue #3255 (commit a8587d7, 2026-12-14); not verified live"
owns:
  - "tools/buildstamp.sh"
exclusive: []
contracts: []
result: "buildstamp.sh prefers sha256sum, falls back to shasum, pipefail; TestUIStamp passes with shasum off PATH. Not verified in the nightly itself."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 buildstamp.sh uses sha256sum or shasum and fails loudly when neither exists
<!-- AC:END -->
