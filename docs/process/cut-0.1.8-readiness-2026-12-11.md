# 0.1.8 readiness: where it stands (2026-12-11)

> status: snapshot, docs only. UPDATED 2026-12-11 for the owner decision of the same day (section 0); sections 1 and 2 are the earlier snapshot and are marked where the decision changes them. Plan: [cut-0.1.8-plan](cut-0.1.8-plan-2026-12-10.md). Notes: [0.1.8 draft](../releases/0.1.8-draft.md). Gates: `release/gates.json`, [ADR 0037](../adr/0037-release-gates-and-night-window.md). Classic 1.14d. Times EST.
> Tags: V = read or run today (command named), S = from the coordinator queue log or another doc, not rechecked, U = judgment.

## 0. Owner decision 2026-12-11 (popup) and what it changes

D: 0.1.8 handles gate G1 (Andariel, 8 of 10 Earned kills per class, ADR 0037 item 2) by running REAL rows on the exact cut bytes, Paladin first, over several nights. 0.1.8 is cut as a RELEASE CANDIDATE (rc, pre-release, with a plain warning that the Andariel evidence is pending), NOT stable. No rule change, no save-resume, no second waiver. Stable follows when the rows exist or the owner waives.

Consequences (S unless tagged; sources are named in sections 3 to 5):
- The older readiness lines "waive G1 again" (risks, owner decision 6) and "no Paladin rows planned" (section 2, G1) are void. G1 is MISSING in the rc tag, honestly, with no waiver file.
- The rc does not need G1. V `tools/didle-gate-check.sh` (lines 61 to 66): on channel rc a MISSING gate only prints `warning, rc release with N gate(s) MISSING` and exits 0; only channel stable exits 1 on a MISSING gate or (when `ship_digest_blocking` is true) a digest mismatch.
- Rows cannot gate the rc, and need not wait for the tag (section 3).

## 1. Merged vs pending

V: `go run ./cmd/effcfg --app --check` on origin/main (`4192adb35`) prints `bfaf8094fdc6` (the 0.1.8 hash holds). V: `git ls-remote --tags origin` ends at `didle-v0.1.6`; there is no 0.1.7 tag yet, and `release/release.json` is still the 0.1.6 rc.

