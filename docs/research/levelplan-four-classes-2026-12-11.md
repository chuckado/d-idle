# Level plan for Amazon, Assassin, Necromancer, Druid (Normal, clvl 1 to 30): families, gates, tests, cards

> status: CORRECTION 2 (card 58301, 2026-12-11; supersedes the counts below): on main `a3c269ad8` (default tables identical to `51b6b249f`) `go run ./cmd/buildlint` B8 is confirmed, and the default-table cap breaks are exactly two skills: `assassin_fireblast_normal30` Wake of Fire Sentry over the cap at clvl 15 to 30 (+1 at 15 to 20, +2 at 21 to 29, +1 at 30; 20 points at clvl 30 against a cap of 19), and `sorceress_normal30_atk` Fire Ball over the cap at clvl 20, 21 and 22 (+1 each: 10 vs 9, 11 vs 10, 12 vs 11). Amazon, Druid and Necromancer default tables: no break. The "14 breaks from clvl 16" and "Fire Ball at 21 and 22" figures (SME file) are withdrawn. The table fix exists on `agent/w-capdata3` at `5042c9358`, NOT on main: buildlint shows no B8 for either table there, and a hand replay gives Wake of Fire exactly at the cap from clvl 12 to 30 and Fire Ball 10 at clvl 21 and 11 at clvl 22 (not 8 and 9, as one earlier hand note said). Tags: V (buildlint and a replay of the table JSON, this card).
>
> status: CORRECTION 2026-12-11 (card 57900): the cap replay below counted quest points as exempt, which is wrong (quest points obey the cap; SME file point 2). Current main (51b6b249f) `go run ./cmd/buildlint` B8 on the default tables: `assassin_fireblast_normal30` Wake of Fire Sentry holds 5 at clvl 15, cap 4 (needs 16); `sorceress_normal30_atk` Fire Ball holds 10 at clvl 20, cap 9 (needs 21); Amazon bow, Druid fire and Necromancer summoner: no hit. The counts and clvl dates in sections 0 (item 2), 3.3, 4 (Assassin row), 6, 9 and 10.2 (item 6) that disagree with this line are withdrawn; the replay numbers are kept as history only.
>
> status: plan, docs only, nothing run, no data changed. Classic 1.14d, offline Normal. Tags: **V** = read in a repo file this run (file named) or computed by me from such files (arithmetic shown); **S** = from a doc of ours that I did not re-read the primary of (doc named); **U** = estimate, judgement or veteran memory, not verified. Where I quote the class audits, their tags carry over (S). Branches `agent/w-barb019` (Barbarian family) and `agent/w-farmgates2` (gates) are NOT on main; I read them from git, so everything about them is V of the branch tip, not of main. Not read this run: the primary `docs/research/decomp71-skill-cap-2026-12-10.md` (the cap rule is S through the audits), `docs/probes/amazon-andariel-2026-12-06.md`, any live log.

## 0. Summary (what to do, in one screen)

