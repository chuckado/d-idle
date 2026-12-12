# 0.1.9 stack: conflict map and resolution plan (2026-12-11)

> status: plan, docs only. Companion to `docs/process/cut-0.1.9-stack-plan-2026-12-10.md` (a doc that lives on a branch, not yet on main; its rehearsal predates the held Group 2 branches below). Tags: V = run or read this session (command named), S = from a held-patch README or a doc, U = judgement or not run. Classic 1.14d; nothing here is D2R. Nothing was committed to a held branch, nothing was pushed or queued; all merge rehearsal happened in throwaway detached worktrees (deleted).

Base: `origin/main` at `a16d7dab0` (V `git rev-parse`), `effcfg --app` hash `bfaf8094fdc6` (V, run on that commit). That is also the 0.1.8 hash, so Group 1 (hash-neutral) is assumed to be on main or landing first; `w-dualwield` is already an ancestor of main (V `merge-base --is-ancestor`).

## 1. The branches and their dependency chain (V `git log --oneline origin/main..<tip>`, `merge-base --is-ancestor`)

None of these is on main yet.

| Branch | Tip | Merge base with main | Contains (ancestors among the group) | Ahead |
|---|---|---|---|---|
| w-barb019 | 25a67ebb1 | 58f217e7f | barbarian family (option B), skill order, attack bands | n/a |
| w-barb019b | c64d971fd | | recert row seeds, `gated:false`; hash neutral | n/a |
| w-barb019c | 739a644fe | 58f217e7f | w-barb019 (and the w-dualwield merge) | 9 |
| w-barb019d | 033a3fa97 | | merge of w-barb019b and w-barb019c; the card's own change is NOT committed (staged patch, section 5) | n/a |
| w-bosscap | e6935e7b2 | e1fc1b206 | spend cap on boss purse and merc revive | 1 |
| w-bosscap2 | 1ed63d217 | e1fc1b206 | w-bosscap plus the Needs-you row on give-up | 2 |
| w-mercplayer / w-mercplayer2 | 5d5f585cd / 83affcd9c | e1fc1b206 | w-bosscap (NOT bosscap2) | 7 |
| w-mercprice | 07a6d934a | e1fc1b206 | w-bosscap, w-mercplayer, w-mercplayer2, plus hire-price data (`hireprice.json`) | 9 |
| w-farmgates | f2095d9c5.. | 82e3f3265 | gates object on farm bands, fail closed | n/a |
| w-farmgates2 = w-past30b branch pointer | 6ff2b95a2 | 82e3f3265 | w-farmgates, plus runtime re-pick wiring | 5 |
| past30b (held patch) | patch on 6ff2b95a2 | | Nightmare bands, Paladin and Sorceress; the branch `agent/w-past30b` sits at 6ff2b95a2 and holds none of it | n/a |

Three independent chains, which only meet in files:

- Barbarian: w-barb019 -> w-barb019b / w-barb019c -> barb019d patch.
- Merc: w-bosscap(2) -> w-mercplayer2 -> w-mercprice (+ its staged test and docs patch).
- Farm bands: w-farmgates -> w-farmgates2 -> past30b patch. The past30b patch also depends on the Barbarian chain (section 3).

`w-bosscap2` is a strict superset of `w-bosscap`; `w-mercplayer2` already carries `w-bosscap`, so landing `w-bosscap2` first and `w-mercplayer2` second merges clean (V, section 2).

## 2. What merges clean, what conflicts (V `git merge-tree --write-tree --name-only origin/main <tip>`, rerun)

| Tip | Result |
|---|---|
| w-past30b, w-farmgates2 (same tip) | clean |
| w-bosscap2 | clean |
| w-barb019b | clean |
| w-mercprice, w-mercplayer2 | CONFLICT: `cmd/d2bot/glancewire.go`, `docs/automation-unlocks.md`, `internal/bot/leveling.go` |
| w-barb019c, w-barb019d (the barb019 content) | CONFLICT: `internal/bot/plan_farmband_test.go` |
| past30b patch on top of the Barbarian chain (a CONFLICT only a patch shows) | `internal/plandata/farmband.json` (many hunks) plus one assertion in `internal/plandata/farmband_test.go`; section 3 |

Sequential simulation in the order of section 6 (V, a merge-tree chain with the same 3 plus 1 files conflicting at the same steps and nothing else): mercprice adds no new conflict once mercplayer2 is resolved, because `git diff w-mercplayer2 w-mercprice` touches none of the three files (V).

