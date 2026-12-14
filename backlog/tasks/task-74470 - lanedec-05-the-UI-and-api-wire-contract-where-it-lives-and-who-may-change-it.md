---
id: TASK-74470
title: 'lanedec-05: the UI and api wire contract: where it lives and who may change it'
status: Done
assignee:
  - user
created_date: '2026-12-14T19:43:00Z'
labels:
  - docs
  - research
  - lane-ops
milestone: m-10
dependencies: []
priority: high
ordinal: 68770000
card: "lanedec-05"
branch: agent/lanedec-05
verified: offline
result: "DECIDED. The api lane owns the wire contract (shape goldens, route table, docs/watch-api.md); the ui lane asks through cards the api card answers; the coordinator links the cards and edits neither side. Reason: one owner, and the two halves are compared by a check on every branch. Owner answered 2026-12-14 (popup, relayed by the coordinator): accepted the recommendation. Owner reviewed 2026-12-14 (one by one, relayed by the coordinator): KEPT: the api lane owns the wire contract. The docs/decisions.md line is drafted in docs/research/lanes-decisions-lines-draft-2026-12-14.md for the owner to check; the coordinator files it (agents may not edit that file); box 2 stays open until it is filed. FILED 2026-12-14 by card lanesfile (TASK-74506): docs/decisions.md index line, approved by the owner as written."
evidence: "internal/watch/testdata/contract/ has shape goldens for 3 of the 18 endpoints ui/tools/botsample.sh lists; no Go test reads ui/test/fixtures."
owns:
  - "docs/research/lanes-proposal-2026-12-14.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: structural decision 05 of the lane split (answered by the owner on 2026-12-14, see result:). Question and recommendation: Where is the wire contract and who changes it? Recommendation: the api lane owns it: internal/watch/testdata/contract/*.shape (additive only, enforced by contract_test.go), testdata/routes.tsv and docs/watch-api.md. The ui lane never edits those; it asks with a card that the api card depends on. The coordinator links the two cards and edits neither file. Evidence: The shape goldens (the additive contract of contract_test.go) cover 3 of the 18 endpoints the Flutter client reads (config, hero, vault; list in ui/tools/botsample.sh) plus the event stream. Most of the other 15 have reply fixtures of another kind under internal/watch/testdata (what they pin was not traced, U). No Go test reads the client's recorded replies (ui/test/fixtures/*_real.json, 2026-12-13), so nothing ties what the client parses to what the server promises. Consumer: the lane pilot cards (see docs/research/lanes-proposal-2026-12-14.md, section 14, item 5). Done when: the owner answered and the coordinator wrote the answer into result: with the date. Agents may not edit docs/decisions.md: the coordinator files the index line there after the answer.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The owner's answer is written in result: with its date and source (chat or popup)
- [x] #2 The coordinator filed the one-line entry in docs/decisions.md, or result: says why no entry is needed
<!-- AC:END -->
