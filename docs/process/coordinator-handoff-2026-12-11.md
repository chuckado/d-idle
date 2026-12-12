# Coordinator handoff, 2026-12-11 (d.idle autonomous coordinator, restart at 04:00 EST)

> status: written about 04:15 EST 2026-12-11 after the coordinator session restarted at 04:00 and lost its agents. Successor of `docs/process/coordinator-handoff-2026-12-10.md` (same template; read that one for the goal, the standing rules and the held-branch procedure, they have not changed). Distilled from the running log `~/.cache/tick/ready-queue.md` (RQ, 272 lines, outside the repo, line numbers cited), `~/.cache/tick/queue-held.sh` and its logs, `~/.cache/tick/held/`, memory files `d2-*.md`, `tools/mergeq.sh list`, `git log origin/main`, `tools/morning.sh` at 04:02. Tags: V = read or run by the author at about 04:05 from the cited source; S = taken from RQ or another doc, not rechecked; U = not read. Memory = `~/.claude/memory/<file>.md`. Host roles, not names: "the worker host" (16 cores), "the lab Mac" (M4), "the owner's laptop".

## 1. Release state

### 1a. Stable 0.1.7 (= the 0.1.6 rc contents)

- V: `release/0.1.7-prep` `d82b5d046` is local only in `~/code/d2lod-wt/cut017` (rooted at tag `didle-v0.1.6` = bot `1767faa24`). The 0.1.7 tag is NOT pushed. Config hash must stay `bfaf8094fdc6` (`go run ./cmd/effcfg --app --check`).
- V: 0.1.6 was published as a PRE-RELEASE at 23:30 12-10 (tag `didle-v0.1.6`, 8 assets, publishedAt 2026-12-11T04:26Z, RQ 236). This unblocks G5 (it was circular). 0.1.5 stays a Draft.
- Gate table, V from `tools/morning.sh` at 04:02 (gate check in cut017): G4, G6, G7, G8 MET; G1 MISSING; G2 PARTIAL; G3 MISSING; G5 MISSING. Missing=3, partial=1; the check says STABLE blocked.

| Gate | What is running / needed | Ends | Then |
|---|---|---|---|
| G1 Andariel table, Earned, 8 of 10 per class | Recert drain started 00:00 (`night.sh drain --go`, andyrecert ttl 31000): six Sorceress slots seeds 6110-6115, all running at 04:02 with "kill result: not yet" (V morning.sh). Paladin slots have NOT started (need night 2). | 08:30 hard stop | `andyrecert.py report --engine e882f88b --write docs/probes/andariel-table-e882f88b-2026-12-11.md` (checklist step 4). Six seeds cannot give a Sorceress MET (needs 10): expect PARTIAL (S: checklist). Owner decided 12-10 20:50: run recert AS IS (fresh clvl-1 hero, Earned label, no kit), word it honestly "standard setup / no kit" (RQ 159). Real risk: Earned heroes have not killed Andariel on the shipped engine in 11 attempts (RQ 154, 158; the broke-hero cause was the tapper re-tapping the optional Smith quest, fixed by w-tapskip which is MERGED, RQ 164-165, 202). Kit rows `recertkit f6057d822` exist as a NOT-ENABLED fallback labelled Unverified (RQ 162). |
| G2 Linux 8 h soak | Stand-in soak E (`linuxsoak5w`, WT=main-night, started 00:00): 24 of 48 samples at 04:00 (V). Record-only tripwire h4 warning "clvl 9 < 10" (does not stop it). | about 08:00 | `tools/linuxsoak-gate-evidence.sh ~/.cache/linuxsoak5/run-E > cut017/docs/probes/linux-soak-0.1.6-standin-2026-12-11.md`; last line must be `GATE G2:`; verify 48/48 and `stop exit`; then `tools/agentreap.sh --list` empty. |
| G3 Mac 8 h soak | Run C (shipped bundle, 12-10) full PASS 1-9 (RQ 97). Run F ABORTED at 4 h (tripwire 8: no merc hired 1802 s after Blood Raven; RQ 198-199). Run G started 22:09:37 with `TRIP_MERC_GRACE_S=999999` (same bundle sha 9860ced3, bot 1767faa24; RQ 207); at 04:00 it was in the sample loop (V, last line `merc=none`). | 06:09:37 | `MAC_LABRUN_HOST=<lab Mac> STANDIN_RUN=G tools/macsoak-gate-evidence.sh --fetch`, then the evidence command with `TRIP_MERC_GRACE_S=999999`, run-C + run-G. Merc tripwire is waived by the owner (decision 12-10, quoted in `docs/probes/mac-soak-runG-2026-12-10.md`): the rc did not claim the free Rogue (cause U; w-rogue added only a log line, RQ 211). |
| G5 update drill | Owner step: run the 0.1.5 to 0.1.6 update on the owner's laptop with the paste block `docs/process/update-drill-neo.md`, then `tools/updatedrill-evidence.sh PASTE --host macos` writes `docs/probes/update-drill-real-*.md`. Not done as of the last RQ entry (Neo items 14 and 15 pending RQ 134, 236). | owner | Without it G5 stays MISSING; the owner may waive it instead. |

