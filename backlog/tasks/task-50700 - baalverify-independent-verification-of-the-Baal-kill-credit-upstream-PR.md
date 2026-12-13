---
id: TASK-50700
title: 'baalverify: independent verification of the Baal kill credit upstream PR'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T00:00:00Z'
labels:
  - docs
  - upstream-pr
dependencies: []
priority: medium
ordinal: 25639000
card: "baalverify"
no_milestone: "verification of one upstream PR draft"
branch: agent/baalverify
lane: next
owns:
  - "docs/probes/baal-credit-pr-verification-2026-12-10.md"
exclusive: []
contracts: []
result: "Closed by owner chat 'all of them' 2026-12-12 (all criteria evidenced on main): PASS WITH CHANGES: oracle re-run 264 cases 0 mismatches (identical to committed), d2d before 6 FAIL / after 12 ok (V run, fresh builds); fix H1 party-stub wording, H2 town level 1 vs 109, H3 autoparty impact; rebase on fresh upstream. Verified live: no."
evidence: "docs/probes/baal-credit-pr-verification-2026-12-10.md (50 lines, sections at lines 7,11,21,27); merge 7749dbdbe 'Merge agent/baalverify'"
verified: offline
closed_by: owner 2026-12-12 chat 'all of them'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the proof standard needs an independent adversarial check before the Baal kill credit PR (fork branch didle/baal-credit-pr, draft docs/upstream/drafts/baal-kill-credit.md) is posted. Done when: the verification doc gives a PASS / PASS WITH CHANGES / FAIL verdict with evidence.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Oracle and d2d test re-run independently (before and after the fork commit)
- [x] #2 Verdict doc docs/probes/baal-credit-pr-verification-2026-12-10.md with ranked findings
<!-- AC:END -->
