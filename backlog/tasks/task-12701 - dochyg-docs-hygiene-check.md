---
id: TASK-12701
title: 'dochyg: docs hygiene check (links, anchors, banners, generated blocks, overdue dark-launch rows, orphans)'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-07T18:00:00Z'
updated_date: '2026-12-07T18:00:00Z'
labels:
  - ops
  - chore
  - merged-not-verified
  - lane-ops
dependencies: []
priority: low
ordinal: 736000
card: "dochyg"
no_milestone: "audit follow-up, tier A"
branch: agent/dochyg
lane: next
verified: U
owns:
  - "tools/ci/docs_hygiene.py"
  - "tools/ci/test_docs_hygiene.py"
  - "tools/ci/docs_hygiene_allow.txt"
  - "tools/ci/check.sh"
  - "tools/ci/README.md"
  - "docs/process/docs-hygiene.md"
  - "docs/process/grill-queue-2026-11-11.md"
  - "docs/grills/0005-automation-ladder/prebrief.md"
  - "docs/probes/paladin-hammer-rerun2-2026-11-30.md"
  - "backlog/tasks/task-12300 - cruftA-fix-dead-doc-links.md"
evidence: "python3 -I tools/ci/test_docs_hygiene.py (9 tests); python3 -I tools/ci/docs_hygiene.py --generated yes: 0 FAIL, 0 overdue dark-launch rows, 93 orphan docs (WARN), about 5 s"
result: "tools/ci/docs_hygiene.py wired into check.sh --hygiene-only: FAIL on dead links and anchors, banner links to nowhere, stale INDEX, STATUS and knobs blocks (skipped on agent/* branches, the merge step regenerates them; BACKLOG has no check mode); WARN on overdue dark-launch rows and orphan docs. Allow file has one entry (FORK-README LICENSE). Based on branch agent/cruftA (#2406; its three files and card are listed in owns: only because this branch carries them until it merges, merge cruftA first). Fixed the 2 remaining dead ADR links in grill-queue-2026-11-11.md on top of cruftA. Offline only; build-specific: nothing."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the cruft audit (ops repo docs/audits/cruft-2026-12-07.md, item 1.20 and section 6) found no check on links, banner targets or stale generated blocks. Done when: check.sh --hygiene-only runs the check and the tree passes it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs_hygiene.py fails on dead links/anchors, banner links to nowhere and stale generated blocks, warns on overdue dark-launch rows and orphan docs
- [x] #2 Wired into check.sh --hygiene-only, tests with fixture trees for each rule, documented in docs/process/docs-hygiene.md
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
