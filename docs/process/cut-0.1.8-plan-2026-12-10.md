# 0.1.8 cut plan: Group 1 branches, gates, nights, commands (2026-12-10)

> status: plan, docs only, nothing in it was run by the author beyond the read-only checks marked V (card cut018plan). Template: the 0.1.7 cut docs ([commands](cut-0.1.7-commands-2026-12-10.md), [evidence](cut-0.1.7-evidence-collection-2026-12-10.md), [owner brief v2](cut-0.1.7-owner-brief-v2-2026-12-10.md)). Scope source: [board](didle-0.1.8-board-2026-12-10.md), [group1 status](didle-0.1.8-group1-status-2026-12-10.md) (G1S), [notes draft](../releases/0.1.8-draft.md), [ADR 0037](../adr/0037-release-gates-and-night-window.md). Classic 1.14d. Times EST.
> Tags: V = read or run by me on 2026-12-10 (merge queue list, `git rev-list` against origin/main `1e8b2161f`, `effcfg`); S = from another doc or card result, not rechecked; U = unverified or my judgment.

> UPDATE 2026-12-11 (owner popup, ready018b): 0.1.8 is cut as a release candidate (rc), not stable. G1 (Andariel, 8 of 10 Earned per class) is handled by real rows on the cut bytes, Paladin first, over several nights, after the tag; no waiver, no rule change, no save-resume. Section 5 items 1 and 3 are decided accordingly (below). The order, the rc versus stable gate table, the exact rc command list and the pre-cut merge list are in [cut-0.1.8-readiness](cut-0.1.8-readiness-2026-12-11.md) sections 3 to 8; where this plan says otherwise (sections 1, 2b G1 row, 3, 7), the readiness doc wins. Section 4 commands stay valid with `channel` rc.

## 0. What 0.1.8 is

Owner decision 2026-12-10 (popup, S: memory `d2-018-release-split-decisions`, G1S header): 0.1.8 is the hash-stable, Go-only Group 1, config hash `bfaf8094fdc6`. Group 2 (skill cap table reorders, opener1; hash-changing) is 0.1.9 with fresh G1 to G5. V: `go run ./cmd/effcfg --app --check` on origin/main prints `bfaf8094fdc6` today. V: `release/release.json` is still 0.1.6 seq 7 rc and no tag `didle-v0.1.7` exists on origin yet (`git ls-remote --tags origin` ends at `didle-v0.1.6`): this plan assumes 0.1.7 is tagged first, and every date below slides with it.

## 1. Branches: in, still held

### 1a. Already on origin/main (V, `git log origin/main --grep`)

| branch | what | note |
|---|---|---|
| w-hop | Warriv/Meshif hop waits for the right quest bit, per-difficulty read | merged |
| w-act4 | quest words 26/27 swap, Act 4 to 5 hop clicks the Harrogath portal (object 566) | merged #2847 |
| w-act3, w-act3b | Council script (345/345/346), orb stairs click, Council target prefers leaders (SU 26,27,29) | merged #2851, #2854 |
| w-tapskip | stand-in tapper gives up an optional quest after two parks | merged; stand-in only (`internal/scenario`, `DIDLE_DEV`, U that it never runs in a shipped hero) |
| w-buildstamp | build stamp | merged |
| already in 0.1.7/0.1.8 text | parkhint, stat35, resistown, placerwire, act34auto, act3town, cfgorder, hcwire, shipdigest (S: plan section 1) | merged earlier |

### 1b. Group 1 still unmerged (V: `git rev-list --count origin/main..agent/<b>`; tips V `git rev-parse`)

