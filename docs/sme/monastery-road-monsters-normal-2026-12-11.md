# Monastery road (Monastery Gate to Catacombs 4): monsters, levels, XP gap, why the Barracks chickens (Normal, 1.14d, 2026-12-11)

> status: current research (card barracksdata, docs only, no game, no code, no machine beyond reading local files). Classic 1.14d LoD Normal; nothing here is D2R. Same method as `docs/sme/pit-tamoe-monsters-normal-2026-12-11.md`: read-only dump of the real excel tables, no memory, no community page.

Tags: V = read from the extracted 1.14d tables or a repo file (named); S = a repo doc's own log reading, cited; ESTIMATE = my arithmetic on V inputs; U = unverified or not in the data. Species names are the `monstats` `NameStr` column as dumped (the bot logs use display names; mapping in section 3).

## 1. Method and sources

- V: tables read from `~/.cache/d2lod-cheat-data/` (`levels.tsv`, `monstats.tsv`, `monlvl.tsv`, `superuniques.tsv`; extracted from the patched 1.14d MPQs, same files `tools/emu/am_env.sh table NAME` dumps, stamp.json lists d2data/d2exp/patch_d2/game.exe sizes). Columns used: levels `Id`, `Name`, `MonLvl1Ex` (Normal, LoD), `MonDen`, `NumMon`, `MonUMin/MonUMax`, `mon1..mon10`, `umon1..`, `Waypoint`, `SizeX/SizeY`; monstats `Level`, `rangedtype`, `A1/A2 Min/MaxD`, `El1Type/Min/Max`, `Res*`, `Exp`, `MinGrp/MaxGrp`, `PartyMin/Max`, `minion1`; monlvl `L-DM`, `L-XP`; superuniques `Class`, `MinGrp`.
- V (repo): damage columns are PERCENT of the monlvl `L-DM` row, points = percent x `L-DM` / 100 truncated (`docs/research/monster-damage-units-2026-12-08.md:11`, V run equal to game.exe `FUN_006538a0`); elemental columns scale the same way (S, same doc line 13).
- V (repo): XP rule `internal/bot/recoveryxp.go:34` (`xpLevelPct`, equal to the V run in `docs/research/xp-gold-trace.md`); per-kill XP rows `internal/levelplan/areaxp.csv` (copy of `docs/research/areamon-table.csv`, 12-seed emulated room population; Inner Cloister 9 seeds).
- S (repo, live logs): `docs/probes/tools-trade-2026-11-22.md` rounds 7 to 27 (Barracks capture and fights), `docs/probes/road-guard-catacombs-2026-12-11.md`, `docs/probes/act1-waypoints-reachability-2026-12-11.md` (WP, chicken counts), `docs/research/barracks-and-waypoints-design-2026-12-11.md` (the design this feeds).
- Not used: any wiki or recollection. Where the data is silent the line says U.

## 2. Area table (V, `levels.tsv` row per area; Normal)

The brief guessed ids 27/28/29/32; the data confirm 27 and 28 and 29 and 32 and show the display names differ: `levels.txt` calls 27 "Courtyard 1" and 32 "Courtyard 2" (the bot says Outer / Inner Cloister), 26 "Monastery" (Monastery Gate), 33 "Cathedral". There is no separate "Monastery Gate" row beyond 26.

| id | area | mlvl N | MonDen | NumMon | packs UMin-UMax | candidate species (`mon1..`, NameStr by id) | waypoint col | DRLG size (V, units of levels.txt, not tiles of play) |
|---|---|---|---|---|---|---|---|---|
| 26 | Monastery Gate | 8 | 600 | 3 | 0-1 | bighead4, corruptrogue3, sk_archer2, skmage_ltng1 | 255 (none) | 64x18 |
| 27 | Outer Cloister | 9 | 600 | 3 | 0-1 | brute3, corruptrogue4, fallenshaman3, quillrat4 | 5 | 56x40 |
| 28 | Barracks | 9 | 680 | 3 | 1-2 | corruptrogue4, goatman5, fallenshaman3, sk_archer3, skmage_fire2 | 255 (none) | 200x200 |
| 29 | Jail 1 | 10 | 680 | 3 | 1-2 | fallen4, wraith2, goatman5, sk_archer3, skmage_fire2 | 6 | 200x200 |
| 30 | Jail 2 | 10 | 680 | 3 | 1-2 | same as Jail 1 | 255 | 200x200 |
| 31 | Jail 3 | 10 | 680 | 3 | 1-2 | fallen4, wraith2, goatman5, sk_archer3, skmage_ltng2 | 255 | 200x200 |
| 32 | Inner Cloister | 10 | 720 | 3 | 0-1 | fallen4, cr_archer4, skmage_ltng2 | 7 | 18x20 |
| 33 | Cathedral | 11 | 680 | 3 | 1-2 | bighead2, wraith2, fallenshaman4 | 255 | 28x34 |
| 34 | Catacombs 1 | 11 | 680 | 3 | 1-2 | bighead2, fallenshaman4, fetish1 | 255 | 200x200 |
| 35 | Catacombs 2 | 11 | 680 | 3 | 1-2 | bighead2, fallenshaman4, arach1 | 8 | 200x200 |
| 36 | Catacombs 3 | 12 | 680 | 3 | 1-2 | zombie3, bighead1, vampire5 | 255 | 200x200 |
| 37 | Catacombs 4 | 12 | 680 | 3 | 1-2 | zombie3, bighead1 (two candidates; NumMon 3 draws what exists, U) | 255 | 22x31 |

