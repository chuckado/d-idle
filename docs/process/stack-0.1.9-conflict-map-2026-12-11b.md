# 0.1.9 stack: conflict map, second measurement (2026-12-11b)

> status: plan, docs only. Supersedes the numbers (not the resolutions) of `docs/process/stack-0.1.9-conflict-map-2026-12-11.md`; read that file for the per-file resolution recipes (its sections 3 to 6), which still hold. Tags: V = command run this session, S = held-patch README, U = judgement or not run. Classic 1.14d; nothing here is D2R. Nothing was committed to a held branch, pushed or queued for code; the only throwaway checkout (detached, used for `git apply --check`) was removed.

Base now: `origin/main` at `5a91c7853` (V `git rev-parse`), 147 commits after the first map's base `a16d7dab0` (V `git log --oneline a16d7dab0..origin/main`). `effcfg --app` hash on this main: `bfaf8094fdc6` (V, `env -u D2BOT_RUN go run ./cmd/effcfg --app`), unchanged: the new main commits (roamloop, stallwatch, soakfreeze, leanloop, flakes, portable, sockpath, brcount, notes, night tooling, gateglobs, shipdigest) are hash neutral.

## 1. Merge-tree result per tip (V `git merge-tree --write-tree --name-only origin/main <tip>`)

| Tip | Tip hash | Behind main | Result vs first map |
|---|---|---|---|
| w-past30b = w-farmgates2 | 6ff2b95a2 | 482 | clean (same) |
| w-bosscap2 | 1ed63d217 | 626 | clean (same) |
| w-mercplayer2 | 83affcd9c | 626 | CONFLICT, same 3 files |
| w-mercprice | 07a6d934a | 626 | CONFLICT, same 3 files (inherits mercplayer2) |
| w-barb019c | 739a644fe | 666 | CONFLICT, same 1 file |
| w-barb019d (branch exists) | 033a3fa97 | 666 | CONFLICT, same 1 file |

New conflicts since the first map: NONE (V). Resolved by main's changes: NONE (V: no conflict disappeared; main's changes since `a16d7dab0` touch none of the files in the four held patches, V loop over `git log a16d7dab0..HEAD -- <file>`).

## 2. Conflicts per tip and the main commit on the same lines (V `git log e1fc1b206..origin/main -- <file>`)

| File | Tips | Main commit that touched the same lines |
|---|---|---|
| `cmd/d2bot/glancewire.go` | mercplayer2, mercprice | `d279cd8a4` whywait (adds `RouteLevel` to `glanceDeps`, re-aligns comments) |
| `docs/automation-unlocks.md` | mercplayer2, mercprice | `274464081` w-tidy1 (rewrites the Vault tidy paragraph) |
| `internal/bot/leveling.go` | mercplayer2, mercprice | `223a898ad` w-rogue (`rogueClaimStep` becomes a `switch` with `rogueGate`) |
| `internal/bot/plan_farmband_test.go` | barb019c, barb019d | `433f10040` nofallback (appends a test at the same end of file) |

Same four commits as the first map; resolutions in that doc's section 3.1 to 3.4 stand.

Auto-merged files that overlap with main's new commits (no conflict, V merge-tree shows "Auto-merging"; still re-run the package tests after landing):

- `internal/bot/goal.go` (past30b): `01df3f6e3` roamloop.
- `internal/bot/resource.go`, `internal/bot/task.go`, `docs/knobs.md` (mercplayer2, mercprice; knobs also bosscap2): `6beffb219` leanloop, `2665b1581` brcount, `0fe8ac640` roamloop shared files. `docs/knobs.md` is generated: regenerate it after the merge, do not hand-resolve.
- `tools/provingground/andyrecert.sh` (barb019d): `0fa51903f` portable and `58c108769` stallfreeze.
- `tools/provingground/golden/setup-banked.tsv`, `scenarios/tiers.json` (merc and barb019d): auto-merged; regenerate the goldens if preflight diffs (U).

## 3. Held patches against a throwaway `origin/main` checkout (V `git apply --check`, detached worktree removed)

| Patch | Result on main alone | Meaning |
|---|---|---|
| `w-barb019d-staged.patch` | FAILS: agreement.json, profiles.json, cls_profiles_test.go, tablerotations.golden.txt, actgates.json, actgates_test.go | expected: it needs the Barbarian chain (base 033a3fa97); not a main change (no patch file was touched by main since `a16d7dab0`, V) |
| `w-mercprice-staged.patch` | FAILS: `internal/task/hiregold_test.go` | expected: needs w-mercprice's hire-price branch (base 07a6d934a) |
| `past30b/past30b.patch` | FAILS: `internal/plandata/farmband.go`; `farmband_gates_test.go` missing | expected: needs w-farmgates2 (gates schema); then conflicts with the Barbarian family map (first map 3.5) |
| `bandfix-farmband.patch` (NEW since the first map) | applies clean on main as text | misleading: its band carries a `gates` object, and the Gates schema is not on main, so it must land after w-farmgates2 (S README) |

