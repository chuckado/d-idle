---
id: TASK-2087
title: 'calledgraph: query tool over `.cpp.map` `calledFunctions`'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-05T18:30:00Z'
updated_date: '2026-12-05T18:30:00Z'
labels:
  - docs
  - research
  - lane-ops
dependencies: []
priority: medium
ordinal: 2087000
no_milestone: "research side card"
card: "calledgraph"
owns:
  - "tools/research/callers_from_map.py"
exclusive: []
branch: "agent/calledgraph"
partial: true
partial_reason: "criterion 2 needs the Redivivus Source/ clone (the .cpp.map files are not in this repo); run python3 -I tools/research/callers_from_map.py --from-docs <audit.md> ... <clone>/Source on the worker host"
result: "tool built; synthetic selftest passes; not verified live, 68-address answer not run (no map data here)"
evidence: "python3 -I tools/research/callers_from_map.py --selftest -> selftest ok"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Consumer: the fidelity open items card. Why: proposed by docs/research/priorart/engine-knowledge-2026-12-05.md (card priorartengine). Done when: answers "who calls FUN_x" for the 68 addresses.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 query tool over `.cpp.map` `calledFunctions`
- [ ] #2 answers "who calls FUN_x" for the 68 addresses
<!-- AC:END -->