Notes (V unless marked):
- `Waypoint` column 255 = none; 5, 6, 7, 8 are waypoint indices of Outer Cloister, Jail 1, Inner Cloister, Catacombs 2. This equals the bot's list (`internal/plandata/areas.json:804`, WP s1.1) and shows the Barracks and Jail 2/3 have none.
- NumMon 3: the game draws 3 species per game from the candidates (as for the Pit doc; U which 3, so any one game has 3 of the 5 Barracks species; the umon list is identical, so rare packs draw from the same species).
- Layout in the repo (S, `tools/probes/capture.pl` live capture, tools-trade round 14, V by that doc): the Barracks played as 40 by 70 tiles (200 by 350 subtiles) in one captured layout; a lab layout was 50 by 56 tiles; the DS1 is chosen per game (round 14), so the 200x200 above is the level-type bound, not the play size. The levels.txt size columns have no stair or waypoint positions; `internal/plandata/areas.json` holds names only (checked: id, name, act, town). The bot learns transitions at run time (`docs/nav-transitions.md:31`: Monastery Gate 26 to 27 `gate` doors, Barracks 27 to 28 `door`, 28 to 27 `far_side_door`, Inner Cloister to Cathedral 32 to 33 `door`). Barracks entry door at (141,2) from the Outer Cloister (S, tools-trade round 3 and 26). U: stair and waypoint coordinates; no static map data exists in the repo (there is no `internal/mapdata`).
- Barracks specifics from the repo logs (S, tools-trade rounds 7, 14, 26): the Smith is a superunique preset (class `smith`, `super 20`, preset 754) at live subtile (73.5,267.5) / lab (23,57); the Barracks has about 20 closed-door presets, a one-cell gap in a one-row wall each; the arrival from the Outer Cloister is at the door (141,2) and about 35 hostiles are in view there (round 25, `remaining` 19 to 35).

## 3. Species, damage type and reach (V monstats, Normal; top hit ESTIMATE)

Top physical or elemental hit = column max x `L-DM` / 100 truncated, at the species level; `L-DM` Normal is 6 at level 8, 7 at 9, 7 at 10, 8 at 11, 8 at 12 (V `monlvl.tsv`). No armour, no unit variance, no champion or unique damage multiplier (not in the dump, U). Ranged = `rangedtype` 1.

