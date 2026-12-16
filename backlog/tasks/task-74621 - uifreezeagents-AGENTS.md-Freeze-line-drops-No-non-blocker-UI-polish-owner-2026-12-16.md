---
id: TASK-74621
title: >-
  uifreezeagents: AGENTS.md Freeze line drops 'No non-blocker UI polish' (owner
  2026-12-16)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-16T16:46:00Z'
updated_date: '2026-12-16T17:50:00Z'
labels:
  - docs
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 68869000
allow-adr: false
card: "uifreezeagents"
no_milestone: "owner decision 2026-12-16"
branch: agent/uifreezeagents
lane: next
verified: U
owns:
  - "AGENTS.md"
exclusive: []
contracts: []
result: "one clause of the Freeze paragraph in AGENTS.md changed; docs only; not verified live"
evidence: "git diff --stat: AGENTS.md 1 insertion, 1 deletion (line 84 only); go run ./cmd/leakcheck -mode fail; tools/preflight-local.sh"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner popup 2026-12-16 answered 'Lift fully' on the UI freeze clause; docs/decisions.md records it (card uifreezedec). AGENTS.md changes only through a lane-ops card. Edit only that clause of the Freeze paragraph (line 84); do not touch other freeze items.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 AGENTS.md Freeze section no longer says 'No non-blocker UI polish' and points to the docs/decisions.md 2026-12-16 line (ui lane may do polish and additive-wire work; bot wins ties; video/codec, Act 3-5 chains, third class, cheated Act 2 drills, verification-of-verification docs stay frozen)
<!-- AC:END -->
