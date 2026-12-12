# Act 2 monster fidelity: every class that spawns in Act 2 Normal, game.exe 1.14d vs d2d (card monfid2, consolidated 2026-12-12)

> status: research, current (static consolidation, docs only: no game, no emulator job, no Go change, nothing pushed or posted). This is the single Act 2 page the card `monfid2` asks for. It follows the layout and the layer table of [act1-monster-fidelity-2026-12-04.md](act1-monster-fidelity-2026-12-04.md) section 5, and it folds the four part audits ([A desert](act2-monster-fidelity-a-desert-2026-12-05.md), [B dungeons](act2-monster-fidelity-b-dungeons-2026-12-05.md), [C late levels](act2-monster-fidelity-c-late-2026-12-05.md), [D bosses](act2-monster-fidelity-d-bosses-2026-12-05.md)) together with the later runs that changed their verdicts: [decomp54](decomp54-act2-head-replay-2026-12-09.md) (think replay at the heads), [decomp56](decomp56-melee-el-side-parts-2026-12-10.md) (El side parts), [decomp58c](decomp58c-duriel-hf-verify-2026-12-10.md), [decomp59](decomp59-duriel-smite-stun-2026-12-10.md), [decomp60](decomp60-summoner-skills-2026-12-10.md), [decomp61c](decomp61c-fire-hit-fix-2026-12-10.md), [decomp61d](decomp61d-fire-hit-verify2-2026-12-10.md), [decomp66](decomp66-arcane-summoner-2026-12-10.md). Nothing was re-run for this page; the only new data is the class list (section 1), derived from the tables.

Tags: **V run** game.exe's own code run under the emulator against d2d (count belongs to the named trace); **V read** disassembly or d2d source read (named doc); **D** derived from the MPQ tables (this page, section 1); **S** an existing trace or upstream proof of ours; **I** inferred; **U** unverified. A claim a PR or a gate could rest on needs V run; everything else is a pointer.

d2d heads in play: the fork head `c8e3eeeab` (read by parts A, B, C), `cbd04ef7b` (part D), and upstream main / the shipped line (decomp54, 56, 59, 60, 61). Where a part says "head" and decomp54 re-ran the think at a newer line, the newer count wins and the row says so.

## 1. Class list (D)

Source: `Levels.txt` rows with Act column 1 (Act 2: ids 41 to 74, 34 rows with a name; the town row 40 holds no monster, Harem Level 1 (50) names none) and `monstats.txt`, both dumped with `am_env.sh table` on 2026-11-01 (the 1.14d MPQ image). Rule: every id in the `mon`1..10 column (Normal), the `nmon` / `umon` columns add only `foulcrow3` (Black Raptor, Hell column; in Normal it comes out of the Black Vulture Nest `crownest3`). Result: **57 Normal monster ids in 23 AI behaviour families**, plus the spawned ids no level names (`maggotegg1..3`, `maggotbaby1..3`, `maggotqueen1`, the nest's `foulcrow3`) and the ten Act 2 superuniques (Radament, Bloodwitch the Wild, Fangskin, Beetleburst, Leatherarm, Coldworm the Burrower, Fire Eye, Dark Elder, The Summoner, Ancient Kaa the Soulless) and the act boss Duriel (class `duriel`, Duriel's Lair 73). Lid in brackets is the Levels.txt id.