| species (NameStr) | game name (S, bot logs) | lvl | areas | group (Min-Max, party) | attack | top hit | type, notes (V resist cols) |
|---|---|---|---|---|---|---|---|
| corruptrogue4 BlackRogue | Black Rogue | 9 | Outer Cloister, Barracks | 3-5 | melee | 8 | physical, Exp 79; the Champion Black Rogues at the arrival (S round 26, flags 4) are this species |
| fallenshaman3 DevilkinShaman | Devilkin Shaman | 9 | Outer Cloister, Barracks | 1, party 2-6, minion `fallen3` | melee column; shaman skills not in this table (U) | 8 | physical, fire res 35; leads a Devilkin (fallen3) group; the top engaged monster in 79 of 196 Barracks chickens (S WP s4) |
| goatman5 DeathClan | Death Clan | 10 | Barracks, Jail 1-3 | 2-4 | melee | 11 | physical, magic res 30, fire res 20; highest plain hit on the Barracks list |
| sk_archer3 BoneArcher | Bone Archer | 9 | Barracks, Jail 1-3 | 2-3 | ranged arrow | 6 | physical, cold res 20, poison res 50 |
| skmage_fire2 BoneMage | Bone Mage | 10 | Barracks, Jail 1-2 | 1-3 | ranged spell, no melee | 8 | FIRE (`El1Type` fire 70-120 percent), fire res 30, poison res 50 |
| skmage_ltng2 BoneMage | Bone Mage (lightning) | 10 | Jail 3, Inner Cloister | 1-3 | ranged spell | 10 | LIGHTNING (40-150 percent), light res 30 |
| brute3 Yeti | Yeti | 9 | Outer Cloister | 2 | melee | 9 (A2 129) | physical, cold res 20 |
| quillrat4 RazorSpine | Razor Spine | 9 | Outer Cloister | 2-4 | ranged spikes + melee | 8 | physical + fire-typed spikes (`El1Type` fire on A2, A2 15-25 percent; El1 damage columns empty, U) |
| corruptrogue3 DarkStalker | Dark Stalker | 8 | Monastery Gate | 3-4 | melee | 7 | physical |
| sk_archer2 ReturnedArcher | Returned Archer | 8 | Monastery Gate | 1-3 | ranged arrow | 5 | physical, poison res 50 |
| skmage_ltng1 ReturnedMage | Returned Mage | 8 | Monastery Gate | 1-2 | ranged spell | 9 | LIGHTNING 40-150 |
| bighead4 Disfigured | Disfigured | 8 | Monastery Gate | 1-3 | ranged bolt | 6 | LIGHTNING bolts 75-110 percent, light res 50 |
| fallen4 DarkOne | Dark One | 10 | Jail 1-3, Inner Cloister | 3-5, party 3-5 | melee | 7 | physical + poison tag (El1 pois on A1, no damage columns, U what it does) |
| wraith2 Wraith | Wraith | 10 | Jail 1-3 | 1-3 | melee | 8 | physical + MANA burn (El1 mana 57-100), physical res 30, poison res 50 |
| cr_archer4 BlackArcher | Black Archer | 10 | Inner Cloister | 2-4 | ranged arrow | 6 | physical arrow with lightning tag (`El1Type` ltng, no damage columns, U damage) |
| fallenshaman4 DarkShaman | Dark Shaman | 11 | Cathedral, Catacombs 1-2 | 1, party 2-6 | melee | 9 | physical, fire res 40, leads fallen4 |
| bighead2 Tainted | Tainted | 11 | Cathedral, Catacombs 1-2 | 2-4 | ranged bolt | 8 | LIGHTNING 75-110, light res 60 |
| fetish1 RatMan | Rat Man | 10 | Catacombs 1 | 1, party 1 | melee | 8 | physical |
| arach1 Arach | Arach | 11 | Catacombs 2 | 2-3 | melee | 11 | physical |
| zombie3 Ghoul | Ghoul | 12 | Catacombs 3-4 | 2-3 | melee | 13 | physical, poison res 50 |
| bighead1 Afflicted | Afflicted | 12 | Catacombs 3-4 | 2-3 | ranged bolt | 8 | LIGHTNING 75-110, light res 70 |
| vampire5 Banished | Banished | 12 | Catacombs 3 only | 1 | ranged (cold) | 10 phys / 6 cold | cold 50-87, physical res 20, cold res 50 |
| smith The Smith | The Smith | 10 | Barracks (superunique) | MinGrp 0, no minions (V superuniques) | melee fire-tagged | 9 | physical + fire tag, poison res -50, `Mod1` 5 |

Name mapping caveat (S): display names (Devilkin, Black Rogue, Death Clan, Bone Mage, Shadow Bender, Mind Dancer) come from bot logs. Devilkin = `fallen3` and Shadow Bender was not matched to a column (U; not a Barracks candidate in the dump, probably a unique mod name or a minion). `fallen3` has no row in the Barracks `mon` list: it is the shaman's minion (V `minion1`), so a Barracks game always carries Devilkin when the shaman is drawn (group 2-6 plus the shaman, ESTIMATE 3-7 units).

Damage types by area (V candidate lists, only the drawn 3 of the species appear in a game): Monastery Gate physical + lightning (mage, bolts); Outer Cloister physical + fire (spikes); Barracks physical + fire (Bone Mage); Jail 1-2 physical + fire + mana burn; Jail 3 and Inner Cloister physical + lightning + mana; Cathedral and Catacombs 1-2 physical + lightning; Catacombs 3-4 physical + lightning + cold (Banished). No cold or poison damage columns on the Barracks list (poison is only a resist). Ranged species on the Barracks candidate list: 2 of 5 (BoneArcher, BoneMage); chosen 3 of 5, so 0, 1 or 2 ranged species per game (ESTIMATE from the draw rule).

