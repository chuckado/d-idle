---
id: TASK-74343
title: 'docdrift2: close verified cards, second pass'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-13T00:09:00Z'
updated_date: '2026-12-15T21:21:00Z'
labels:
  - docs
  - chore
milestone: m-10
dependencies: []
priority: low
ordinal: 68731000
card: "docdrift2"
branch: agent/docdrift2
lane: next
result: "Closed 30 cards after a per-criterion read of each owned doc on origin/main (section or line in the Criteria check below); 2 reverted (41600 has WATCH and see-below rows, not OK or FAIL; 43400 names no three questions). Offline, docs only."
verified: offline
evidence: "merged via queue #3146 (commit 61f913a, 2026-12-13); not verified live"
owns:
  - "backlog/tasks/task-25738 - setupfail-Fable-review-of-setup-caused-run-failures-register-causes-first-cards.md"
  - "backlog/tasks/task-27610 - neocheck-0.1.6-Neo-install-and-check-list.md"
  - "backlog/tasks/task-27700 - sandboxroll-plan-to-roll-the-sandbox-containers-to-didle-line-20261209.md"
  - "backlog/tasks/task-27720 - hcscope-hardcore-variables-scope.md"
  - "backlog/tasks/task-27963 - storagesurvey-lab-host-storage-survey-and-safe-cleanup.md"
  - "backlog/tasks/task-27964 - storagesurvey2-cold-disk-moves-log.md"
  - "backlog/tasks/task-27975 - gateplan-evidence-plan-for-every-open-0.1.6-release-gate.md"
  - "backlog/tasks/task-29010 - storagesurvey3-pass-2-of-the-cold-disk-moves.md"
  - "backlog/tasks/task-31290 - decomp61b-independent-verification-of-the-Fire-Hit-to-hit-PR-candidate.md"
  - "backlog/tasks/task-33651 - nightpre-night-pre-flight-rehearsal-2026-12-10.md"
  - "backlog/tasks/task-34150 - glossprop-glossary-term-proposals-from-the-2026-12-10-docs.md"
  - "backlog/tasks/task-35100 - cutrehearse-0-1-7-cut-rehearsal.md"
  - "backlog/tasks/task-36770 - decomp70-Act-5-end-to-end-for-earned-runs-game-vs-d2d-vs-bot.md"
  - "backlog/tasks/task-43501 - heldint-held-Group-1-integration-check.md"
  - "backlog/tasks/task-43701 - clvl30-who-spends-points-past-clvl-30-and-the-minimal-continuation.md"
  - "backlog/tasks/task-44200 - runegap-Mac-run-E-sampling-gap-2026-12-10.md"
  - "backlog/tasks/task-45400 - parkfind-park-findings-hint-truncation-and-chores-while-parked.md"
  - "backlog/tasks/task-46301 - navstuck-M4-seed-2800-nav-stuck-analysis.md"
  - "backlog/tasks/task-47000 - nextprs-next-upstream-PR-candidates-after-Fire-Hit.md"
  - "backlog/tasks/task-47400 - barbstall-Neo-Barbarian-stall-after-Den-of-Evil-from-the-code.md"
  - "backlog/tasks/task-47600 - barbplan-Barbarian-level-plan-proposal.md"
  - "backlog/tasks/task-48100 - lpprogram-level-plan-for-every-class-program-spec.md"
  - "backlog/tasks/task-48800 - apiinv-native-client-API-inventory-and-v1-contract-proposal.md"
  - "backlog/tasks/task-48801 - gearschema-gear-tables-schema-2-re-extraction-note.md"
  - "backlog/tasks/task-50200 - standin-earned-run-player-stand-in-design.md"
  - "backlog/tasks/task-50700 - baalverify-independent-verification-of-the-Baal-kill-credit-upstream-PR.md"
  - "backlog/tasks/task-50902 - mergereh-rehearsal-of-the-held-0.1.8-merges.md"
  - "backlog/tasks/task-52602 - briefv2-owner-brief-v2-for-the-0.1.7-cut.md"
  - "backlog/tasks/task-52603 - cut019plan-0.1.9-stack-plan-merge-rehearsal-and-evidence-plan.md"
  - "backlog/tasks/task-53100 - runfabort-Mac-soak-run-F-abort-diagnosis-and-run-G-plan.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Each closed card names the file and merge commit that fulfil its criteria on origin/main
