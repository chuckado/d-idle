# clvl 31 to 45 continuation: SME answers for 7 classes (2026-12-10)

> status: advice from the d2-sme role for `docs/research/past-clvl30-continuation-2026-12-10.md` and `docs/process/levelplan-all-classes-program-2026-12-10.md` (Nightmare/Hell rows). Docs only, nothing run. Classic 1.14d, offline, softcore. Tags: S = standard knowledge (veteran experience plus the cited sme KB, not re-fetched this turn), U = unsure, needs a source or a live check. Sources inside the repo: `docs/sme/mechanics-progression.md` (XP formula, area levels, penalties; V there), `docs/sme/mercenary.md`, `docs/sme/class-*.md` (not re-read here).

## 0. The short verdict

- At clvl 30 a Normal hero is in Act 3 to 5. Do not "farm" Normal to reach 45. The sensible path is: finish Normal (Act 3 to Baal) while it still gives full XP, then start Nightmare at clvl 38 to 42 and level in Nightmare Act 1 to 2 up to 45 and beyond (S; the KB records "reach 40 to 45 on Normal before Nightmare", mechanics-progression 7).
- XP needed: clvl 30 to 45 is 24.36 M XP (4,663,553 to 29,027,522, KB section 4). By band: 31 to 35 = 4.97 M, 36 to 40 = 7.64 M, 41 to 45 = 11.76 M (C from the table). From clvl 25, a monster above you gives XP x clvl/mlvl, a monster 6+ below you gives 80.9% falling to 5.08% beyond -9 (KB 2.2). So the working rule: kill things whose mlvl is within -5 to +4 of clvl.
- The bot's wall is not XP. It is Nightmare's -40 resist penalty and +3 monster skill levels (KB section 6). Gate on resists and life, not on clvl alone.
- Gap in docs/sme: no per-area immunity table for Normal/Nightmare, no Nightmare act-by-act danger list per class, no merc table by difficulty with levels. Queue research (section 6).

## 1. Where to go, by difficulty (S unless marked)

Area levels from the KB (V, diablowiki Alvl table): Normal A3 21 to 24, A4 26 to 28, A5 24 to 29; Nightmare A1 36 to 40, A2 43 to 48, A3 49 to 54, A4 56 to 58, A5 58 to 62.