## 4. Unique, champion and special packs (V levels/superuniques; S live logs)

- V: pack count per level `MonUMin`-`MonUMax`: Barracks 1-2, Jail 1-3 1-2, Cathedral and Catacombs 1-2, Monastery Gate, Outer Cloister, Inner Cloister 0-1. The Barracks therefore always has at least one pack and up to two, plus the Smith (superunique; superuniques.tsv gives the Smith Mod1 5 and MinGrp 0/MaxGrp 0, so no escort).
- V (run): Barracks 8.2 uniques and 10.7 minions per clear, 0.0 champions (12-seed emulated population, `docs/research/areamon-table.csv:28`; mean mlvl 9.25, range 7 to 13). The 8.2 "unique" units exceed the 1-2 pack count, so a pack contributes several flagged units or the column counts rare units from a second source (U which).
- Conflict (flagged): the run says champions 0.0 everywhere in Act 1; the live capture in tools-trade round 26 lists four Champion Black Rogues (class 46, flags 4) at the Barracks arrival, plus Plague Fester, Ice Fang the Mauler and Sin Kill the Axe (S). The live game wins; the emulated population does not show champions in these seeds (U why).
- S (tools-trade round 26): a clvl 20 Paladin with 279 life lost 150 to 250 life in the first seconds at the arrival with those uniques and 19 to 35 melee in view; the doc's own verdict was "the champion Black Rogues and the two uniques at the arrival decide it". Merc and kit numbers there are from a sandbox hero, not from the recert drain.
- Pack modifiers (lightning/cold enchanted, cursed, etc.) are in `monumod` tables that I did not dump here (U); `docs/research/act1-monster-fidelity-2026-12-04.md` F20 is the existing read.

## 5. XP gap factor for clvl 13 to 18 (V rule, ESTIMATE per area)

Rule (V, `internal/bot/recoveryxp.go:34`): gap = clvl - monster level; 0 to 5 gives 100 percent, 6 / 7 / 8 / 9 gives 80.9 / 62.1 / 43.0 / 23.8, 10 or more 5.08. Against plain units of the area level (pack bosses and minions run higher, section 6):

| area (mlvl) | 13 | 14 | 15 | 16 | 17 | 18 |
|---|---|---|---|---|---|---|
| Monastery Gate (8) | 100 | 80.9 | 62.1 | 43.0 | 23.8 | 5.08 |
| Outer Cloister, Barracks (9) | 100 | 100 | 80.9 | 62.1 | 43.0 | 23.8 |
| Jail 1-3, Inner Cloister (10) | 100 | 100 | 100 | 80.9 | 62.1 | 43.0 |
| Cathedral, Catacombs 1-2 (11) | 100 | 100 | 100 | 100 | 80.9 | 62.1 |
| Catacombs 3-4 (12) | 100 | 100 | 100 | 100 | 100 | 80.9 |

V run per-kill XP (`internal/levelplan/areaxp.csv`, includes packs and per-unit gap; columns c12 and c16 only, no c14/c15 in the data, not interpolated): Barracks 148.2 at clvl 12 and 118.0 at 16 (units 99.6, clear 14.5 min); Jail 1 155.9 / 139.3; Jail 2 152.9 / 136.6; Jail 3 128.6 / 111.6; Cathedral 133.5 / 125.5; Catacombs 1 157.2 / 149.3; Catacombs 2 185.7 / 180.2; Catacombs 3 265.5 / 265.3; Catacombs 4 132.5 / 124.9; Monastery Gate 110.9 / 71.9; Outer Cloister 99.3 / 65.9; Inner Cloister 129.2 / 116.9 (the gap is mild up to clvl 16 on every road area).

Per-kill XP formula (V from the Pit doc, `docs/sme/pit-tamoe-monsters-normal-2026-12-11.md` s5): monstats `Exp` x `L-XP` / 100 x gap share; `L-XP` Normal is 100 at level 8, 110 at 9, 120 at 10, 130 at 11, 140 at 12 (V `monlvl.tsv`).

## 6. Why a clvl 14-16 hero with 1-2 potions chickens at the Barracks

Only data-backed facts; every number tagged. Hero side inputs come from the repo's logs (hero max life 150 and 1.5 potions and 13 hostiles at the median Barracks chicken, S WP s4; `combat.chickenPct` 25 in Normal, V `docs/knobs.md:86`; Minor Healing Potion heals 30 to 45, S tools-trade round 26). Nothing below is measured on this class of hero by me.

