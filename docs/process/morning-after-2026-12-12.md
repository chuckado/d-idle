# Morning after the 2026-12-11 night: ordered plan (Sat 2026-12-12)

> status: PLAN, docs only; nothing here was run. Covers 08:30 EST onward after the 00:00 to 08:30 run (3 drain slots, seeds 6110 to 6112, plus the Linux stand-in soak, nice 19). Sources (all V, read in the repo today): [night commands](night-2026-12-11-commands.md), [worker restart plan](worker-restart-plan-2026-12-11.md), [oracle rerun sheet](oracle-rerun-night-2026-12-11.md), [0.1.7 owner checklist](cut-0.1.7-owner-checklist-2026-12-11.md), [0.1.8 readiness](cut-0.1.8-readiness-2026-12-11.md), `tools/morning.sh`, `tools/provingground/stallwatch.sh`, `tools/linuxsoak-gate-evidence.sh`; S = coordinator queue log. Classic 1.14d. Times EST. Heavy worker-host work stops at 08:30 or whenever the owner plays, whichever is first.

## 1. 08:30 read the night (agent, read-only)

    cd ~/code/d2lod-wt/nightrun && MAC_LABRUN_HOST=<mac> MAC_SOAK_OUT=<path> tools/morning.sh
    tools/night-precheck.sh          # GO/NO-GO rows; read before any new start

| Output | How to read it | Then |
|---|---|---|
| Night id from the state file | Must be `2026-12-12`; no state file means it guesses nothing | stop and find the folder by hand |
| One line per drain seed | RUN.txt `rc` = finished; `ttl window end, not a try` = cut at 08:30; `boss_killed` KILL or MISS | table below |
| `STALLED ROWS` banner, `INVALID-STALLED` | Stall watchdog (`stallwatch.sh`): the bot's virtual clock was unchanged for the limit in wall seconds; the watchdog appended `STALLED` + `INVALID-STALLED` to RUN.txt, TERMed its own run, exit code 75 (EX_TEMPFAIL). Neither a try nor a pass: never count it toward G1. Earlier S: seed 6111 froze at about 03:05 in a "roam: done" loop with the clock frozen | report seed, stall time and virtual second; does not change a row that finished |
| Linux soak samples, TRIPWIRE lines | 48 samples expected (8 h, 10 min cadence); any TRIPWIRE is a hard stop of that run | run the evidence tool below |
| Mac samples and verdict | one Mac soak; may be absent | G3 input only |
| `mergeq failed`, both timers, `slots alive` | cleanup gate for section 2 | section 2 |

Ledgers per seed (`~/.cache/andyrecert/night-2026-12-12/level.*-<seed>/ledger.jsonl`, found by morning.sh): record final clvl, last area, Andariel attempts and `boss_killed`. Then:

    python3 -I tools/provingground/andyrecert.py report --ledger <ledger.jsonl> --write docs/probes/andariel-table-e882f88b-2026-12-12.md
    tools/linuxsoak-gate-evidence.sh ~/.cache/linuxsoak5/run-night-2026-12-12

`linuxsoak-gate-evidence.sh` prints `GATE G2: MET` only when the full 8 h ran with no hard tripwire, final clvl reached the h8 floor and the bot and config bind lines match; otherwise `GATE G2: PARTIAL (reasons)`. A `10-vclock=FAIL...` reason is the virtual-clock check (same freeze family as the stall row); h4 clvl is record-only.

What each outcome means for 0.1.8 (U: judgment; the file `gates.json` and ADR 0037 decide):

| Night result | G1 (Andariel table) | G2 (Linux soak) | G3 (Mac soak) |
|---|---|---|---|
| 3 rows finished, any Andariel attempt, kills or not | PARTIAL: 3 Sorceress rows, no Paladin; below the 8 of 10 per class bar, so owner accepts partial or waives | n/a | n/a |
| Seeds end clvl below 18 in town, 0 attempts (last drain: clvl 15 to 17) | no G1 evidence; the farm-band fix is 0.1.9 (hash change), so a second waiver is the likely path | n/a | n/a |
| Stand-in clears Blood Raven and runs 8 h, MET | n/a | stand-in half MET for the 0.1.6 BUNDLE (V: the soak runs the 0.1.6 bundle, which has no w-brcount and no roamloop); it is a stand-in soak of the 0.1.6 build, NOT a test of w-brcount | n/a |
| Stand-in PARTIAL (h6 tripwire "Blood Raven not dead" again, or 10-vclock) | n/a | stays PARTIAL, as for 0.1.7 (expected again: the bundle has no w-brcount) | n/a |
| Mac soak clean 8 h | n/a | n/a | MET only for the shipped-bundle half unless a Mac stand-in also ran |
| Any STALLED row | row void, report as a bot bug | n/a | n/a |

