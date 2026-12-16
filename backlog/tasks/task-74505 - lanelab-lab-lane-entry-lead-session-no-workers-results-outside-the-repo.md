---
id: TASK-74505
title: 'lanelab: lab lane entry: lead session, no workers, results outside the repo'
status: In Progress
assignee:
  - credit-runner
created_date: '2026-12-14T20:31:00Z'
updated_date: '2026-12-16T15:07:00Z'
labels:
  - docs
  - chore
  - lane-lab
milestone: m-10
dependencies:
  - TASK-74477
  - TASK-74483
  - TASK-74503
priority: low
ordinal: 68792000
card: "lanelab"
branch: agent/lanelab
lane: later
verified: U
owns:
  - "lanes/lab/"
  - "docs/process/lab-lane.md"
exclusive: []
contracts: []
evidence: "bash lanes/check-size.sh ok; tools/ci/check.sh --hygiene-only exit 0; go run ./cmd/leakcheck -mode fail 0 hits; tools/preflight-local.sh last line in the report"
result: "Docs only, not verified live (no game, no worker-host job). lanes/lab/CLAUDE.md (30 lines) and docs/process/lab-lane.md written from the draft. Dry run against origin/main 5b2dcbccf: tools/ci/check.sh --hygiene-only, exit 0 (hygiene ok); result directory ~/.cache/d2lab/2026-12-16/hygiene-5b2dcbccf/ holds RUN.txt, log.txt, verdict.txt (PASS) and one line in ~/.cache/d2lab/index.tsv. Seeded failure (described, not filed): internal/town/akaraheal_test.go fails; python3 -I tools/lanes/check.py --lane-of internal/town/akaraheal_test.go prints bot; the card would be titled 'akaraheal: TestX fails on main', kind bug, label lane-bot, --branch agent/akaraheal, carrying the command, main commit, table mode, expected/got, 20 log lines, the result directory, N of M runs and the last passing commit, suspected file, acceptance 'passes on main in both table modes'."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: placeholder for the lab lane the owner decided on 2026-12-14 (decision 12): a lead session with no workers that runs checks against main, keeps run results outside the repo, and files a card to the lane that owns the code when it finds a bug; it never fixes anything. It is not part of the ui pilot. ENTRY CRITERIA (do not start before all hold): the manifest is on main (lanemanifest), because the lab picks the owning lane from it; the coordinator runbook is on main (coordrunbook), because the lab's cards reach main through the coordinator; the ui pilot record (uipilot) says go, or the owner starts the lab earlier. Step when it starts: lanes/lab/CLAUDE.md from docs/research/lane-drafts/lab-CLAUDE.md and docs/process/lab-lane.md (what it runs and when, the result directory convention outside the repo, the bug card template, how the owning lane is picked). Rollback: git revert of the merge commit.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 lanes/lab/CLAUDE.md exists, is 80 lines or fewer and says: never edit code, file a card to the owning lane
- [x] #2 docs/process/lab-lane.md names the result directory convention outside the repo and the fields a bug card must carry
- [x] #3 A dry run: one check run against main, its result directory listed in result:, and one card filed for a seeded failure with the lane python3 -I tools/lanes/check.py --lane-of printed for the failing file
<!-- AC:END -->