Morning checklist (V, merged): `docs/process/morning-0.1.7-checklist-2026-12-11.md`; status screen `tools/morning.sh` (read-only; set MAC_LABRUN_HOST to see run G). Evidence generators are on main only (use `~/code/d2lod-wt/main-night`), not on the release branch: write their output into cut017 and commit there. After the evidence: `tools/didle-gate-check.sh didle-v0.1.7`, `effcfg`, `tools/didle-release-meta.sh didle-v0.1.7 --dry-run`. Tag push, signing approval and Publish stay the owner's (memory d2-publish-standing-auth). Fix lines 25, 38, 91 of `docs/releases/0.1.7-draft.md` in cut017 (Baal detection text, RQ 106). Several MISSING = no-go this week.

### 1b. 0.1.8 = Group 1 (Go-only, hash `bfaf8094fdc6` unchanged), queue script

Mechanism (V `~/.cache/tick/queue-held.sh`): `--go --merge-main [--from B] [--accept-tip]` queues each branch in its ORDER list through `mergeq add` (background), polls up to 40 min, STOPs on a failure, a stale tip, a dirty worktree or a merge conflict. Log `~/.cache/tick/queue-held/go-rest7.log`; the instance run at 04:01 was waiting on w-nofallback.

Merged (V: `git log origin/main` merges and `mergeq list`; branch refs of these are gone): w-tapskip, w-buildstamp, w-hop, w-act4, w-act3, w-act3b, w-act3chain, w-act2chain, w-gidskip, w-act5, w-seals, w-stairs, w-park, w-tidy1, w-nophone, w-whywait, w-dualwield, w-routetable, w-baalrestart (banner: changes the game start path for heroes past Baal, U keys r/n/h), drillrows. Plus docs branches (morning, notes018e, cut018plan and others).

| Branch | Tip (V) | State |
|---|---|---|
| w-nofallback | 521418334 (ORDER expects 433f10040: needs `--accept-tip`) | mergeq #2894 RUNNING since 03:50 (V); unknown classes get no rows plus an error, hash-neutral (RQ 190) |
| w-rogue | 223a898ad | HELD, logging only: names the gate that blocks the free Rogue claim; cause unfound (U, RQ 211) |
| w-lastchar | 68f5c6e02 | HELD: entrypoint/`didlebundle` resume the last played hero; U real Mac Stop+reopen (RQ 228, 233) |
| w-apiadd | 92b6b6f28 | HELD: /api/config contract 1.1, SSE topics, tipView, quest words; goldens regenerated (RQ 249, 257) |
| w-hirereader | 010413df5 | HELD: `Reader.Offers()` parses the d2d `menu` rows; reader only, no behaviour (RQ 259) |

