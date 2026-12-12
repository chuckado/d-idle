# Tamoe Highland, Pit 1-2 and comparison areas: monsters, levels, XP penalty (Normal, 1.14d, 2026-12-11)

> status: current research (card 64700, docs only, no game, no code). Classic 1.14d LoD, Normal. D2R-only facts are flagged D2R.

Tags: V = read from the real 1.14d excel tables or a repo run (how given); S = community snippet (search result, page itself blocked or not read); U = from memory or inference; ESTIMATE = my arithmetic on V inputs.

## 1. Method and sources

- V: `levels`, `monstats` dumped read-only from the patched 1.14d MPQ tables with `tools/emu/am_env.sh table levels|monstats` (the repo's own wrapper, card areamon, docs/research/areamon-trace.md:31). Columns `MonLvl1Ex` (Normal, LoD), `mon1..mon10`, `NumMon`, `MonUMin/MonUMax`, `MonDen`, monstats `Level`, `Res*`, `A1*`, `El1*`, `Exp`.
- V (repo): per-kill XP and unit counts from the 12-seed game.exe room population: `internal/levelplan/areaxp.csv`, `docs/research/areamon-table.csv`, `docs/research/areamon-trace.md` section 3.
- V (repo): `docs/sme/mechanics-progression.md:75` area levels Normal/NM/Hell agree with the dump (Tamoe 8, Pit 1 and 2 7, Black Marsh 6).
- S: community cross-check, search snippets only (the wiki pages answered 403 or Cloudflare to curl and WebFetch): https://diablo2.diablowiki.net/The_Pit (Pit 1 Normal level 7; roster Devilkin, Devilkin Shaman, Dark Stalker, Dark Archer, Bone Warrior), https://diablo2.diablowiki.net/Tamoe_Highland (Normal 8), https://projectdiablo2.miraheze.org/wiki/Zones (Pit 1 Normal 7, NM 39, Pit 2 NM 40; this is a mod wiki, weak), https://www.almarsguides.com/Computer/Games/Diablo2/Farming/Locations/Act1/ThePit/index.cfm (Hell immunities; Hell only, not used here). No community page was read in full.

## 2. Area table (V unless marked)

Area level equals the Normal monster level of plain units (`MonLvl1Ex`); units' real level equals the area level except bosses/minions (areamon-trace.md Q2). Candidate species: `mon1..` columns; the game picks `NumMon` of them per level (all rows below: 3 of the 4-5 listed; U which 3 per game, the V run population mixes seeds). `UMin-UMax` = unique/champion packs per level, rolled by the level (V `levels` columns).

| lid | area | mlvl N | MonDen | NumMon | UMin-UMax | candidate species (monstats display names) | clear units mean (V run) | mean mlvl incl. packs (V run) |
|---|---|---|---|---|---|---|---|---|
| 4 | Stony Field | 4 | 520 | 3 | 1-2 | Skeleton, HungryDead, Foul Crow Nest, MoonClan, DarkRanger | 152 | 3.6 |
| 5 | Dark Wood | 5 | 520 | 3 | 1-2 | Carver, VileHunter, SpikeFiend, VileLancer, SkeletonArcher | 231 | 5.2 |
| 6 | Black Marsh | 6 | 520 | 3 | 1-2 | Blood Hawk Nest, Returned, Brute, NightClan, CarverShaman, VileArcher | 199 | 5.7 |
| 7 | Tamoe Highland | 8 | 520 | 3 | 1-2 | DarkStalker, ThornBeast, DarkLancer, ReturnedArcher, ReturnedMage (fire) | 194 | 7.7 |
| 10 | Underground Pass. 1 | 4 | 600 | 3 | 1-2 | Misshapen, Carver, VileHunter, SkeletonArcher | 195 | 4.6 |
| 12 | Pit 1 | 7 | 600 | 3 | 1-2 | BoneWarrior, Devilkin, DarkStalker, DarkArcher | 148 | 7.4 |
| 14 | Underground Pass. 2 | 4 | 600 | 3 | 1-2 | same four as UP 1 | 48 | 3.8 |
| 16 | Pit 2 | 7 | 600 | 3 | 1-2 | same four as Pit 1 | 50 | 7.9 |
| 21-25 | Tower Cellar 1-5 | 7 | 1024 | 3 | 1-1 | Devilkin, Ghost, BloodClan, DarkArcher | 20, 16, 21, 16, 33 | 7.7-8.2 |
| 29-31 | Jail 1-3 | 10 | 680 | 3 | 1-2 | DarkOne, Wraith, DeathClan, BoneArcher, BoneMage (fire in 1-2, lightning in 3) | 63, 90, 89 | 10.3-10.5 |
| 34-35 | Catacombs 1-2 | 11 | 680 | 3 | 1-2 | Tainted, DarkShaman, RatMan (Cat 1) or Arach (Cat 2) | 78, 96 | 11.0-11.2 |
| 36-37 | Catacombs 3-4 | 12 | 680 | 3 | 1-2 | Ghoul, Afflicted, Banished (vampire, Cat 3 only) | 69, 50 | 12.8, 10.9 |

Stony Field in the dump lists no Fallen; its "Foul Crow Nest" row spawns crows (V read of `levels`).

Conflict (small): the community roster for Pit 1 names a Devilkin Shaman; `levels` has no `fallenshaman3` in the Pit rows. The shaman appears as the leader of a Fallen group through the Devilkin's party columns (monstats PartyMin/PartyMax, not checked row by row, U). The four species above are the V list.
Conflict (doc): areamon-trace.md Q1 says "3 species in every Act 1 level, 4 to 6 in the fields"; the dump agrees: 3 are drawn from 4 to 6 candidates.

## 3. Pit 1, Pit 2, Tamoe: what spawns and what it does (V from monstats, Normal)

Damage columns are PERCENT of the monlvl `L-DM` row (docs/research/monster-damage-units-2026-12-08.md section 2, V run); `L-DM` is 5 at level 7, 6 at level 8 (V `monlvl` table, `~/.cache/d2lod-cheat-data/monlvl.tsv`). Top physical hit below = A1Max x L-DM / 100, truncated (ESTIMATE; no armour, no unit variance, no champion/unique multiplier). Resists are monstats Normal columns.

| species | where | type | attack, top hit | notes |
|---|---|---|---|---|
| BoneWarrior (skeleton3) | Pit 1-2 | melee skeleton, mlvl 7 | physical, A1Max 121 -> 6 | poison 50, cold 40; groups 2-4; has `SkeletonRaise` in the skill list (U what that does for a non-mage) |
| Devilkin (fallen3) | Pit 1-2, Tower Cellars | melee, groups 3-4 | physical, 101 -> 5; El1 lightning column 1-50 (S: lightning tag only) | pack with a shaman leader (see conflict); fire-resist 0 in Normal |
| DarkStalker (corruptrogue3) | Pit 1-2, Tamoe | melee, groups 3-4, mlvl 8 | physical, 117 -> 7 at level 8 | has `CountessFirewall` in skill1 (V); a fire-wall caster |
| DarkArcher (cr_archer3) | Pit 1-2, Tower Cellars | ranged (`rangedtype` 1) | arrow 90 -> 4 at level 7; cold element column 40-60 | cold-damage arrows (El1 type cold); the Pit's main ranged threat |
| ThornBeast (quillrat3) | Tamoe | ranged spikes | physical 117 -> 7, spike 15-25 x2; cold-typed El1 25-40 | |
| DarkLancer (cr_lancer3) | Tamoe | melee | physical 151 -> 9 at level 8, cold El1 60-80 | highest single hit in Tamoe |
| ReturnedArcher (sk_archer2) | Tamoe | ranged skeleton | 50 -> 3 | poison 50 |
| ReturnedMage (skmage_fire1) | Tamoe, mlvl 8 | ranged caster | fire El1 70-120 -> up to 7 at level 8 | fire 30, poison 50; `SkeletonRaise` (V: raises skeletons) |

Ghosts and bats: none in Tamoe or either Pit (V: no wraith, vampire bat or bighead in the Pit/Tamoe `mon` lists). Wraith (Ghost, mana burn damage) are Tower Cellar and Jail only; bighead (Afflicted/Tainted/Misshapen, lightning bolts, 140-180 percent El1) are Underground Passage, Catacombs 1-4 and, in the Cave rows, none. Shamans: CarverShaman in Black Marsh, DarkShaman in Catacombs 1-2 (V).

Damage types by area (V candidate lists): Tamoe physical + fire (mage) + cold (lancer, spikes) + poison; Pit 1-2 physical + cold arrows + fire wall (Stalker) + poison resist notes; no lightning in the Pit (Devilkin El1 type tag is lightning in the column but the V run did not measure it, U) and Tower Cellars add goatman fire (BloodClan 161 -> 8).

## 4. Unique, champion and special packs

- V: unique/champion pack count per level is rolled 1-2 (`MonUMin/MonUMax`) in Stony Field to Tamoe, UP, Hole, Pit, Jail, Catacombs; 1 in the Tower Cellars; a pack is boss + minions (areamon-table.csv: Pit 1 1.8 uniques and 5.8 minions per clear, Pit 2 2.6 and 7.2, Tamoe 2.2 and 7.6).
- The V run shows champions at 0.0 in every Act 1 row of areamon-table.csv; "unique" means rare monsters (areamon-trace Q4 and d2d-spawns.md columns); Normal champion packs exist in the game but did not appear in the 12-seed run, U if they can in other seeds.
- Pack mods for Normal Act 1 come from the monster-mod table; the most dangerous elements are Lightning Enchanted, Cold Enchanted and Cursed (docs/research/act1-monster-fidelity-2026-12-04.md F20, V read; the bot rates none of them).
- Superuniques: none in Tamoe, Pit 1 or 2 (S, docs/levelplan3.md:32 "no superunique"; consistent with the V `levels` rows having no superunique column set, but I did not read the `superuniques` table, U). Elsewhere (U, memory): Rakanishu Stony Field, Treehead Dark Wood, Countess Tower Cellar 5, Pitspawn Fouldog Jail 2 (S docs/sme/play-safety.md:76), Andariel Catacombs 4.
- Pit 2 has a treasure chest (levels.txt id name "Cave 5 Treasure" is the Pit 2 row, V; the chest itself U).

## 5. XP and the level-gap rule

Rule (V run, game.exe `FUN_0057e2f0` under the emulator, 119,790 of 119,790 grid lines, docs/research/xp-gold-trace.md:19 and :36): hero 0-5 levels above the monster gets 100 percent, then 80.9 / 62.1 / 43.0 / 23.8 / 5.1 percent at gap 6 / 7 / 8 / 9 / 10 or more (gap = clvl - monster level). The repo's port is `internal/bot/recoveryxp.go:34` (`xpLevelPct`, V-equal per xp-gold-trace.md:106). `internal/telemetry/exp.go:6` holds only the experience-to-level table, not the penalty (the brief named exp.go; the rule is in recoveryxp.go). Per-kill XP = monstats `Exp` x monlvl `L-XP` / 100 (V: L-XP is 90 at level 7, 100 at level 8, 120 at 10, 130 at 11, 140 at 12) x gap share.

Penalty for a clvl 14-17 hero against plain units of the area level (ESTIMATE from the V table):

| area (mlvl) | clvl 14 | 15 | 16 | 17 |
|---|---|---|---|---|
| Pit 1-2 (7) | gap 7: 62.1 | gap 8: 43.0 | gap 9: 23.8 | gap 10: 5.1 |
| Tamoe (8) | gap 6: 80.9 | gap 7: 62.1 | gap 8: 43.0 | gap 9: 23.8 |
| Tower Cellars (7) | 62.1 | 43.0 | 23.8 | 5.1 |
| Jail (10) | 100 | 100 | 80.9 | 62.1 |
| Catacombs 1-2 (11) | 100 | 100 | 100 | 80.9 |
| Catacombs 3-4 (12) | 100 | 100 | 100 | 100 |

The run's XP per kill (V, areaxp.csv, includes packs and the gap per unit) at clvl 12 / 16: Tamoe 83.3 / 42.8, Pit 1 81.7 / 35.7, Pit 2 118.9 / 71.3, Black Marsh 53.0 / 12.8, Dark Wood 43.3 / 8.6, Stony Field 30.9 / 8.5, Tower Cellar 1-5 156-190 / 79-131, Jail 1-3 129-156 / 112-139, Catacombs 3 265.5 / 265.3. The clvl 16 values are above the plain-unit penalty because the pack bosses and minions have higher levels than the area (V run, `leveladd`). Interpolated clvl 14-15 values are not in the csv (only clvl 12 and 16): I did not interpolate.

Source conflict (flagged): `internal/danger/gap.go:7` uses 0.80 / 0.61 / 0.42 / 0.27 / 0.12 / 0.02 for gap 6-11, and its own comment calls the tail an interpolation (U). The V run says 80.9 / 62.1 / 43.0 / 23.8 / 5.1 at gap 6-10 and flat 5.1 from 10 up (xp-gold-trace.md:19), while Blood Moor at clvl 12 (gap 11, mean mlvl 1) pays 0.4 of 22 (about 1.8 percent, areamon-table.csv row 2), which does not equal 5.1. Unresolved; it does not affect the numbers above (max gap 10 at clvl 17 against Pit).

## 6. Summary: a clvl 14-17 hero's gate (no numbers beyond the data)

1. Tamoe (mlvl 8) pays 81 -> 24 percent of plain XP from clvl 14 to 17; Pit 1-2 (mlvl 7) pays 62 -> 5 percent; both are exhausted for plain kills around clvl 16-17, only the pack bosses (higher level) keep the area alive (V run per-kill 42.8 and 35.7-71.3 at clvl 16).
2. Threat in Tamoe and Pit is low-level (top plain physical hit about 4-9 points at monster level 7-8, ESTIMATE), no wraiths, bats or bigheads; the real hazards are DarkArcher cold arrows, the DarkStalker fire wall, DarkLancer and the fire mage in Tamoe, and Lightning/Cold Enchanted or Cursed unique packs (1-2 per level).
3. Pit 2 is the richest per kill of the three at clvl 16 (71 XP, 50 units, 7 min clear, areaxp.csv) but small; Pit 1 and Tamoe are big (148 and 194 units, 19.5 and 13.6 min).
4. Against the Catacombs (mlvl 11-12, 100 percent to clvl 15-16) the Pit and Tamoe lose about 20 to 95 percent of kill XP over clvl 14-17; they are a fallback, not a band, once clvl 16 is reached.
5. Not measured: survival of a clvl 14-17 hero in these areas, Normal champion packs, any Pit/Tamoe live XP/h; those are U and need a drill.
