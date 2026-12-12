# 0.1.9 cut: stack plan, merge rehearsal and evidence plan (2026-12-10)

> status: plan, docs only. Rehearsal was done in a throwaway worktree (agent/cut019reh, deleted after this doc; nothing pushed or queued). Tags: V = run or read this session (command named), S = from a doc or the ready queue, U = estimate or judgement. Classic 1.14d. Companion to `docs/process/held-merge-rehearsal-2026-12-10.md` (Group 1), `docs/process/didle-0.1.8-board-2026-12-10.md` and ADR 0037.

## 1. Candidates for 0.1.9 (tips from the ready queue, V `git rev-parse` on 2026-12-10)

"Hash" = moves the effcfg `--app` hash alone on top of Group 1 (S queue notes; the stacked chain is section 2). Group 1 = the 19 held hash-neutral 0.1.8 branches; all are still unmerged (V `merge-base --is-ancestor`).

| Candidate | Tip | Status | Hash | Owner decisions / open items |
|---|---|---|---|---|
| w-dualwield (Group 1 base) | e704dddb8 | built | no | schema-1 gear cache gets a built-in pair fallback (skill ids 133/140/147), so the rule works WITHOUT re-extraction. |
| w-barb019 | 25a67ebb1 | built | yes (alone 3b452674f857) | Barbarian family option B and the 15/14 Andariel row are provisional (U). Left: BA4 buy-or-keep second one-hander (Go), earned runs, special-monster Bash split. |
| w-barb019b | c64d971fd | built | no | Barbarian recert row seeds 6300-6309, `gated:false`. The owner rejected the "to clarify" toolkit popup: ask in plain text. |
| w-bosscap | e6935e7b2 | built | yes (alone bd1ab4ff086a) | Is giving up player-visible (no "Gave up" needs-you row)? Are 12 failures and +2 levels right? Knobs `quests.spendCapFails` 12, `quests.spendCapLevels` 2, ship ON. |
| w-mercplayer | 5d5f585cd | built | yes (a08d6184d264 stacked) | Purse share 50 is the agent's pick (U). Cards 2-4, 7, 9 skipped. Andariel quest word (Done vs reward-pending) not read live. |
| w-mercplayer2 | 83affcd9c | built | yes (a147ba897d0b stacked) | `merc.autoHire` default 0. Red-before was NOT run (rule broken, S queue). |
| capbotrule | 790eb42ae | built, held | no (Go; ship digest moves) | Queue labels it 0.1.8. Board C21 says the bot rule and the 12 table reorders (C22) must ship in ONE release, so it rides with 0.1.9 unless all 12 tables go to 0.1.8. |
| capdata | c6070df5a | built for 4 of 12 tables (hammerdin x3, sorceress_normal30_atk) | yes | Remaining 8 tables (amazon_javelin, amazon_multishot_endgame90, assassin_fireblast, assassin_sentry, barbarian_frenzy_guide, druid_fire_guide, druid_tornado_endgame90, necromancer_poison_nova_sme): NOT STARTED, 8 allowlist lines stay. |
| opener1 | 76d1cad8a | built | yes (alone 4a71d1a0e2b3) | Owner decided 0.1.9. Conflicts only in `release/gates.json`. Which G1 rows use the default table: Sorceress row uses `-b`, not the default (S G1R section 8). |
| Per-class level plans (program doc) | none | spec only; lpguard, lpact2, lpbarb cards proposed | lpguard no, lpact2 and lpbarb yes | lpbarb overlaps w-barb019 (farmband family vs v3 row): coordinator question (a) of the program doc must be answered first. Other 5 classes: not started, about 19 nights (U, program doc). |
| clvl 31-45 continuation rows | none | spec only (`docs/research/past-clvl30-continuation-2026-12-10.md`) | yes if plan data (U) | Sorceress locked on `sorceress_normal30_atk` banks points from clvl 31; capdata's table change touches the same table. Owner decision pending. |
| Gear cache schema-2 re-extraction | none | not started | U (is the gear table among the 96 hashed files? not checked) | Not needed for the dual-wield rule (fallback above); only for exactness. |
| andyarms | f04ebcf17 | built, dark | yes (alone 31f25e7f3dc8) | Hold until a night reads the arms. Does NOT merge on the stack (section 3). |
| durielrow | 3448d9966 | built, `enabled:false` | U | Not in the shipped set. Not rehearsed. |

Not started and not in this stack: Amazon ammo supply, Assassin name bug, Druid/Necromancer rows (board C27-C31).

## 2. Rehearsal (V)

Throwaway worktree off current `origin/main` (608ddd0d0). Group 1 stacked in `queue-held.sh` order (19 branches, `--no-ff`), then the 0.1.9 branches in dependency order. Hash command each time: `env -u D2BOT_RUN go run ./cmd/effcfg --app` (hash only).