ORDER tail after w-nofallback is w-rogue, w-lastchar, w-apiadd, w-hirereader (V ORDER). Later Group 1 candidates not in ORDER: w-gear2 `f68826f5f` (hash-neutral tests on w-dualwield, now merged: probably a trivial rebase), `hirecapture 633111d62` (read-only tool, NOT run), w-routetable merged. Open Group 1 ideas without a branch: drill.charselect.box, Decrepify (no curse state), sealPos, Baal restart B1 `okDifficulty` and B2 char-select key (w-baalrestart covers part), the `internal/boss/run.go` leader-preferring pick (w-act3b did Match.Prefer), a `Difficulty[0]` audit, the phone-home guards (w-nophone merged; fork TODO done: `didle/launcher-no-default-dsn e837dce3a`), journal portal step for the Canyon (spec only, RQ 129).
0.1.8 cut plan: `docs/process/cut-0.1.8-plan-2026-12-10.md` (V file exists; 11 owner decisions listed there; recommends a non-blocking reduced G1 recert since the ship digest is report-only in 0.1.8). Notes: `docs/releases/0.1.8-draft.md` (notes018e, merged).

### 1c. 0.1.9 stack (hash-changing, HELD, never queue before the 0.1.8 cut)

Plan `docs/process/cut-0.1.9-stack-plan-2026-12-10.md` (V). Order and tips (V `git rev-parse`; RQ for the content). The hash chain in the plan: `bfaf8094fdc6` -> barb019 `3b452674f857` -> bosscap `dd9bc140ec0c` -> mercplayer `a08d6184d264` -> mercplayer2 `a147ba897d0b` -> capdata `faa6848f19ad` -> opener1 `d22707d34e99` (RQ 200). Later tips moved the hashes again (mercplayer2 alone `a3b80fa2ba20` RQ 193, capdata2 `a8b1369c3e0e`, capdata3 `9ccf1f068457`, barb019d `06d044269a8a`, past30b `13db9790fd1e`), so the cut agent must recompute at the end.