The first map's `git apply --check` results against the stack (barb019d clean after step 6, mercprice clean after step 4) are unchanged: no input moved (U, not re-run on a rebuilt stack this time).

## 4. New item: the bandfix patch (card 59911, S README)

Adds one gated band `tamoe_pit2_late` (areas 7,16, clvl 14-17, gates.minLife 126 caster / 168 martial) to `difficulties.normal.caster.bands` and `.martial.bands` in `internal/plandata/farmband.json`, plus `internal/bot/plan_farmband_late_test.go`. Hash on base+farmgates: 49fee03806f0 (S).

Interaction: barb019 and past30b both rewrite the `families` map of the same file. The README's own advice (S): keep their text and re-add the two inserts. After the stack, the inserts belong under the families that still exist: `caster` (necromancer, druid) and `martial` (amazon, assassin), plus the new one-class `sorceress`, `paladin` and `barbarian` Normal rows if those families must get the band (U: the README test covers Sorceress and Barbarian at clvl 14-17, so after the split the band must be copied into `sorceress` and `barbarian` too, or the test fails; decide with the card owner). Add its test to the stack rehearsal.

## 5. Current landing order and hash chain (read from the READMEs; base bfaf8094fdc6)

Order (unchanged from the first map, plus bandfix):

1. 0.1.8 cut (hash neutral, `bfaf8094fdc6`).
2. Barbarian chain: w-barb019b, w-barb019c (resolve `plan_farmband_test.go`).
3. w-bosscap2.
4. w-mercplayer2 (three conflicts), then w-mercprice and its staged patch. Needs the owner's player-owned merc decision (the w-rogue hold).
5. w-farmgates2.
6. past30b, regenerated against the stack, with the `TestFarmBandBarbarianOwnFamily` assertion fix.
7. bandfix (new): re-add the two inserts after step 6.
8. barb019d staged patch last (goldens change with everything above).

Hash chain (first map V values; the bandfix step is S/U and not measured here):

| Step | After | `effcfg --app` |
|---|---|---|
| 0 | main | bfaf8094fdc6 |
| 1 | barb019 b/c (barb019d branch tip) | 3b452674f857 |
| 2 | bosscap2 | dd9bc140ec0c |
| 3 | mercplayer2 | a147ba897d0b |
| 4 | mercprice (staged patch neutral) | 8986e884085c |
| 5 | farmgates2 (neutral) | 8986e884085c |
| 6 | past30b regenerated | 819b45f5fd90 |
| 7 | bandfix | not measured (README alone-on-base 49fee03806f0 S; changes the hash, since it edits farmband.json) |
| 8 | barb019d staged patch | e34499c23e7b without step 7; will differ with it (U) |

READMEs' alone-on-base hashes (S): barb019d 3b452674f857 to 06d044269a8a, mercprice a3b80fa2ba20 to 2e723982ade9, past30b bfaf8094fdc6 to 13db9790fd1e, bandfix 49fee03806f0. The cut commit sets `release/gates.json` `config_hash` to the final value once, after the last step; do not bump per step.

## 6. What to do first after the 0.1.8 cut

1. Rebase nothing; merge from main. Re-run `git merge-tree --write-tree --name-only origin/main <tip>` for the six tips; expect exactly the four conflicts above (any new file is news).
2. Ask the owner for the merc decision (player-owned until Andariel, the w-rogue hold): it gates steps 4. If merc stays auto, drop the extra `rogueGate` case.
3. Land the Barbarian chain first (step 2), then bosscap2; each is a data or small code merge with one test-file conflict at most.
4. Resolve and land mercplayer2 + mercprice per the first map's 3.1 to 3.3, regenerate `docs/knobs.md`, run `go test ./cmd/d2bot -run 'Merc|Glance'` and the bot/task merc tests on the worker host.
5. Land farmgates2, then regenerate the past30b patch and the bandfix inserts against the stack in one throwaway checkout; add `internal/plandata/farmband_test.go` to the past30b card's `owns` (first map, open question 3).
6. Commit the barb019d patch only after cards 49900, 50600 and 53104 are on main (ownscheck).
7. Freeze evidence after each hash-changing step (ADR 0037); rerun `buildlint` (rule B8 allowlist) and the FarmBand/FarmGates tests at the end.

## 7. Not done

No whole-repo test or vet, no rebuilt-stack rehearsal (the first map's hashes were not recomputed), the bandfix step is unmeasured, and nothing was run live.
