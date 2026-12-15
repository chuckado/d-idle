---
id: TASK-2342
title: 'qevidence: answer rates from the session records at hand'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-05T21:00:00Z'
updated_date: '2026-12-05T21:00:00Z'
labels:
  - docs
  - probe
  - ladder
dependencies: []
priority: medium
ordinal: 744342
card: "qevidence"
no_milestone: "player questions review 2026-12-05, pending the owner's decision"
lane: next
verified: offline
owns:
  - "docs/probes/question-answer-rates-2026-12.md"
evidence: "docs/design/player-questions-review-2026-12-05.md (review, read-only; sections named in the description)"
result: "docs/probes/questions-evidence-2026-12-05.md: from the written drill and session records (no session directories exist outside the repo): 30 opened/0 answered/30 faded in the one recorded session summary; scripted drills 89 opened, 64 answered across runs d to h; the one human hour 27 of 33; no answer changed behaviour in any record; no player profile with learned rules was readable. Read-only, no run."
controls: "not a measurement yet: proposal card; the variable-control lines are filled when the card is pulled"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: The hypothesis that questions feel good was never tested with a person (review section 1). The session records and feedback bundles that exist can give the answer rate and the number of learned rules without a new session. Proposal pending the owner's decision. Done when: one page with questions opened, answered, faded and rules learned per session, read-only, with the source of every number.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Per session at hand: opened, answered, faded, rules learned, answers that changed behaviour, from summary.json and the ladder log; sources named
- [x] #2 Count of saves or profiles that hold at least one learned rule (the audience of the rule freeze)
- [x] #3 No run, no write; says what could not be read
<!-- AC:END -->