| # | Branch | Tip (V) | What (S: RQ) | Patch / note |
|---|---|---|---|---|
| 1 | w-dualwield | merged | Frenzy/Double Swing need two one-handers (decomp80) | merged #2888 |
| 2 | w-barb019 | 25a67ebb1 | Barbarian farm band family, attack bands, kit rows (RQ 160) | on w-dualwield |
| 3 | w-barb019c | 739a644fe | agency fixture regeneration + derive.go note (RQ 204) | order: barb019 -> barb019c -> barb019b |
| 4 | w-barb019b | c64d971fd | Barbarian G1 recert row seeds 6300-6309 (RQ 166) | |
| 5 | w-barb019d | NOT COMMITTED | owner "Battle Orders first" (BO clvl 24, Frenzy 25), Andariel row 16/15, life 260 | patch `~/.cache/tick/held/w-barb019d-staged.patch` (+ README), base 033a3fa97; worktree `~/code/d2lod-wt/w-barb019d` staged |
| 6 | w-bosscap | e6935e7b2 | optional-quest spend cap, defaults 12/2 | owner decided 6 fails / +2 levels (RQ 218): a DEFAULTS commit on top at stack time, plus update the tests that count 12 |
| 7 | w-bosscap2 | 1ed63d217 | needs-you row `quest:gaveup:<id>` (hash-neutral, RQ 212) | |
| 8 | w-mercplayer | 5d5f585cd | `merc.auto`, claim order, 50 percent purse share (APPROVED RQ 197) | merge bosscap files drop at stack |
| 9 | w-mercplayer2 | 83affcd9c | `merc.autoHire`, merc:dead row, claim errand (RQ 193-194) | |
| 10 | capdata | c6070df5a | cap-correct Paladin x3 + sorceress atk tables | |
| 11 | w-capdata2 | e09f8d690 | 7 more tables | |
| 12 | w-capdata3 | 5042c9358 | cap-aware buildfile Expand | |
| 13 | w-farmgates, w-farmgates2 | 12b2ea7ef, 6ff2b95a2 | `Band.Gates`, hero stats at pick sites (hash-neutral, RQ 230-234) | |
| 14 | w-resistpen | 75befa35d | d2d readiness stops subtracting the resist penalty twice (RQ 272); owner-visible safety change: gate may open about 40 points less gear | red commit eb4734b5d |
| 15 | w-past30b | NOT COMMITTED (base 6ff2b95a2) | gated Nightmare farm bands, DISPLAYED floors -10/-40 | patch `~/.cache/tick/held/past30b/past30b.patch` + README, sha prefix 104eedb142f7 |
| 16 | w-mercprice | 07a6d934a | `TestHireStepReadyAtRealPrice`, wrong 360 Desert price docs | NOT committed: patch `~/.cache/tick/held/w-mercprice-staged.patch` + README, hash `a3b80fa2ba20` -> `2e723982ade9`; the docs correction is already on main (#2876) |
| 17 | opener1 | 76d1cad8a | Sorceress opener (hash 4a71d1a0e2b3) | conflicts only release/gates.json |
| out | andyarms f04ebcf17, durielrow 3448d9966 | | held until a night reads the arms (memory d2-018-release-split-decisions) | andyarms conflicts on goldens: OUT of the stack |
| other | capbotrule 790eb42ae | | hash-neutral bot rule for the cap (held 0.1.8 candidate? RQ 70; decide at the stack) | |

THE OWNSCHECK BLOCKER (V RQ 246, 263, 266, 272): a stacked card (a branch on top of unmerged branches) shows the predecessors' task files and stack files as "outside owns", so the pre-commit `ownscheck` fails. The classifier REFUSES widening `owns` into `backlog/tasks` (final: report, do not work around). NEVER `--no-verify`. The remedy that worked: save the staged work as a patch with a README under `~/.cache/tick/held/` (done for w-barb019d, past30b, mercprice) and commit it when the predecessors have merged to main (the stack merges one by one at the 0.1.9 cut). Open item on the stack: `agency` fixtures (barb019c fixed), the 0.1.9 cut must also refresh `release/gates.json` (conflict), and `ship_digest_blocking` flips to true for 0.1.9: nothing may change after the freeze (RQ 200). Open data work: 8 of 12 skill-cap table reorders, gear schema-2 cards C-E, other classes' level plans (`docs/research/levelplan-four-classes-2026-12-11.md`; its cap-break count is a FALSE ALARM per w-capdata4, RQ 270: only `barbarian_frenzy_guide` still breaks the cap).

## 2. Upstream PRs (psi29a/d2decomped)

Standing rules (memory d2-decomp-pr-standing-push, d2-pr-855-special): push decomp PRs and answer or fix CodeRabbit without asking; never reply to or touch the maintainer; up to 5 open PRs not counting #855; noreply owner identity plus trailer `Agent: Claude Code`, never `Co-Authored-By`; body leak-checked; fork pushes go to the private forge and the GitHub fork only, NEVER to the public `d2d-didle` repo (two stray pushes there on 12-10, both deleted, RQ 227, 265).

| PR | What | State (S: RQ at the cited line) |
|---|---|---|
| #855 | `--lockstep` and `--time-scale` | special; not counted (U: no change tonight) |
| #1041 | Baal kill credit (bit 14 for heroes outside the party/Act 5) | posted 12-10; CodeRabbit round 1: Major fixed `ca68cfa0d`, Minor declined and accepted; all builds green at 22:15; no maintainer comment (RQ 179, 185, 203) |
| #1042 | Meshif boat landing (spawn index 5) | posted; 2 rounds of CodeRabbit all fixed (`f3cb70d0d`); builds green except macOS Intel infra rerun; no maintainer comment (RQ 206, 227, 244) |
| #1043 | Gidbinn guardian's roll (champion alone or unique with mods, 3-6 fetishes) | posted; fixed `2c73da6f1` (range check, altar check, include-cleaner); 450/450 rows, 0 mismatches; threads unresolved (RQ 260, 265) |

Open slots: 3 of 5 used (V by count of the table, not rechecked against `gh pr list`). A watch agent (`a81d678e45bce6eb8`, now dead with the restart) polled #1041-#1043; the new coordinator must re-check each tick: `gh pr view <n> --repo psi29a/d2decomped --json state,reviewDecision,statusCheckRollup` (read only).

In verification: PR candidate 5 "Council rounds" (the death slot FUN_005bbc00 counts needy players over the WHOLE game; d2d ended the flail round at the first death). Fork `didle/council-rounds-pr 1c2249909` (private only), docs `docs/research/prnext3-council-rounds-2026-12-11.md`, draft `docs/upstream/drafts/council-rounds.md`. Independent reviewer result `councilverify` (merged, doc `docs/probes/`): PASS WITH CHANGES; a fixer agent was running when the session died (U: no result in RQ). Hooks the reviewer attacked: carry test and drop are oracle hooks, record bytes set by hand, "landed" always true. Do not post until the fixer's re-check says PASS (verify by reading the probe doc on main).

Dropped: Gidbinn drop trigger (first candidate): FAIL, the oracle attached the record by hand to every unit; real game attaches only to class 407; current upstream d2d already matches; retraction in `docs/research/decomp78-correction-2026-12-10.md` (RQ 183-184). Earlier dropped: Duriel Holy Freeze (memory d2-oracle-starts-at-changed-function). Merged upstream: #1034 Fire Hit (RQ 127).

Method lessons (memory d2-oracle-starts-at-changed-function; RQ 172, 183, 201, 253): (1) the oracle must derive state from the REAL path the game runs (real entry function, real attach, real spawn), never hand-bind records or stub the thing the PR changes; (2) compare per seed, not only as a set of outcomes (the guardian PR went from set to 450/450 per seed); (3) one independent Opus reviewer (d2-reviewer, singly) attacks the oracle before anything is posted, and a PASS WITH CHANGES means fix and re-check, then post; (4) make the test fail loudly without data (`D2_REQUIRE_DATA=1`; a SKIP exiting 0 hides failures); (5) re-author fork commits under the owner noreply identity before posting.

## 3. The native UI

- DECIDED 12-10 ~23:00: FLUTTER (owner: "I want a flashy ui"); Slint and Gio dropped; Raylib kept only as an escape hatch because the UI is a separate client of the local API (memory d2-ui-native-decisions; RQ 216, 241). No Electron, no webview, no CEF. Timeline: spikes now, BUILD AFTER the 0.1.7 cut.
- Memory gate 250 MB (owner 23:10; measured Flutter 115-176 MB). A separate effects budget stands: the flashy-slice glow costs about 19 percent CPU while the pointer is active, which breaks the pack's 3 percent glow gate (it holds at rest); relaxing the glow gate to a different number is an OPEN owner question (RQ 239).
- Docs (all `docs/research/`, V merged unless marked): `flutter-decision-pack-2026-12-10.md` (proposed ADR 0038 text, ui/ layout, CI, eleven week-one cards 54410-54420; agents never write `docs/adr/*`: owner or grill adopts), `flutter-codesign-recipe-2026-12-10.md` (sign each framework then the app, round trip through the extractor verified), `flutter-flashy-slice-2026-12-10.md`, `flutter-four-ideas-spike-2026-12-10.md` (lock-in LOW; four owner ideas inventory/minimap/game feed/idle corner window all workable), `flutter-client-api-gaps-2026-12-10.md`, `native-client-api-inventory-2026-12-10.md`, `native-ui-mac-bundle-2026-12-10.md`, `ui-mac-window-{slint,flutter,raylib}-2026-12-10.md`, `ui-fair-pixel-compare-2026-12-10.md`, `native-ui-next-steps-2026-12-10.md`, `idle-mode-trends-and-design-2026-12-10.md` (360x232 corner window, Ghost mode), `slint-decision-pack-2026-12-10.md` (reference only now).
- Updater: `w-symlinks 0b0598d3a` (darwin-only safe in-bundle relative symlinks in `internal/didleupdate/extract.go`, TASK-54005) is DONE and HELD (ships updater code; hash `bfaf8094fdc6`); `codesign --verify` of the extracted spike failed before the recipe, the recipe fixes it (V RQ 232). Decide where it queues (0.1.8 updater change vs build week).
- GUI rule: GUI programs only through `tools/guirun.sh` (private Xvfb); never open a window on or screenshot the owner's desktop or laptop; Mac window tests only on the lab Mac through `tools/labmac.sh`. Raylib leftover 150 MB at `~/maclab/raylibspike` on the lab Mac for the owner to remove (the owner's disk item, RQ 237). Lab Mac console was LOCKED (one paint only) during the Slint test: Retina and paced scroll remain unmeasured (owner step: unlock, attach a 2x display).
- Pending owner questions: the four-ideas viewer page (owner wanted to see the ideas as pictures; V artifacts of the earlier pictures: bake-off and fair compare are private artifacts, RQ 152, 186), the glow gate (above), one-day Flutter custom-painter spike on the owner's hardest worry (proposed 00:01, RQ 241; the owner may have answered since: U), the Flutter ADR adoption.

