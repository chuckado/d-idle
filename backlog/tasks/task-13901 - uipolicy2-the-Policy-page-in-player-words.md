---
id: TASK-13901
title: 'uipolicy2: the Policy page in player words, plan card, 44 px choices'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-07T23:00:00Z'
updated_date: '2026-12-07T23:00:00Z'
labels:
  - watch
  - feature
  - merged-not-verified
  - lane-api
dependencies: []
priority: medium
ordinal: 737000
card: "uipolicy2"
wireframe: n/a
no_milestone: "card 3 of the wireframe build order (docs/research/ui-audit-2026-12-07.md, findings 5 and 6)"
branch: agent/uipolicy2
lane: next
verified: U
owns:
  - "internal/watch/policysheet.go"
  - "internal/watch/policyvisible.json"
  - "internal/watch/testdata/policysheet/**"
  - "tools/uishots/policy_page_test.go"
exclusive: []
contracts: []
evidence: "go vet + go test -p 1 ./internal/watch ./tools/uishots ./cmd/d2bot: ok. Rendered with headless Chromium at 390 px: page content about 1240 px (was about 2500). Pictures in ~/.cache/uiaudit/policy (not committed). | Verify batch 3 (api-verify-20261217c, 2026-12-16): offline-proven on main: tools/uishots TestPolicyPagePlainAndTouchSized (jargon denylist, 44 px class, two builds); go vet and go test -p 1 -count=1 ./internal/watch ./tools/uishots ok. Still needs: a headless browser measure of the Policy page height at 390 px (about 1240 px claimed; policycheck.py MAX_H is 1400) and rendered 44 px."
result: "Policy page: plan card (name, play style, proof line from the catalogue), six rows plus the boldness dial, each a title, one line, 44 px segmented choices and one line for the chosen option; locked options show the price of the unlock; player words come from policyvisible.json (title, line, per-option label and says); no file names, internal ids, wired badges or guess marks; own policy.css. tools/uishots/policy_page_test.go checks the jargon denylist, the 44 px class and the card count for two builds. NOT done: the page height bound is measured by hand (1240 px, no headless browser in go test); the plan card shows the class's first catalogue build until /api/hero carries the hero's real plan; the API JSON still carries the long table text."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the Policy page was 2,500 px tall with dev jargon and 28 px buttons (audit findings 5, 6). Done when: short, plain, 44 px controls, plan card.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Plain words, no jargon on the page, tested for two builds
- [ ] #2 Controls at least 44 px, page about 1240 px at 390
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