1. All four classes have NO class-specific data today. Amazon and Assassin run the Paladin's `martial` bands; Necromancer and Druid run the `caster` bands made for the Sorceress. The only `active:true` row is the Paladin's (V `levelplan-normal.json`, `farmband.json` read on main at `210b713ca`).
2. The Sorceress needs no new family: she is the `caster` family's own class, her inactive row equals the caster bands before clvl 13 (V lpsources 3), and she has an Andariel gate row (V `actgates.json`). Her one data fault is `sorceress_normal30_atk` holding Fire Ball 10 at clvl 20 against a cap of 9 (V buildlint B8 on 51b6b249f; the earlier "11th and 12th point at clvl 21 and 22" was the older table). It is a table fix, not a band fix.
3. Mechanism: copy the Barbarian's choice (V branch `w-barb019`, test comment "0.1.9 spec D1 option B"): one `farmband.json` family per class, so no class ever reads another class's rows. After this plan `caster` = [sorceress] and `martial` = [paladin]; the new families are `amazon`, `assassin`, `necromancer`, `druid`.
4. Honest content of the first version: Amazon and Assassin get the Barbarian-proposal windows (U, one level later than the Paladin's) plus a class gate row; Necromancer and Druid keep the caster windows unchanged (V numbers, the SME file gives no reason to move them, sections 7 and 8) and only gain their own family so they can carry gates and a class Andariel row. No number in this plan beats the first earned run; every window is U until one exists.
5. Two Go gaps block part of what the veterans ask for (section 2.3): `actgates.json` cannot carry a life floor or an antidote count (V `ActGate` struct), and band `gates` cannot express a physical-damage or supply floor (V `Gates` struct on `w-farmgates2`).
6. Order (program doc section 1 is the brief's order): Necromancer, Amazon, Druid, Assassin; the Assassin table has a cap fault that must land first. Seven cards, section 11. Everything changes `plan.tables_hash`: 0.1.9 Group 2.

## 1. Starting point per class (V unless tagged)

| Class | Normal Act 1 source today | Own review row | Andariel gate (V `actgates.json` + `data/questboard/families.json`) | Default table |
|---|---|---|---|---|
| Paladin | own ACTIVE row (22 slices) | active | class row 18/18, retreat | `paladin_normal30_v2` |
| Sorceress | `caster` bands (7 rows) | inactive, 15 slices | class row 18/18 | `sorceress_normal30_atk` |
| Barbarian | `martial` on main; own `barbarian` family on `w-barb019` (16 rows, all tag U) | inactive, 16 slices | class row 15/14 provisional on the branch; archetype melee 15/14 on main | `barbarian_melee_normal30` |
| Amazon | `martial` (Paladin copy, 10 of 16 rows say "copied from the shipped Paladin level plan v3 row") | inactive, 16 slices; its windows equal the Barbarian REVIEW row (cold plains 4-8, stony 7-12, woods 9-13, tamoe 10-14, jail 13-16, catacombs 13-18) | none: archetype melee 15/14, family tagged UNSURE | `amazon_bow_normal30` |
| Assassin | `martial` (Paladin copy) | inactive, 16 slices, same windows as Amazon | none: archetype `caster` 18/18 (families.json maps Assassin to caster, tagged UNSURE) | `assassin_fireblast_normal30` |
| Necromancer | `caster` | inactive, 15 slices | class row 18/18 `provisional` | `necromancer_summoner_normal30` |
| Druid | `caster` | inactive, 15 slices | none: archetype caster 18/18 (UNSURE) | `druid_fire_normal30` |

Active class takes ONLY its own slices (`stepsFor`, S program doc section 0); a family fallback keeps the shipped Act 2+ rows (S lpsources 1). So a family may stop at Act 1 and the hero continues on the shipped progression rows; the martial family and the Barbarian branch family do carry five Act 2 rows (V `farmband.json`: rocky_dry_hills 16-24, far_oasis 17-25, lost_city 19-26, claw_viper_temple 21-27, ancient_tunnels 22-28 for `martial`).

Current band windows that this plan starts from (V `farmband.json` on main):

| Row | `martial` (Paladin copy; Amazon, Assassin) | `caster` (Sorc, Necro, Druid) | Barbarian family (V branch `w-barb019`, tag U) |
|---|---|---|---|
| blood_moor | 1-3 | 1-4 | 1-4 |
| cold_plains | 3-6 kit 4 | 5-8 kit 4 | 4-8 kit 5 |
| caves (9,13) | 6-9 | 6-9 | 6-9 |
| stony_field | 5-8 kit 6 | 8-12 | 7-10 kit 8 |
| black_marsh / dark_wood | 7-11 / 8-11 | in tamoe_marsh 9-13 (7,6,5) | 9-11 / 9-12 |
| tamoe | 9-13 | (above) | 10-14 |
| jail | 11-14 | none | 13-16 |
| catacombs | 12-18 (35,36) | 13-21 (36,35,34) | 14-19 |
| forgotten_cellars | 15-22 | none | 16-22 |
| catacombs_late | 15-24 | none | 16-24 |
| Act 2 rows | 5 rows to clvl 28 | none (shipped rows) | 5 rows, entry +1 |

## 2. The exact data shape

### 2.1 Families and sharing (V `internal/plandata/farmband.go`, `farmband.json`)

- `families` is a map `familyName -> [lowercase class ids]`. `ParseFarmBand` rejects a class in two families, an unknown family under `difficulties`, a duplicate band id inside a family, a band without areas, a bad level range, a tag not in V/S/U, and an empty `why`. `Bands` errors when a family has no bands for a difficulty and when the class is unknown (no fallback to another class).
- "Sharing" means only this: classes listed in one family read one band list. Today the sharing is explicit data (`martial`: paladin, barbarian, amazon, assassin; `caster`: sorceress, necromancer, druid). The Barbarian branch already pulls `barbarian` out of `martial`. This plan pulls out the other four:

```json
"families": {
  "caster":      ["sorceress"],
  "martial":     ["paladin"],
  "barbarian":   ["barbarian"],
  "amazon":      ["amazon"],
  "assassin":    ["assassin"],
  "necromancer": ["necromancer"],
  "druid":       ["druid"]
}
```

and `difficulties.normal.<family>.bands` for each. Row order is behaviour: of two plain bands holding a clvl the LATER row wins (V `Pick` doc). Each class family is a full copy; a copy that differs from its source in no row is allowed in step 1 only if tagged U and named (card `lpfam`, section 11).

### 2.2 Gates on bands (V branch `w-farmgates2`)

`Band.Gates` holds `minFire`, `minCold`, `minLightning`, `minPoison`, `minLife` (positive ints; an empty object is rejected). `PickWith(..., hero)` skips a gated band whose gates are unmet or whose hero reading is nil (fail closed) and the pick falls back to the other band that holds the clvl (never to another class). In the bot a gated band joins the steps at pick time after the last step that enters at or below its level (`stepsOpt`), reading `Player.Resist` and `MaxLife` from the snapshot.

Consequence for data (V from that `PickWith` doc, my reading): a gated band is an overlay. Its window must be covered by an ungated band of the same class, or a hero below the gate has no band at those levels. Every gated row therefore needs a named ungated cover; a test must assert it (section 10.2).

In Normal every resist reads 0 (V actgates tag `minResist`: "Normal has no resist penalty"), so the four resist gates do nothing in Normal and `minLife` is the only gate that can bite. How much it bites: a hero that follows its default table never falls below the table's own life (section 3.2), so a table-life floor catches only an off-plan hero (stat points spent elsewhere, an imported or respecced character). That is still worth having (U), but it is insurance, not the answer to the class dangers below.

### 2.3 Gaps the schema cannot close (V structs)

| What the veterans want | Why it cannot be written today | Needs |
|---|---|---|
| Andariel life floor and antidote count (Barbarian SME review items 2; Necromancer, Druid, Assassin SME readiness rows) | `ActGate` (V `actgates.go`) has `level`, `levelMerc`, `potions`, `torso`, `minResist`, `requiresRetreat`, `noRetreat*`, `provisional` only | one Go card: `minLife`, `antidotes` (shared with the Barbarian row; `DisallowUnknownFields` makes a JSON-only try a parse error) |
| Amazon: quiver or javelin stock before a band | `Gates` has no supply field; `ammo` is a future line of `internal/supply/priority.go:14` (S Amazon audit) | AM3 of the Amazon audit (supply card) |
| Amazon: physical melee pressure | no physical resist or defense stat in `Gates` or `HeroStats` | not worth a field before an earned run shows deaths by class of damage |
| Necromancer / Druid: minion or summon count before a band | not in `HeroStats` | NA5 census card first; only then a field |

## 3. Method and two checks that apply to every class

### 3.1 How windows are chosen (the rule, so no number is invented)

1. Start from the class's present source row (`martial` or `caster`, V above).
2. For a class with an own review row in `levelplan-normal.json` use its windows only as a cross-check (V: the Amazon and Assassin review rows are the unadjusted Barbarian review row, "today's melee rows, no survival model", S lpsources 3).
3. A delta against the source needs an SME-file reason (section 5 to 8 cite it) AND a number measured in a file. Where only the veteran reason exists, the window is `tag: U` and the SME question list (section 12) asks for the number.
4. The Barbarian proposal's "entry = Paladin entry + 1 to 2, exit shifted the same, so no gap opens" (V proposal section 3) is the only shift rule in the repo. Applying it to a class whose SME file says it is NOT a weak-damage no-aura melee is a judgement; I apply it to Amazon and Assassin and say so.

### 3.2 No-gear life by clvl, from each default table (V arithmetic)

Formula (V SME class files section 1 and 3, checked: it reproduces the SME's own table, e.g. Necromancer clvl 10 = 45 + 1.5 x 9 + 2 x 42 = 142.5): life = start + per-clvl x (clvl - 1) + per-Vit x Vit points added by the table. Start life is U in every SME file (not in the tables): Amazon 50, Assassin 50, Druid 55, Necromancer 45, Sorceress 40. Vit points summed from the `rows` of each default table (`build-<table>.json`).

| clvl | Amazon bow | Assassin fireblast | Druid fire | Necromancer summoner | Sorceress atk |
|---|---|---|---|---|---|
| 5 | 118 | 88 | 101 | 85 | 88 |
| 8 | 169 | 139 | 136 | 120 | 124 |
| 10 | 203 | 173 | 158 | 142 | 148 |
| 12 | 222 | 192 | 172 | 156 | 172 |
| 15 | 258 | 243 | 196 | 180 | 208 |
| 16 | 275 | 260 | 208 | 192 | 220 |
| 18 | 309 | 294 | 230 | 194 | 244 |
| 20 | 343 | 328 | 254 | 198 | 268 |

Reading (V of the numbers, U of what they mean): the Necromancer is within 3 percent of the Sorceress at clvl 8 (120 against 124), which is the entry the caster Stony Field row was written for; from clvl 16 to 20 her life is flat at 192 to 198 because the table moves Vit to Strength (Vit total stops at 62; table rows 17 to 21 spend stat points on Str). The Druid is above the Sorceress at 5 and 8 and below her from clvl 12. Amazon and Assassin are 30 to 40 percent above the casters at clvl 8 and 15.

### 3.3 Skill-order check against the cap rule (V replay of the five default tables)

Rule: the nth point of a skill needs `clvl >= reqlevel + n - 1` (S: decomp71, run against game.exe, quoted by the Necromancer audit section 2 and the Assassin audit 1.3 where `rules.cpp:1513` `can_learn` says the same; the repo's own `points_test.go:150` says the opposite, the Assassin audit leaves it open). I replayed every row of each default table with `reqLevel` from `data/capabilities/capabilities.json` (itself S: "generated row: class is S"), counting quest-tagged points as exempt. CORRECTION (banner): quest points are checked against the cap too, so this replay is withdrawn in favour of buildlint B8.

| Table (default) | Rows | Cap breaks (current main, V buildlint B8 on 51b6b249f) |
|---|---|---|
| `amazon_bow_normal30` | 2-30 | 0 (`amazon_javelin_normal30` is B8, not the default) |
| `assassin_fireblast_normal30` | 2-30 | 1 skill: Wake of Fire Sentry over the cap at clvl 15 to 30 on main (holds 5 vs cap 4 at 15; the Radament point at 15 is the first over; +2 at 21 to 29); the fixed table on `agent/w-capdata3` 5042c9358 has 0 |
| `druid_fire_normal30` | 2-30 | 0 (`druid_fire_guide` is B8, not the default) |
| `necromancer_summoner_normal30` | 2-30 | 0 |
| `sorceress_normal30_atk` | 2-30 | 1 skill: Fire Ball over the cap at clvl 20, 21 and 22 on main (10 vs 9, 11 vs 10, 12 vs 11); the fixed table on `agent/w-capdata3` 5042c9358 has 0 |

So the Assassin and the Sorceress are the two default tables with a cap fault, and both are small. The Assassin one matters for the Andariel fight: if the cap is real, the game refuses points the table plans, and the Wake of Fire level at clvl 15 to 18 is one point above what the cap allows. (The earlier "14 rows" and "Wake of Fire 7, not 8 at clvl 18" figures came from the quest-exempt replay and are withdrawn.) Settle the cap first (Assassin audit card 1) or fix the table to the cap (it loses nothing if the cap is not real, because points only move later). The dispute itself is not mine to settle.

## 4. Quest and readiness anchors per class (S: `docs/sme/class-*.md` section 10; table values V from my replay)

Den, Blood Raven, Countess and Andariel are quest slices, not bands (V `ApplyFarmBand` keeps only area 8, Den, from the shipped rows; band classes have no Blood Raven row, V lpsources 3). The board and the journey own them. The anchors below are what the family bands should respect; they are class-specific readiness numbers from the SME files (all U in those files) set against what the default table holds (V).

| Class | Den / Blood Raven (SME) | Table holds | Andariel (SME) | Table holds at clvl 15 / 16 / 18 |
|---|---|---|---|---|
| Amazon | clvl 5-6, Fire Arrow >= 3, 4 health + 1 mana, 3+ arrow stacks | Fire Arrow 5 at 6 | clvl 14-16, life >= 220, Exploding Arrow 1 (clvl 12), antidotes, merc | life 258/275/309, Exploding Arrow 4/5/7 |
| Assassin | clvl 6-8, Fire Blast >= 4, 4 health + 3 mana | Fire Blast 4 at 6 (`Fire Trauma`) | clvl 16-18, Wake of Fire >= 4, life >= 230, 4 mana + 4 health, merc | life 243/260/294, Wake of Fire 5/6/8 on the older table (cap at 16/17/18 is 5/6/7; current main breaks the cap at 15, see banner) |
| Druid | clvl 6-8, Firestorm >= 5 | Firestorm 5 at 6 | clvl 16-18, Fissure (Eruption) >= 5, life >= 190, Cyclone Armor cast first, merc | life 196/208/230, Eruption 4/5/7, NO Cyclone Armor in the table |
| Necromancer | clvl 7-8, Raise Skeleton >= 3, Skeleton Mastery >= 2, Clay Golem 1 at 6 | RS 3 SM 2 at 7; golem at 6 | clvl 16-18, RS and SM 5 each, mage 1+, life >= 150, 6 potions, merc | life 180/192/194; RS 4, SM 4 until clvl 18 (RS 5 at 18, SM 5 at 19) |

Finding (V arithmetic): the Necromancer default reaches the SME's "5 and 5" only at clvl 19, one level after the proposed 18/18 gate; the Druid default has no Cyclone Armor at all (V audit summary 2). The other two classes meet their SME readiness row on paper.

## 5. Amazon

**Family `amazon`, 16 rows** (11 Act 1, 5 Act 2). Windows = the Barbarian-branch rows (section 1 table, V) with the deltas below. All tag U.

| Row | Window (kit) | vs `martial` today | Reason / note |
|---|---|---|---|
| blood_moor | 1-4 | exit 3 to 4 | Fire Arrow starts at clvl 2 and the start javelin is the attack until a bow is bought (V table `main_attack`: Throw to clvl 2) |
| cold_plains | 4-8 (5) | entry 3 to 4 | review row 4-8 (V) |
| caves | 6-9 | same | |
| stony_field | 7-10 (8) | entry 5 to 7 | review row says 7-12 (V); exit 10 as the Barbarian |
| black_marsh, dark_wood | 9-11, 9-12 | entry +1 to +2 | review row merges them as `woods` 9-13 (V); keep two rows so the picker has one area per window |
| tamoe, jail | 10-14, 13-16 | +1, +2 | review row equal (V) |
| catacombs | 13-18 | entry 12 to 13 | the Amazon SME says Andariel clvl 14-16 (S), so keep her review exit 18 (V) instead of the Barbarian's 19 |
| forgotten_cellars, catacombs_late | 16-22, 16-24 | entry +1 | Barbarian rows |
| Act 2 (5 rows) | Paladin entry +1 | | same rule as the Barbarian proposal |

**First class-specific danger.** Not life (V section 3.2: her life is the highest of the four at every level). The audit's top gap is supply: the quiver was lost in 6 of 24 runs and never re-bought when poor; every kill was a run that kept its quiver (S Amazon audit summary 4, section 4 rank 1). Then physical melee reaching a ranged, low-defence hero: SME section 8 lists "out of arrows or mana mid-pack, merc dead then melee packs" as the predicted bot deaths (U, predicted not seen). A band cannot gate either today (section 2.3). Cheapest honest guard for v1: the Barbarian-style later entries above (less exposure to the later bands while the quiver risk exists), and activation only after the supply card.

**Gate on bands.** `minLife` on the Act 2 rows only, floor = table life at the band's entry clvl rounded down to 5 (rule, section 3.2): rocky_dry_hills entry 17 gives 290 (V: 292), far_oasis 18 gives 305 (V: 309). U whether any floor is wanted: the Amazon's life is not the binding resource.

**Skill-order check.** `amazon_bow_normal30`: 0 breaks (V replay). Fire Arrow 5 at clvl 6, 10 at 15; Multiple Shot 1 at 7 (reqlevel 6, V capabilities); Exploding Arrow 1 at 12 (reqlevel 12, so the exact floor) and 4 at 15. Matches the SME Andariel row. The multishot endgame table's opening (no Vitality until clvl 8, four of the first five points on passives and a buff) is NOT the default; it matters only for `--build endgame` (S audit AM5).

**Andariel gate row (Barbarian pattern).** Today: archetype melee 15/14 (V). The SME file says clvl 14-16 (U) while the measured cells (CHEATED kit, S) killed 2 of 8 at clvl 18 and 3 of 8 at clvl 22, and the audit's own AM2 card quotes a probe proposal of 26. Proposal: class row `{"level":18,"levelMerc":18,"potions":6,"torso":true,"minResist":0,"provisional":true}` (18 = the level of the first measured cell, U), tagged "NOT a measurement; the earned row AM6 replaces it". It will not pass G1 before the supply card; that is the point of the order.

## 6. Assassin

**Family `assassin`, 16 rows.** Same windows as the Amazon (the two review rows are identical, V). The one SME-driven change I am willing to propose without a number: none; the SME file says "weak between clvl 12 and 18 until Wake of Fire has points" (S section 8) and the table holds Wake of Fire 5 at 15 (V), so the weak window is clvl 12 to 14, which the later Jail (13) and Catacombs (13) entries already respect for a hero at the table's pace (U). Sentry placement time argues for the merc: a Rogue after Blood Raven, Act 2 Desert merc later (SME section 5, S).

**First class-specific danger: traps and life.** "Trap-laying while a pack is already on top; running out of mana mid-pack (traps 13 to 20 mana each); no merc" (SME section 8, U predicted). V facts around it: the trap planner has only run on a CHEATED clvl 30 hero (S Assassin audit 0 item 2); mana is thin (SME: pool 49 at clvl 10, V table puts 10 Energy points by clvl 3); life 173 at 10 (V section 3.2) is below the Amazon's 203 and above the Necromancer's 142. `Gates.minLife` is the only floor available. Veteran-only guard: mana potion column, which is a kit, not a band.

**Gate on bands.** `minLife` on jail and catacombs rows with the rule floor: jail entry 13 gives about 210, catacombs entry 13 about 210, cellars entry 16 gives 260 (V arithmetic, 192 at clvl 12 plus 17 life per level from the table's Vit pace). U that these floors add anything for an on-plan hero (section 2.2).

**Skill-order check.** One B8 break on Wake of Fire Sentry from clvl 15 (holds 5, cap 4; section 3.3 as corrected). Blocker: a family that sends her into Catacombs at 13 on the strength of a Wake of Fire she does not legally hold is data that lies. Fix before activation (not yet on main): merge the table fix on `agent/w-capdata3` at `5042c9358` (buildlint B8 clean there for both default tables), then re-run `go run ./cmd/buildlint` on main. Do this BEFORE the Assassin family activates; the cap oracle card (`skillcap-oracle` of the audit) is the test, not the fix. Related V faults that do not touch bands but touch the Andariel kill: `classOptions[Assassin]` names `Fire Blast` and `Dragon Flight`, neither a row (immune workaround dead), `NeedsWeapon(Assassin)` true although the table needs none (S audit gaps 4 and 5).

**Andariel gate row.** Today the archetype `caster` 18/18 applies (V; family tag UNSURE). SME says clvl 16-18 and life >= 230, 4 mana + 4 health. Proposal: an explicit class row `{"level":18,"levelMerc":18,"potions":6,"torso":true,"minResist":0,"provisional":true}`: same numbers, but the Assassin gets a row of her own and a G1 line of her own (no row exists for her today, V). The life floor (230) and the mana potions cannot be written yet (section 2.3); the table's life at 16 is 260 (V), so the floor would not bind.

## 7. Necromancer

**Family `necromancer`, 7 rows = the `caster` rows, unchanged (V numbers), tag U for the family copy.** Reason (V): clvl 8 life is 120 against the Sorceress's 124, the table holds Raise Skeleton 3 and Skeleton Mastery 3 at clvl 8 where the SME Stony Field-class anchor is RS >= 3, SM >= 2 at clvl 7-8 (S), the Clay Golem lands at 6, the entry of `caves`. Nothing in the SME file or the audit argues for moving a caster window. The caster row `catacombs` 13-21 (36,35,34) carries her whole Act 1 XP (measured 600 XP/min at clvl 15 to 20, V `farmband.json` why); a Necromancer-specific Jail or Cellars row has no source.

**First class-specific danger: low life with an army that dies.** V: start life 45 (SME), +1.5 per clvl, life 85 at clvl 5, 142 at 10, flat 192 to 198 from clvl 16 to 20 (section 3.2). SME: "life is the binding resource", skeletons at levels 1 to 3 have 29 to 53 life so the player dies first unless they stand between her and the monsters; Blood Raven's fire arrows if skeletons are not between; "Andariel's poison cloud kills the whole army" (S SME sections 3, 8; the later estimate section 'Andariel poison numbers' calls the 3-skeleton fight the one she wins, U). Corpses: raising needs a hostile corpse in reach (V audit section 4).

**Gate on bands.** `minLife` on forgotten_cellars and catacombs_late (entry clvl 15 on the caster family, 180 by the rule; the Necromancer is the one class where an on-plan hero sits at the floor for five levels, so the gate is cheap insurance and also the only class where a Vit-to-Str table change would show). Cover required (section 2.2): the ungated `catacombs` row holds clvl 13-21, which already covers cellars' 15-24 window up to clvl 21; the cover for clvl 22 to 24 is a worker decision (Q-N2).

**Skill-order check.** 0 breaks (V). Table is tight at Clay Golem 6, mage 12 and 13, Bone Armor 14 (S audit section 2). RS and SM reach 5 and 5 at clvl 19 only (section 4).

**Andariel gate row.** Exists: 18/18 provisional (V). Keep it. The lever is not the gate level (the SME 5/5 appears at 19; the audit's estimate says army size follows skill level and the 3-skeleton row is where she wins): it is the table variant NA4 of the audit. Life floor 150 (SME) is met (V: 180 at 15); antidotes are not writable (section 2.3). The earned runs `level.fresh-andariel-necro-b/-c` exist in `tools/provingground/scenarios/levelfresh.json` (S audit section 5) and are the first evidence for any number here.

## 8. Druid

**Family `druid`, 7 rows = the `caster` rows, unchanged (V numbers), tag U.** Reason (V): the Druid's life is above the Sorceress at clvl 5 (101 against 88) and 8 (136 against 124), the table holds Firestorm 5 at clvl 6 (SME Den/Blood Raven anchor: Firestorm >= 5 at clvl 6-8) and Fissure 5 at clvl 16 (SME Andariel anchor, V `Eruption`). The caster Cold Plains 5 and Stony Field 8 stand.

**First class-specific danger: the summons that are not there.** The brief's "Druid summons" is, for the default table, an absence: `druid_fire_normal30` buys no summon, no Energy and no defence skill (V audit summary 2; SME section 4 buys Raven, Spirit Wolf, Oak Sage, Dire Wolf), and the chores defaults name "Creeper", "Wolves" and Oak Sage that this table never owns (V audit). So with the default there is nothing to fail at; the danger is a hero with 44 mana at clvl 10 (V SME table: 44) and Fissure at 15 mana with a 2 s cast delay (S SME section 8) standing in melee when mana is out, no pet to absorb. If the owner picks the summoner variant, the danger moves to the unproven minion census (Necromancer audit item 4 applies; Druid minion class ids are U). Which table is default is an open owner decision (section 12 Q-D1); this plan assumes the shipped default.

**Gate on bands.** `minLife` on the late rows by the rule: catacombs_late/cellars entry 15 gives 195 (V 196). The Druid is the class where life is at the SME floor (>= 190 at Andariel, V: 196 at clvl 15 is 6 above it), so a floor at 195 is nearly the SME number, which is a reason to take it (S, U which value).

**Skill-order check.** 0 breaks (V). Fissure holds 1 at 12 (the reqlevel), 5 at 16.

**Andariel gate row.** Archetype caster 18/18 applies (V). Proposal: explicit class row 18/18 provisional (same numbers, row of her own). The SME wants "Cyclone Armor cast before the fight" and the default table has none; the row cannot say so. Flag: a Druid G1 on the default table is a result for a build the SME file does not recommend.

## 9. Sorceress: the check

- Her family `caster` is data about her (V: the caster rows equal her review row before clvl 13, entries Blood Moor 1, Cold Plains 5, Caves 6, Stony Field 8, Woods 9; she differs in Jail 13-16 (own row only) and Catacombs 13-18 against the family's 13-21).
- Andariel row exists, 18/18 (V). Retreat off.
- Fixes owned elsewhere: Fire Ball cap fault (V buildlint B8 on 51b6b249f, clvl 20; S card in 0.1.8), `freshBuild` vs catalogue default mismatch (S program doc section 2).
- After `lpfam` she keeps exactly today's behaviour: `caster` = [sorceress] with the same 7 rows; the test of section 10.2 pins every clvl 1 to 35.

## 10. Hash impact, tests, order

### 10.1 Hash (V `tablesHash()` in `internal/effcfg/effcfg.go`, per the Barbarian proposal section 1)

Any edit under `internal/plandata/` (farmband.json, actgates.json, a `build-*.json`) moves `plan.tables_hash`. Every card below is 0.1.9 Group 2 and each class activation needs fresh G1 to G5 evidence after its edit (S program doc section 0). `data/questboard/families.json` (archetype of a class) is outside `plandata`; whether it is hashed is U.

### 10.2 Tests (two-class rule, V AGENTS.md; shapes modelled on `TestFarmBandBarbarianOwnFamily` on `w-barb019`)

1. `TestFarmBandFamiliesExplicit` (plandata): the `families` map equals the exact seven-entry map of section 2.1, every class of `internal/d2/classtraits.json` is in exactly one family and has bands in `normal`. Adding a shared class later is a visible test edit.
2. `TestFarmBandClassFamiliesPinned` (plandata), per new family: held band id per clvl 1 to 35 pinned for the class (table-driven, same style as the Barbarian test), AND Paladin and Sorceress held bands pinned unchanged against their pre-split rows (two-build rule: the changed class plus one untouched).
3. `TestFarmBandNoSilentShare` (plandata): for each of the five non-Paladin classes, `Bands(normal, class)` differs from the Paladin's in at least one row (id, window or areas) OR its family carries a `U` "unchanged copy" row tag, so an accidental copy cannot ship unnoticed. Necromancer and Druid fall under the second branch in v1 and the test names them.
4. Gate tests (after `w-farmgates2` is on main): per gated band, `PickWith` with life one under the floor falls back to the named cover band; with nil hero the band is skipped; with the floor met the band holds. A coverage test: every gated band's `[min,max]` window is covered by an ungated band of the same family (section 2.2).
5. `actgates_test.go`: every class has a class row or an explicit archetype with a `provisional` line; Amazon, Assassin, Druid new rows parse; `minLife`/`antidotes` once added.
6. A cap test over the default tables (buildlint B8 on main, checked this card at `a3c269ad8`): 0 breaks for Amazon, Druid and Necromancer; Assassin (Wake of Fire, clvl 15 to 30) and Sorceress (Fire Ball, clvl 20 to 22) break until the `5042c9358` table fix is merged. The quest-exempt replay in section 3.3 is withdrawn; banner 2 has the counts.
7. Per package `go test -p 1 ./internal/plandata ./internal/bot` on the small box; whole repo only on the worker host.

### 10.3 Order and file ownership

`farmband.json` is one shared file (rules-short 2): one owner per wave. Sequence in the merge queue: `w-barb019` (family `barbarian`, branch) first; `w-farmgates2` (gates) next if any gated rows ship; then `lpfam`; then one class card at a time.

## 11. Cards (hand-written proposals; ids are for the coordinator; sizes in agent-hours are U, by analogy to the program doc; nights are heavy-run nights, 23:00 to 07:00 EST window, hidden instance)

| # | Card | Owns | Depends | Size | Nights | Done when |
|---|---|---|---|---|---|---|
| 1 | `lpfam`: split families, copies only | `internal/plandata/farmband.json`, `farmband_test.go`, `internal/bot/plan_farmband_test.go` | `w-barb019` merged | 3 h | 0 | Tests 1 to 3 of 10.2 green; every class's held band for clvl 1 to 35 equals today's (Barbarian: the branch's); `go test -p 1` on the two packages; no behaviour change, hash changes |
| 2 | `lpgate1`: `minLife` and `antidotes` in `ActGate` | `internal/plandata/actgates.go`, `actgates_test.go`, the reader in `internal/bot/actgate.go` | none; shares the field with the Barbarian row | 4 h | 0 | Fields parse (unknown still rejected), board reads them, two-class test (Paladin has none and passes) |
| 3 | `lpnec`: Necromancer class rows | `farmband.json` (own block), `actgates.json` (class row text only), tests | 1, 2; NA3 name fixes if the chore row is touched | 4 h | 3 (G1, S program doc) | gated cellars/catacombs_late with named cover; Andariel row life 150 + antidotes; two-build tests; fresh G1 10 seeds, label Earned, `writes after start: 0` |
| 4 | `lpama`: Amazon rows | `farmband.json`, `actgates.json`, tests | 1, 2, AM3 supply card, AM4 | 5 h | 3 | rows of section 5, class row 18/18 provisional; G1 only after AM3 |
| 5 | `lpdru`: Druid rows | same | 1, 2; owner answer Q-D1 | 4 h | 3 | rows unchanged from caster plus gates; class row; note in result that the default table lacks Cyclone Armor |
| 6 | `lpass`: Assassin rows | same | 1, 2; `skillcap-oracle` and `assassin-tablefix` of the Assassin audit | 5 h | 3 | rows of section 6, B8 clean table |
| 7 | `lpq`: SME answers to the list below into this doc | `docs/research/levelplan-four-classes-2026-12-11.md` | none | 2 h (d2-sme) | 0 | each Q answered or kept U with the reason; numbers still tagged |

`lpfam` alone ships no user-visible change; its value is the guard (a class can no longer inherit another class's rows without a test edit). Totals: about 27 agent-hours, 12 nights, one class at a time.

## 12. Questions for the d2-sme agent

Amazon
- A1. Her Act 1 is "strong" (SME section 8) yet the plan puts her one level behind the Paladin. For a bow Amazon with a Rogue and 2 quivers, what are the real entry levels for Cold Plains, Stony Field, Dark Wood, Jail, Catacombs? (Today U, Barbarian-shifted.)
- A2. What does a veteran mean by "Amazon vs physical" in Normal Act 1 and 2: melee packs reaching a ranged hero, or physical-immune types? (SME section 9 says the latter are 0 in Nightmare, so I read it as the former.) Which Act 1/2 monsters kill a bow Amazon first, and at what life?
- A3. Andariel: 15/14 (archetype, V), 14-16 (SME), 18 (first measured cell, 2 of 8) or 26 (probe, S)? Which life and antidote floor?

Assassin
- S1. Wake of Fire from 12 on 1 to 4 points: does a veteran enter Jail (Barracks) and Catacombs at 13, or wait for Wake of Fire 5 at 15?
- S2. Which monsters punish a trap-laying hero worst in Act 1 (placement time), and does Burst of Speed at 5 points change the entry?
- S3. Is Psychic Hammer at clvl 10 or Cloak (needed at 19) the right order; is the Energy 10 by clvl 3 right with a fire-trap main attack (U)?
- S4. Andariel: clvl 16, 17 or 18 with Wake of Fire 7; life 230 enough with her poison?

Necromancer
- N1. Skeleton count at Raise Skeleton 3 and Mastery 3 (clvl 8) in a Normal Stony Field pack: safe, or one clvl later?
- N2. Which cover for the gated cellars row at clvl 22 to 24 (an ungated Catacombs extension, or Tamoe/Act 2)? Is a life floor of 180 sensible for a hero who needs minions alive?
- N3. Mages at 3 to 5 by clvl 17 against RS and SM 5 and 5 by clvl 17: which one carries Andariel (NA4)?
- N4. Blood Raven: which hero position and which quest clvl?

Druid
- D1. Which table is the default: fire (shipped) or summoner? The shipped one has no Energy, defence or summon (V audit); the readiness row asks for Cyclone Armor.
- D2. Entry levels for Stony Field and the Marsh with 44 mana at clvl 10; is Fissure cast delay 2 s a reason to stay one band lower?
- D3. Andariel: 16, 17 or 18 with Cyclone Armor missing; life floor 190 or higher?

All four
- Q1. Which Act 2 rows for Amazon and Assassin (copy of the Barbarian +1) and which for Necromancer and Druid (shipped rows now; the caster family has none)?
- Q2. Is Tristram (Cain) a farm band for any of the four, or only a quest? (S Barbarian review item 5: humans do it at 11 to 13; the schema has no quest bands.)
- Q3. Countess (Forgotten Tower) at 13 to 16 for any class?

## 13. What this plan could not check

- Whether `kitLevel` means the same full kit for a bow Amazon (arrows) as for a Paladin: not read (U).
- How `stepsFor` behaves when a family stops at Act 1: taken from the program doc and lpsources (S), not re-run.
- All life numbers are no-gear and use U start life; the real `MaxLife` includes gear, so gate floors by the rule in section 3.2 are conservative (V of the direction, U of the size).
- Nothing was run in the game; no earned run of any of the four classes exists (S audits).