| AI family | ids (level) and areas |
|---|---|
| Zombie | zombie5 Plague Bearer (17): Lost City [44], Ancient Tunnels [65] |
| Brute | brute4 Crusher (19): Canyon [46] |
| FoulCrowNest | crownest3 Black Vulture Nest (15): Far Oasis [43] |
| Baboon | baboon1 Dune Beast (18): [51 to 54] |
| PantherWoman | pantherwoman1 Huntress (14) [41, 49], 2 Saber Cat (15) [42], 3 Night Tiger (17) [44], 4 Hell Cat (19) [46] |
| PantherJavelin | slinger1 Slinger (14) [41], slinger2 Spear Cat (15) [56, 57, 60], slinger4 Hell Slinger (19) [46], slinger5 Spear Cat (15) [42], slinger6 Night Slinger (17) [44] |
| SandLeaper | sandleaper1 (14) [41], 2 Cave Leaper (15) [42], 3 Tomb Creeper (17) [44] |
| SandRaider | sandraider1 (13) [47, 48], 2 Marauder (17) [44], 3 Invader (18) [51 to 54, 65] |
| Scarab | scarab1 Dung Soldier (14) [41, 55, 59], 2 Sand Warrior (16) [43, 62 to 64], 3 Scarab (17) [62 to 64], 4 Steel Weevil (19) [46, 66 to 73] |
| Swarm | swarm1 Itchies (16) [43], swarm2 Black Locusts (17) [62 to 64] |
| Vulture | vulture1 Carrion Bird (14) [41], vulture2 Undead Scavenger (15) [42, 43] |
| SandMaggot | sandmaggot1 (16) [43, 62 to 64], 2 Rock Worm (17) [62 to 64], 3 Devourer (19) [46] (+ eggs, young, queen) |
| Mummy | mummy1 Dried Corpse (13) [47 to 49], 2 Decayed (15) [56, 57, 60], 3 Embalmed (18) [45, 58, 61, 65], 4 Preserved Dead (23) [66 to 73] |
| GreaterMummy | unraveler1 Hollow One (15) [56, 57, 60], 2 Guardian (18) [45, 58, 61], 3 Unraveler (20) [66 to 73] |
| ClawViper | clawviper2 (15), clawviper3 Salamander (18): [45, 58, 61] |
| BatDemon | batdemon1 Desert Wing (15) [56, 57, 60] |
| PinHead | blunderbore1 (18) [51 to 54], 2 Gorbelly (20) [66 to 73] |
| Skeleton | skeleton4 Burning Dead (13) [47 to 49], skeleton5 Horror (14) [55, 59] |
| SkeletonBow | sk_archer4 Burning Dead Archer (13) [47, 48], sk_archer5 Horror Archer (18) [51 to 54] |
| SkeletonMage | skmage_cold4 [51], fire3 [49], fire4 [52], ltng3 [55], ltng4 [54, 65], pois3 [59], pois4 [53] (levels 14 / 17) |
| Wraith | wraith3 Specter (19) [74], wraith4 Apparition (20) [66 to 73] |
| Goatman | goatman4 Hell Clan (19): Arcane Sanctuary [74] |
| Vampire | vampire1 Ghoul Lord (19): [66 to 74] |

(Ids in brackets are Levels.txt ids; area names are in the part tables.) Count check against the parts: A names 27 (+1) ids for 41 to 46, B 31 for 47 to 64, C 16 for 46, 65 to 74; the union over duplicates is the 57 above (D).

## 2. Verdict rows per family

MATCH = stats V run, think V run 0 differ at a head, and no family-specific piece open. PARTIAL = think and a named piece match, another named piece is untested. UNTESTED = the family's own mechanic never ran. DEVIATES = a difference found. Stats of every row: 242,220 row cases and 85,213 Normal units (levels 2 to 74), 0 differ (V run, S monster-stats-trace); wake, melee roll, velocity, mode rate and get-hit length likewise 0 differ (S, section 3 of each part). Think: decomp54 re-ran 23 Act 2 AI rows, 3,000 each, at upstream main, the shipped line and `didle/rebase-20261208`: 0 differ (V run); only the lab pin `d7e6d7769` differs (Baboon 954, Panther Woman 506, walk against run; fixed upstream by `43a9c27e1`, V run).