| item | state | evidence |
|---|---|---|
| Group 1 branches (w-hop, w-act2/3/4/5 chains, w-seals, w-stairs, w-park, w-tidy1, w-nophone, w-dualwield, w-whywait, w-lastchar, w-hirereader, w-apiadd2 and the rest) | merged (S: queue log "Group 1 queue complete") | cut plan section 1 is stale on this |
| w-brcount (Blood Raven own-exit counting) | merged (S: #2914) | V: it is in the 0.1.8 draft as a PENDING MERGE comment that must now be removed |
| sockpath (short control socket path) | merged (S: #2916; V: `git log` shows its merge) | same PENDING MERGE comment to remove |
| leanloop (lean hero from clvl 13 reaches far-below areas) | merged (V: `git log origin/main` shows `6beffb219`, merge `a0bce2c6b`) | S: the fix is PARTIAL: roads to some areas still need a portal scroll, so a lean hero without a portal does not get Dark Wood; effect on XP rate unproven until a measured run |
| flakes (d2dview pacing test, sni test) | superseded: `agent/flakes2` is merged (V `git log origin/main`: merge `5a891078c`, shared files `aad503bcf`); the older text follows. Was: NOT merged (V: `agent/flakes` is 2 commits ahead of origin/main: `b228e6fda`, `bd8f04d94`; S: the agent was stopped partway on the 11:06 load order) | test-only; the whole-repo verify saw exactly these two fail under load 39 and pass alone (S) |
| docs: 0.1.8 draft notes | updated by ready018b (this branch): rc banner, Known limits (G1 pending, stand-in soak retest, partial lean fix, farm band row held for 0.1.9) | PENDING MERGE comments: check they are gone at the cut (`grep -n 'PENDING MERGE' docs/releases/0.1.8.md`, expect no line) |
| 0.1.9 farm band data fix (Tamoe + Pit 2) | held, hash-changing (`bfaf8094fdc6` to `49fee03806f0`) | S: owner 11:50, goes to the 0.1.9 stack |

Whole-main verification (S: `docs/probes/main-after-group1-final-2026-12-11.md`): vet pass, effcfg pass, hygiene pass, didlebundle and d2d-container pass with a long TMPDIR; race skipped (owed), the two flaky tests above. Ship digest main `391b18840c62` vs rc `96788aa88162` (report-only in 0.1.8).

## 2. Gate evidence for 0.1.8

`gates.json` has `soaked_version` "0.1.6" and `ship_digest_blocking: false` (V). The cut sets `soaked_version` to 0.1.8, so every 0.1.6/0.1.7 soak file stops matching and each gate needs new files.

| gate | what 0.1.8 needs | what exists | gap |
|---|---|---|---|
| G1 Andariel 8/10 per class, shipping engine | a table on the cut bytes (decision 2026-12-11: real rows, no waiver; rc ships with G1 MISSING) | Nothing for 0.1.8. The 0.1.7 table is MISSING too (S: gate check for v0.1.7). Last drain: 6 Sorceress seeds ended clvl 15-17 in town, 0 kills, none started an Andariel fight. S: corrected diagnosis (`recert-time-budget`): clvl 18 needed 344,008 XP; seeds were 12.8k to 14.6k short, because 575 minutes at clvl 13+ went to the Blood Moor lean loop at about 6 XP/min. The farm band is two levels early or wrong for the area (data fix is 0.1.9) | tonight's drain (3 Sorceress slots, 00:00 to 08:30) tests the Blood Raven and lean fixes on the shipped hash. Best case a PARTIAL (3 rows, one class), not MET. Superseded by the 2026-12-11 decision: Paladin rows follow on the next nights (section 4) |
| G2 Linux 8 h soak (rc-bound plus stand-in) | files named `linux-soak-0.1.8-rc-bound-*` and `-standin-*` with `GATE G2: MET` | 0.1.7: shipped-config PASS, stand-in PARTIAL (S: both stand-in soaks aborted at the h6 tripwire "Blood Raven not dead after 21600s, clvl 11"; tripwires 1-7 and 9 pass) | re-test on the new main: tonight's Linux soak. Pass means the Blood Raven counting fix lets the stand-in clear the tripwire. U: it is the first real test of w-brcount; a miss stays a miss |
| G3 Mac 8 h soak, final bundle | `mac-soak-0.1.8-*` | 0.1.7: run C PASS partial logs, stand-in run aborted at h6 as above (S) | one Mac M4 soak tonight on the shipped bundle; whether the shipped-config and stand-in runs can overlap on one box is U; two nights if not. The Mac host was at load 18.9 on 10 cores (S) |
| G4 Windows smoke, 30 min | `windows-smoke-0.1.8-*` | none for 0.1.8 | needs a Windows machine and the built bundle. The lab Windows host's ssh key is denied (S: queue log: the key is denied, owner must fix). Either the owner restores that key, or the owner runs `tools/winsoak.sh smoke` on their own PC. Cannot start before the bundle exists |
| G5 update drill 0.1.7 to 0.1.8, real client | `update-drill-real-*` MET for the 0.1.8 pair | none; the 0.1.7 drill is itself still pending the owner (S: owner checklist `cut-0.1.7-owner-checklist-2026-12-11.md`) | needs the 0.1.7 stable cut and published, then a 0.1.8 draft or rc with assets; owner steps on a real client |
| G6 offline release-file tests | the two shell tests pass | cheap, V that they exist in `gates.json`; not re-run here | run at the cut |
| G7 Baal unlock | `GATE G7: MET` in every `baal-unlock-*` file | 0.1.7 file says MET for detection, restart not claimed (S) | w-baalrestart: not on main (cut plan section 2c); the draft says "restart past Baal is not live-verified". Owner go still open; without it G7 stays as 0.1.7 |
| G8 release notes | `docs/releases/0.1.8.md` | draft only | cleanup in section 1, plus the G5 line after the drill |

## 3. Evidence binds to the PIN, not to the release branch: what that does to the schedule

Question asked: the evidence binds to the cut commit plus config hash, so must rows run AFTER the cut commit exists?

Answer (V reads, S reasoning):
1. V `docs/process/run-labels.md` section 1: a run is Earned only with a clean tree AND a commit that is an ancestor of origin/main; otherwise Unverified, and the judge counts a kill as a miss (`andyrecert.py`, per the Paladin plan section 3.7). V `cut-0.1.8-plan` section 4: the release branch is created from the 0.1.7 tag and merges the pinned main commit `$PIN`; it is never queued, so its own commits are never on main. So the cut commit (the tagged tip) can NOT be the commit a row runs on; a row runs on `$PIN` (or any main commit with the same shipped bytes).
2. The release branch tip differs from `$PIN` only in metadata and docs: `release/release.json`, `release/gates.json`, `docs/releases/0.1.8.md`, `docs/probes/*`, CHANGELOG (the plan's step 4 `git diff --stat didle-v0.1.7..HEAD -- . ':!docs' ':!backlog' ':!CHANGELOG.md'` shows Group 1 Go files plus metadata). The two proofs that the bytes are the same are `go run ./cmd/effcfg --app --check` (config hash `bfaf8094fdc6`) and `go run ./cmd/effcfg --digest --short` at `$PIN` against the tip (shipped-closure digest; report-only in 0.1.8, `ship_digest_blocking` false, V `release/gates.json`). So the evidence "binds to the cut" through hash plus digest, not through the commit id.
3. So the order is fixed by one event: choosing `$PIN`. Rows may start the night after `$PIN` is chosen and the night worktree is detached on it (Paladin plan section 3.1: `git checkout --detach <cut>`, where `<cut>` means `$PIN`, and do not run `night.sh pin` on later nights). The rc tag may be created before or after the first row; neither order lets the rows gate the rc, because the gate script reads evidence from the TAG's tree (V cut plan section 4, "Binding rule") and rows finish after the tag.
4. Rule that must hold for every night: no change to a shipped file on main between `$PIN` and the last row. A later main merge that changes shipped bytes (the 0.1.9 stack; the farm band data fix changes the hash to `49fee03806f0`, S) is fine for main, but it makes later rows evidence for different bytes. Hold the hash-changing stack until the rows are done or the owner stops the campaign; docs, tools and test-only merges are fine (S: `effcfg --digest-diff $PIN origin/main` must list no shipped file; U that this is the exact test, the digest is the tool).
5. The G1 table cannot be in the rc tag tree. Whatever the rows show goes in `docs/probes/andariel-table-*.md` on main and in a later tag's tree. ADR 0037 item 5 is the precedent: stable 0.1.7 was the 0.1.6 rc bytes with only version, seq, channel and notes changed (V ADR 0037), so stable here is a new tag on the same bytes carrying the G1 file. U: its version number. `0.1.9` is already the name of the hash-changing stack plan (V `cut-0.1.9-stack-plan-2026-12-10.md`), so the coordinator must pick the stable number (0.1.9 shifted, or a patch number); it is not decided here.

### 3a. What an rc needs and what stable needs (ADR 0037, `release/gates.json`, V gate-check script)

| gate | for the rc tag (channel rc) | for the stable tag |
|---|---|---|
| G1 Andariel table, 8 of 10 per class, `GATE G1: MET` | not required: MISSING prints a warning, exit 0. Do not add a waiver file | required: both classes at 10 valid runs and 8 or more kills (V `andyrecert.py report`: Paladin alone prints PARTIAL), or an owner waiver quoted in a file (a second waiver is excluded by the 2026-12-11 decision unless the owner decides it) |
| G2 Linux soak (rc-bound plus stand-in files, both `GATE G2: MET`) | warns if missing. Carry tonight's files if they exist (bound to `$PIN`) | required MISSING-free; PARTIAL passes with a warning |
| G3 Mac soak | same as G2 | same as G2 |
| G4 Windows smoke, exact bundle | same; needs the built rc bundle (the Windows host key is still an owner item) | required |
| G5 update drill on a real client | cannot exist at tag time for an rc that is not published yet (the 0.1.7 drill used the published 0.1.6 rc as the target); MISSING warning at tag, drill after publish | required, run on the published rc |
| G6, G8 | the two offline shell tests and `docs/releases/0.1.8.md`: required in practice (cheap) | required |
| G7 Baal unlock | glob matches every `baal-unlock-*` file, each needs the marker; keep the 0.1.7 file; no new PARTIAL file | same |
| config hash | `config_hash` in `gates.json` must equal `effcfg --app` (`bfaf8094fdc6`) | same |
| ship digest | WARN only (`ship_digest_blocking` false); the 0.1.9 flip makes it block | blocks only if the flag is true by then |

S: the rc is therefore a documentation and honesty exercise on top of the tool: nothing stops it, so the rc notes carry the pending list (draft banner, `docs/releases/0.1.8-draft.md`). The `sign` approval and Publish stay owner steps.

## 4. Order and realistic timeline (U, times EST; today Fri 2026-12-11)

| step | when | who | evidence it yields |
|---|---|---|---|
| 1. 0.1.7 drill, then 0.1.7 stable cut (owner checklist `cut-0.1.7-owner-checklist-2026-12-11.md`) | 12-11 evening or 12-12 | owner | stable 0.1.7. 0.1.8 rc G5 needs it published |
| 2. Merge the pre-cut queue (section 7) | 12-11 to 12-12 daytime | merge queue | `$PIN` candidate |
| 3. Tonight (night 12-11 to 12-12): 3 Sorceress drain slots plus the Linux stand-in soak, Mac soak | 00:00 to 08:30 | agents on the worker host and Mac | partial evidence: first real test of the Blood Raven counting fix and the lean fix; at best 3 Sorceress rows, so G1 is PARTIAL at most. The binary and commit those rows ran on must be the `$PIN` candidate or the rows are not evidence for the rc bytes (S: today main is the candidate) |
| 4. Morning read, fix pack if a soak miss is real, then choose `$PIN`, run the rc cut list (section 6) | 12-12 daytime | agent prepares, owner tags | rc tag on `$PIN` bytes. Soak files from step 3 are carried if they ran on those bytes (digest check) |
| 5. Paladin rows, night 1 (6 slots if capacity allows, else 3; start-by from the first measured per-hero time, Paladin plan sections 2 and 3) | 12-12 night or 12-13 night | agents | the real per-hero wall time; first kills or the M4 loop shape |
| 6. Later nights: Paladin to 10 valid runs, then the Sorceress remainder (it needs 10 valid too; tonight gives at most 3) | per the cases below | agents | G1 table |
| 7. Windows smoke and the update drill on the published rc | after publish | owner | G4, G5 for the stable tag |
| 8. Stable tag | when G1 is MET for both classes, or the owner waives | owner | stable |

Nights needed, from the Paladin plan section 2 (S arithmetic there, nothing re-measured here): case A (90 to 150 min per hero) Paladin done in 1 night; case B (400 to 500) 4 nights at 3 slots, 2 at 6; case C (600 to 900) impossible in the 510 minute window with an unchanged harness, which needs an owner decision (longer window or higher row budget; no resume, per the decision). The Sorceress remainder is 7 more valid heroes at 318 to 490 wall minutes (V Paladin plan table): 3 more nights at 3 slots.

Realistic reading (U): rc tag 12-12 to 12-14, given the 0.1.7 drill and the Windows key; Paladin table 12-13 to 12-17; both classes MET not before about 12-19, and the M4 loop (Paladin reaches clvl 18, then loops on the potion and gold route guard, V `m4-act2-andariel-stall-2026-12-10.md`) means "8 of 10" may never be reached with this code. Stop rule (Paladin plan section 5, item 4, a proposal): 4 finished Paladin runs with no kill pause the campaign for a fix card. In that case the rc stays an rc and the notes keep the pending line; the owner chooses a waiver or a new rc.

## 5. Risks

- The rc label rests on the notes. The tool lets the rc through with G1, G5 and others MISSING; the draft banner and Known limits are the only warning a tester sees. Keep them.
- Hash and digest drift between `$PIN` and the last row (section 3 item 4).
- The leanloop fix is partial; the stand-in may still stall at Blood Raven (a miss is reported as a miss); G4 has no machine path until the Windows key is restored; capacity is shared and the run stops when the owner plays; any slip in the 0.1.7 cut moves G5 for this rc.
- The 12-11 popup left open: the stable version number, and what happens after the stop rule fires.

## 6. RC cut command list for 0.1.8 (mirrors `cut-0.1.7-owner-checklist-2026-12-11.md`, channel rc)

Marked OWNER where only the owner may act (tag ruleset, `sign` environment, Publish). Everything else an agent does in `cut018`. All commands are as in cut plan section 4 unless said; nothing here has been run. `R` = `~/code/d2lod-wt/cut018`.

A. Pre-checks (agent, read-only)
```
cd ~/code/d2lod-bot && git fetch origin --tags
git tag -l 'didle-v0.1.7'                                   # must print the tag (0.1.7 stable cut done)
PIN=<chosen main commit, written to ~/.cache/tick/night-engine-commit.txt>
git merge-base --is-ancestor $PIN origin/main && echo on_main
env -u D2BOT_RUN go run ./cmd/effcfg --app --check          # bfaf8094fdc6
go run ./cmd/effcfg --digest --short                         # note it for gates.json
tools/mergeq.sh list | grep -E 'akaraheal|paladintools|rowmetrics'   # none queued or pending (section 7)
```
B. Release branch (agent)
```
git worktree add ~/code/d2lod-wt/cut018 -b release/0.1.8-prep didle-v0.1.7
cd ~/code/d2lod-wt/cut018 && git merge --no-ff $PIN -m "0.1.8-prep: merge pinned main $PIN"   # read each docs/backlog conflict
```
C. Metadata commit (agent)
- `release/release.json`: version 0.1.8, seq 9, channel `rc`, `min_updatable_from` 0.1.0, notes: "Release candidate. The Andariel evidence (gate G1) is still being collected; see the release notes."
- `release/gates.json`: `soaked_version` "0.1.8", `ship_digest` = the value from step A, `config_hash` unchanged `bfaf8094fdc6`. No G1 waiver file.
- `docs/releases/0.1.8.md` from `0.1.8-draft.md`: keep the release candidate banner and Known limits; drop "(draft)" and the PENDING MERGE comments; remove lines for branches that did not merge (the plan section 1c list). Add the G-status paragraph (section 3a).
- CHANGELOG line. Commit message quotes the 2026-12-11 owner decision.

D. Evidence (agent, one commit per gate, from main where the generators live)
- Carry only files whose run was on `$PIN` bytes: G2 `linux-soak-0.1.8-{rc-bound,standin}-*.md`, G3 `mac-soak-0.1.8-*.md`, G7 the 0.1.7 baal file. G1, G4, G5 will be MISSING in this tag: that is allowed for rc.

E. Checks (agent or owner, read-only)
```
cd $R && git status --short                                  # empty
go run ./cmd/effcfg --app --check                            # bfaf8094fdc6
go run ./cmd/effcfg --digest --short                         # equals gates.json ship_digest (WARN only otherwise)
tools/didle-release-meta.sh didle-v0.1.8 --dry-run           # expect channel=rc prerelease=true seq=9
tools/didle-gate-check.sh didle-v0.1.8                       # expect exit 0 with "warning, rc release with N gate(s) MISSING"; G1 listed MISSING
tools/didle-release-meta_test.sh && tools/didle-release-files_test.sh
```
F. OWNER: read the notes banner and Known limits (the release candidate banner under the title and the Known limits of the draft); delete the OWNER APPROVES WORDING comment on line 1 if the file carries one (as in 0.1.7).

G. OWNER: tag and push (admin bypass of the tag rule).
```
cd $R && git tag didle-v0.1.8 HEAD && git push origin release/0.1.8-prep didle-v0.1.8   # starts the didle-release workflow
```
H. OWNER (optional): Actions, didle-release, tag `didle-v0.1.8`, dry_run true, before step G's push is real.

I. OWNER: the workflow stops at the `sign` environment: read the job summary and approve; read the draft (SHA256SUMS, MANIFEST.json.sig, assets; manifest channel must say rc); press Publish. Publishing a pre-release is the last gate; installs on update_channel rc see it, stable installs reject it (V `docs/self-update-didle.md`).

J. After publish (agent): normal PR off origin/main with `release/release.json` 0.1.8 seq 9 channel rc and `docs/releases/0.1.8.md`; queue it as a branch (the release branch is never queued). Tell testers the build is an rc with the Andariel evidence pending.

K. After publish (owner, with agent): update drill 0.1.7 stable to 0.1.8 rc on a real client (`update-drill-neo.md`), Windows smoke (`tools/winsoak.sh smoke` on the exact bundle). Their files go to main and to the stable tag's tree.

## 7. What must merge before the cut

State read today (V `git rev-list --count origin/main..agent/<b>` and `git log`, on origin/main `8cb2c949b`; no tag `didle-v0.1.7` exists on origin yet).

| branch | state | needed before `$PIN`? |
|---|---|---|
| akaraheal (heal before shop, mana top-up shrink; 3 commits, Go in `internal/town`; card says PR 2972) | NOT merged | yes: it changes shipped behaviour in the Paladin gold and potion loop the rows test. Re-run `effcfg --app --check` after it merges (expect `bfaf8094fdc6`). If it fails the check it is 0.1.9 |
| paladintools (`ANDY_CLASS` filter, Paladin start-by from measured time, seed and tree NO-GO lines; 2 commits; brief: PR 2973, S) | NOT merged | yes for the Paladin nights (tools only, no shipped bytes) |
| rowmetrics (per-hero row metrics script, morning pointer; 2 commits; brief: PR 2974, S) | NOT merged | yes for reading the nights (tools only) |
| videofpsfix | the local branch exists but has no commit of its own (V: its tip is an ancestor of origin/main, `rev-list --count` 0), so there is nothing to merge yet and the fix is not on main | wait for it if the owner wants it in the rc; if it touches shipped bytes it must land before `$PIN`, else it goes to 0.1.9 |
| stall2, stall6111 (diagnosis docs, commits `64b3b7461`, `e84eb57b3`) | NOT merged | no (docs); merge when queued |
| stallwatch, roamloop, portable, flakes2, planswitchon | merged (V `git log origin/main`) | done; V `effcfg --app` prints `bfaf8094fdc6` on origin/main today |
| 0.1.8 draft banner and notes (this branch, ready018b) | this branch | yes, docs only |

Anything else held for 0.1.9 stays held: farm band row (Tamoe and Pit 2, hash `49fee03806f0`), opener1, andyarms, the free Rogue claim, w-baalrestart (owner go still open).

## 8. Owner decisions that remain

1. Stable version number and its trigger (section 3 item 5).
2. Case C (per-hero time above 510 min): longer window or higher row budget, or accept PARTIAL (Paladin plan section 5).
3. Slots 3 or 6 for Paladin night 1; start of the campaign date.
4. The stop rule (4 finished Paladin runs, no kill).
5. Still open from the older list: Windows host key, w-baalrestart go, potion policy, the farm band life floor (0.1.9).
