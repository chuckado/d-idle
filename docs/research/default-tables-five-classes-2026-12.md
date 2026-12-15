# Default fresh tables for the five classes without a v2 table (card tables5, 2026-12-14)

> status: research doc, nothing built or run. Card TASK-1659 (`tables5`). Owner decision (popup, 2026-12-14): fix the five defaults NOW from the existing guide tables; do not wait for each class's proof run. This doc is the table plan and the gap list. Nothing here switches a class on; the Freeze (AGENTS.md, owner 2026-12-14: no third class, no Act 3 to 5 chains) stands, and every card in section 8 is a proposal for the coordinator.

Tags: V = read in a file of this repo this run (path given) or a test; S = secondary (a guide or SME doc of this repo, or a bot repo as quoted there); U = unverified, judgment or not read. Target is classic 1.14d; the guides cited are largely D2R pages (class-skill differences U, as the tables' own `tags` say). No number below comes from memory: each is from the named file.

## 0. Answer in ten lines

1. Today only two classes have a "fresh" (v2) table: `freshBuild` in `internal/leveler/build.go` maps `sorceress` to `sorceress_normal30_atk` and `paladin` to `paladin-normal30-v2` (V). The other five resolve through `gear.DefaultBuild` in `internal/gear/gear.go` (V): `necromancer_summoner_normal30`, `druid_fire_normal30`, `amazon_bow_normal30`, `assassin_fireblast_normal30`, `barbarian_melee_normal30`.
2. Those five "defaults" are already Maxroll-following Normal 1 to 30 tables, not placeholders (V, each table's `tags`). "Fixing the default" therefore means closing the places where the table and the combat profile disagree, not writing five new tables.
3. Barbarian: already done on main. Card barbshouts (TASK-1654, status Verify) changed the default table in place: Howl 12, Shout 13, Double Throw 14, Battle Orders 24, Frenzy 25 to 30 (V `internal/plandata/build-barbarian_melee_normal30.json`; V card result line). Remaining: a gear gap, not a table gap.
4. Necromancer: keep `necromancer_summoner_normal30` (summoner) as default, measured direction only; `necromancer_leveling_normal30` (Maxroll, Bone Spear) stays opt-in. Reasons in section 2.
5. Druid: the table already is the Maxroll order; the gap is a dead Cyclone Armor buff row in the profile. Recommendation: delete the dead row rather than spend two Fissure points, owner may overrule (section 3).
6. Amazon: table is already BUILDV2'd in place (SME, edited in place); the gaps are two dead profile rows (Jab, Valkyrie) and the missing weapon swap. No guide table improves it.
7. Assassin: one data gap, Fade (1 point, reqLevel 18, prerequisite Quickness already bought).
8. None of this has an earned run: every class has exactly one proven skill row and `writes after start: 0` evidence for the table is absent (V `docs/skill-proof-matrix.md` counts; tags U for any play claim).
9. Order of cards (owner's order): Necromancer, Druid, Barbarian, Amazon, Assassin. Barbarian's table card is already merged; its row in section 8 is the open gear gap.
10. Mechanism question for the coordinator: edit the default table in place (what barbshouts and the Amazon BUILDV2 did) or add a `-v2` file plus a `freshBuild` entry (what Sorceress and Paladin did). Section 7.

## 1. How a class gets its table today (V, code read)

- `leveler.SelectBuild(class, level, owned)` (`internal/leveler/build.go`): for a class with a `freshBuild` entry a level-1 character gets it; an older character keeps the legacy table if it already owns a skill the new table never buys (V comment and body). Classes without an entry return `DefaultBuildName(class)`.
- `DefaultBuildName`: the `defaultBuild` map (sorceress `fallback`, paladin `paladin-normal30`) else `gear.DefaultBuild(class)` (V); an unknown class returns "" so the caller fails loudly (V comment; matches the AGENTS.md rule "never fall back silently to the Sorceress").
- A table names its combat profile with its `combat` key (V: `barbarian_melee_normal30` has `"combat": "barbarian"`, summoner `summoner`, leveling `bonespear`). The profile file is `internal/combat/classdata/profiles.json`; its attack bands, buff groups, moves, aims and corpse aims are what the hero tries to cast. A skill the profile names and the table never buys is a dead row (the tablecover idea, card TASK-1655, `docs/research/skill-usage-review-2026-12-04.md` section 4 rows 1, 7, 9).
- Legality: `gen_builds.py` and `CheckTable` check reqLevel and prerequisites against skills.txt (V, each table's `tags`). Capability rows give `reqLevel` and `reqSkills` per skill (V `data/capabilities/capabilities.json`); the numbers quoted below are read from there.
- The skill-usage review (V `docs/research/skill-usage-review-2026-12-04.md`) section 3 is the per-class comparison against Maxroll, SoloPlay and Koolo; section 7 point 3 is the owner decision this card records.

Proof state: `docs/skill-proof-matrix.md` (generated) lists for the default profile of every one of the five classes one proven row ("1" in the proven column of its summary table; do not copy counts, regenerate). The review's seven-class view (section 4, "Seven-class view") says the same: "1 proven" for each of the five (V).

## 2. Necromancer (first)

### Which table
- Default today: `necromancer_summoner_normal30`, profile `summoner` (V `gear.DefaultBuild`, table `combat` key). Skills by clvl 30: Raise Skeleton and Skeleton Mastery alternating, Clay Golem 6, Amplify Damage 11, Raise Skeletal Mage from 12, Bone Armor 14, Corpse Explosion from 15, Teeth one point only (V table rows). Main attack Teeth to clvl 14 then Corpse Explosion (V `main_attack`).
- Opt-in alternative: `necromancer_leveling_normal30`, profile `bonespear`: Teeth to 17, Clay Golem 6, Amplify Damage 11, Iron Maiden 12, Bone Armor 14, Corpse Explosion 17, Bone Spear from 18 (V rows). Skills 2 to 26 are V from Maxroll Necromancer leveling (URL in the table `tags`, fetched 2026-10-29 by the table's author; not re-fetched by this run); rows 27 to 30 are U (own choice). Its respec at clvl 27 is NOT implemented (V `respec` block, `enabled: false`).
- Review section 3 says a summoner start is a common human choice (U) and that which table is the better default is unmeasured; since then it was measured, with a CHEATED setup:
  - V `docs/probes/necromancer-compare-2026-12-05.md`: Andariel arena, table B (summoner) 7 kills of 7 valid at clvl 18; table A (leveling) 0 of 6 at clvl 18 and failed at clvl 20, 3 of 6 died. Direction only: setup writes (level, kit, potions, merc), no A/A noise estimate, clvl 14 and 16 cells not run.
  - V `docs/probes/necrosolid-2026-12-06.md`: table B at clvl 18 read about 50 percent from two defects (a judge gap and a navigation failure), not the table; with both fixed 11 and 10 of 12 on two seed sets, 21 of 24 pooled (95 percent interval 68 to 97). The probe's own verdict says "kit-solid arena (setup-equipped), direction only". A re-run of table A after those two fixes does not exist (U): table A's 0 of 6 predates the fixes, so the margin may be narrower than 7 of 7 against 0 of 6 suggests (the judge gap hit a minion army, which table A does not have, so it may not apply to A; I did not check).
- Recommendation (judgment, tagged U on the part past the probes): keep the summoner table as the Necromancer default and say so in the card result; keep `necromancer_leveling_normal30` opt-in. Why: only table B has an arena measurement that kills, a second table-comparison cell at the same level is missing for A after the fixes, and B matches the profile (below). A Maxroll-faithful default would be a different claim ("what guides play") than the measured one ("what kills Andariel in our arena"); the card should not conflate them. If the owner wants guide fidelity first, the opt-in is one `levelerBuild` setting away.

### Gap list (table versus profile)
| gap | tag | note |
|---|---|---|
| Summon caps in the summoner profile are guesses: Raise Skeleton `max` 12, Skeletal Mage `max` 4, Revive `max` 8; skills.txt params not read, `capSeen` finds the real cap live | V file, U values | `internal/combat/classdata/profiles.json` `necro.summons`; the curve `step3` is S (Kolbot SkillData.js lines quoted in the row). Review gap 10 |
| Iron Maiden is the first curse row (`when: eliteOrBoss`) and has key F9, but the summoner table never buys it (it buys no Iron Maiden point; the probe says an arm needs a table copy) | V | `necromancer-compare-2026-12-05.md` last paragraph. Capability tier of Iron Maiden: `reqLevel` 12, prerequisite Amplify Damage (V capabilities) |
| Revive (reqLevel 30, prerequisites Raise Skeletal Mage and IronGolem) and Fire Golem (reqLevel 30, prerequisite IronGolem) are in the profile and layout, never in the Normal 1 to 30 table | V capabilities and profile | live only after clvl 30 on the endgame table; cannot be a Normal gap |
| Curses beyond Amplify Damage have no cast rule in the engine (Dim Vision, Iron Maiden, Terror, Confuse, Life Tap, Attract, Decrepify listed unsupported); the necromancer-support doc is dated 2026-11-20, so check it still holds | S `docs/process/necromancer-support.md` section 2 | not table work |
| Mana: `mana_heavy` true acts only from Nightmare; the arena deaths in necrosolid section 2.3 were hero first-contact deaths and a purse limit | V necrosolid | table B pool 65 in that probe (V text); not a table gap |
| Tablecover draft run: Necromancer "none" | V card TASK-1655 AC3 | draft test lives on a branch (agent/barbshouts 1f37f3d3c), not in this tree; `internal/combat/tablecover_test.go` does not exist on main (V `ls`) |
| No fresh uncheated Normal run; proven row count is one | V matrix | earned run cards exist in `docs/classes/necromancer-gap-2026-11-27.md` (`necro.level-1-30`, `necro.act1-earned`), none run (that doc says so) |

What the bot cannot do for the Necromancer: no weapon swap (S Maxroll uses a wand with Teeth, the bot plays what it has); respec driver absent; summon cap not read from the game. Tags: V for the three (table `respec`, `docs/gear.md` is not read for the wand claim, so the weapon claim is S).

## 3. Druid

### Which table
- Default today: `druid_fire_normal30`, profile `druid` (V). Rows: Firestorm 2 to 5 plus the Den point, Molten Boulder 6 and 7, Firestorm to 11, Fissure (skills.txt name `Eruption`) from clvl 12 every level (V rows); main attack Firestorm to 11 then Eruption (V). Stats to 30: 34 Strength, 111 Vitality, 0 Energy (V rows summed).
- Source: skills 2 to 15 V Maxroll Druid leveling, skills 16 to 30 V Icy Veins "Fastest Leveling" and Maxroll; neither buys Oak Sage, Arctic Blast or Cyclone Armor before clvl 30 (V table `tags`; both guides are D2R, classic differences U, as that tag says).
- Guide table in the repo: `druid_fire_guide` (tier experimental, profile `fire`, V): Firestorm 2 to 6, Molten Boulder 7 and 8, Oak Sage 16, Arctic Blast 17, Cyclone Armor 18, Volcano 24, Molten Boulder 25 and 26, then Firestorm 27 to 30 (V rows). It is the table the review calls "our own guide table" (review section 3). Note its rows spend Eruption quest points on a capped skill (the gap doc says "needs a goal-file change, not done", V `docs/classes/druid-gap-2026-11-28.md` AC 3), and it leaves Fissure at fewer points than the default by clvl 30 (it stops buying Eruption at 23).
- Recommendation: keep `druid_fire_normal30` as the default. It is the one that matches the Maxroll order it cites; the guide table is a different shape (Volcano, Oak Sage) that nobody has measured. The gap is the profile, not the table. Two ways to close it:
  1. (my recommendation, U on value) remove Cyclone Armor from the `druid` profile's buff group so the profile says what the hero does. Reason: Cyclone Armor needs Arctic Blast first (V capabilities: reqLevel 12, reqSkills Arctic Blast), so it costs two points taken from Fissure; one point absorbs about 40 damage and then needs a recast (S `docs/sme/class-druid.md` section 3: "absorbs 28+12*slvl elemental damage ... One point = 40 damage absorbed"; the same file notes it "fails after that").
  2. Buy both skills as the guide table does (Arctic Blast 17, Cyclone Armor 18). The Druid gap doc's own proposal (SME change 3) was "not applied, low confidence", and it also records that the ready table asks for Cyclone Armor before Andariel (V `druid-gap-2026-11-28.md`, "Proposed, not done"). Owner may prefer this; the cost is two Fissure points at clvl 17 to 18, an effect I have not measured (U).

### Gap list
| gap | tag | note |
|---|---|---|
| Dead rows in profile `druid`: Cyclone Armor buff, layout keys for Oak Sage, Raven, Spirit Wolf, Fenris | V | `profiles.json`; review gap 7 |
| Fissure ground aim: radius 3 "guessed from the vent spread"; Fissure and Volcano ground aim and the d2d effect have no verdict | V file, U values | `aims` row `source`, `docs/process/druid-support.md` (cited by the gap doc) |
| Cyclone Armor and Hurricane recast clocks are guesses | U | `druid-gap` AC 7 |
| Summon Grizzly has no key (F8 is the last) | V | `druid-gap` AC 7 |
| Cast length above the flat 650 ms gap (S community tables 18 frames against 16.25), no measurement | S | review gap 5 |
| Maxroll's respec to Tornado/Hurricane at 38 is unused | V | table `tags` |
| No Druid skill was ever cast live per the gap doc; the matrix lists one proven row | V (as quoted) | check the matrix before quoting; the gap doc is from 2026-11-28 |

Cannot do: no pets as a screen without a summon table (a wolf or bear build needs a table and a profile with empty attack bands; review 08 finding A4 per the gap doc, S); no respec.

## 4. Barbarian

### Which table
- Default: `barbarian_melee_normal30`, profile `barbarian`. Already on main with the barbshouts fix (V rows): Bash 2, Axe Mastery 3 to 5, Double Swing from 6, Howl 12, Shout 13, Double Throw 14, Battle Orders 24, Frenzy 25 to 30; main attack Bash to 17, Double Swing 18 to 24, Frenzy 25 to 30 (V `main_attack`). Stats: Vitality and Strength in 5-point blocks (rows 5 each; the "5-point rows are U" per the table tags).
- Guide table: `barbarian_frenzy_guide` (experimental, profile `frenzy`, V): Howl 11, Shout 12, Double Throw 13, Increased Stamina 14 and 15, Iron Skin 22 to 24, Frenzy 25 to 28 and 30, Battle Orders 29 (V rows). Its note says Frenzy "needs two one-hand weapons (the bot's dual-wield rule)" and Battle Orders and Shout upkeep and the mana pool of 10 to 20 are unverified (V note).
- Recommendation: no further table change. The default now follows the profile. Do not swap to the guide table: it differs by Increased Stamina and Iron Skin (passive, kept out of the buff ladder, V gap doc) and Battle Orders only at 29.

### Gap list
| gap | tag | note |
|---|---|---|
| Double Swing and Frenzy need two one-hand weapons; the bot starts with an axe and a shield; the gear check drops the skill, so the default profile fights with Bash | V reading | `docs/classes/barbarian-gap-2026-11-28.md` AC 7 (policy gap B2 in `docs/process/barbarian-support.md`, not read here); the main-attack note in the table says the same (the kit holds the shield until tier T18, SME 2026-12-10) |
| Profile `moves` row Leap Attack (range 12, minGap 6, escape rule) is never bought by the table; its numbers are "planning values" | V | `profiles.json` `moves` `source`: "U judgment" |
| Layout names Battle Command (not buyable in Normal 1 to 30) | V | profile layout |
| Buff uptime: lab run on the Mac mini, seeds 900 to 904, 4 to 5 buff casts per run after the fix, uptime median 0.13 whole run and 0.38 in fights; setup CHEATED, exploratory | V card TASK-1654 result | not an earned run |
| Stamina is read by nothing (B7) | S gap doc | |
| Respec to Whirlwind or War Cry at clvl 30 not used (needs a physical-immune answer) | V | table `tags` |
| One proven row only | V matrix | |

Freeze note: the Barbarian 0.1.9 card is a third-class item the Freeze forbids (V AGENTS.md "Freeze"); the table work above is data, already merged, and changes no class's playability.

## 5. Amazon

### Which table
- Default today: `amazon_bow_normal30`, profile `amazon` (V). BUILDV2 already applied in place, per the table's own tag: Magic Arrow 2, Fire Arrow 3 to 6, Multiple Shot 7, Fire Arrow 8 to 11, Exploding Arrow from 12 (V rows). Main attack: Throw (clvl 1 to 2, javelin), Fire Arrow 3 to 11, Exploding Arrow 12 to 30 (V `main_attack`). Stats to 30: 135 Vitality, 7 Strength, 3 Dexterity (V rows summed). `ammo: bow` (V).
- Guide variants in the repo: `amazon_javelin_normal30` (profile `javelin`, Poison Javelin from 6, Lightning Bolt from 14, V rows) and `sololeveling_amazon_leveling` (experimental opt-in "never a default", Power Strike line, profile `javelin`, V). Maxroll spends points 6 to 10 on Poison Javelin and swaps weapons; the bot has no weapon swap, so those points went to Fire Arrow (V table `tags`, U adaptation).
- Recommendation: keep `amazon_bow_normal30` as the default; no row change from any guide table. A table row cannot close the Maxroll difference (the weapon swap is behaviour, not data).

### Gap list
| gap | tag | note |
|---|---|---|
| Valkyrie is the profile's buff group but is reqLevel 30 and needs Dopplezon (24, needs Slow Missiles 12, needs Inner Sight) and Evade (24, needs Avoid 12, needs Dodge 6): six prerequisite skills; no Normal 1 to 30 table can buy it | V capabilities | review gap 1 and tablecover draft list "Amazon Jab and Valkyrie"; the gap doc calls it "inert, SME". Recommend deleting the row from the default profile, a combat-lane change |
| Jab (reqLevel 1, no prerequisite) is a band fallback never bought | V capabilities, profile | one point would buy it; not recommended (U) |
| No weapon swap (Poison Javelin line, S Maxroll) | S | not data |
| Fire immunes later: bow line is mono-element | S review section 3 | |
| Shot length above flat gap | S | review gap 5 |
| Admission uses melee floors for a bow Amazon (life gates 160 to 220 bind on Vitality; a hero with 96 life from levels at clvl 24 may not be admitted) | V gap doc, "S" for the 96 | `docs/classes/amazon-gap-2026-11-28.md` AC 7 |
| Javelin stack consumption by a javelin skill is U (SME change 4); TASK-204 Deferred | U | |
| Starts with a Javelin and a Buckler; must buy a bow and arrows at Charsi first (Hunter's Bow needs 28 Dex, start 25, V weapons.txt per the table `tags`) | V tags | |
| One proven row | V matrix | |

## 6. Assassin

### Which table
- Default today: `assassin_fireblast_normal30`, profile `assassin` (V). Skills: Fire Blast (skills.txt `Fire Trauma`) 2 to 5, Claw Mastery from the Den point, Burst of Speed (skills.txt `Quickness`) 6 to 10, Fire Blast 11, Wake of Fire (skills.txt `Wake of Fire Sentry`) 12 to 30, Izual points split Wake of Fire and Fire Blast, last two points into Fire Blast (V rows). Main attack Fire Blast to 11, Wake of Fire Sentry 12 to 30 (V). Stats to 30: 112 Vitality, 23 Strength, 10 Energy (V rows summed).
- Guide variant: `sololeveling_assassin_leveling` (experimental, "never a default"): Fire Blast to 10, Shock Field 11, Charged Bolt Sentry from 12, Psychic Hammer 17, Quickness 18, Fade 19, Weapon Block 20, Cloak of Shadows 21, Lightning Sentry from 24 (V rows). It is a post-respec phase applied from clvl 2 (V table note), so it is a different build, not a default candidate.
- Recommendation: keep `assassin_fireblast_normal30`. One data change: buy Fade once, 1 point at clvl 18 or later (capability: reqLevel 18, prerequisite Quickness; the table buys Quickness 5 points at clvl 6 to 10, so the prerequisite is met; V). The SoloLeveling table buys it at 19 (V row), which is the only guide row in the repo I read that buys Fade; I did not fetch Maxroll for it (U that Maxroll buys Fade in Normal). The point must come from Wake of Fire (the only skill with spare points; cost 1 of 19 points, U effect). Profile buffs group is `["Quickness", "Fade"]` (V), so after the point the group fires both.

### Gap list
| gap | tag | note |
|---|---|---|
| Fade is in the profile buff group, never bought | V | tablecover draft list "Assassin Fade" (card TASK-1655 AC3); fix above |
| Shadow Warrior (reqLevel 18, needs Cloak of Shadows and Weapon Block) in the layout, not bought | V capabilities | not recommended before 30 (U) |
| Trap planner unverified live: whether standing sentries appear in the snapshot as friendly units is U (the cap of five and the cover check depend on it) | V gap doc, U fact | `docs/classes/assassin-gap-2026-11-28.md` AC 7; `internal/combat/trap.go` header |
| Death Sentry only from clvl 30+, so no Normal 1 to 30 run exercises the corpse path | V gap doc | |
| Mana is the binding constraint; `mana_heavy` for the sentry table not applied | S/V gap doc | |
| No martial-arts table or profile (new combat grammar, not data) | V gap doc | |
| Admission by melee floors although the build is a trapper (SME asked for caster floors; the trait is per class) | V gap doc | |
| Maxroll respec to Lightning Sentry at 36 to 38 unused | V table `tags` | |
| Assassin "none ranked" in the review and one proven row | V review section 4 | |

## 7. Mechanism and risks (judgment, tagged U)

- In place or `-v2`: Sorceress and Paladin each got a new file and a `freshBuild` entry, with the legacy kept for a hero that already bought a skill the new table drops (V `SelectBuild`). barbshouts and the Amazon BUILDV2 edited the default in place. For the additive rows here (Fade at 18, an optional Cyclone Armor pair at 17 and 18) in-place is the smaller change, and the point cost lands on rows past clvl 12. The risk is a running hero whose spent points then differ from the table; the repo's drift tests (`internal/leveler/builddrift_test.go`) cover Sorceress, Paladin and `amazon_bow_normal30` (V names in the tests), not the other four. Whether a `-v2` file is worth it for rows that only add a point is the coordinator's call.
- The profile edits (delete Valkyrie, Cyclone Armor or Leap Attack rows) are in `internal/combat/classdata/profiles.json`, which is the `bot` lane (V `tools/lanes/check.py --lane-of`), same as the plandata tables. Both are in the `bot` lane, so one card per class can own both files if the coordinator wants (this doc proposes plandata-only cards plus one profile card).
- The tablecover draft test (card TASK-1655) is not on main; section 8 card T0 depends on it for "a gap may only shrink".
- Nothing here has an earned run; any "this fixes X" claim for play needs a zero-write run, per the earned-evidence rule in `AGENTS.md`. The cards below say "merged, not verified live".

## 8. Proposed cards (proposals for the coordinator, not created)

Card ids and sizes are mine; the coordinator picks ids unique across worktrees. All `lane-bot`; `exclusive: []`; no card needs a live game. Order is the owner's.

| # | card | owns | size | change | gate |
|---|---|---|---|---|---|
| T0 | tablecover (existing TASK-1655) | `internal/combat/tablecover_test.go` | S | land the generic test with the explicit known-gap list so cards below can shrink it | `go test ./internal/combat -p 1` |
| T1 | necrodefault | `internal/plandata/build-necromancer_summoner_normal30.json` tag text, a test in `internal/plandata` that pins the default and the opt-in | XS | no row change; record the decision with the V probes (necromancer-compare, necrosolid); read Skills.txt for summon caps in the generator if gap 10 is wanted (separate card, GG) | plandata tests |
| T1b | necrocaps | `internal/combat/classdata/profiles.json` (necro `summons` rows) | S | replace U `max` tags with skills.txt values after reading them once (review gap 10) | `go test ./internal/combat` |
| T2 | drudead | `internal/combat/classdata/profiles.json` (druid `buffs`) or `internal/plandata/build-druid_fire_normal30.json` rows 17 and 18 | XS to S | owner picks: delete Cyclone Armor row, or add Arctic Blast and Cyclone Armor from rows 17 and 18 of `druid_fire_guide` | tablecover test, `internal/plandata` skillpoints tests |
| T3 | barbgear | (existing barbshouts is merged) a gear-policy card in `internal/gear` or `internal/town` | M, not data | second one-hand weapon so Double Swing and Frenzy fire (policy gap B2); owner decides whether it is in the Freeze | not proposed as a table card |
| T3b | barbdead | `internal/combat/classdata/profiles.json` (barbarian `moves` Leap Attack) | XS | buy Leap Attack or drop the move row | tablecover test |
| T4 | amazondead | `internal/combat/classdata/profiles.json` (amazon `buffs` Valkyrie, Jab fallback) | XS | delete the dead rows; no table change | tablecover test |
| T5 | assfade | `internal/plandata/build-assassin_fireblast_normal30.json`, matching goal file and golden rows | XS | 1 Fade point at clvl 18 from a Wake of Fire row | plandata tests, `TestBuildTablesConsistent` |

Ranked by value for the cost: T5 and T4 are one-row changes with a clear legal check; T2 needs the owner's pick; T1 is a documentation pin; T3 is the only one that changes play and is the same Freeze question the Barbarian card raised.

## 9. Open questions for the owner
1. Necromancer: keep the summoner table as default (recommended) or make the Maxroll caster table the default? The only measured comparison is a CHEATED arena at clvl 18 and 20 and predates two fixes.
2. Druid: delete the dead Cyclone Armor row (recommended) or buy Arctic Blast plus Cyclone Armor from the guide table?
3. Amazon and Assassin profile rows: delete dead Valkyrie/Jab (Amazon); buy Fade (Assassin). Both are cheap; any objection?
4. In place or `-v2` files? (Section 7.)
5. Does the second one-hand weapon for the Barbarian fall under the Freeze? (Table work does not; gear policy is behaviour.)

## 10. Dead ends and what I did not read
- I did not open Maxroll or any web page this run; every guide statement is from a repo file that cites the guide (S), so guide facts are one step removed.
- I did not read `docs/process/barbarian-support.md`, `docs/process/druid-support.md` or the SME class files in full; claims from them are marked S via the gap docs.
- No test, build or game was run; `tools/preflight-local.sh` runs only on the doc and card (recorded in the commit).