- Normal Act 3 (alvl 21 to 24): at clvl 31 the monsters are 7+ levels under you; XP is already thin. Finish the quest line (Travincal, Mephisto) and leave. Do not farm Lower Kurast or Travincal in Normal (U on exact decay but the table says 100% only within -5).
- Normal Act 4 (Plains, City of the Damned, River of Flame, Chaos Sanctuary; alvl 26 to 28): the clvl 31 to 34 band. Plains and CotD are fine. River/Chaos at clvl 31 to 35 is a gate question (Diablo has a lot of fire/lightning hits; Chaos has Oblivion Knights with Lower Resist/Mana Burn via skills, S). A modest hero with 0 to 30 resists clears Normal Diablo at 33 to 40 by standard play (S); if the bot's gate fails, lengthen the Act 5 stay below instead of grinding Act 4.
- Normal Act 5 (Bloody Foothills to Worldstone Keep, alvl 24 to 29 on Normal): the clvl 34 to 40 band. Ancients need clvl 20 minimum on Normal (KB 6, S), so fine. Siege/Anya/Nihlathak/Ancients/Baal give most of the XP in this band. Normal Baal is a big bar jump (Normal Baal mlvl about 60 per the KB's 1.09 table, U for 1.14d; the XP per kill is high but not checked).
- Normal "farm runs": Pindleskin (Nihlathak's temple door) is the human default for XP plus drops from Normal Act 5 at 35 to 45, Andariel/Countess/Pit for early runes. For d.idle gates they are not allowed to be needed (section 5). As XP they are a small convenience, not the plan (U on Pindleskin's Normal mlvl; check monstats).
- Nightmare Act 1 (alvl 36 to 40; Blood Moor 36, Cold Plains 36, Stony Field 37, Dark Wood 38, Black Marsh 38, Tamoe 39, Cave 2 37, Pit 39/40): the clvl 38 to 44 band. Monster level is 36 to 40, which equals clvl; 100% XP and the XP per kill is Nightmare-scaled, so this is faster than Normal Act 5 from about clvl 38. Skip Den of Evil rerun except for the Nightmare quest reward (KB 6: recommended).
- Nightmare Act 2 (alvl 43 to 48): clvl 42 to 47 band. Halls of the Dead, Far Oasis, Lost City, Valley of Snakes, Canyon of the Magi are the efficient spots; Maggot Lair/Tombs at alvl 44 to 48 (S).
- Nightmare Act 3 (alvl 49 to 54): not before clvl 45 or a passed resist gate (flayers, spiders and Council all hit elementally; poison is the usual killer, S).
- Not in this range: Chaos Sanctuary at 35 (Normal or Nightmare), Nightmare Act 4/5, Hell anything.

## 2. Immunities and class skills (all U unless noted; no per-area table in docs/sme)

General facts (S): Normal has almost no 100% immunities (some 25 to 75% resists only); Nightmare adds a minority of immunes per element; Hell is where immunities are common (KB 6 says "more immunities" in NM/Hell). The rule: the bot needs a second damage type or must skip immune packs, and must never stand still against an immune champion.

| Class | Main damage | Fails against | Safe answer |
|---|---|---|---|
| Paladin (Blessed Hammer, Concentration) | magic | very few monsters are magic immune; in 31 to 45 none matter (S) | Hammerdin is the least immunity-limited build; its problem is mana and the Blessed Hammer cap (one new point per level above clvl 18, see past-clvl30 section 3) |
| Sorceress (Blizzard, cold) | cold | cold immunes (Nightmare Act 5 frost mobs are mostly Hell, a few Nightmare Act 3 and 4 packs, U) | Static Field 1 (free) works on non-boss immunes; skip the pack; a second element is not needed before 45 |
| Sorceress (Fire Ball) | fire | fire immunes (Nightmare Act 3 and 4, U) | same; Fire Mastery after Fire Ball |
| Barbarian (Whirlwind, Frenzy, physical) | physical | physical immunes are rare before Hell (S), but exist in Nightmare Act 2 and 3 (U) | skip immune packs; kit weapons with elemental damage are fixed gear, not a gate |
| Amazon (Lightning Fury, Strafe) | lightning / physical | lightning immunes (Nightmare Act 3 and 5, U) | switch to the physical kit skill (Jab or Strafe, build data) or skip |
| Assassin (Lightning Sentry, Fire Blast, Martial Arts) | lightning / fire / physical | the one-element trap | Martial Arts or Fire Blast fall-back; Shadow Warrior; trap builds are weakest in this band |
| Necromancer (Bone Spear, Poison Nova) | magic / poison | poison immunes are many in Nightmare Act 2 to 3 (U); Bone Spear is not blocked by physical immunity | Bone Spear/Teeth are the immune-proof answer; Poison Nova alone stalls |
| Druid (Fire Claws/Fissure, Hurricane) | fire / cold / physical | fire immune packs | Raven, Grizzly and the Tornado physical share the load; Summoned Grizzly (clvl 30) is the second damage type |

The bot's rule (recommendation): a pack is "immune" when the main skill does 0 damage for N hits (the log line "damage=0 skill=X" or the monster resist read from memory, which is V in `docs/d2-1.14d-memory.md`, not re-read). Then switch skill or leave the pack. A hero with only one working element must not be sent to Nightmare Act 3 (S).

## 3. Resist floors (S from KB 6 and 7)

Displayed resist = gear total minus the penalty: Normal 0, Nightmare -40, Hell -100; cap 75; poison included; magic not penalised (V A5/B3 in the KB). Scroll of Resistance (Anya, Normal Act 5 quest "Prison of Ice") gives +10 to the four resists in that difficulty (KB 7), do take it.

Gates for the bot (recommendations; all U numerically, S in direction):

| Difficulty and band | Fire/Cold/Lightning, displayed | Poison, displayed | Life (clvl 31 to 45) |
|---|---|---|---|
| Normal Act 4/5 | none required; raw 0 to 30 is normal | none | caster 9 x clvl, melee 12 x clvl |
| Nightmare Act 1 (clvl 38 to 44) | at least -10 each (raw 30); better 0 | at least -40 (no poison gear) | 10 x clvl caster, 13 x clvl melee |
| Nightmare Act 2 (42 to 47) | at least 0 each (raw 40) | at least -20 | same |
| Nightmare Act 3 (45+) | at least +20 each (raw 60), lightning the lowest | at least 0 | same plus belt of 4 columns of mana/heal |

Any gate that cannot be met from the fixed kit (no drops, section 5) fails closed: the hero stays in the previous band rather than walking in with a negative resist. Verify live by reading the resist stats from memory, not the character screen guess (the stat read for displayed resists is already used by the bot, the log line to look for is the potion-belt and resist snapshot in the soak summary, U on exact name).

Mercenary: a Normal Act 2 merc dies in Nightmare; hire again at NM entry (S, KB mercenary doc not re-read). Normal Act 2: offensive Might merc or defensive Prayer; Nightmare: Holy Freeze (offensive) or Defiance (defensive). Require the merc alive and level at least clvl minus 6 before entering Nightmare; otherwise rehire. Merc XP loss: its level lags the player's.

## 4. The ladder rows (clvl bands)

| Band | Difficulty and place | XP source | Entry gates (all must hold) | Stop / leave rule |
|---|---|---|---|---|
| 31 to 35 | Normal Act 4: Plains, City of the Damned, then River of Flame and Diablo when the gate passes; Normal Act 5 start (Foothills, Highlands, Arreat) | quest bosses, packs at alvl 26 to 29 | life at least caster 9 x clvl or melee 12 x clvl; potions in belt, merc alive; mana above 60% before a boss | no band exit above clvl 35; on a death, town and retry once, then drop one zone back (S) |
| 36 to 40 | Normal Act 5 to Baal (Ancients, Nihlathak, Worldstone Keep, Throne, Baal) | quest bosses, Baal | the 31 to 35 gates, plus a resist scroll taken | start Nightmare at clvl 38 to 42 after Baal is dead; not before (S) |
| 41 to 45 | Nightmare Act 1 (Blood Moor to Pit, Cave 2, Countess) then Act 2 from clvl 43 | packs at alvl 36 to 48 at near-100% XP | the Nightmare Act 1/2 rows in section 3, merc rehired, belt full, life per section 3 | leave to Normal Act 5 on two deaths in one trip; do not enter Nightmare Act 3 below clvl 45 or a failed gate |

These rows are S for the clvl and area choices, U for the life numbers (class and gear dependent; calibrate from the first soak and record the life of a clvl 35 and 40 hero per class).

## 5. Skill points past 30 and what not to do

Skill point cap: a skill takes one point per level above its required level (past-clvl30 section 3, D71); points arrive one per level from 31 to 45, so 15 more points. The first rule: finish the main synergy the plan names, then these (S unless U):

- Paladin: Blessed Hammer to the cap, Concentration, Vigor 1 to 5 (movement and stamina), Holy Shield 1 at clvl 30 requirement, then Concentration synergy fill. Charge stays out (blocked in capabilities).
- Sorceress (cold): Cold Mastery 1 first if not yet taken (it is the biggest single multiplier for Blizzard; clvl 24 requirement), then Ice Blast and Glacial Spike toward the Blizzard synergy, Frozen Armor 1, Teleport 1 (clvl 18; if the bot cannot drive it, leave it banked). Fire Ball: Fire Mastery after the Fire Ball cap, then Meteor.
- Barbarian: Mastery of the weapon skill, Natural Resistance (clvl 30, helps the Nightmare floor), Battle Orders 1 (clvl 30), Iron Skin; Whirlwind points follow the plan.
- Amazon: Valkyrie 1 to 5 (clvl 24), Critical Strike, Penetrate, Evade after the plan's synergy skills; Dodge and Avoid are a trap (they only help while standing).
- Assassin: Shadow Warrior/Master only if the build uses it; Fade (clvl 30) is the Nightmare survival skill (resist and damage reduction); Burst of Speed 1; do not maximise Venom before 45.
- Necromancer: Bone Spear and Bone Armor to the synergy, Skeleton Mastery and Skeleton Mage if the plan uses them, Amplify Damage or Iron Maiden 1 as the curse; Corpse Explosion 1 after Bone Spear; Revive (clvl 30) is optional.
- Druid: Summoned Grizzly (clvl 30), Heart of Wolverine or Oak Sage 1 for life, Cyclone Armor 1; Hurricane/Tornado synergy only if the build has it.
- Stat points: 5 per level. Strength and dexterity only to the gear's requirement (fixed kit), the rest into Vitality; energy never. For casters Vitality over Energy is the standard choice (S).

Do NOT (S):
- Make any gate depend on a drop (fixed kits per level; unkitted runs never gate, memory d2-gates-never-depend-on-drops). If a resist floor needs gear the kit does not have, the gate does not pass; it is not a farm target.
- Chaos Sanctuary at clvl 35, Nightmare Act 3 with a negative resist, and anything in Hell below clvl 60 (KB 7: Hell entry 70 to 80).
- Farm Normal beyond clvl 40 for XP; mlvl 24 to 29 gives under 50% from clvl 40 (KB 2.2). Rerun the Normal Baal only for the quest.
- Invent a quest or boss lock for skills (memory d2-no-skill-locks); keep game behaviour for points (cap per level).
- Skip the Nightmare merc rehire or the resist scroll.
- Run a Poison Nova or lightning-only hero in Nightmare Act 2 or 3 without a second skill.

## 6. Gaps to research (for the main agent)

1. A per-area immunity table for Normal and Nightmare Acts 1 to 3 (which monster types are fire/cold/lightning/poison/physical immune); U everywhere above.
2. Nightmare merc table by act with the aura and level (the KB covers the general rule).
3. Normal and Nightmare XP per kill for the key bosses (Normal Baal, Diablo, Nihlathak, NM Countess, NM Andariel) from MonStats exp and levels, to check section 4's bands against a calculated XP rate.
4. Life and resist numbers per class at clvl 35 and 40 from a fresh uncheated soak, to replace the U numbers in section 3.
5. Check: Static Field limits (S: 25% Normal, 33% Nightmare, 50% Hell of current life at 1.14d; not verified).