## 3. Why each file conflicts and how to resolve it

### 3.1 `cmd/d2bot/glancewire.go` (struct `glanceDeps`): w-mercplayer2

- Main commit that touched the same lines: `d279cd8a4` "whywait: dashboard says why a held story quest waits" (V `git log e1fc1b206..origin/main -- <file>`). It added the field `RouteLevel func() (task.RouteLevel, bool)` and re-aligned every field comment, which gofmt does when a longer name joins the block.
- mercplayer2 added three fields (`MercClaimOffer`, `MercManual`, `MercView`) after `PlayCap`, in the old, shorter alignment.
- Resolution: take main's block (with `RouteLevel`), then append mercplayer2's three fields and their comments unchanged, then run `gofmt -w`. Keep both. Rehearsed: builds, `go vet ./cmd/d2bot` clean, `go test ./cmd/d2bot -run 'Merc|Glance'` ok (V). Check afterwards that the code constructing `glanceDeps` (`useGlance`) still sets `RouteLevel` and the three merc fields; the compiler does not force it.

### 3.2 `docs/automation-unlocks.md`: w-mercplayer2

- Main commit: `274464081` "w-tidy1: Vault Tidy runs on a single press" rewrote the first sentence of the "Vault tidy" section (no preview step). mercplayer2 left the old sentence and added a new section "Mercenary care" right after it, so the hunk touches the same paragraph.
- Resolution: keep main's rewritten Tidy paragraph, drop mercplayer2's stale copy of it, keep the whole "Mercenary care (card mercplayer, owner 2026-12-10)" section and the "auto_merc word check" paragraph. Pure doc; nothing depends on the choice (V diff read).

### 3.3 `internal/bot/leveling.go` (`rogueClaimStep`): w-mercplayer2

- Main commit: `223a898ad` "w-rogue: name the gate that blocks the free Rogue claim (HELD for 0.1.9 merc player decision)" turned the single early-return `if` into a `switch` whose cases call `r.rogueGate("<reason>")` (diagnostic text for the dashboard) and moved `td` and `p` above it. mercplayer2 inserted `if r.mercManual() && !MercClaimOrder.Load() { return false }` above the old `if` and wrapped the `ClaimMerc` call so a successful claim clears `MercClaimOrder`.
- Resolution (rehearsed, builds and tests pass): keep main's `switch`, and add one case after the `merc.enabled is 0` case and before the `rogueClaimUntil` case:

      case r.mercManual() && !MercClaimOrder.Load():
          return r.rogueGate("merc.auto 0: waiting for the player's claim order")

  That keeps mercplayer2's behaviour and gives the player-owned claim a visible reason, which is what the w-rogue card exists for. Keep mercplayer2's wrapped `ClaimMerc` closure from the second hunk (it merges without conflict). The case must sit after the `Tune == nil` case so `mercManual()` never sees a nil tuning (U: `mercManual` reads `r.e.Tune`; not checked for its own nil guard).