| branch (tip) | ahead | player-facing | in queue |
|---|---|---|---|
| w-act3chain (`f73569503`) | 3 | Khalim's parts picked up first, Cube counted in stash, wrong-level object search fails fast, Gidbinn to Ormus | #2857 queued, ready (V mergeq) |
| w-gidskip (`3bdb99332`) | 3 (stacked on act3chain) | Gidbinn leg never auto-starts | not queued |
| w-act2chain (`15856aee3`) | 2 | tomb search starts at the right tomb | not queued |
| w-act5 (`a519a5f01`) | 3 | Baal walking form wait, portal click retry, wave block set | not queued |
| w-seals (`1d93024aa`) | 2 | seal boss must die, 3 rounds then report | not queued |
| w-stairs (`64a854fc8`) | 1 | Summit stairs two clicks | not queued |
| w-park (`866c409e5`) | 1 | parked hero runs nothing queued | not queued |
| w-tidy1 (`1d4e9570c`) | 2 | Vault Tidy one press | not queued |
| w-nophone (`7f899590a`) | 2 | no engine crash-report env | not queued |
| w-lastchar (`68f5c6e02`) | 2 | app reopens on the active hero | not queued; not named in G1S or the draft (U: add to notes) |
| w-dualwield (`e704dddb8`) | 4 | Frenzy/Double Swing need two weapons; needs re-extracted gear cache | not queued |
| w-whywait (`36510954d`) | 2 | held quest says why it waits | not queued |
| w-routetable (`4f61342ed`) | 1 | server route test only | not queued |
| w-baalrestart (`769efe3be`) | 1 | answers the difficulty box after Baal | not queued; owner go needed (section 5) |
| drillrows (`4b28465e8`) | 2 | none (eight CHEATED proof rows) | not queued |

Queue at the time of writing (V `tools/mergeq.sh list`, in the ops checkout): #2857 w-act3chain, #2856 raylibmac, #2858 drillsteps, #2855 readme016 queued; w-act4, w-act3 (#2851), w-act3b (#2854) merged. G1S said "all eight unmerged": that is stale for w-hop, w-act4, w-act3.

### 1b2. Added 2026-12-11 (notes018f; verify at the cut)

- Merged since 1b: w-lastchar (app reopens on the active hero), w-hirereader (reader only), w-apiadd2 (API additions, goldens additive). All hash-neutral `bfaf8094fdc6` per their cards.
- MERGED to origin/main (checked 2026-12-11): agent/w-brcount `eaecc7f01` (Blood Raven own-exit counting; bot behaviour change, owner decided to ship in 0.1.8) and agent/sockpath `552fa4d37` (control socket falls back to a short path; whole didlebundle and d2d-container packages verified on a long temp dir). Their PENDING MERGE markers were removed from the draft.
- Waived 0.1.7 gates to re-test: G1 Andariel evidence and stand-in soak progression (G2/G3); the soaks need the Blood Raven fix in the pinned bytes.

### 1c. Held out of 0.1.8 (V `rev-list`; reasons S)

- Hash-changing, 0.1.9: opener1, andyarms, skill-cap reorders, w-bosscap/w-bosscap2 (spend cap 6/2 defaults commit pending at the 0.1.9 stack), w-barb019*, w-capdata2/3, w-past30, w-farmgates*, w-gear2, w-mercplayer*.
- Held by owner: andyarms and durielrow (until a night reads the arms), w-rogue (HELD for the 0.1.9 merc player decision, V commit subject).
- Unclear for 0.1.8 (U, ask the coordinator): w-nofallback (unknown class gets no plan rows; Go behaviour in `internal/bot/plan.go`, effect on the hash not stated) and w-symlinks (`internal/didleupdate/extract.go`, Mac update extractor accepts in-bundle symlinks; it touches the update path that G5 exercises, so if it ships it is a G5 item).
- Not yet built: w-decrepify, w-sealpos, w-baalprog B3 to B7 (G1S section 3).

Merge rule (S: held rehearsal): resolve the two known keep-both test conflicts (`internal/saves/saves_test.go`, `internal/scenario/campsim_objects_test.go`; V: w-act3/w-act4 merges already resolved them); after EVERY merge re-run `env -u D2BOT_RUN go run ./cmd/effcfg --app --check` (must print `bfaf8094fdc6`; cfgscope finding: the hash depends on `D2BOT_RUN`). Branches that do not state a hash in their card (w-hop, w-act3, w-act4 merged; w-baalrestart, w-whywait, w-lastchar, w-park open) are checked after the merge, not on faith.

## 2. Gates for 0.1.8 (ADR 0037, `release/gates.json`)

### 2a. What "report-only in 0.1.8, blocks from 0.1.9" means in practice

V `release/gates.json`: `ship_digest_blocking: false`, `ship_digest` unset. V `docs/process/ship-digest.md`: `tools/didle-gate-check.sh` prints a `ship digest:` line; with `ship_digest` set and different it prints `WARN` and the exit code does not change. V today: `effcfg --digest-diff 1767faa24 HEAD` lists 52 shipped files changed or added since the 0.1.6 rc, including `internal/boss/act1.go`, `act2.go`, `act3.go`, `encounter.go`, `run.go`, `script.go`, `internal/nav/pads.go`, `internal/combat/fighter.go`, `internal/bot/loop.go`, `cmd/d2bot/boss.go`. So for 0.1.8:

- The config hash match is the only commit binding the gate script enforces (`config_hash`). The digest cannot fail the tag.
- Evidence bound to `1767faa24` (the 0.1.7 evidence) will print a digest WARN if `ship_digest` is set to the soaked commit's value. The WARN is the honest statement "these bytes were not soaked". It does not block the 0.1.8 tag.
- From 0.1.9 the flip makes the same mismatch block. So 0.1.8 is the last release where reusing old evidence is tolerated by the tool; the plan below does not rely on that for the soaks.

### 2b. Gate table

| gate | must re-run for 0.1.8? | why | plan |
|---|---|---|---|
| G1 Andariel table (8 of 10 per class, shipping engine) | The tool does not force it (hash equal, digest report-only). My recommendation: re-run a reduced report-only recert, not a hard gate (U, owner decides, section 5 item 3) | A Go-only fix that touches `internal/boss` (act1/act2/act3 scripts, run.go, encounter.go), nav (`pads.go`) and `cmd/d2bot/boss.go` changes shipped boss paths. The Andariel fight itself is `act1.go`/`encounter.go`; w-hop changes only the hop after the kill, but the digest cannot tell which files matter. The 0.1.7 table is bound to commit `1767faa24` and engine pin `e882f88b` (S: cut-0.1.7 evidence doc) | Keep the 0.1.7 G1 file as carried evidence with a WARN line and a plain note in `docs/releases/0.1.8.md`; add a smaller Earned recert (4 Paladin, 4 Sorceress seeds on the pinned build, one night) whose result is written but does not block, so a regression in the Andariel path would at least be seen |
| G2 Linux 8 h soak, shipped config (park cleanly) plus stand-in | Yes | The file globs use `{soaked}`; for 0.1.8 set `soaked_version` to 0.1.8, so the old `linux-soak-0.1.6-*` files stop matching (V gates.json). The soak exercises park, w-park, w-tidy1, w-nophone and every changed loop file | one night, both runs concurrently (ADR 0037 item 3 allows unlimited heavy runs 00:00 to 08:30) |
| G3 Mac 8 h soak, final bundle | Yes | Same glob rule; also w-lastchar and the entrypoint changes only show on the real bundle | two M4 runs (shipped config, stand-in), see section 3; the soaked darwin tarball must be the bytes that ship (S: gate-evidence-plan) |
| G4 Windows smoke (30 min, `tools/winsoak.sh smoke`) | Yes | New bytes; w-nophone and w-lastchar touch `cmd/didlebundle` (launcher) | owner's Windows box or the lab Windows host (U which), 30 min |
| G5 update drill, real client, 0.1.7 to 0.1.8 | Yes, and it is the first drill between two published releases (S: plan section 3) | `docs/probes/update-drill-real-*.md` glob matches the 0.1.7 file too; the 0.1.8 file must be added alongside and every match needs `GATE G5: MET` | after the 0.1.8 draft or rc exists; same owner steps as 0.1.7 evidence section 5; if w-symlinks ships it must be on the Mac client |
| G6 offline release-file tests | Re-run (cheap) | | `tools/didle-release-meta_test.sh`, `tools/didle-release-files_test.sh` |
| G7 Baal unlock | Re-evidence, see 2c | w-baalrestart changes the restart path | |
| G8 release notes | Yes | `docs/releases/0.1.8.md` from the draft | after the player-wording review in section 6 |

### 2c. G7 and w-baalrestart

V `docs/probes/baal-unlock-faithful-2026-12-10.md`: the 0.1.7 G7 line is `GATE G7: MET (detection and Nightmare unlock ... restart into Nightmare NOT claimed: decomp76 B1/B2, fix held for 0.1.8)`. The glob `docs/probes/baal-unlock-*.md` matches every file, and every match needs the marker, so a new restart file must also carry `GATE G7: MET` or PARTIAL; a PARTIAL file makes the whole gate PARTIAL (V gates.json logic, evidence doc section 0). Do not add a PARTIAL file unless the owner wants to see PARTIAL.