## 2. Cleanup (08:30 to 09:00)

1. Wait for `slots alive` 0. Reap only registered processes: `tools/agentreap.sh andyrecert`, `tools/agentreap.sh linuxsoak5w`, `tools/agentreap.sh linuxsoak5e` for leftovers, then `tools/agentreap.sh --list` must be empty. Never `pkill`, never `kill` a pid you did not start. Do not reap while a soak is still inside its window.
2. Nightly timers: `d2-nightly-race.timer` (fires 23:10), `d2-pg-nightly.timer` (23:40) and `d2-gate-measure.timer` (01:30) stay STOPPED until the owner agrees; they would double manual runs. The night sheet's `systemctl --user start d2-pg-nightly.timer d2-nightly-race.timer d2-gate-measure.timer` is run only after the owner says so; ask in the report.
3. Play containers (`d2play-20261125q`, `d2play-20261108`, `d2play-20261128-sorc`) and the five old rebase test instances stay stopped unless the owner asks (`docker start <name>`). S: stopped by the owner at 11:05 on 12-11.
4. Move the night folders aside only by hand (the tools never move a run).

## 3. Heavy jobs, only when the owner is not gaming (agent, one at a time, nice 19)

Gate before every job: `labrun hosts` (load1 under 8 for oracle work, under 24 for a measured run), `labrun WORKER -- pgrep -af 'steamapps|Pixels'` must print nothing, `date`. If the owner starts a game or load passes the limit: reap by agent name and rerun later; a killed run is void.

| Order | Job | Size | Rule |
|---|---|---|---|
| 1 | Linux `-race` of main (whole repo; the two load-flaky tests, `TestPacingEndToEnd` and `TestRegistersAndReregisters`, first alone). Merge the flakes branch first if the owner wants it (test-only) | 30 to 60 min, up to 16 cores | alone: never with a drain, soak or any Wine job. U: the estimate. Owed since the whole-main verification skipped race |
| 2 | Imbue oracle rerun, steps 1 to 8 of the oracle sheet section 2.3 (`game 1-300 class` byte-compared to `pn5_imbue.expect`; parent diff 240 of 300 differ; tip 0; `elig` 11862 cases 0 differ; 1050 and the 1-960 mixed run) | minutes to tens of minutes each | worker host for the emulator, builder host for the two `drop-dump` builds; `tools/agentrun.sh oraclenight --ttl ... -- nice -n 19 ionice -c3 ...`; any count off by one is a failure |
| 3 | Council follow-up on #1051: registry rows in `docs/research/re/structs.tsv`, `e.view` in `council_rounds.py`, the 211 expect rows byte-identical | minutes | after step 2; light |

The oracle sheet limits the oracle runs to the night window; the owner's rule (S: worker host is also the gaming PC) now overrides it in the owner's favour: run them whenever the owner is away, and stop on play.

Imbue PR post, after a CLEAN rerun only: check `gh pr list --repo psi29a/d2decomped --author shatteredeagle --state open`. V today: #1051, #1049, #855 open. The limit counts PRs other than #855, so 2 of 5 are in use and the imbue PR may go. Rebase on upstream main, rerun `tests/test_drops`, push to `ghfork` only (no force), open only on the owner's go, read CodeRabbit after 10 minutes and answer it inline only. The agent never posts without the go. Note: the oracle sheet's own text still says a limit of 3 and "waits"; the coordinator's limit of 5 (not counting #855) is the current one (S).

## 4. The 0.1.7 cut after the owner's update drill (G5)

State (V, owner checklist): release branch `release/0.1.7-prep3` (local), tip `c28e7b594`, G1 and the stand-in halves of G2 and G3 WAIVED, G5 is the one hard gate and is MISSING until the drill. Tonight's results do not change 0.1.7.

