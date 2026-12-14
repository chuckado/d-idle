---
id: TASK-74506
title: 'lanesfile: file the lane decisions: ADR 0044 and the decisions.md lines'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-14T21:59:00Z'
updated_date: '2026-12-14T22:16:00Z'
labels:
  - docs
  - chore
  - lane-ops
milestone: m-10
dependencies: []
priority: high
ordinal: 68793000
card: "lanesfile"
branch: agent/lanesfile
lane: now
allow-adr: true
verified: offline
result: "Filed: docs/adr/0044-lanes-first-revision.md (status proposed until the ui pilot record exists; decisions 1, 3, 5, 7, 8, 11, 12, alternatives, rollback); docs/decisions.md gained the Current truth bullet Lanes, first revision and the twelve index lines with the text the owner approved, the seven 'no ADR yet' lines now pointing at ADR 0044; box 2 ticked on lanedec-01 to lanedec-12. AGENTS.md not edited: card agentsmd-lanes (TASK-74507) created as Proposed. docs/adr/README.md was not named in the brief and has no 0044 line yet. Docs and cards only; not verified live."
evidence: "git diff origin/main --stat: docs/decisions.md 13 insertions, the new ADR file; python3 -I tools/backlog/check.py: 0 findings; python3 -I tools/ci/ownscheck.py and tools/preflight-local.sh clean."
owns:
  - "docs/decisions.md"
  - "docs/adr/0044-lanes-first-revision.md"
  - "backlog/tasks/task-7446[6-9] *"
  - "backlog/tasks/task-7447[0-6] *"
  - "backlog/tasks/task-74503 *"
  - "backlog/tasks/task-74507 *"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the owner approved the twelve drafted lines for docs/decisions.md as written on 2026-12-14 (popup, relayed by the coordinator), and the coordinator's brief names docs/decisions.md and one new ADR file for this card (the allow-adr exception of AGENTS.md). Done when: the boxes below hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/decisions.md has the Lanes, first revision bullet in Current truth and twelve dated index lines with the approved text (grep -c 'lanes proposal decision\|proposal](research/lanes-proposal' counts them)
- [x] #2 docs/adr/0044-lanes-first-revision.md exists with status proposed and covers decisions 1, 3, 5, 7, 8, 11 and 12, the alternatives and the rollback
- [x] #3 Box 2 is ticked on lanedec-01 to lanedec-12 and python3 -I tools/backlog/check.py prints 0 findings
<!-- AC:END -->