What becomes verifiable (S: G1S row w-baalrestart, D76 U3):
1. Offline (unit, already on the branch, S: 6 of 8 subtests plus `TestOkDifficulty` were red before): `okDifficulty` accepts Nightmare after progression >= 5, and the character-select code answers the difficulty box. Re-run on the merged tree.
2. Tests to add (U, my proposal): (a) a table test driving the synthetic Baal-kill save (word `0x28 = 0x2001`, progression byte `5*(d+1)`, D76 section 4 bytes; the faithful fixture still writes `0x8001`/progression 0, G1S says so) through detect, restart, box answer and `okDifficulty`, per difficulty; (b) a regression test that a hero at progression below 5 never sees the new branch (the "every managed start" risk); (c) a test per class (Paladin, Sorceress) that the key choice is data, not a literal (AGENTS build-flexibility rule).
3. Live: `drill.charselect.box` (G1S section 3 item 4: not built; card spec exists): hero with progression >= 5, start at character select, Return, expect the box, record the screen name and which of R/N/H work (D76: keys are d2d code reads, game.exe hotkeys U). CHEATED setup row, one instance, about 0.5 night. Without it "restart verified" cannot be said.
4. Still unverifiable: a real Baal kill's on-disk bytes (D76 Q6, U) and the exit path from level 132 (D76 U6). w-baalprog B3 to B7 changes what the G7 fixture asserts; it is not in Group 1, so G7 for 0.1.8 claims at most "detection from a synthetic save; restart box answered in a lab character-select drill (CHEATED)", never "earned Baal restart". Owner decision whether that earns a MET marker (section 5 item 5).

## 3. Nights schedule

Window: worker host unlimited concurrent heavy runs 00:00 to 08:30 EST (V ADR 0037 item 3); per-package `nice 19` any hour. One instance per agent, hidden instances only (S: AGENTS.private). Dates are relative to T0 = the night after the Group 1 merge and the pin (`tools/night.sh pin`, 22:00; V `tools/night.sh` header). Calendar guess in section 7.

| slot | where | what | notes |
|---|---|---|---|
| T0 evening | the worker host at nice 19 | merge the Group 1 queue; whole-package `go test -short -count=1 -p 1 ./internal/bot` on the worker host, vet, gofmt, effcfg check | G1S item 6 was never done (U) |
| N1 00:00 to 08:30 | worker host | (a) Linux stand-in 8 h soak (`night.sh soak`), (b) Linux shipped-config 8 h soak, (c) reduced recert drain (`night.sh drain`, 4+4 seeds, refuses after 00:20: a Sorceress slot needs 490 min, V night.sh), (d) the CHEATED drill rows (section 4 list) on hidden instances i1..i5 (capacity: `tools/capacity.sh --add`) | runs (a)(b) bind pinned commit; (c)(d) fit the 3-run limit lifted by ADR 0037 but one core per instance: check load |
| N1 in parallel | Mac M4 | G3 run C (shipped config) 8 h | started in the evening so it ends in the same night; C and F ran on the same box in 0.1.7 (V evidence doc section 4); whether both can overlap is U, plan two slots |
| N2 | Mac M4 | G3 stand-in run F (about 8 h) | only if C and F cannot overlap |
| N2 | worker host | rerun anything that read VOID or Unverified; `drill.charselect.box` and the first G7 restart row | fix pack from N1 goes in the pin first |
| any day | Windows, owner or lab | G4 smoke on the built bundle | needs the bundle |
| any day | owner | G5 drill | needs the draft/rc assets |

Nightly timers (`d2-pg-nightly`, `d2-nightly-race`) stay stopped during the window (V runbook).

## 4. Commands

Binding rule (V cut-0.1.7 commands doc): `tools/didle-gate-check.sh` reads evidence from the TAG's tree, so every evidence doc must be committed on the release branch before the tag. Difference from 0.1.7: 0.1.7 branched from the 0.1.6 tag because it shipped the rc bytes. 0.1.8 ships new Go, so the release branch must contain the Group 1 code. The plan: branch from the 0.1.7 tag (keeps the version metadata lineage), then merge the pinned main commit that holds Group 1 (not a cherry-pick of 15 branches). Option B is branching straight from the pinned main commit; both give the same tree, so pick the one the owner prefers (section 5 item 8). Never queue the release branch in the merge queue.