| # | Merge | Result | Resolution | Hash after |
|---|---|---|---|---|
| 0 | origin/main | n/a | n/a | not run at start (V 0.1.8 doc: bfaf8094fdc6) |
| 1-19 | Group 1 (tapskip ... drillrows) | clean except 2 | w-act4: `internal/saves/saves_test.go` keep both tests (HEAD's, then Act 4 words; shared closing braces between). w-act3: `internal/bot/campsim_objects_test.go` union of the `plain` list (adds "Durance stairs", keeps "Harrogath portal"). Same as the 0.1.8 rehearsal. | bfaf8094fdc6 (unchanged) |
| 20 | w-barb019 | clean | | 3b452674f857 |
| 21 | w-barb019b | clean | | 3b452674f857 (no change) |
| 22 | w-bosscap | clean | | dd9bc140ec0c |
| 23 | w-mercplayer | CONFLICT | `cmd/d2bot/glancewire.go`: keep HEAD's field block (gofmt-aligned) and add `MercClaimOffer func() bool`. `docs/automation-unlocks.md`: keep HEAD's Tidy sentence, append the new "Mercenary care" section. | a08d6184d264 |
| 24 | w-mercplayer2 | clean | | a147ba897d0b |
| 25 | capbotrule | clean | | a147ba897d0b (Go only) |
| 26 | capdata | CONFLICT | `internal/points/tables_test.go`: one hunk, the hammerdin test header: the two sides disagree (capbotrule's side says the table "breaks" the cap, capdata's says it "keeps" it). Took capdata's (the table is fixed). | faa6848f19ad |
| 27 | opener1 | CONFLICT | `release/gates.json` `config_hash` line only: took HEAD (the cut bumps it). | d22707d34e99 (`effcfg --app --check` holds) |
| - | andyarms | CONFLICT | `tools/provingground/golden/setup-banked.tsv`, `tools/provingground/scenarios/tiers.json` (golden: regenerate). Aborted, not on the stack. | n/a |

Hash by branch, alone on Group 1: barb019 +1 step (bfaf8094fdc6 to 3b452674f857), bosscap +1 (dd9bc140ec0c), mercplayer +1, mercplayer2 +1, capdata +1, opener1 +1; barb019b and capbotrule 0. The hash is a digest, so "by how much" has no size: every row above moves it, and the per-branch alone values are in section 1. Final stack hash d22707d34e99 (V) replaces `config_hash` in `release/gates.json` in the cut commit.

Checks (V unless noted):
- `labrun <worker host> -- nice -n 19 go vet ./internal/... ./cmd/...` on the 24-merge tree (before capbotrule, capdata, opener1): exit 0. Then per-package tests at nice 19: cmd/d2bot, cmd/d2scenario, internal/bot, combat, effcfg, gear, merc, plandata, questboard, scenario all `ok`. Final-tree result: section 2b below.
- Merc spend caps vs bosscap: stacked in the right order they merge clean and bot, merc and questboard tests pass. The player's Revive ignores both the purse share and the spend cap (S queue), so the two rules do not fight. Merge bosscap before mercplayer: mercplayer's card lists bosscap files in `owns:` (S queue, "drop after bosscap merges").
- Barbarian bands vs the dual-wield allowlist: barb019 deletes 4 allowlist entries from `internal/scenario/testdata/tier_attack_allowlist.json`; the scenario package has a stale-entry test, and it passes on the stack (V `internal/scenario` ok).
- Barbarian recert row vs andyrecert: `gated:false` in the seed data, so `andyrecert.sh drain` is unchanged (S queue: 20 queue lines identical, report omits Barbarian, `--include-ungated` rehearses). Not re-run here.
- capdata vs capbotrule: both touch the per-level cap tests; the one conflict above is a wording contradiction a human must keep consistent (V).
- Lab runs keep `merc.auto` 1; only the app preset lays 0 (S). So G1 (lab config) does not exercise the player-owned merc; the shipped-config G2 park run does (U).

## 2b. Final-tree check
Final tree (all merges above except andyarms), `labrun <worker host> -- nice -n 19 sh -c 'go vet ./internal/... ./cmd/... && go test -p 2 ./internal/points ./internal/plandata ./internal/buildlint ./internal/agency ./internal/legit ./internal/effcfg ./internal/scenario'`: vet exit 0; points, plandata, buildlint, legit, effcfg, scenario `ok`; **internal/agency FAILS** (`TestOffPlan/barbarian_whirlwind_maxed`: the "why" no longer names the skipped skill; `TestPlannerAgreementFixture`: fixture rows 31 to 33 for `barbarian_melee_normal30` at clvl 12, 18, 24 now read Double Swing, Double Swing, Frenzy instead of Bash, Bash, Bash; agreement 42 of 60). Cause: the same two tests fail on `agent/w-barb019` at its own tip (V, `go test ./internal/agency` on that tip), so it is a gap in w-barb019 (its data change needs the agency fixture and the TestOffPlan case regenerated), not a stack interaction. It is a blocker for queueing w-barb019: a card must regenerate the fixture first. Other whole-repo packages not run (small-box rule).

## 3. Order for the real cut (U)

1. 0.1.8 Group 1 first (already planned); tag.
2. Then, one PR each, in this order: capbotrule + capdata + the remaining 8 table reorders (one card, so a legal-rows replay shows 12 of 12 clean), w-barb019, w-barb019b, w-bosscap, w-mercplayer, w-mercplayer2, opener1. Each queue add bumps the hash; `release/gates.json` `config_hash` is NOT bumped per PR: the cut commit sets it to the final value (the queue's preflight may warn per PR, U).
3. andyarms and durielrow stay out until a night reads the arms.
4. Freeze: from the first evidence run on, no Go or data change. ADR 0037 and `release/gates.json` say `ship_digest_blocking` flips to true for 0.1.9 (S gates.json note), so ANY later Go change moves the digest and invalidates the evidence, not only data changes.

## 4. Evidence plan (ADR 0037; `docs/process/gate-evidence-plan-2026-12-10.md`)

Everything hash- or commit-bound is re-run. ADR 0037 item 5 let 0.1.7 inherit 0.1.6 evidence ONLY because it kept commit 1767faa24 and hash bfaf8094fdc6; 0.1.9 changes both, and 0.1.8 changes the digest, so nothing carries over except the tooling and the seed registry.

| Gate | What must be re-run on the 0.1.9 bundle | Cost (U) | Reuse |
|---|---|---|---|
| G1 | Andariel 8 of 10 per class on the shipping engine at the new hash: Paladin seeds 6100-6109 and Sorceress 6110-6119 (spares 6120-6123, 6130-6133). Both classes change: capdata alters both tables, opener1 the Sorceress default, merc and bosscap knobs both. Barbarian (6300-6309) is not gated; claim it only after its own 8 of 10 (3 nights, best earlier cell 2 of 8: expect no claim) | 2 nights; Paladin finishes night 1, Sorceress needed 2 nights for 10; 20 slots | Seeds, runbook, `andyrecert.py` report |
| G2 | Linux 8 h on the exact bundle: shipped-config park run plus the stand-in run, in parallel (the unlimited 00:00-08:30 window allows it). `soaked_version` to 0.1.9 and the globs renamed | 1 night, can share night 1 with G1 only if load allows (U; 39 on 16 cores at 13:00 daytime) | Harness |
| G3 | Mac 8 h on the final signed darwin bundle, shipped and stand-in runs on the Mac mini. Not in the night window, so it runs in parallel | 1 day. If the notarized bytes differ from the soaked bundle, re-soak | Script, binding check |
| G4 | Windows smoke of the exact zip, 30 min; owner must make the PC reachable | 1 h plus an owner action | none |
| G5 | Real-client update drill 0.1.8 to 0.1.9 (the real feed or signed draft assets); owner publishes or approves signing | 1 h agent time after the owner step | Doc shape |
| G6, G8 | Offline: regenerate; write `docs/releases/0.1.9.md` | minutes | n/a |
| G7 | Not hash-bound but code-bound: check `git diff <0.1.8 tag>..<cut> -- internal/quest/baaldone.go`; if empty the 0.1.7 or 0.1.8 evidence stands (the glob has no version). mercplayer2 reads that file's predicate and does not edit it (S queue) | 0 if unchanged | the doc |

Critical path: freeze day D, bundle built D; nights D and D+1 give G1 and G2 (G3 the same day on the Mac); G4 and G5 need the owner D+1 or D+2; earliest cut D+2. Each missed seed or tripwire costs one more night (S gate plan). Total heavy worker-host time about 2 nights plus the Mac day (U). Needs no whole-repo tests on the small box.

## 5. Open questions for the coordinator and owner

1. Does capbotrule ride with 0.1.9 (recommended) or go to 0.1.8 with all 12 tables?
2. Who does the remaining 8 table reorders (not started; Amazon, Assassin, Druid, Necromancer, Barbarian)?
3. Barbarian: keep farmband family option B (w-barb019) or the v3 row of the program doc (lpbarb)? One mechanism (program doc 3.1).
4. Bosscap and mercplayer numbers: 12 failures, +2 levels, purse share 50.
5. Claim Barbarian in the 0.1.9 notes? Recommend no (no 8 of 10 yet).
6. Land-or-skip: clvl 31-45 continuation rows and the gear schema-2 re-extraction (no card yet).