| # | family | think | skills, side parts, missiles | open piece | verdict |
|---|---|---|---|---|---|
| A1 | Zombie | 0 differ (V run, pace corpus 649 before the fix, decomp54) | El poison 50 % equal (decomp56 V run, poison conversion closed) | none | **MATCH** |
| A2 | Brute | 0 differ | none | none | **MATCH** |
| A3 | Foul Crow Nest | head replay 1,018 of 3,000 label (part A), 0 of 0 at the line (decomp54 s5) | nest ends mode 0 + flag 0x20000, d2d `die` | effect of the flag (I) | **PARTIAL** (small) |
| A4 | Baboon (Dune Beast) | 0 at the line; 954 at the lab pin | El life drain skipped before `9baf321c1` | none at the line | **MATCH** at the line (lab pin DEVIATES, harder) |
| A5 | Panther Woman | 0 at the line; 506 at the lab pin | none | none at the line | **MATCH** at the line (same pin note) |
| A6 | Panther Javelin | 0 differ | MissA1 pantherjav records closed (V read); pots `pantherpotorange / green` with `rancidgascloud` | flight and cloud record U | **PARTIAL** |
| A7 | Sand Leaper | 0 differ | Leap and knockback ported | landing spot gate, knockback 10 vs 5, GH replaced by a think: U (only the landing wait V run) | **UNTESTED** |
| A8 | Sand Raider (Marauder, Fire Eye) | 0 differ | Fire Hit: per-swing rating rule found and fixed on a fork branch (decomp61c, V run 390 of 390, verified with changes by decomp61d); El side part values equal (decomp56 V run) | fix only on a fork branch (U whether on the line); Fire Hit S1 element chain beyond the rating U | **PARTIAL** |
| A9 | Scarab (Beetleburst) | 0 differ | Jab (S1 hit), lightning 20 to 25 % equal (decomp56) | Jab outcome, rally reach to the group, Beetleburst's family mod 20 bolt burst: U | **UNTESTED** |
| A10 | Swarm (Itchies, Black Locusts) | 0 differ | stamina drain skipped by d2d until `9baf321c1` (V read ancestry, decomp54) | drain value after the fix not differenced; Itchies stamina drain U | **PARTIAL** |
| A11 | Vulture | 0 differ | none | flyer path U (L9) | **MATCH** |
| A12 | Sand Maggot (+ egg, larva, queen) | 0 differ for all four thinks | goospit records closed; MagottUp / Down / Lay | lay, burrow, hatch loop and spit flight U | **UNTESTED** |
| A13 | Mummy | 0 differ | poison side part equal (decomp56) | none | **MATCH** |
| A14 | Greater Mummy (Hollow One, Guardian, Unraveler; Radament, Kaa) | 0 differ | raise outcome equal by V read both sides (life, flags 0x4020000); mummy and UnHolyBolt records closed | corpse search reach (`FUN_005f2a00`), delay and links, usable-gate line test: U | **UNTESTED** |
| A15 | Claw Viper (Salamander, Fangskin) | 0 differ | El lightning and fire side parts equal (decomp56) | charge gate (mask 0xc01) and charge hit (`FUN_005cf900`) never run | **UNTESTED** |
| A16 | Desert Wing (BatDemon) | 0 differ at the line | lightning side part equal | flight modes S2 to S4 and hit-while-aloft U | **UNTESTED** |
| A17 | Pin Head (Blunderbore) | 0 differ | Smite stun 45 / 60 / 80 frames equal, 51 of 51 (decomp59 V run); El stun 15 / 20 / 30 not added in both | cadence of the Smite sequence U | **MATCH** (rule); cadence U |
| A18 | Skeleton (Burning Dead, Horror) | 0 differ | El rows equal (decomp56) | none | **MATCH** |
| A19 | Skeleton Archer | 0 differ | skbowarrow4 / 5 records closed | arrow flight equal in Act 1 (decomp47), Act 2 rows U | **PARTIAL** |
| A20 | Skeleton Mage (7 rows) | 3,000 / 0 at the heads (decomp54) | skmage1 to skmage4 records closed | poison cloud and cold shot flight U | **PARTIAL** |
| A21 | Wraith (Specter, Apparition) | 0 differ | mana drain 50 / 60 % was dropped by d2d, landed by `9baf321c1` (V read ancestry); the fork head `c8e3eeeab` still lacks it | value after the fix not differenced | **PARTIAL** |
| A22 | Goatman (Hell Clan) | 0 differ | none | none | **MATCH** |
| A23 | Vampire (Ghoul Lord) | 3,000 / 0 at the heads (decomp54; 11 of 1,500 earlier, cause never isolated) | Fireball and Missile records closed, Firewall and Meteor via the generic cast | Firewall, Meteor, Fireball record values never run | **PARTIAL** |
| A24 | Bosses and uniques (Radament, Summoner, Duriel, ten superuniques, champions) | think 0 differ for Radament, Summoner, Duriel (decomp54) | Summoner Fire Ball, Glacial Spike, Frost Nova equal on element, level, length, 64-missile ring, 9 of 9 (decomp60 V run); Duriel Holy Freeze level aip1 equal (decomp58c, refutes decomp58); Smite stun equal (decomp59) | Duriel Jab, Charge and sequence frame lengths; Cursed, Lightning / Fire Enchanted, Mana Burn and family-mod runtime effects (death bolt burst on scarabs, corpse cloud on mummies): U; mods inits 157,618 cases 0 differ (S MA06) | **PARTIAL** |