```
cd ~/code/d2lod-bot && git fetch origin --tags
# 0. the pinned commit (written by night.sh pin) and the pre-checks
PIN=$(cat ~/.cache/tick/night-engine-commit.txt)
git -C ~/code/d2lod-wt/main-night rev-parse HEAD            # must equal $PIN
env -u D2BOT_RUN go run ./cmd/effcfg --app --check          # bfaf8094fdc6 at $PIN
# 1. release branch
git worktree add ~/code/d2lod-wt/cut018 -b release/0.1.8-prep didle-v0.1.7
cd ~/code/d2lod-wt/cut018
git merge --no-ff $PIN -m "0.1.8-prep: merge pinned main $PIN (Group 1)"   # expect only docs/backlog/generated conflicts; read each
# 2. metadata commit: release/release.json 0.1.8 seq 9 channel (rc or stable per section 5 item 1),
#    release/gates.json soaked_version "0.1.8" and ship_digest = `go run ./cmd/effcfg --digest --short` at $PIN,
#    docs/releases/0.1.8.md from 0.1.8-draft.md, CHANGELOG
# 3. evidence: generate on origin/main (generators are not on older tags), then
git checkout agent/evid018 -- docs/probes/<file>            # one commit per gate: "0.1.8: G<n> gate evidence"
#    G1 (carried): copy of the 0.1.7 table + the report-only recert file; G2 linux-soak-0.1.8-{rc-bound,standin}-*.md;
#    G3 mac-soak-0.1.8-*.md; G4 windows-smoke-0.1.8-*.md; G5 update-drill-real-*-0.1.8-*.md; G7 baal-unlock-*.md
# 4. checks
git diff --stat didle-v0.1.7..HEAD -- . ':!docs' ':!backlog' ':!CHANGELOG.md'   # Group 1 Go files + metadata only; read it
go run ./cmd/effcfg --app --check                          # bfaf8094fdc6
go run ./cmd/effcfg --digest --short                       # compare with gates.json ship_digest (WARN only)
tools/didle-release-meta.sh didle-v0.1.8 --dry-run         # channel/prerelease/seq as chosen
tools/didle-gate-check.sh didle-v0.1.8                     # exit 0, no MISSING
# 5. owner only
git tag didle-v0.1.8 HEAD
git push origin release/0.1.8-prep didle-v0.1.8            # starts the didle-release workflow
#    optional dry run: Actions, didle-release, tag=didle-v0.1.8, dry_run=true
#    Mac job: approve the `sign` environment after reading the summary; read the draft (SHA256SUMS, MANIFEST.json.sig, assets); Publish
# 6. a normal PR: main release.json 0.1.8 seq 9 + docs/releases/0.1.8.md; tell testers
```

Notes: V `go run ./cmd/effcfg --app --check` ran on the plan worktree and printed `bfaf8094fdc6`. The `agent/evid018` branch name is a placeholder (U): create it off origin/main like `evid017`. If the rc-first route is chosen, steps 2 to 5 run once for the rc (soaks bind to the rc bytes) and again for stable with only version/channel/notes changed, exactly as 0.1.7 did (ADR 0037 item 5).

Drill rows to run in N1/N2 (all CHEATED, mechanics only, never counted as evidence of game balance; S: draft Evidence section): `drill.act1.warriv-nobit`, `drill.act1.warriv-nightmare`, `drill.act3.council`, `drill.act3.orb-stairs`, `drill.act4.hop`, `drill.act5.summit-stairs`, `drill.act5.baal`, plus `drill.act1.kill-to-sail` (exists) and the proposed `drill.charselect.box`. No row exists for seals (G1S).

## 5. Owner decisions needed

1. DECIDED 2026-12-11: rc only; stable follows later on the same bytes with the G1 file. (Was: rc first or stable direct, G1S section 4, S. Recommendation: rc first (U), because G2 to G5 are bound to the shipped bytes and Group 1 is 15 branches of untested-live Go; stable-direct only if the owner accepts soaking an unsigned pinned build.)
2. Release the whole Group 1 queue at the pin, and the order (G1S: after the 22:00 pin).
3. DECIDED 2026-12-11: real Earned rows on the cut bytes, Paladin first, no waiver; the rc ships with G1 MISSING and a warning in the notes. (Was: G1 for 0.1.8: carry the 0.1.7 table with a WARN plus a non-blocking reduced recert (recommended, U) or demand a full 8 of 10 re-run (about two more nights, 0.1.7 cost: one Sorceress run 318 to 490 min).)
4. w-baalrestart go: it changes every managed start of a hero with progression >= 5 (its own result). Include or hold to 0.1.9?
5. G7 wording if the character-select drill passes but only on a CHEATED row.
6. 8-of-10 Earned versus Verified labelling and the 7-of-10 fallback (still open, S: G1S). No fallback rule exists (V evidence doc section 2).
7. w-nofallback, w-symlinks: in 0.1.8 or 0.1.9 (hash effect not stated).
8. Release branch lineage: from the 0.1.7 tag plus merge (above) or from the pinned main.
9. Whether the live probes for D76 U3 (difficulty box) and U6 (Baal exit) run in the night window.
10. Glossary proposals (agents may not edit): act-done word, seal boss bind, throne wave block set, progression byte, difficulty box (G1S section 4).
11. Flip `ship_digest_blocking` for 0.1.9 (already decided 2026-12-10, S: gates.json note); owner action is only to confirm it ships with that commit.

