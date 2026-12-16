---
id: TASK-74589
title: 'rel0110: prepare the 0.1.10 release candidate files (UI in the downloads)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-16T03:18:00Z'
updated_date: '2026-12-16T03:40:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: high
ordinal: 68846000
card: "rel0110"
no_milestone: "0.1.10 with the UI in the downloads (owner decision 2026-12-14); packing dry run 12 green (run 49707544490)"
branch: agent/rel0110
lane: now
verified: U
evidence: "go run ./cmd/effcfg --app prints 7b7012c6c52b (matches gates.json); bash tools/didle-gate-check.sh didle-v0.1.10 runs (G2-G5 MISSING, rc warns); leakcheck 0 hits"
result: "0.1.10 rc files written (release.json seq 11, notes, docs/releases/0.1.10.md); gates.json unchanged because effcfg --app already prints 7b7012c6c52b; nothing published or verified live; OWNER DECISION NEEDED on the G1 waiver carry-over"
owns:
  - "release/release.json"
  - "release/gates.json"
  - "docs/releases/0.1.10.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: dry run 12 (DIDLE_UI_PACK=true) passed every build job and the tars carry the UI: darwin bin/didle-ui.app (290 files), linux bin/didle-ui/ with exec didle-ui, windows zip without UI. The cut needs the release files, in the 0.1.9 style (card rel019, TASK-74452). The tag push, DIDLE_UI_PACK=true and the publish are the coordinator's and the owner's steps, not this card. Done when the boxes hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 release/release.json says version 0.1.10, next seq, channel rc, prerelease true, notes in the 0.1.9 style (short, honest: UI included, what was and was not run on a real download); release/gates.json config_hash equals what go run ./cmd/effcfg --app prints on the branch tip (re-read it, do not copy); G1/earned-gate wording is left exactly as it is and the notes state the status plainly (earned Andariel evidence: 1 GREEN of 3 judged earned Paladin runs with the P2-P4 treatment knobs on, which are not the shipping default; 0 of 2 in the earlier baseline; the owner's waiver of 0.1.9 does not automatically carry over: say that the owner must decide)
- [x] #2 docs/releases/0.1.10.md is written from git log didle-v0.1.9..origin/main (grouped in plain words: UI window and launcher, packaging, bot changes incl. the Andariel stage-portal/merc-feed/summon-cap fixes, tables v2 for Druid and Assassin, update path, CI and release tooling), with a Known issues section that is honest: Mac UI not yet launched from a notarized download by a person, Linux UI not drilled on clean distros, Windows download has no UI, ffmpeg pin from one CI run, H.264 video path untested on a real download, earned Act 1 evidence as above, sources tagged VERIFIED (how) or NOT VERIFIED; no private hostnames, home paths or secrets; tools/didle-gate-check.sh and tools/preflight-local.sh clean
<!-- AC:END -->
