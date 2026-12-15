# Area pilot bot/vault: the baseline, and what to measure after ten cards

> status: BASELINE taken 2026-12-14 (card areavault-pilot). The "after" column of section 2 is empty on purpose: it is filled when ten vault cards have gone through the area. Plan: [areas-proposal-2026-12-14.md](../research/areas-proposal-2026-12-14.md).

Rule status: the import rule of `go test ./tools/areas` is blocking for `bot/vault` from its first day (owner decision 2026-12-14, popup, card areadec-06; the card's result line is written by the coordinator).

Tags: **V** = run in this job on 2026-12-14 on the worker host, command named; **U** = not measured yet. No game, no live run, no memory write: this record is about the code base, not about play.

## 1. What changed for a vault session (V)

| | Before: the bot lane | After: the area | Command |
|---|---|---|---|
| Tracked files to consider | 2,899 | 162 | `python3 -I tools/areas/areagraph.py scope bot/vault` |
| Go lines without tests | 204,155 | 20,659 (16,406 in the area's own packages, the rest its files inside `cmd/d2bot`, `internal/loot`, `internal/lootrules`, `internal/town`, `internal/bot`, `internal/env`) | same |
| Go lines with tests | 382,922 | 35,773 | same |
| Packages the area's code compiles against | no bound | 17 outside itself: 15 core, `internal/appetite`, `internal/cubejobs` | same |
| Instruction text special to the subject | none (the bot lane file is a draft for 107 packages) | `lanes/bot/vault/CLAUDE.md`, 28 lines | `wc -l` |
| Own tests as CI runs them (short, no game tables, `-p 1`) | no named set; the lane's 107 packages take 429 s the same way, 295 s of it `bot/loop` | 12 packages, 12 s wall (of which `internal/ether` 9 s), largest process 183 MB | `python3 -I tools/areas/area.py test bot/vault` |
| The vault tests inside the big packages | part of whole-package runs | about 30 s with a `-run` filter (`cmd/d2bot` 4.9 s, `internal/watch` 6.4 s, `internal/bot` 4.7 s of test time; the rest is compiling) | the command in the area file |
| Import edges to other bot areas | not known | 8, each listed with a reason in `tools/areas/allow.tsv`; a ninth fails `go test ./tools/areas` | `go test ./tools/areas` |
| Knob file of the subject | `internal/env/tuning_loot.go`, 15 of the 109 vault branches of the last 30 days edited it | `internal/env/tuning_vault.go` (15 knob registrations, moved unchanged) | `python3 -I tools/areas/areagraph.py hotfiles --slice vault` |

Behaviour unchanged by the pilot's code step (card areavault-knobs), each value identical on main before and on the branch after (V): `go run ./cmd/effcfg --app` hash d7bdc011c09b (the pin in `release/gates.json`); `go run ./cmd/effcfg --lab` hash aa50190f7ee0; `go run ./cmd/effcfg --app --check` exit 0; `go run ./cmd/d2scenario setup-golden` prints "setup golden ok"; `go run ./tools/knobdump` output byte-identical (same knobs, same order). The ship digest (`--digest --short`) changes, as it does for any change of a shipped Go file; it is report-only.

## 2. How vault work crossed the area, and the table to fill in

Baseline: branches merged in the 30 days from 2026-11-14 that touched a Go or Dart file of the vault slice (`bot/vault`, `api/vault`, `ui/vault`, `core/vault`, `lab/vault`). V, `python3 -I tools/areas/areagraph.py slices` and `history --area bot/vault`.

| # | Measure | Baseline (30 days) | After ten vault cards | Go when |
|---|---|---|---|---|
| 1 | Branches that touch the slice | 109 | | |
| 2 | Fully inside the slice | 22 (20 %) | | above 20 % |
| 3 | At most 2 files outside | 48 (44 %) | | not below 44 % |
| 4 | Share of their files inside the slice | 49 % | | not below 49 % |
| 5 | Median files per branch | 11 | | not above 11 |
| 6 | Branches touching `bot/vault` that also touch `api/vault` | 43 of 71 | | recorded (the three-card rule of the lanes plan decides this one) |
| 7 | New lines in `tools/areas/allow.tsv` | 8 lines at the start | | 0 new, at least 1 removed |
| 8 | Reds on main caused by a vault card | not counted before | | 0 |
| 9 | Files a worker says it had to read outside the area (from its report) | not asked before | | none, or a short list the area file then names |
| 10 | Job `area-tests`: ran on every vault merge and agreed with job `test` | job did not exist | | no disagreement |
| 11 | Rule test failures that were not a real new edge | test did not exist | | 0 |

The files outside the slice that vault branches edited most (baseline, V, `hotfiles --slice vault`): `internal/env/tuning_loot.go` 15, `internal/watch/funwire.go` 14, `cmd/d2bot/ladder.go` 8, `cmd/d2bot/d2dbackend.go` 8, `tools/uishots/serve.go` 6, `internal/watch/http_view.go` 6, `cmd/d2scenario/run.go` 6. The first is removed by card areavault-knobs. The others are shared mount and wiring files; the proposal (section 7) lists them as the next registration-file cards.

Who fills in the "after" column: the coordinator, from git (`areagraph.py slices --since <day the area file was first named in a brief>`), the merge queue log and the workers' reports. A measure that was not taken counts as no-go. Who decides: the owner, on this record.

## 3. Not measured here

| Unverified | Settle with |
|---|---|
| Whether a session that is given the area file reads less (tokens, files opened) | compare two worker reports on similar vault cards, one briefed with the file and one without |
| Test time and memory on the small box | `python3 -I tools/areas/area.py test bot/vault` there (it prints seconds and the largest process) |
| The job `area-tests` on GitHub | its first run after card areavault-ci merges |