- Owner-visible note: w-rogue was HELD for exactly this decision (the player's merc). If the owner decides `merc.auto` stays 1 for 0.1.9, drop the case and the unlock; this is a policy choice, not a text merge.

### 3.4 `internal/bot/plan_farmband_test.go`: w-barb019 (hence w-barb019c, w-barb019d)

- Main commit: `433f10040` "nofallback: an unknown class gets no plan rows after the farm schedule" appended `TestStepsForUnknownClassNoFallback` at the end of the file. w-barb019 appended `TestApplyFarmBandBarbarianOwnRows` at the same place. Two appends at the same end-of-file position conflict; the closing braces are shared lines.
- Resolution: keep both tests. Main's test body ends with the shared closing `\t}` and `}` that git left after the conflict block, so write main's test, then its closing `\t}\n}`, a blank line, then the Barbarian test, then the shared closing lines. Rehearsed: gofmt clean, both tests pass (V `go test ./internal/bot -run 'FarmBand|StepsFor|Barbarian'`).
- Semantics: `nofallback` makes an unknown class get no rows; the Barbarian now has its own family so it is not "unknown". Passes (V).

### 3.5 past30b patch over the Barbarian chain: `internal/plandata/farmband.json` (NOT visible to merge-tree; a patch, not a branch)

- Why: the past30b patch is based on w-farmgates2, which still has the pre-Barbarian family map `caster [sorceress, necromancer, druid]`, `martial [paladin, barbarian, amazon, assassin]`. past30b splits `sorceress` and `paladin` into one-class families (so only they carry Nightmare rows). w-barb019 splits `barbarian` out of `martial`. Both rewrite the `families` object and add class blocks at the same place; `git apply --3way` leaves about 20 conflict hunks (V). It also conflicts in the `note` string, where each side appended a sentence.
- Resolution (data, deterministic; rehearsed, V): start from the barb019 version of the file, then
  1. families = `caster [necromancer, druid]`, `martial [amazon, assassin]`, `barbarian [barbarian]`, `sorceress [sorceress]`, `paladin [paladin]`;
  2. `difficulties.normal.sorceress` = a copy of `difficulties.normal.caster` and `difficulties.normal.paladin` = a copy of `difficulties.normal.martial` (V: both equal the patch's copies, because barb019 does not change the caster and martial Normal rows);
  3. add past30b's `difficulties.nightmare` object verbatim (sorceress 2 bands, paladin 2 bands, all gated);
  4. `note` = barb019's note plus past30b's added Nightmare sentence;
  5. write with `json.dumps(indent=1)` (one-space indent, trailing newline) so the diff is small.
- A test assertion breaks by design: `TestFarmBandBarbarianOwnFamily` (`internal/plandata/farmband_test.go:99`, from w-barb019) asserts `Family("paladin") == "martial"`. After step 1 it is `"paladin"`. Change the assertion to `"paladin"` and its message (rehearsed; the rest of that test, which pins the Barbarian clvl 1-15 bands and Paladin/Sorceress Normal rows, still passes, V).
- This is why past30b must land AFTER the Barbarian chain: the committed branch (barb019) can be merged as it stands, the uncommitted patch (past30b) is the one to redo. Reversed, the barb019 merge would conflict instead, probably in the same hunks (U, not run).
- The past30b patch also adds `internal/plandata/farmband_gates_test.go` hunks (applied clean) and the task card and research doc (the apply reports "already exists" only because my rehearsal had them from a first failed attempt; ignore).

## 4. Hash chain (V: `env -u D2BOT_RUN go run ./cmd/effcfg --app`, hash only, on each rehearsal commit; U for any other order)

| Step | Branch | Conflicts | `effcfg --app` after |
|---|---|---|---|
| 0 | main (after Group 1) | | bfaf8094fdc6 |
| 1 | w-barb019d branch tip (barb019, b, c; no patch) | 3.4 | 3b452674f857 (HASH-CHANGING; matches the README "alone on base") |
| 2 | w-bosscap2 | none | dd9bc140ec0c (HASH-CHANGING; same as the 0.1.9 rehearsal) |
| 3 | w-mercplayer2 (carries mercplayer) | 3.1, 3.2, 3.3 | a147ba897d0b (HASH-CHANGING; same as the 0.1.9 rehearsal) |
| 4 | w-mercprice (hire prices as data) | none new | 8986e884085c (HASH-CHANGING) |
| 4b | w-mercprice staged patch (test and 360 doc fixes) | none | 8986e884085c (neutral: tests and docs only) |
| 5 | w-farmgates2 | none | 8986e884085c (neutral: gates schema, no data row uses it yet) |
| 6 | past30b patch | 3.5 | 819b45f5fd90 (HASH-CHANGING; farmband.json is hashed) |
| 7 | barb019d staged patch | none | e34499c23e7b (HASH-CHANGING) |

Final stack hash: **e34499c23e7b** (V, on the rehearsal tree with the resolutions above and these branches only; capdata, capbotrule, opener1 and the other 0.1.9 candidates of the 2026-12-10 plan are NOT in it, so the cut's `release/gates.json` `config_hash` must be recomputed with them). The intermediate hashes depend on the order (U: other orders not run); the end hash should not for pure data, but that was not tested. READMEs' alone-on-base hashes (barb019d 3b452674f857 -> 06d044269a8a, mercprice a3b80fa2ba20 -> 2e723982ade9, past30b bfaf8094fdc6 -> 13db9790fd1e, S) differ from the chained ones by construction.

The mercprice README says its patch is the test and docs; its hash move (a3b80fa2ba20 to 2e723982ade9, S) comes from the already committed `hireprice.json` on the branch, which matches step 4 changing the hash and step 4b not.

## 5. The held patches (S READMEs; V by `git apply --check` and rehearsal)

- barb019d staged patch: base 033a3fa97; applies clean on the stack after steps 1 to 6 (V). Content: Bash main attack until T18, Andariel Barbarian row, Battle Orders 24 then Frenzy 25-30, regenerated agency and combat goldens. Its ownscheck needs the predecessor cards (49900, 50600, 53104) merged first, so commit the patch only after step 1 lands.
- mercprice staged patch: tests, card 56901 and 360 doc fixes; clean after step 4. Its README says ownscheck counts stack files as outside its `owns`; that clears once w-mercplayer2 is on main.
- past30b patch: base 6ff2b95a2; does NOT apply to a main that has the Barbarian chain (section 3.5): regenerate its `farmband.json` hunk as described, not by `--3way`.

## 6. Landing sequence

1. 0.1.8 first (Group 1; hash-neutral, bfaf8094fdc6). The 0.1.9 chain below starts from that main.
2. Barbarian chain: merge w-barb019b, w-barb019c (3.4 resolution), then commit the barb019d patch (hash 3b452674f857 after the first, e34499c23e7b only at the very end).
3. w-bosscap2.
4. w-mercplayer2 (3.1 to 3.3), then w-mercprice and its staged patch. Needs the owner's merc-player decision (the w-rogue hold).
5. w-farmgates2.
6. past30b, regenerated against the stack (3.5), including the `TestFarmBandBarbarianOwnFamily` assertion.
7. barb019d patch (data only; last, because its goldens change with everything above).

Every hash-changing step (1, 2, 3, 4, 6, 7) invalidates evidence: freeze afterwards per ADR 0037. As in the 2026-12-10 plan, do not bump `release/gates.json` `config_hash` per step; the cut commit sets it to the final value.

## 7. Gates and lints that this stack can break

- Skill-cap lint (`go run ./cmd/buildlint`, rule B8: the nth point of a skill needs `clvl >= reqlevel + points held`). V on the final rehearsal tree: 58 violations, 0 new, 58 allowlisted; also 0 new on the barb019d branch before and after its patch. The Barbarian table `barbarian_melee_normal30` does not appear among the B8 breakers after Battle Orders 24 / Frenzy 25-30 (only the allowlisted `barbarian_frenzy_guide` does, 1 level late). Not run on the intermediate steps 2 to 5 (none touches build tables, U). WATCH: capdata's table reorders (not in this stack) shrink the allowlist; landing them together with these steps needs the stale-entry test re-run (U).
- Farm-band gates (`internal/plandata` and `internal/bot` FarmBand and FarmGates tests): pass on the rehearsal tree after the 3.5 resolution (V `go test -p 1 ./internal/plandata ./internal/buildlint ./internal/agency ./internal/combat`; `go test -p 1 ./internal/bot ./internal/task ./internal/merc -run 'Merc|Rogue|Claim|Farm|Hire|Barb|Plan'`). Without the assertion fix, `TestFarmBandBarbarianOwnFamily` FAILS (V). The Barbarian has no Nightmare bands (past30b gates Paladin and Sorceress only); farm gates fail closed to the shipped Nightmare rows, so a Barbarian past clvl 30 keeps the shipped rows (S past30b doc, U not run live).
- Displayed resist floors in past30b: on the memory backend `Player.Resist` is raw (S README), so the displayed floor is lenient by the penalty until `agent/w-resistpen` lands; not a conflict, a behaviour caveat to put in the cut notes.
- Not run: whole-repo `go test`, `go vet ./...` (small-box rule), `internal/bot` full package, the Proving Ground golden files after the merc steps (they auto-merged: `tools/provingground/golden/setup-banked.tsv`, `scenarios/tiers.json`, `apppreset.json`; regenerate them if the preflight diffs). The mercplayer2 live drills remain unverified live.

## 8. Open questions

1. Owner: is the merc player-owned until the Andariel kill still the 0.1.9 decision (3.3, the w-rogue hold)?
2. Does the cut want to record the chained hashes in `docs/process/` per step, or only the final one (U)?
3. past30b needs a re-derived patch after the Barbarian chain lands; its card (57300) `owns` already lists `farmband.json` and the test file but not `internal/plandata/farmband_test.go` (the assertion fix). Add that path to the card or the ownscheck will fail (U, not run).