1. Monster level is not the lever. The Barracks Normal level is 9 (V levels). A clvl 14-16 hero is 5 to 7 levels above it; the XP gap is 100 percent at clvl 14, 80.9 at 15, 62.1 at 16 (V rule, s5). Top plain hits are 6 to 11 points (ESTIMATE, section 3), with Death Clan 11, BlackRogue 8, Devilkin Shaman 8, Bone Mage fire 8, Bone Archer 6. Against 150 life that is 4 to 7 percent per hit; the chicken line (25 percent = 37.5 life) is crossed after a total of about 113 points (ESTIMATE: 150 x 0.75) from full, i.e. about 10 to 19 top hits from full life. The hero is at 16 percent (24 life) at the median chicken, so the fight has already burned about 126 points when the line fires (S WP s4 plus ESTIMATE).
2. Pack size and count are the lever. The Barracks draws 3 of 5 species (V NumMon), groups of 3-5 (Black Rogue), 2-4 (Death Clan), 2-3 (Bone Archer), 1-3 (Bone Mage) and a shaman with a party of 2-6 Devilkin (V monstats), with `MonDen` 680 (V) over a level whose played size is about 40 x 70 tiles in the captured layout (S round 14). The emulated clears put 99.6 units in the Barracks (72 to 143 over 12 seeds, V areamon-table), 8.2 flagged uniques and 10.7 minions on top (V run); the live arrival shows 19 to 35 hostiles in view at the door (S round 25). With 13 hostiles in range at the median chicken (S WP s4) and a top hit of 6 to 11 each, a few simultaneous melee hits per second exceed the 30 to 45 a Minor potion returns (ESTIMATE; no hit-rate data: the to-hit and attack speed columns were not used, U).
3. The arrival is a choke. The only entry is the door at (141,2) from the Outer Cloister (S), the arrival crowd is next to it, and the Smith walk goes 150 subtiles through the crowd without fighting (S tools-trade round 25, about 35 in view). The walk, not the Smith, is what costs life.
4. Ranged and elemental pressure is small but present. 2 of the 5 candidate species are ranged (Bone Archer 6, Bone Mage fire 8 per hit, V + ESTIMATE); with 3 drawn per game, 0 to 2 of them appear. Fire resist is the relevant resistance for a clvl 14-16 hero: Bone Mage fire (70-120 percent) and Razor Spine spikes in the Outer Cloister; the Barracks has no lightning, cold or poison attacker on its list (V). Resist data for the hero is U (not in this task).
5. Unique and champion packs at the arrival. 1-2 packs are rolled per level (V) and the live capture shows four Champion Black Rogues, Plague Fester, Ice Fang and Sin Kill at the arrival (S round 26). Champion damage and HP multipliers are not in the tables I dumped (U); the sandbox hero (clvl 20, 279 life) lost 150 to 250 life in seconds there (S), larger than the 150 life of the clvl 14-16 chicken population, so the pack alone can exceed the whole bar.
6. Potion arithmetic (ESTIMATE): 1.5 Minor potions return 45 to 68 life in total (30 to 45 each, S). The distance to the chicken line from full life is about 113 (ESTIMATE). So 1-2 potions cover at most about 40 to 60 percent of the room between full life and the chicken line, and only if each drink lands while the hero stands untouched; with 13 hostiles in range and a 6 to 11 top hit, one drink offsets about 3 to 7 top hits (ESTIMATE) while one or more melee attack at once.
7. Consequence for the logs. The median chicken shows 16 percent life, which is below the 25 percent line: the line fires after a pack tick has already crossed it (S WP s4). The knob rows for earlier lines (crowd drink 65, crowd portal 70) need conditions (S design doc s1.3); nothing in the monster data changes that.

What the data cannot say: the Barracks unit count a hero actually faces in one walk (only clear totals), champion damage, the to-hit or attack rate of any species, whether the shaman's own skills (the species table has none) add ranged damage, or the exact Smith room position per game (layout varies, S round 14).

## 7. Open questions and conflicts

- Which 3 of the 5 Barracks species appear in a given game is not in the data; a per-game dump of the draw would answer it (U, needs a game).
- Emulated population shows 0.0 champions; live shows four (section 4). Unresolved.
- `internal/danger/gap.go:7` uses a different gap table than `internal/bot/recoveryxp.go:34` (flagged in the Pit doc s5); the area table above uses recoveryxp.go.
- Display names to monstats ids for Shadow Bender and Mind Dancer not matched (U).