Count (24 rows): **9 MATCH** (A1, A2, A4, A5, A11, A13, A17, A18, A22; A4 and A5 at the line, not at the lab pin), **9 PARTIAL** (A3, A6, A8, A10, A19, A20, A21, A23, A24), **6 UNTESTED** (A7, A9, A12, A14, A15, A16), 0 DEVIATES open at the line (the Baboon / Panther walk and the Locust / Wraith drains were differences, closed upstream). The tally is mine (I); recount from the table when a row moves.

## 3. Layers that apply to every family (status; layer table of the Act 1 doc section 5)

| id | layer | status for Act 2 | tag |
|---|---|---|---|
| L1 | stats rows, level, life roll, exp | 0 differ over Act 2 levels | V run (S) |
| L2 | wake radius, think cadence | 0 differ | V run (S) |
| L3 | think act and pace | 23 AIs, 0 of 3,000 each at upstream main and the line | V run (decomp54) |
| L4 | melee roll and get-hit; El side parts | rolls 0 differ; El1..3: 640 of 640 comparable cases equal, one latent difference (game.exe gives El2 / El3 the El1 numbers, no Act 1 or 2 row affected) | V run (decomp56, re-run from the real entry in decomp60) |
| L5 | monster missile record | brackets, HitShift, element, can-block closed at the fork head; Act 2 rows read | V read (parts) |
| L6 | missile flight, aim, collision | equal for the Act 1 shooters (decomp47); Act 2 rows (pantherjav, pots, goospit, mummy, UnHolyBolt, vampire) not run | S for the engine, U for the rows |
| L7 | attack and cast cadence | strike tick equal for Act 1 classes (decomp48); MonSeq rows of Act 2 (Jab, Fire Hit, Smite, MagottLay, seq_mummyres) not run | U |
| L8 | movement speed | 0 mismatches over every row | V run (S) |
| L9 | path, door and crowd cases | open; Act 2 dungeons stall in door chains (Halls, Claw Viper Temple 1, Maggot Lair 1) | U |
| L10 | hit recovery of a monster | gate, bands, length equal; Leaper get-hit is replaced by a think | S, U for Leaper |
| L11 | regeneration | equal (formula V run for summons); superuniques lose the regeneration in `Hpmultiply` (Radament, Summoner, Duriel have DamageRegen 0) | V read |
| L12 | pack integration (room scan, rally, corpse search) | cell radius vs near-room list; Scarab rally and Greater Mummy corpse reach U | U |
| L13 | spawn population | Act 2 rooms game side V run; d2d side U; lid 45 anomaly (1.1 vs expected) open | partly V run |
| L14 | status effects on monsters | freeze, chill equal; poison and stun not re-run | V run (S MA11) |
| L15 | unique and champion runtime effects | inits equal; runtime effects U | U |

## 4. Top 10 ranked open items, with closing steps

Ranked by effect on the Act 2 hero (share of units and the damage a layer carries, I), then cost. None has a fork fix branch except item 1's Fire Hit rating.

