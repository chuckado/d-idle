# 0.1.9 stack: members, conflicts, order, recerts (2026-12-12)

> status: plan, docs only (card stack19c). Extends `docs/process/stack-0.1.9-conflict-map-2026-12-11b.md` (resolution recipes live in the first map, `stack-0.1.9-conflict-map-2026-12-11.md`, sections 3 to 6). Tags: V = command run this session, S = held-patch README or queue note, U = judgement or not run. Classic 1.14d; nothing is D2R. No build, test or live run was done; nothing here was committed to a held branch.

Base: `origin/main` at `f69e8faa7` (V). `effcfg --app` hash on main was `bfaf8094fdc6` in the 11b map (S; not re-measured here, the quiet rule forbids a build).

## 1. Members

File overlap = files changed by two members (V: `git diff --name-only origin/main...<branch>`, pairwise `comm`; generated shared files, `docs/knobs.md`, `agreement.json` and `backlog/` ignored). Hash step: whether the member moves `effcfg --app`.

| Member | Where | What it changes | Overlap with other members | Hash step |
|---|---|---|---|---|
| barb019c (+019b) | `agent/w-barb019c` 739a644fe | Barbarian: gear tiers, class profile, dual-wield gear check, act gates, `farmband.json` families, build file (data plus gear code) | none with members below except via barb019d | changes (3b452674f857 in the 11b chain, S) |
| barb019d | `agent/w-barb019d` 033a3fa97 + `w-barb019d-staged.patch` | Barbarian recert tooling (`andyrecert.*`, `tiers.json`, `levelfresh.json`), `setup-banked.tsv` | `farmband.json` with bandfix; `tablerotations.golden.txt` with capdata and capdata4; `setup-banked.tsv` with mercprice | staged patch changes (e34499c23e7b without bandfix, S) |
| mercplayer2 | `agent/w-mercplayer2` 83affcd9c | player-owned merc: `cmd/d2bot` merc wiring, `internal/merc`, `questboard`, `automations.json`, `features.json`, `leveling.go`, `routeguard.go` | mercprice (inherits it) | changes (a147ba897d0b, S) |
| mercprice | `agent/w-mercprice` 07a6d934a + staged patch | merc hire price (`plandata/hireprice.*`, `town/merc.go`, tuning knobs) on top of mercplayer2 | death-rules on `routeguard.go` (V); barb019d on `setup-banked.tsv` (V) | neutral (8986e884085c, S) |
| skill caps | `agent/capdata` c6070df5a (hammerdin x3, sorceress_normal30_atk), `agent/w-capdata4` 5042c9358 (contains capdata, per V `merge-base --is-ancestor`; adds amazon, assassin, druid, necromancer data, `buildfile.Expand`, `skillcap.go`, B8 lint) | build files under `internal/plandata`, `docs/plan/data`, `data/build-cap-ratchet.json` | capdata is a subset of capdata4 (take capdata4 only); `tablerotations.golden.txt` with barb019d | changes (U: no number measured for caps) |
| capbotrule | `agent/capbotrule` 790eb42ae | bot rule: `points/legal.go`, `agency/validate.go`, `leveler/autoalloc.go`, `skilltree.go` | `points/tables_test.go` with capdata and capdata4 | U (rule, probably neutral on a fresh run; not measured) |
| farm-band fix (bandfix) | `~/.cache/tick/held/bandfix-farmband.patch` (V: 3 files, +117) | one gated band `tamoe_pit2_late` in `farmband.json` plus `plan_farmband_late_test.go`. Owner decision 23:05: row shortened to clvl 14-16 (S queue note); the patch text still says 14-17 (V, README line), so edit it | `farmband.json` with barb019 chain and past30b (both rewrite `families`) | changes (alone on base+farmgates 49fee03806f0, S) |
| farmgates2 / past30b (the gate schema bandfix needs) | `agent/w-farmgates2`, `past30b/past30b.patch` | `Band.Gates`, `PickWith`; past30b regenerated per family | `farmband.json` with barb019 | farmgates2 neutral; past30b 819b45f5fd90 (S) |
| bosscap2 | `agent/w-bosscap2` 1ed63d217 | boss cap knobs/data | none found in the 11b map | changes (dd9bc140ec0c, S) |
| resist double-count fix | `agent/w-resistpen` 75befa35d | `readinessfacts.go`, `d2/player.go`, `d2dsrc/player.go`, `leveler/resistgate.go` | none (V pairwise) | U: reads change what the bot sees, so plausibly changes behaviour, not the config hash |
| potion policy A | `agent/potionA` tip eb3e6c395 (V, branch exists; patch `potion-policy-a-0.1.9.patch`, held); proposal `docs/process/potion-spend-policy-proposal-2026-12-11.md`. New `resource.healPortalPct` 35 (0..60, 0 = old), `tripHealPct` unchanged at 50 (S) | heal-only portal trips (owner decision 23:05) | changes: 1a70554341c7 alone on main (S) | U: whether it is stacked or dark is open; internal/resource/town.go and docs/knobs.md (V) |
| tidy stage | no branch needed: `loot.rulesEngineLate` value 1 (S: owner popup 22:58, "with the 0.1.9 stack"; replay 0 mismatches in 264,600 decisions, S queue 20:20) | knob flip in the data/dark-launch row; sell stage stays dark | none | changes the hash (a default flips; U that it shows in `effcfg --app`) |
| deathrules | `agent/deathrules` bcdbf75ce (card only) + worktree edits | R2 and R3 removed, R1/R5/R11 softened, clvl-18 Andariel gate dropped, chicken and cheap floors kept (owner 23:15). Card owns `internal/bot`, `internal/env`, `internal/questboard`, `data/questboard/act1.json`, `data/darklaunch`, `docs/knobs.md` | V: uncommitted so far, only `internal/bot/routeguard.go` (+9/-3) and a new `deathrules_test.go` | changes (new defaults; the card's AC 2 asks for the new hash) |

## 2. Predicted conflicts

Known and still valid (V, 11b map): `cmd/d2bot/glancewire.go`, `docs/automation-unlocks.md`, `internal/bot/leveling.go` (mercplayer2 and mercprice against main), `internal/bot/plan_farmband_test.go` (barb019c and 019d). `git merge-tree` against current main was clean for capdata, capbotrule, w-capdata4, w-resistpen, bandfix-held (V, no conflict lines); I did not re-run it for the merc and barb tips.

New or newly relevant:

1. `internal/bot/routeguard.go`: mercprice already touches it (V), and deathrules edits it now (V). Both are on the road guard (`RouteLevelHold`, `probeRoadEntry` region in mercprice's diff against main). Expect a textual conflict if both edit near `routeGuardHop`; resolve by keeping both intents (U).
2. `internal/plandata/farmband.json`: barb019 chain, past30b and bandfix all edit it (V for barb019d x bandfix). The only file where order decides the result; see the 11b map section 4.
3. `internal/combat/testdata/tablerotations.golden.txt`: capdata, capdata4 and barb019d all change it (V). Regenerate after the last member, do not hand-merge.
4. `tools/provingground/golden/setup-banked.tsv`: barb019d and mercprice (V); regenerate if preflight diffs.
5. `internal/points/tables_test.go`: capbotrule against capdata/capdata4 (V). Small, keep both.
6. Death-rules overlap with `leveling.go`, the route files and plandata: NOT yet knowable. The branch has no commits beyond its card (V `git log`), and its worktree edit is `routeguard.go` only. Its card allows the whole of `internal/bot` and `internal/env`, so `leveling.go` (also touched by mercplayer2) and `resource.go`/`task.go` (merc) may collide once it is committed. Re-run `git merge-tree --write-tree --name-only origin/main agent/deathrules` when it is committed (U for the result).
7. `docs/knobs.md` is generated: regenerate after every step, never resolve by hand (S 11b map).

## 3. Recommended order and hash chain

Order (the 11b order, with the new members placed by overlap; U for placement of the unmeasured ones):

| Step | Member | Reason | `effcfg --app` after |
|---|---|---|---|
| 0 | 0.1.8 cut | baseline | bfaf8094fdc6 (S, V in 11b) |
| 1 | barb019b, barb019c | data plus gear code; resolve `plan_farmband_test.go` | 3b452674f857 (S) |
| 2 | bosscap2 | clean | dd9bc140ec0c (S) |
| 3 | skill caps: w-capdata4 (includes capdata), then capbotrule | data first, rule second, so the rule's tests see legal tables; B8 lint must be green | NEW LINK, not measured (U) |
| 4 | mercplayer2 | 3 known conflicts | a147ba897d0b before the cap link; will differ (U) |
| 5 | mercprice (+ staged patch) | neutral on top of step 4 | same as step 4 (S) |
| 6 | farmgates2 | neutral | same (S) |
| 7 | past30b regenerated | rewrites `families` | 819b45f5fd90 in the old chain; will differ (U) |
| 8 | bandfix, edited to clvl 14-16 | re-add the inserts under surviving families | not measured (S alone 49fee03806f0) |
| 9 | deathrules | last code member: it touches the files merc also touches, so it merges onto the settled tree. Built (S, held README, branch `agent/deathrules` fd83eb2b6): R4 sets `quests.andarielGateLevel` to 11 (not "no gate"); R5 levels 2 to 1 (validator minimum 1). Alone: 4d96b7722a05 (S) | NEW LINK (U; 4d96b7722a05 alone, S) |
| 10 | resist double-count fix | independent of everything (V); place it late so its effect shows alone | NEW LINK or neutral (U) |
| 11 | potion policy A | branch `agent/potionA` eb3e6c395 exists (V) | NEW LINK (U; 1a70554341c7 is its value alone, S, not stacked) |
| 12 | tidy stage knob (`loot.rulesEngineLate` 1) | a knob flip; keep it separate so a revert is one commit | NEW LINK (U) |
| 13 | barb019d staged patch | goldens change with everything above | e34499c23e7b in the old chain; every link after step 1 shifts it |

Which links of `bfaf8094fdc6 -> 3b452674f857 -> dd9bc140ec0c -> a147ba897d0b -> 8986e884085c -> 819b45f5fd90 -> e34499c23e7b` change: the first three hold if the cap data (step 3) does not touch config; caps are build-data, and whether `effcfg --app` covers build data is U, so step 3 may add a link or leave the value unchanged. **Combined stack hash: UNMEASURED** (U; no rebuilt stack was measured, the values above are per member or per alone-link, S). Every value from step 4 on is not trustworthy until the stack is rebuilt and re-measured, because steps 3, 8, 9, 11 and 12 are new or edited since the chain was measured. The cut commit sets `release/gates.json` `config_hash` once, after the last step (S, 11b map section 5).

## 4. Recert rows

Rules (S `docs/process/run-labels.md`): Earned needs a fresh-created hero or an EARNED-chain save, no premade item set, `resource.gearDecisions` 1 and `leveler.gearScore` 1, zero writes after the start, a registered seed, a clean tree on main. A hash change retires earlier evidence (ADR 0037 freeze, S 11b map), so recert rows are per final hash.

How the stack is proven: `docs/process/recert-plan-0.1.9-2026-12-12.md` (queued as `agent/recert19`, #3066; not on main yet, S).

Night order (S queue 23:05): night 1 is the Paladin probe for 0.1.8 (seeds 6100-6105, 6 slots). The 0.1.9 recerts follow only after the stack lands and the hash is measured.

| Member | Needs its own fresh Earned row? | Class and seeds |
|---|---|---|
| barb019c/d | yes: Barbarian has no row today; fresh-created Barbarian (U on seeds; barb019d's `andyrecert` tooling is for this) | Barbarian |
| skill caps | yes, for every class whose build file changed (Paladin hammerdin, Sorceress, Amazon, Assassin, Druid, Necromancer). Cheaper alternative: one row per class that actually plays (U) | per class |
| merc (player-owned, price) | yes, but only if the owner decides merc is player-owned: the behaviour change shows on a full Act 2 run | Paladin and Sorceress |
| farm band | yes: Tamoe/Pit row at clvl 14-16 is only reached in a long run | Sorceress and Paladin |
| deathrules | yes, and compare deaths against the prior Earned rows: the point of the change is more deaths accepted | Sorceress and Paladin (the card's AC 1 names those two) |
| potion policy, tidy | yes, in the same rows (spend and stash behaviour are visible only in long runs) | any Earned row |
| resist fix | not separately; covered by any row after it lands (U) | n/a |

Suggested sequence once the stack lands: (a) Sorceress and Paladin Earned on the final hash (covers caps, merc, band, deathrules, potion, tidy at once); (b) Barbarian fresh row; (c) Amazon, Assassin, Druid, Necromancer only after (a) is green. A red in (a) is bisected by the step list in section 3, which is why each step should be its own commit.

## 5. Open decisions for the owner

1. Merc: player-owned until Andariel, or keep auto (gates step 4 and the `rogueGate` case; S 11b map).
2. Potion policy A: branch `agent/potionA` exists (V, eb3e6c395). Who writes the build brief, and does it ship on or dark?
3. Resist double-count fix (`w-resistpen`): still HELD on the owner's own hold (S queue); land in the stack or later?
4. Death-rules: the card's `owns` is broad (`internal/bot`, `internal/env`, `internal/questboard`); confirm that is intended, since it widens the conflict surface (V).
5. Skill caps: take w-capdata4 whole (it contains capdata), and is a Frenzy/Double Swing B8 remainder for Barbarian (S queue: B8 only for barbarian_frenzy_guide, Double Swing clvl 8, Frenzy clvl 26) an accepted allowlist entry or a fix?
6. Tidy: ship `loot.rulesEngineLate` 1 as its own commit at the end (recommended) or inside another step.
7. Recert scope: one Sorceress plus one Paladin Earned row, or one per class changed by the caps.
8. Hash policy: re-measure the whole chain once on a throwaway rebuilt stack before the cut (needs worker-host time, not tonight).

## 6. Not done

No build, test, vet, live run or rebuilt stack; merge-tree was run only for the five tips named in section 2; hash values after step 3 are unmeasured; deathrules is not committed, so its real file set is unknown.