## 4. Owner decisions log, 2026-12-10 and 12-11 (memory files in brackets)

1. Release split: 0.1.8 = Group 1 (Go-only, hash unchanged); skill-cap table reorders and opener1 = 0.1.9; Council: keep all three kills, fix only the dead class-347 script plus the stairs click; andyarms and durielrow held [d2-018-release-split-decisions].
2. Stable 0.1.7 = rc contents; hash-changing branches wait [d2-stable-equals-rc-contents]. Windows 8 h soak is smoke only [d2-windows-soak-not-hard-gate]. Soak gate = park cleanly [d2-soak-gate-parks-cleanly].
3. Worker host unlimited runs 00:00 to 08:30 EST (replaces the 3-run cap) [memory d2-*-window-0000-0830, the worker-window note].
4. Barbarian: two-weapon kit from clvl 24 (shield and Bash until 23), then "Battle Orders first": BO at 24, Frenzy 25; extended Frenzy after clvl 30; War Cry a later meta unlock [d2-018].
5. Give-up: optional-quest spend cap 6 failures, lift after +2 levels (`quests.spendCapFails` 6, `quests.spendCapLevels` 2) [d2-018, 23:12].
6. Mercenary [d2-merc-player-managed-until-andariel]: player manages hire and revive at first; auto revive unlocks at the Andariel kill; buy-best auto hire unlocks at the Duriel kill; free Rogue claim is a PLAYER action; no grandfathering (Option B); purse share 50 percent APPROVED (`merc.revivePursePct`).
7. Den of Evil SoloPlay arm: drop the 1000-gold condition; no gold knob.
8. Recert runs tonight as is (fresh clvl 1, Earned label, honest wording); kit rows are a fallback, not enabled [RQ 159].
9. Park: a parked hero runs nothing queued (w-park merged); hint limit 200 with word-boundary cut [RQ 116].
10. Act 3 to 4 hop is automatic only after the first Mephisto kill [d2-act3-to-4-auto-first-kill] (act34auto merged).
11. UI: native drawn, Flutter chosen, memory gate 250 MB, build after the cut [d2-ui-native-decisions]. Raylib spike approved and done.
12. Tidy in ONE press (no preview, confirm) [RQ 110] (w-tidy1 merged).
13. Gidbinn: skip the leg by default (w-gidskip merged: `blade_old_religion` autoStart never; the player may still start it).
14. Config: dashboard edit beats automation; the shipped-closure digest is report-only in 0.1.8, blocking from 0.1.9 [d2-config-consolidation-decisions].
15. PR policy: up to 5 open upstream PRs, #855 excluded; standing push [d2-pr-855-special, d2-decomp-pr-standing-push].
16. Hardcore: a dial only, feats keep counting at weight 2 [d2-hardcore-dial-and-feats].
17. Owner said the 0.1.6 Neo checklist items 3-8, 13 worked; Barbarian reached clvl 10 and is on Cain (23:25, RQ 235); park banner verified synthetically, the owner reports when it occurs.