| rank | item | why | closing step |
|---|---|---|---|
| 1 | Skill hits of the big melee families: Fire Hit (Sand Raider), Jab (Scarab), Claw Viper charge hit and gate, Marauder | the largest unmeasured damage layer: Fire Hit's S1 fire is 100 to 130 % of the level's damage; decomp61c found a per-swing rating rule and fixed it on a fork branch only | land `didle/sandraider-firehit` after the decomp61d changes; then run `FUN_005db2d0` (Jab) and `FUN_005cf900` (charge) through the `msk_*` harness with a player defender, record dump of the hit as the oracle |
| 2 | Pack integration L12: Scarab rally and charge, Greater Mummy corpse reach, Arcane Sanctuary packs | scarabs are 17.7 % of late units and charge together; corpse reach decides how many mummies a fight has | run `FUN_00619790` and `FUN_005f2a00` on populated rooms of levels 66 to 74 and compare with `near_order` (extend the `mon-wake` harness) |
| 3 | L6 flight for the Act 2 shooters (Hell Slinger and pots, goospit, UnHolyBolt, skmage cloud, vampire missiles) | 38 % of dungeon weight; the aim comment in d2d suggests EASIER | reuse the decomp47 launch rig with these rows, position per frame and hit frame |
| 4 | Vampire Firewall, Meteor, Fireball records (and the 11 earlier think residuals) | 10.4 % of late units, 20 % of Arcane Sanctuary, the biggest caster hit | `mon_missile.py` rows for `vampirefireball`, `firehead`, meteor, firewall; replay the residual cases |
| 5 | Leaper mechanics (start spot, knockback 10 vs 5, GH replaced by a 15-frame think) | 24 % of desert kills, the first thing a Rocky Waste hero meets | `FUN_005d9d50` and `FUN_005fd470` on a Rocky Waste scene (`leap_land_wait.py` rig); `FUN_0057cee0` with a Leaper defender |
| 6 | L7 cadence of the MonSeq rows and fast runners (Smite, Jab, Fire Hit, MagottLay, seq_mummyres; Panther Run 10 to 13) | a one-frame error in a 12-frame swing is about 8 % on the rate; Duriel's sequence frame lengths are the one difference found on a real boss | the frame oracle `mf1_frames.py` (never written), now for MonSeq rows |
| 7 | Family mods and unique runtime effects: Beetleburst's bolt burst, Leatherarm's corpse cloud, Lightning / Fire Enchanted, Cursed, Mana Burn (Kaa) | the most frequent Act 2 hooks and the biggest random danger of any unique | one hooked-missile harness for the death and hit events, one unique per mod |
| 8 | Maggot loop and Claw Viper charge gate, Guardian raise outcome | maggot egg fields stall the bot and spawn the attackers per clear; viper charge needs a clear path | the five maggot functions on an egg scene; `FUN_005fd470` mask 0xc01 per scene; `FUN_005ccb10` / `FUN_005cc960` on a populated corpse |
| 9 | L9 path and door mazes of the Act 2 dungeons, and the Arcane pad classes | S probes show stalls in Halls 1, Claw Viper Temple 1 and Maggot Lair 1; bot `internal/nav/pads.go` hops class 192 only, 16 of 40 pads are classes 304 to 306 (decomp66 V run) | layout oracle for levels 47 to 64 (matrix MA04 has none); the bot finding goes to the nav owner |
| 10 | Population of lids 41 to 74 (lid 45 anomaly) and the lab binary pin | every area-based number rests on L13; the lab pin `d7e6d7769` still runs Baboon and Panther Woman as `run` (harder, V run decomp54) | `ms_spawn.py` on lid 45 for 12 seeds, then the per-room generator compare; rebase the lab pin to the line |

## 5. Not done, glossary

- Nothing here was re-run, and the cited parts are unchanged. The class list uses the 2026-11-01 table dump; a newer patch would need a re-dump (U for later patches).
- Counts in section 2 are my tally of the table (I); the per-part counts (A 4 / 1 / 11, B 6 / 1 / 9, C 9 / 1 / 5) are history and are superseded by decomp54, 56, 59, 60 and 61 where they differ.
- No PR candidate: the differences found are fixed upstream (Baboon and Panther walk, Locust and Wraith drains), refuted (Duriel Holy Freeze level) or latent (Smite stun max vs replace, El2 / El3 numbers).
- Glossary: no missing term.
