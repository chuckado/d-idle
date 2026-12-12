# Level plan for four classes: SME answers (2026-12-11)

> status: current, 2026-12-11. Answers section 12 of `docs/research/levelplan-four-classes-2026-12-11.md` (agent/lp4, #2883). Advice only, nothing run. Author: d2-sme agent. Classic 1.14d, offline Normal, clvl 1-30 and up to the Andariel kill. Tags: S = standard knowledge or a repo doc named here, EXP = veteran experience (not looked up), U = unsure. I invent no new repo numbers; EXP numbers are judgement and say so. Merc prices: `docs/research/merc-hire-price-correction-2026-12-11.md`.

## 0. Verdicts that change the plan

1. **The Desert Mercenary cannot be the Andariel merc.** Lut Gholein opens only after Andariel dies (S, game flow). The `docs/sme/class-*.md` section 10 Andariel rows ("merc hired, Act 2 Desert, Defiance/Prayer") are unreachable. The merc at the Andariel gate is the free Act 1 Rogue (Blood Raven reward, only if no merc is employed; S `docs/sme/mercenary.md` section 2). The Desert merc is the Act 2 purchase after the kill. The merc cards and gates should say so.
2. **Quest skill points are not exempt from the cap (EXP, and S: `can_learn` per the lp4 doc section 3.3).** The cap is checked when a point is spent, not when it is earned. The Radament and Izual points wait until the cap allows them. The replay that counts them as exempt overstates the legal skill level. By my arithmetic (nth point needs clvl >= reqlevel + n - 1, Wake of Fire reqlevel 12) the legal Wake of Fire level is 4 at clvl 15, 5 at 16, 7 at 18 (lp4 doc section 4 writes 5/6/7 at 15/16/18 or "cap 5/6/7": re-check, U which is right).
3. **Cyclone Armor does not help against Andariel (EXP; U on the exact absorb types).** It absorbs elemental damage; her damage is physical plus poison. Drop it from the Druid Andariel readiness row. It does help against Blood Raven's fire arrows (EXP). So D1's "table has no Cyclone Armor" is not a fault for Andariel.
4. **Andariel is weak to fire (S: `docs/sme/class-necromancer.md`, "Andariel poison numbers": fire -50, cold 50, lightning 50, poison 80, life 1,024, monster level 12).** Amazon Fire/Exploding Arrow, Assassin Wake of Fire and Druid Fire/Fissure get a bonus; cold builds and Cold Arrow Rogue get a penalty. Hire the FIRE Rogue (100 gold variant, S mercenary.md), never the Cold one.

## 1. Farm areas by clvl band (all four; EXP unless tagged)

| clvl | Area | Note |
|---|---|---|
| 1-4 | Blood Moor | Den of Evil is a quest slice at clvl 6-8, not a band |
| 4-8 | Cold Plains, then Cave level 1 | Burial Grounds (Blood Raven) at 7-8 for ranged or summon classes |
| 7-10 | Stony Field | Rakanishu (lightning) and the Cairn Stones; waypoint here |
| 9-12 | Dark Wood, Black Marsh | Tristram (Cain) only as a quest, see Q2; Black Marsh is the waypoint hop to Hole and Forgotten Tower |
| 12-16 | Tamoe Highland, Jail (Barracks) | Jail waypoint saves the walk |
| 13-18 | Catacombs (to Andariel) | Cathedral/Catacombs is the XP engine up to Andariel at 16-18 |
| 16+ | Cellars rows | after Andariel the right place is Act 2, see Q1 |

The windows in lp4 sections 5-8 agree with this table within a level. Class-specific dangers per band:

- **Amazon (EXP).** 1-8: Fallen packs and Fallen Shamans closing on a low-defence ranged hero, out of arrows (the audit's top risk, S lp4 section 5). 7-10: Rakanishu lightning, Quill Rats. 13+: Vile Archers and Dark Ranger style missile packs kill by chip damage, merc dead then melee.
- **Assassin (EXP).** 1-11: fine with Fire Blast. 12-15: the weak window (S `class-assassin.md` section 8). Trap-layer killers: fast melee that arrives before the trap is down (Fallen, Carvers, Quill Rat spikes at range, Dark Wood). A trap hero out of mana (Wake of Fire 13 each) stands naked.
- **Necromancer (EXP).** 1-3: 1-3 skeletons with 29-53 life (S class-necromancer.md section 8) die; the hero (45 start life) is the real tank. Blood Raven and Dark Rangers kill the hero over the army. Fire Arrow, Fire Bolt types hit the squishy summons less than melee, so keep the army between hero and pack.
- **Druid (EXP).** 1-11: Firestorm is strong but mana (44 at clvl 10, S lp4 section 8) is thin; Fissure from 12 has a 2 s delay (S class-druid.md section 8). Danger is a pack reaching a hero with an empty pool and no pet.

## 2. Answers to the question list

### Amazon

- **A1 (EXP).** Cold Plains 4-5, Stony Field 7-8, Dark Wood 8-9, Jail 12-13, Catacombs 13: the same numbers as the lp4 proposal minus one level. A bow Amazon with Fire Arrow 5 and a Rogue is stronger than the Barbarian-shifted rows assume; the +1 is a purse and arrow-supply margin, not a combat need. Keep it while the supply card is open, remove it after. U on the exact entries, I have no number from a run.
- **A2 (EXP).** Your reading is right. "Vs physical" in the SME file is a build-flavour line from the Hell immunity table; in Normal there are no physical immunes (S class-amazon.md section 7: 0 in NM, 2 in Hell Act 1). The real Normal Act 1/2 risk is melee packs reaching a ranged hero: first killers are Fallen packs (Act 1), then Sand Raiders and Sand Maggot/Scarab swarms (Act 2). Life at which a bow Amazon should leave: below about 40 percent with no potion (EXP; same line as `docs/sme/potion-policy.md`).
- **A3 (EXP and S).** Gate 18, not 14-16 and not 26. 14-16 is the SME's number for a hero with a working quiver and a fire-weak target; the bot's quiver loss makes that false. 26 comes from a CHEATED probe and is not evidence (S lp4 section 5). Life 258+ at 15 (table) and 6 healing potions, 3 antidotes, 2 stacks of arrows (EXP).

### Assassin

- **S1 (EXP).** Wake of Fire 4 at clvl 15 is the real entry for Jail and Catacombs: wait. Enter Jail at 14 at the earliest (one level of Wake 3 plus Fire Blast), Catacombs at 14-15. The lp4 entry of 13 is one level early. U on whether a run shows it.
- **S2 (EXP).** Worst for a trap-layer: fast melee and ranged chip damage that interrupt the 1 s class cast; Fallen and Carvers, Quill Rats, and anything that arrives mid-cast. Burst of Speed at 5 points gives more run speed to disengage and lay behind; it does not change the entry level (EXP).
- **S3 (EXP and S).** Neither Psychic Hammer nor Cloak of Shadows is worth a point before Andariel; Cloak (reqlevel 12 in `data/capabilities/capabilities.json`, S) is a late-Normal tool. The table's five Burst of Speed points at clvl 6-10 are a waste while Fire Blast is the main attack: 1-3 are enough, and the other points are Fire Blast (U, the SME file takes Fire Blast to 9). Energy 10 by clvl 3 is too much when Fire Blast costs about 3-4 mana (S class-assassin.md section 4 shows 6); it pays off only at Wake of Fire (13 mana, five traps need 65). Do not change it without data.
- **S4 (EXP).** Gate 18, Wake of Fire 7 legal (not 8); clvl 16-17 only with a fire Rogue and 3 antidotes. Life 230 is fine with the antidotes (the table gives 260 at 16, S lp4 section 3.2). Mana is the binding resource, not life: 4 mana potions plus a mana column.

### Necromancer

- **N1 (EXP).** Raise Skeleton 3 and Mastery 3 at clvl 8 in Stony Field: safe if the hero stands behind them. Not safe if corpses are scarce (a pack that dies to the hero leaves nothing to raise). U which is likelier, so keep one level of margin: entry 8.
- **N2 (EXP).** After Andariel is dead, go to Act 2, not to a cellars row. Act 2 (Sewers, Halls of the Dead, Maggot Lair) is the best Necromancer ground in Normal: corpse-rich, melee-heavy. Life floor 180 is sensible (S 180 at clvl 15 on the table, lp4 section 3.2). The table moving Vitality to Strength at clvl 17-21 (lp4 section 3.2) is a veteran miss: Strength only to wear gear.
- **N3 (EXP).** Skeletons carry Andariel. Raise Skeleton and Mastery 5 and 5 beat mages 3-5 for the first fight: skeleton count follows skill level (3 at level 4, 5 at 10, 8 at 18, S class-necromancer.md estimate table, U as an estimate). Mages are ranged but glass; with her fire -50 (point 4 above) a fire mage helps, a cold mage is wasted. Keep mage 1-3.
- **N4 (EXP).** Blood Raven at clvl 7-8 (S section 10 row), hero behind the skeletons at bow range, Teeth as a ranged filler, Bone Armor optional. Quest clvl 7-8 is right.

### Druid

- **D1 (EXP).** Keep the shipped fire table as the default. A Druid summoner at clvl 1-18 is slower and its pets (Raven, Spirit Wolf) die to Andariel's poison; the real tank wolves (Dire Wolf, Grizzly) arrive at clvl 18+ and 30 (S class-druid.md section 4 path). The honest default for a bot with no pet-aware logic is fire plus a merc. Cyclone Armor: see point 3.
- **D2 (EXP).** Stony Field at 8-9 and Black Marsh at 10-11 with 44 mana: stay one band lower than the Sorceress because Fissure's 2 s delay punishes a hero in melee. U (no run).
- **D3 (EXP).** 18, life floor 190 is right (S class-druid.md section 10) and the table gives 196 at 15, 208 at 16, 230 at 18. 16-17 only with Fissure 5 and 3 antidotes.

### All four

- **Q1 (EXP).** Act 2 rows: Amazon and Assassin = the Barbarian +1 (lp4 proposal); Necromancer and Druid: shipped caster rows plus the Maggot Lair risk (Druid dies to melee swarms when mana is out). The SME file (S class-druid.md section 8) blames "wasps in the Act 2 jungle"; the jungle with wasps is Act 3 (EXP, U).
- **Q2 (EXP).** Tristram is a quest, not a band, for all four. Cain's rescue is worth it only at clvl 11-13, for the quest reward (S Barbarian review item 5 in the lp4 doc); no waypoint, and the XP is below Stony Field/Dark Wood for the risk. Ranged classes (Amazon, Assassin, caster) can do it earlier; a Necromancer in Tristram's open ground loses skeletons to the ranged packs.
- **Q3 (EXP).** Countess at 13-16 is not a farm band for any of the four; it is a rune drop and "gates never depend on drops" (memory). She is a quest-optional slice for a ranged hero with 4 health potions (fire bolts, S class-amazon.md section 8). Skip unless a gate wants her.

## 3. Skill-order sanity

- **Rule (S).** The nth point needs clvl >= reqlevel + n - 1; quest points are spent under the same rule (point 2). When the cap blocks the planned skill the right move is a point into a skill with a lower reqlevel that helps the main attack, not an unspent point.
- **Assassin: Wake of Fire over the cap from clvl 15 to 30 on main (buildlint B8 at 15; lp4 banner 2 withdraws the "14 breaks from clvl 16" figure).** The table spends one point per level on Wake of Fire from clvl 12 (legal) and the Radament and Izual points as extras (illegal: those two or three points can never be absorbed because the cap grows exactly one level per clvl). Fix: at the Radament point (clvl ~15) and the Izual points (clvl ~24) take **Fire Blast** (reqlevel 1, never capped; it gives +9 percent per level to Wake of Fire and Wake of Inferno, S `class-assassin.md` section 4 table). The main-line points stay on Wake of Fire. After clvl 24 the Wake of Inferno point (reqlevel 24, S) replaces the extra Fire Blast. Burst of Speed beyond 3 is the donor for earlier Fire Blast points (point 6 below).
- **Sorceress Fire Ball: over the cap at clvl 20, 21 and 22 on main (buildlint B8 at 20; +1 each; the "11th at 21, 12th at 22" wording is withdrawn).** Fire Ball reqlevel 12. Take **Fire Bolt** at 21 and 22 (synergy to Fire Ball, reqlevel 1, never capped; the table already keeps Fire Bolt as the clvl 1-11 attack). Order: Fire Bolt, Fire Bolt, then the planned Teleport/Telekinesis/Frozen Armor, then Fire Ball resumes at clvl 23. U on the synergy percentage (EXP: about 14 percent per Fire Bolt level in 1.14d). Note (58301): the Fire Blast (Assassin) and Fire Bolt (Sorceress) picks in these two bullets are POWER choices, not legality fixes; any reqlevel-1 skill makes the moved point legal.
- **Amazon, Druid, Necromancer: 0 breaks (S lp4).** EXP agrees. Two sanity notes: the Amazon's Multiple Shot is a late and cheap point; the Necromancer's table is tight at Golem 6, mage 12-13, Bone Armor 14 (S lp4 audit), fine.
- **Point 6.** Assassin Burst of Speed: 5 points at clvl 6-10 in the shipped table (V from `internal/plandata/build-assassin_fireblast_normal30.json`; the SME file buys 1). EXP: the extra 2-4 points belong in Fire Blast. Not a cap fault; a power fault. Do it in the same card as the cap fix.

## 4. Merc choice (EXP unless tagged)

| Class | Before and at Andariel | After (Act 2) |
|---|---|---|
| All four | Rogue, Fire variant, free from Blood Raven if no merc (S). Hire for gold only if Blood Raven is not yet dead and clvl >= 8 (S mercenary.md section 2); the free one is better | Desert Mercenary, Normal, Defiance (Combat Prayer, Offensive Blessed Aim; S mercenary.md section 1) |
| Amazon, Assassin | Rogue is a second ranged body; Assassin traps need a tank, so the Rogue only distracts | Defiance (EXP: survival over damage). Prayer heals the hero too if the bot cannot use potions fast (U) |
| Necromancer, Druid | Rogue; skeletons and the merc are separate tanks | Desert shares auras with minions (S mercenary.md section 1): Defiance for a hero who stays at range, Prayer for a pet-heavy hero |

Real prices (S, merc-hire-price-correction): Rogue Normal 130-285 at clvl 10, 205-397 at 15 (free via Blood Raven); Desert Normal 350 up to clvl 11, 350-455 at 12, 402-612 at 15, 665-875 at 20; so the hire gate is 350-455 at clvl 12 and about 650 at clvl 15 (the repo's 400 is short from clvl 12, S doc finding). Revive cost grows with merc level (S, mercenary.md section 3 formula is a D2R page, U).

## 5. Potion and antidote counts at the Andariel gate (EXP, with repo anchors)

- Anchors (S `class-*.md` section 10): Amazon 4 health + 1 mana, Assassin 4 mana + 4 health, Druid 4 mana + 4 health, Necromancer 6 health (and mana for summons). Add: 3 antidotes for all four (EXP). Reason: her poison does not stack and caps at about 6.3 life/s (S class-necromancer.md, Andariel poison numbers); an Antidote gives +50 resist for 30 s (S same file), a 30 s fight needs about 1 per 30 s. Two is enough for a clean fight, three for a retreat.
- Add 1 rejuvenation if the shop has one (U; early shops often do not, S potion-policy.md). 2 TP scrolls.
- Mana column: Assassin and Druid need it (Wake 13 each, 5 traps = 65; Fissure 15). Necromancer and Amazon: the SME counts.
- Verify live: log lines `combat potion` and `status life` per fight (S potion-policy.md soak method); the belt must show these counts at the Catacombs 4 exit.

## 6. Life, AC, resist thresholds at the gate

| Class | Life floor (SME S) | Table life at 15/16/18 (S lp4) | My verdict |
|---|---|---|---|
| Amazon | 220 | 258/275/309 | fine; the supply, not life, binds |
| Assassin | 230 | 243/260/294 | fine; mana binds |
| Druid | 190 | 196/208/230 | tight at 15, ok at 18 |
| Necromancer | 150 | 180/192/194 | 150 is too low (EXP): keep 180, do not lower; the hero fights alone once skeletons die |

- **Resist.** Normal base is 0 (S `docs/sme/resist-floors.md` section 1), poison 0 raw; the gate `minResist 0` is right. Her poison is handled by Antidote, not gear.
- **AC (U).** There is no veteran AC threshold for Normal Act 1. Do not gate on it. The plan's "torso: true" (body armour) is the right proxy.

## 7. Summon safety when the pet dies (EXP; U where marked)

- **Necromancer.** Skeletons and mages need a corpse to re-raise (S lp4 section 4). A Clay Golem needs none. A dead pet costs the mana to recast, no experience, no gold. The army does NOT follow every transition: skeletons and golem appear next to the hero after a portal/stairs if near, are lost on leaving the game, and are lost on waypoint use (U). Rule for the bot: never fight while the army is dead, recast first, retreat to a TP when life < 60 percent and the army is down.
- **Golem vs raven vs wolf.** Clay Golem (clvl 6) is a real tank (high life, slows enemies); a Raven is a distraction (no body) with a duration; Spirit Wolf has low life; Dire Wolf (clvl 18) and Grizzly (clvl 30) are the real tanks. Pets of any kind die to a boss poison spray; against Andariel the merc and the hero stay out of range and the army must be 5+ (point 3).
- **What a human does when the pet dies.** Retreats one screen, recasts, never melee-trades. The bot has the same rule: minLife gate plus recast.

## 8. Things the bot cannot do (for the main agent)

- **Assassin trap placement (S capability gap, lp4 section 2.3 and Assassin audit 0 item 2).** The trap planner has run only on a CHEATED clvl 30 hero. Trap-laying while a pack is on top is a predicted death. A recommendation: keep the Assassin family dark (as the lp4 plan already says) until an uncheated run shows trap placement works at clvl 12-16.
- **Amazon Valkyrie, Decoy, Dodge/Avoid.** Not in the default table, so nothing to fail (S lp4). The table is a bow Fire Arrow / Exploding Arrow line. Valkyrie needs reqlevel 30 in Normal (U); not a band issue.
- **Druid shape-shifting.** In wolf/bear form the Druid cannot cast Fissure; each shift costs mana and reverting is free (U on the numbers). The shipped fire table has no shapeshift, so there is no fault. A wolf build is a different table.
- **Assassin martial arts and Dragon Flight, Barbarian-style melee.** Dead end in `classOptions[Assassin]` (S lp4 section 6); not a band issue.
- **Teleport staff, runes, gear.** Out of scope; gates do not depend on drops (memory).

## 9. Gaps in docs/sme for the main agent to queue

1. Andariel readiness rows say "Desert merc hired" (point 1 above). Reword the four `class-*.md` section 10 rows.
2. No SME source for entry levels of Jail, Catacombs, Tristram and the Countess by class; only EXP here. A soak at each band would turn the EXP into V.
3. The cap rule for quest points is not settled in `docs/sme` (point 2). The Assassin audit card should include a live check: spend a Radament point at clvl 15.
4. Cyclone Armor absorb types and Druid pet lifetimes are U; read `skills.txt`.
5. The potion counts above (antidotes 3) are EXP; a Proving Ground cell on Andariel with 0, 2, 3 antidotes would fix the number.
