---
id: TASK-74400
title: 'uitestkit: owner UI test kit (dmg, replay data, how-to)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-13T22:02:00Z'
updated_date: '2026-12-15T21:27:00Z'
labels:
  - docs
  - chore
milestone: m-19
dependencies: []
priority: medium
ordinal: 68745000
card: "uitestkit"
branch: agent/uitestkit
lane: next
verified: U
evidence: "merged via queue #3207 (commit 1bed2a3, 2026-12-13); verified live"
owns:
  - "docs/ui-test-howto.md"
  - "ui/tools/testkit.sh"
  - "ui/tools/testkit_proxy.py"
exclusive: []
contracts: []
result: "dmg 0.1.8 built on the lab Mac (sha256 0e5351ff...3716c, 9.3 MB), testkit.sh + testkit_proxy.py run the app on fixture data with placeholder vault art, screenshots of Live, Vault, Hero, Quests checked in the real window on the lab Mac; real-bot path not run (verified live: fixture only)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 dmg built from merged main, size and sha256 recorded
- [x] #2 testkit.sh runs the app with fixture data and vault art, screenshots checked
- [x] #3 docs/ui-test-howto.md one page
<!-- AC:END -->