## 5. Open owner items (WAITING ON YOU, in the order to raise them; ask by popup, never hold)

1. G5 update drill on the owner's laptop (paste block `docs/process/update-drill-neo.md`), or waive G5. Snooze ended; this is first.
2. Glow gate: relax the 3 percent CPU glow budget (measured 19 percent while the pointer is active, 0 at rest) or make glow opt-in.
3. Four-ideas viewer page (Flutter ideas as pictures for the owner), and the one-day custom-painter spike on the hardest idea.
4. Remove `~/maclab/raylibspike` (150 MB) on the lab Mac; also `~/maclab/flutterspike` (about 4.4 GB) and the Mac's low disk (9.8 GiB free at 22:00, RQ 207).
5. Resist fix timing: w-resistpen changes when the Nightmare/Hell gate opens (about 40 points less gear on d2d): ship in 0.1.8 or at the 0.1.9 stack?
6. Council rounds PR: post after the fixer's PASS (standing approval covers it; ask only if the verdict is unclear).
7. Still open from the board (RQ 80, 118): Earned vs Verified wording and a 7-of-10 fallback; Radament/Duriel fidelity funding; glossary proposals #2722; next class; accept CHEATED Act 4 mechanics runs; w-baalrestart owner go (the note above); `merc.autoHire` unlock point wording; Gidbinn confirm; the watchdog copy (stop it?) and the orphan 0.1.4 engine pid on the lab Mac.
8. Parked: never raise Neo tests, M4 notification, questions system, scheduled agent jobs, vault knob.