## 6. Risks: owner-visible behaviour changes (plain language, for the notes)

All S (offline tests; no change here was watched on a real machine, U).

- **A hero past Baal restarts on its own (w-baalrestart).** After the Baal kill the next game opens a difficulty box; the hero now answers it. This touches every managed start for a hero that is past Baal, so a wrong key could start the wrong difficulty. Unverified live; needs your go. Risk: high blast radius, narrow audience (few heroes are past Baal).
- **Vault Tidy is one press (w-tidy1).** No preview to confirm; it sells and discards nothing. Check by hand.
- **A parked hero does nothing by itself (w-park).** Keep, Identify, Sell and Equip wait for your tap. A hero you expected to tidy while parked will not. The hint says "Tap Start".
- **No crash reports to the engine (w-nophone).** d.idle removes `SENTRY_*` and `D2D_CRASH_NOTES` from the engine environment; the engine will not phone home. May move the report-only ship digest.
- **The app reopens on your last hero (w-lastchar).** Before, it could open the first hero in the list. If you rely on the old order, it changes.
- **Go East and Sail East (w-hop).** The hero waits for the right quest bit and no longer clicks Talk by mistake; the Nightmare and Hell hop reads its own difficulty.
- **Two-weapon skills check both hands (w-dualwield).** A shield kit no longer picks Frenzy or Double Swing; needs a re-extracted gear cache, otherwise it falls back to a built-in list. Barbarian is not supported in 0.1.8; the notes must not suggest it.
- **The stand-in tapper stops re-tapping an optional quest (w-tapskip).** Test harness only; the shipped hero is not affected (U: confirm `DIDLE_DEV`-only). Matters for evidence: nights that ran before it ran without it.
- **Act 3, 4, 5 mechanics (w-act3 and friends, w-act4, w-act5, w-stairs, w-seals, w-act3chain, w-act2chain).** The hero may behave differently from Council to Baal, but nothing past Andariel has an earned run (U); it is mechanics only. The notes must say so.
- Evidence risk: the soaks bind to new bytes; a regression in a soak is a real signal, but the 0.1.7 harness bug (earned hero stalled on the optional Smith quest, V owner brief v2) means a miss can be harness-shaped; read each miss before judging.

## 7. Timeline estimate (U, depends on the 0.1.7 cut landing)

Assume the 0.1.7 cut closes on 12-12 (S: owner brief v2: G1 MET no earlier than 08:30 on 12-12).

| step | when | effort |
|---|---|---|
| queue the unmerged Group 1 branches in G1S order, merge, whole-package tests, effcfg check | 12-12 daytime | about 4 to 6 h of queue time (mergeq add can take 2+ min each, V ops rules; 14 branches) |
| pin, N1 soaks and drills | night 12-12 to 12-13 | 8.5 h window |
| read evidence, fix pack if any miss, N2 | 12-13 | 0 to 1 night |
| Mac G3 | overlaps N1/N2 | 8 h per run |
| rc tag, draft, G4, G5 | 12-13 or 12-14 | owner about 1 h plus signing approval |
| stable tag (if rc first) | 12-14 or 12-15 | owner steps as 0.1.7 |

Best case stable 12-14, realistic 12-15 to 12-16, no-go if G2 or G3 fail on stability (rerun, do not waive: S owner brief v2 step 5).

## 8. Open questions for the coordinator

- Is 0.1.7 tagged yet? None on origin at the time of this plan.
- Does `didle-gate-check.sh` read `{soaked}` from `gates.json` only? Setting `soaked_version` to 0.1.8 orphans the 0.1.6 evidence globs by design, but G7 and G5 globs do not use it: confirm the intended carry-over of the 0.1.7 G5 file (it would count as a match needing its own marker, and it has one).
- The reduced recert needs Proving Ground ledger access (U where it lives, S evidence doc section 2).