<!-- AC:END -->

## Criteria check (V, read on origin/main 2026-12-12; section numbers are the doc's own)
- 25738 setup-failures review: register sec 1-2; rules that did not prevent, sec 4; ranked set and what-not-to-build, sec 5.2-5.3; first three cards table with title, owns, size, sec 6.
- 27610 neo checklist: 15 numbered checks, log paths line 6, update-path and failure-report and publish sections.
- 27700 sandbox roll: sec 2 build, sec 5 roll and order, sec 6 verification, sec 7 rollback, sec 8 owner steps.
- 27720 hardcore scope: sec 1 existing, sec 2 targets, sec 3 gaps, sec 4 sized proposal.
- 27963 storage survey: category table line 14 with done vs owner candidate, keep list line 31, commands as text; cleanup log sec 1-7 path and size per removal.
- 27964 cleanup log: table at line 450 with source, destination, files, GB.
- 27975 gate plan: per gate sec 1-6 checker pattern, producer, earliest MET, GATE line; table line 79; timeline sec 8; owner-only sec 9.
- 29010 pass 2: area table lines 7-16 with files and GB; owner lists from line 27.
- 31290 decomp61b: V read sec 1, V run sec 2, touched monsters sec 3, upstream state and rebase sec 5.
- 33651 night preflight: go/no-go table line 5.
- 34150 glossary proposals: entries sec A-B, conflicts sec C.
- 35100 cut rehearsal: sec Result (scratch clone, V), evidence files line 34, owner commands line 47.
- 36770 decomp70: tags S / V read d2d / D lines 3-5; no V run claim line 18.
- 43501 held integration: doc with 4 sections.
- 43701 clvl30: allocator trace sec 2, tables sec 3, banking sec 1 and 4, minimal change sec 5, gates sec 6.
- 44200 run-E gap: Verdict and Facts and Consequence sections.
- 45400 park findings: 31 quests measured sec 1; chores verdict with goal.go and playcap.go lines sec 2.
- 46301 navstuck: Verdict section.
- 47000 next PRs: tags line 7, ranked table sec 1, brief outline for top two sec 5.
- 47400 barb stall: ranked causes sec 2, owner checks sec 3.
- 47600 barb plan: today's rows sec 1, proposed rows sec 3-4, tables_hash note line 10.
- 48100 level-plan program: order sec 1, slices and evidence sec 2, guard and lint sec 3, wording sec 4, three cards sec 5.
- 48800 API inventory: endpoints sec 1, JS-only logic sec 2, auth sec 3, v1 contract sec 4, compat sec 5, effort sec 6, release plan sec 7; tags used throughout.
- 48801 gear schema 2: scratch measurement sec 3 (V run), rule off vs on sec 4, plan sec 5.
- 50200 stand-in: inventory sec 1, policy and owner decisions sec 2, tapper config sec 3, tests sec 4, effort and label effect sec 5; tags line 3.
- 50700 baal verification: re-run sec "What was re-run (V run)", verdict and ranked findings.
- 50902 held merge rehearsal: table of 19 merges.
- 52602 owner brief v2: the v2 brief, sec 1-2.
- 52603 0.1.9 stack plan: candidate table with status, hash, owner decisions sec 1; merge order, conflicts, hash chain sec 2-3; ADR 0037 evidence plan sec 4.
- 53100 run-F abort: root cause with V tags sec 1-2; relaunch options with exact command sec 3 and line 49.
## Reverted (left open)
- 41600 night readiness: rows 6 and 8 are WATCH and "see below", not OK or FAIL.
- 43400 wseals: card names "three questions" but neither card nor doc lists them.