## 6. Rules and gotchas learned (12-10 night)

- Agents get ONE report: after the final report they stop. Never let an agent wait for a mid-run answer; send corrections with SendMessage only while it still runs. A SubagentHandback waiter re-reported five times: never leave one running (AGENTS.private.md).
- WRONG-AGENT SLIP: the 250 MB gate went to the updater agent; check the agent id and name before every SendMessage (RQ 221).
- Stray pushes to the PUBLIC `d2d-didle` repo happened twice (meshfix, the PR watch agent): put "never push to d2d-didle; remotes are the private forge and the GitHub fork" in every PR brief; delete a stray branch at once (both were).
- `queue-held.sh`: default dry; `--go` queues in ORDER; a tip mismatch STOPs unless `--accept-tip`; `--merge-main` STOPs at a conflict (resolve by hand in the branch worktree, commit, update the ORDER tip, rerun with `--from`); the script treats a failed mergeq row as a stop even when stale (it stopped on the old #2857 entry; drop stale rows first); a restarted script has the OLD tips baked in.
- Stale FAILED mergeq entries: V now only #1971, #1973, #2352 remain failed (older dropped: #1767 #1895 #1898 #2673 #2684, RQ 144); weaker evidence on those three; decide to drop. `mergeq.py` accepts `--card` and ignores it (RQ 152). Run `mergeq add` from the ops checkout, in the background (2+ minutes), never from a worktree.
- /tmp full holds: the queue marks a branch "tmp full" at 93 percent tmpfs (#2827 held once); /tmp/claude-1000 (24 GB at 18:45) is the live session's own transcripts and must not be deleted while a session runs; scratch under other names is cleanable after 24 h only (RQ 133, 182). Ask a cleanup agent after the session rotates.
- Disk policy (RQ 250, V df 04:02: 105 GB free of 1.8 TB, 94 percent): the go build cache grows about 6 GB/h (49-69 GB); do NOT clean it during the 00:00-08:30 window (the drain, soak and merge gates need it hot); clean with `go clean -cache` after 08:30 or when free < 60 GB; stop launching builders below 100 GB. 143 worktrees (about 19 GB): the cleanup scripts are `~/.cache/tick/wt-clean.sh` and `cleanup.sh` (read first).
- Load was 37 on 16 cores at 04:02 (the recert slots plus agents): the preflight is slow (more than 100 s; `mergeq add` 2-3 minutes; the pre-commit preflight timed out once at load 50). Retry once, never skip hooks.
- The classifier denies are final (owns widening, pkill, force-push). Never `pkill`; use `tools/agentreap.sh <name>` and `agentrun.sh`.
- The watchdog: `d2-coordinator-watchdog.timer` on the worker host (every 5 min; alert at 40 min stale heartbeat, resume at 60 min via `claude --resume` once per 3 h; log `~/.claude/state/watchdog.log`; keep `~/.claude/state/coordinator.json` session_id current when the session is replaced). Its copy-session rule: ONE active coordinator; check the RQ first line before acting on ticks (RQ 1).
- Evidence rules: runs read Earned only if clean tree, pinned engine (`d2d.line20261209-e882f88b-linuxbuild`, flipped 23:30 per the plan; V `night.sh status` to confirm), zero writes after start; the M4 Act 2 runs (2800, 3800, 3801, relaunched 18:07-18:16) prove rc behaviour only (Unverified), never count toward G1 (RQ 156). 2800 and 3800 were cancelled at 20:3x (Andariel stall, broke hero root cause fixed by w-tapskip); 3801 was left running (U now).
- Nightly timers `d2-pg-nightly.timer` and `d2-nightly-race.timer` are STOPPED (V inactive); restart after 08:30 (section 7).

## 7. The next 24 hours (EST, 12-11 to 12-12)

| When | Step |
|---|---|
| now | First tick: ListAgents (expect 0 running: the restart lost them), CronList, `~/.cache/tick/status.sh`, `tools/mergeq.sh list` (V: only #2894 running), `df -h /`. Restart the agent count to 4 or more from the RQ and the lists above. Re-arm the tick crons. Check `queue-held.sh --dry` and, if no instance runs, restart `--go --merge-main --from w-nofallback --accept-tip`. |
| now | Reconstruct what died: the PR watch agent (a81d678e45bce6eb8), the Council fixer, w-farmgates2 runtime-red test, the notes and cut agents (U: check `git log origin/main` and `~/code/d2lod-wt/*` for uncommitted trees before starting duplicates). |
| 06:10 | Mac run G ends (06:09:37). `MAC_LABRUN_HOST=<lab Mac> STANDIN_RUN=G tools/macsoak-gate-evidence.sh --fetch` then the G3 evidence command into cut017 (checklist step 1); commit in cut017. Record the waiver wording. |
| 08:00-08:15 | Soak E ends (about 08:00): G2 evidence (checklist step 2). |
| 08:15 | Andariel table report (checklist step 4); read each miss; `tools/agentreap.sh --list` clean (the drain kills its own runs at 08:30). |
| 08:30 | Restart the nightly timers: `systemctl --user start d2-pg-nightly.timer d2-nightly-race.timer`. Then `go clean -cache` if free disk < 120 GB. Resume daytime tick; the unlimited run window closes. |
| morning | Owner: checklist step 6 (gate check, G5 drill or waiver, tag and push, sign approval, Publish). Then the post-pin queue "go" if still pending (the held branches above). |
| 12-11 daytime | Finish 0.1.8 Group 1 queueing (w-rogue, w-lastchar, w-apiadd, w-hirereader, w-gear2, w-symlinks decision), then the 0.1.8 cut per `cut-0.1.8-plan-2026-12-10.md`. Check #1041-#1043 each tick. |
| 22:00 | Night 2 slots for the PALADIN recert drain (the Sorceress drain tonight covers six of ten seeds; `andyrecert.sh drain` refuses starts 00:20-08:30, so slots start at 00:00 or earlier than 00:20; arm the soak/drain with `tools/night.sh pin` at 22:00 first, then `soak`, then `drain --dry` and `--go` at 00:00; `tools/night.sh status`). Re-pin `main-night` at 22:00 and re-record `~/.cache/tick/night-engine-commit.txt`; the old pin was f2da05a42. |
| 12-12 | G1 may reach MET about 12-12 (S). Barbarian G1 rows (seeds 6300-6309) wait for the 0.1.9 stack. |

Open questions for the next coordinator: who owns re-queuing the lost agents' branches (V list above covers every held branch with a tip); whether 3801 on the lab Mac is still running (U); whether the engine flip at 23:30 actually happened (V: drain started 00:00, so likely yes; confirm `readlink ~/d2d-lab/fork/bin/d2d.current`); this doc's tip table was read at 04:05 and the held tips may have moved.