| Step | Who |
|---|---|
| Drill on the Neo (install 0.1.5, `update_channel` rc, the paste block, send `~/didle-update-drill.txt`) | owner |
| A: `tools/updatedrill-evidence.sh` on a main checkout, writes `update-drill-real-<date>-macos.md`, must end `GATE G5: MET` | agent |
| B: edit `docs/releases/0.1.7.md` G5 bullet, status line, Known limits sentence | agent |
| C: read the wording, delete line 1 (`OWNER APPROVES WORDING`) | owner |
| D: commit evidence and notes on the release branch | agent if told |
| E: `git status --short`, `go run ./cmd/effcfg --app --check` (`bfaf8094fdc6`), `tools/didle-release-meta.sh didle-v0.1.7 --dry-run` (`channel=stable prerelease=false seq=8`), `tools/didle-gate-check.sh didle-v0.1.7` (all eight MET) | agent |
| F: tag and push `didle-v0.1.7` and the branch (admin bypass of the tag rule) | owner only |
| G, H: optional dry run, then approve the `sign` environment after reading SHA256SUMS and the sig | owner |
| I: publish the draft (not recallable in effect) | owner |
| J: main PR (release.json 0.1.7 seq 8 stable, notes, waiver and evidence files, gates.json edits) after publish | agent |
| K: say "go" for the post-pin queue (w-tapskip, Group 1 leftovers, the Blood Raven cancel-classification fix first) | owner |

If the drill fails: do not tag; nothing was pushed, nothing to undo; see checklist section 5.

## 5. Owner decisions in the morning, with the evidence that will exist

| Decision | Evidence by then | Agent recommendation (U) |
|---|---|---|
| G1 for 0.1.8: accept partial / waive again / hold a night | The 3-row andariel table file, per-seed final clvl and attempts, STALLED rows; the diagnosis `recert-time-budget` (S: the clvl 18 target of 344,008 XP was 12.8k to 14.6k short for the last drain, the cause being the lean loop) | Accept partial only if a row actually fought Andariel; otherwise waive again, with the farm-band fix as the 0.1.9 stack head (hash change `bfaf8094fdc6` to `49fee03806f0`, S). Hold only if the owner wants a Paladin row |
| Potion policy A for 0.1.9 (fewer heal-only portal trips; B mana ceiling, C leave) | `potion-spend-policy-proposal-2026-12-11.md` and `potion-open-questions-2026-12-11.md` (S: ~600 visits per run, 42% end under 100 gold, 1,438 of 3,373 visits are "heal below the resume line") plus tonight's gold and potion lines per seed | A, if tonight's seeds show the same spend; 0.1.9 only |
| Second-host ssh key (denied, S) | none new; the 11:32 placement rule moves work to the NAS and the Mac first | Owner restores the key or the work stays off the second host. Needed for G4 Windows smoke too (S: the lab Windows host key is also denied; alternative: owner runs `tools/winsoak.sh smoke` on their own PC) |
| Mac soak | the Mac sample count and verdict from morning.sh | If clean 8 h: G3 shipped-bundle half; whether a stand-in Mac run can overlap (U, host load was 18.9 on 10 cores): a second night otherwise |
| Farm band gates (minimum life for Tamoe + Pit 2, clvl 14 to 17: 126 caster / 168 martial) | S: prior-art note `band-life-gate-prior-art-2026-12-11.md` says the numbers match the only documented rule (9x and 12x clvl, tag U, written for clvl 31 to 45); SME says Pit 2 is the real risk; `farm-gates-extension-design-2026-12-11.md` | Keep the floors as U with the kit guards; no new potion-count gate (S: kit guards already cover it). Judge by tonight's deaths in the band, if any. 0.1.9 |
| Also open (S) | w-baalrestart go; rc first or stable direct for 0.1.8 (rc first, U); timers back on; containers | Timers and containers: only on the owner's word |

## 6. Order of the day (EST)

| Time | Step |
|---|---|
| 08:30 | section 1 (morning.sh, precheck, ledgers, evidence tool) |
| 08:45 | section 2 (reap, report timers and containers as waiting on the owner) |
| 09:15 on, owner away only | section 3 jobs in the listed order, one at a time |
| Whenever the owner sends the drill | section 4, agent steps A, B, D, E, J around the owner's C, F, H, I |
| Report to the owner | one summary: night table, G-gate readout, the five decisions of section 5 |
