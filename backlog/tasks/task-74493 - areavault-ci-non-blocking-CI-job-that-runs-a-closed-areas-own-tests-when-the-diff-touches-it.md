---
id: TASK-74493
title: 'areavault-ci: non-blocking CI job that runs a closed area''s own tests when the diff touches it'
status: In Progress
assignee:
  - credit-runner
created_date: '2026-12-14T20:23:00Z'
labels:
  - ops
  - chore
  - lane-ops
milestone: m-10
dependencies:
  - TASK-74492
priority: medium
ordinal: 68793000
card: "areavault-ci"
branch: agent/areavault-ci
lane: next
verified: U
result: "Code done offline; the job has not run on GitHub yet (box 4 open, not verified). Job area-tests in .github/workflows/ci.yml: continue-on-error, no job needs it, notify-failure does not watch it; it runs tools/areas/ci.sh, which for each closed area the diff touches runs python3 -I tools/areas/area.py test (go vet, short tests without game tables, -p 1, then ./tools/areas). Run here: BASE=HEAD prints 'the diff ... does not touch it' and exits 0; no base runs bot/vault (12 s) and exits 0; GO=/bin/false makes area.py test exit 1. TestAreaJobIsInCIAndNonBlocking passes and fails when continue-on-error is removed (mutation run). The workflow file parses as YAML with jobs checks, crossbuild, test-windows, test, area-tests, release, notify-failure. One row added to docs/ci.md."
evidence: "go test ./tools/areas ok; mutation M7 'job area-tests is not continue-on-error'; tools/areas/ci.sh rc 0 both ways; area.py test with GO=/bin/false rc 1"
partial: true
partial_reason: "box 4 needs the first run of the job on GitHub after the merge; the coordinator records the run id and closes the card"
owns:
  - ".github/workflows/ci.yml"
  - "tools/areas/ci.sh"
  - "tools/areas/ci_test.go"
  - "docs/ci.md"
exclusive: []
contracts: []
updated_date: '2026-12-15 05:11'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the lanes plan scopes CI by lane and keeps the Go lanes on the whole-repo job; an area can still give a fast, named verdict (about 15 s for bot/vault) before the 30-minute job ends. Step: job area-tests in .github/workflows/ci.yml (job-level, no on.paths filter; continue-on-error; nothing needs it; notify-failure does not watch it), tools/areas/ci.sh (for each closed area the diff touches: go vet, short tests without game tables, -p 1, then the import rules), one row in docs/ci.md. The whole-repo test job stays the gate. Collision: card uici (TASK-74480) also edits ci.yml; this job is a separate block above release. Green checks: go vet and D2_TABLES_DIR=/nonexistent go test -short -count=1 -p 1 on the packages named; tools/preflight-local.sh. Rollback: git revert of the merge commit. Packages: ./tools/areas. Done when: the boxes hold on main; box 4 needs a run on GitHub (not verified here).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestAreaJobIsInCIAndNonBlocking passes: ci.yml has job area-tests with continue-on-error, it runs tools/areas/ci.sh, no job needs it
- [x] #2 BASE=$(git rev-parse HEAD) tools/areas/ci.sh prints that the diff does not touch bot/vault and exits 0; with BASE unset it runs the area and exits 0
- [x] #3 GO=/bin/false python3 -I tools/areas/area.py test bot/vault exits 1 (a failing test run is reported)
- [ ] #4 First run of the job on GitHub recorded in result: (run id, duration, verdict)
<!-- AC:END -->
