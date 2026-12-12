# Kolbot-SoloPlay Sorceress and Necromancer builds (register P005)

> status: research note, card `spbuilds` (TASK-2002), 2026-12-12. Idea source only: SoloPlay is GPL-3.0 and nothing here is copied; every statement is a paraphrase with a file pointer. Rules: `docs/process/prior-art-sweep.md`.

Tags: V = read in the cloned source this session (shallow clone of blizzhackers/kolbot-SoloPlay at commit `cf741fd`, the same commit as the other P010 reads, studied outside this repo). U = not read or inferred. No S rows. The card names `libs/SoloPlay/...` paths; at this commit the tree has no `libs/` level, so the files are `BuildFiles/<class>/`, `Config/<Class>.js`, `Core/ClassAttackOverrides/<Class>Attacks.js`, `Core/AutoBuild.js` (the card's `Functions/...` names no longer exist). Lines are by file and symbol, not line number, because I read the files in pieces (a line pointer would be a guess). D2R facts: none used; the files branch on `me.classic` / `me.expansion` and I note which side is read. Our target is 1.14d LoD (expansion).

## 1. How the stages work (V: `BuildFiles/sorceress/sorceress.js`, `necromancer/necromancer.js`, `Core/Quest.js` characterRespec, `Core/Globals.js` finalRespec)

- Stages are Start, then (Sorceress only) Stepping, then Leveling, then the chosen final build. A `CharInfo` object per class holds `respecOne` (26 for both), `respecTwo` (Sorceress 63 expansion / 60 classic; Necromancer 0 = unused) and a `levelCap` table per difficulty and softcore/hardcore.
- Respec is the free Akara quest respec, done in town once per game mode and only when the Den of Evil is complete (Quest.js `characterRespec` bails with "den is incomplete" otherwise). The final respec fires at the exact clvl the final build says (`finalRespec`), and the bot refuses a final respec below 60.
- Level caps (V, expansion): Sorceress SC Normal 33, Nightmare 64; HC Normal 36, Nightmare 71. Necromancer SC Normal 33, Nightmare 70; HC Normal 36, Nightmare 71. Hell has no cap (100). The bot stops leveling a difficulty at the cap and moves on.

## 2. Sorceress

### Point order and stats, clvl 1 to 25 (Start build; V `sorceress.StartBuild.js`)
- Skill order (comments give the clvl): Charged Bolt to 3 (clvl 4), Ice Bolt 1 (5), Frozen Armor 1 (6), Telekinesis 1 (7), Frost Nova 1 (8), then Static Field and Ice Blast as "optional" entries, Static Field to 4 (10), Nova to 7 (17), Teleport 1 (18), Static Field to 6 (20), Ice Blast 1 (22), Glacial Spike 1, Ice Blast to 4 (23). Blizzard and Cold Mastery are listed but noted as never reached before the respec. The file header says "Blova", the skill tab is Lightning: Start is a Charged Bolt, Nova, Static Field leveler.
- Stats (V): Energy to 40, Vitality 15, Energy 45, Vitality 20, Energy 50, Strength 15, Vitality 25, Energy 60, Vitality 40, Strength 35, then all Vitality. So early Sorceress puts about a third of her points in Energy (mana pool), not Dexterity.

### Attack slot per level band (V: AutoBuildTemplate keys in Start; keys are clvl)
- clvl 1: left-click normal attack, Fire Bolt as the right skill. Belt all health potions (4 columns). Buffer: 4 HP, 10 MP potions.
- clvl 2: Charged Bolt primary; secondary is Ice Blast once it is learned, else Ice Bolt, else Fire Bolt or plain attack. Belt two HP columns, two MP columns. Town trip below 35 percent HP (0, i.e. never, on hardcore).
- clvl 12: Nova is the main skill with Charged Bolt as the alternate, Frost Nova and Ice Blast on the extra slots; dodge when HP is at or below 50 percent; dodge range 7, or 15 once Blizzard is learned.
- clvl 24: if Blizzard is hard-pointed, Blizzard main with Nova and Charged Bolt behind it.
- Config/Sorceress.js (V): Dodge turns on from `respecOne` (26); `DodgeHP` 90 on hardcore else 75 (the clvl 12 template overrides to 50); `DodgeRange` 15; `TeleStomp` off.
- Attack code (V, `Core/ClassAttackOverrides/SorceressAttacks.js`): the override ranks its skills by estimated damage per mana, uses Static Field when a mob is within its range and not resistant, uses Frost Nova to chill and to kill Fallen, and uses Telekinesis for chests and doors. A comment says Ice Blast 4 plus one Ice Bolt point does about 70 percent of Nova 7 damage for about a third of the mana (their skills.txt reading; I did not re-check).

### Respecs and what they respec into (V)
- Respec 1 at clvl 26: Stepping build, a Blizzard build. Points at respec 27 (expansion): Warmth 1, Frozen Armor 1, Static Field 1, Teleport 4, Blizzard 1, then Ice Blast 15, then Blizzard to 20, Chain Lightning, Lightning Mastery, Lightning 5 and so on. Stats: Energy 69, Strength 48, Vitality 165, Strength 61, Vitality 200, Strength 100, Vitality 252, then a "block" Dexterity and all Vitality. Attack: Blizzard main, Ice Blast secondary, Static Field or Lightning on the third slot, Cold-immune mobs skipped. Belt 2 HP 2 MP; HP buffer 2 (5 in Normal), MP buffer 2 to 5. (The classic branch differs and was not used for conclusions.)
- Respec 2 at clvl 63 (expansion): Leveling build, a "Blizzballer": 70 points: Warmth, Frozen Armor, Static Field, Teleport 1, Meteor 1, Fire Mastery, Cold Mastery, Lightning Mastery, Nova 1, Frozen Orb 1, Fire Ball 20, Blizzard 20, Nova 5, Ice Blast 15, then Meteor, Ice Blast, Cold Mastery. Stats Energy 50, Strength 48, Vitality 165 / 61 / 200 / Strength 127 / Vitality 252 / all Vitality. Attack: Blizzard and Ice Blast, Meteor and Fire Ball as the fire pair, Nova and Static on the extra slots; skip fire- and cold-immune mobs (the fire mastery plan).
- Respec 3 (final) at clvl 75 or later, after Diablo is dead and the item set of the chosen final build is in hand (V gating in each final file: clvl >= 75 and `me.diablo`, plus item checks such as Infinity on a Lightning final). Final files exist for Blizzballer, Lightning, Cold, Blova, Meteorb and Ensorb. I read only the headers and respec gates of these; their point and stat tables were not read (U for numbers).

### Merc (V)
- All Sorceress builds ask for a Holy Freeze merc (Act 2 Nightmare-or-lower hire via the shared `MercData` table; the table was not opened). Config/Sorceress.js loads rune-word files for the merc (Infinity if ladder, Insight, Fortitude, Treachery); those are gear-stage details.

### Potions carried (V)
- Belt 4 HP columns at clvl 1, 2 HP + 2 MP from clvl 2 on; HPBuffer 4 and MPBuffer 8 to 10 early, dropping to 2 later as the belt fills. I did not find a Rejuvenation rule for the Sorceress in these files (U; the Necromancer file has one).

## 3. Necromancer

### Point order and stats, clvl 1 to 25 (Start build; V `necromancer.StartBuild.js`)
- Skill order: Teeth 4 (clvl 4), Amplify Damage 1 (5), Clay Golem 1 (6), Bone Armor 1 (7), Weaken 1 (8), Dim Vision 1 (9), Teeth 7 (11), Golem Mastery 1 (12), Iron Maiden 1 (13), Corpse Explosion 1 (14), Bone Wall 3 (17), Bone Spear 6 (23), Decrepify 1 (24), then Bone Spear to 20 until the respec. It is a Bonemancer start.
- Stats: Strength 20, Energy 45, Vitality 70, Strength 35, Energy 85, then all Vitality. (A lot of Energy, then Vitality.)

### Attack slot per level band (V: templates keyed by clvl)
- clvl 1: no skill set (plain attack), belt 4 HP columns, Clay Golem, HP buffer 6 and MP buffer 8, town below 35 percent HP.
- clvl 2: Teeth as the main and alternate skill; belt 2 HP 2 MP; Rejuvenation buffer 6.
- clvl 18: Corpse Explosion on (explode corpses with it), Teeth; once Bone Spear has a hard point, Bone Spear becomes main with Teeth as the low-mana fallback.
- Attack code (V, `NecromancerAttacks.js`): curses are cast per target (Amplify Damage, Decrepify; Decrepify gated to the Poison build); Bone Prison is used on some targets if mana allows twice its cost; corpse explosion is tried before committing to an attack when the character has no summons; Teeth is the mana-short fallback, Poison Dagger the next one.
- Config/Necromancer.js (V): Clay Golem when learned; `Revives` is 0 after clvl 10 except for the Summon build; `IronGolemChicken` 30 (leave game when the iron golem is hurt, for Iron Golem builds).

### Respecs (V)
- Respec 1 at clvl 26 (the only mid-game one; `respecTwo` is 0): into the Leveling build ("explosionmancer", Bone Spear). 29 points: Decrepify 1, Summon Resist 1, Bone Prison 1, Attract 1, Bone Spear 9, Bone Prison 3, then Bone Spear 20, Bone Spirit, Bone Prison 20, Corpse Explosion 20, Bone Wall, Teeth. Stats (expansion): Strength 48, Energy 50, Vitality 100, Strength 61, Vitality 165, Vitality 252, Strength 156, then all Vitality.
- Attack after respec: Bone Spear main, Teeth fallback, Corpse Explosion on, Clay Golem, belt 2 HP 2 MP, HP buffer 2 (expansion), MP buffer 6 under clvl 80.
- Final respec at clvl 75 or later after Diablo with the item gate (Bone, Summon and Poison build files all test an Enigma armor). Final builds: Bone, Summon, Poison, Griefmancer (Griefmancer has a different gate and is Phase Blade based). Final point tables were not read.

### Merc (V)
- Necromancer wants a Might merc (an Act 2 mercenary) for Start, Leveling, Bone and Summon; Griefmancer asks for Blessed Aim, Poison for Holy Freeze.

## 4. First Andariel fight (V: `Scripts/andariel.js`, `Tools/SoloIndex.js`)
- The script refuses to start Andariel below clvl 12 (prints "too early") and SoloIndex skips the `andariel` entry below clvl 11. So the earliest fight is clvl 11 to 12 for any class. Typical clvl is not stated anywhere I read (U).
- If poison resistance is below 75 the bot first does town chores for an antidote (and a thawing potion if cold resistance is below 75) and portals back (V, andariel.js).
- Kit at the fight: Sorceress at clvl 12 to 24 uses the Nova/Charged Bolt/Ice Blast template (section 2); Necromancer at clvl 11 to 17 uses Teeth plus curses and Clay Golem (clvl 18 is when Bone Spear and Corpse Explosion turn on). Merc: the Act 2 merc is hired before this in the normal order; the exact trigger was not read (U). The script sets merc watch off just before `killTarget` (V, andariel.js), so the merc is not healed or revived by the bot during the fight; on the quest-bug path (Nightmare or Hell, Andariel not yet killed that difficulty) it also disables town checks, merc use and the chicken after the kill.
- Boss skip rules: later in Nightmare a clvl-high Sorceress who can reach Anya skips Andariel for better xp (V).

## 5. Answers to the card's questions
| Question | Answer | Tag |
|---|---|---|
| Point order | Sections 2 and 3; per-clvl comments exist only for Start builds | V |
| Stat targets | Section 2 and 3 tables | V |
| Attack slot per band | Templates keyed by clvl 1, 2, 12, 24 (Sorc), 1, 2, 18 (Necro) | V |
| First Andariel clvl and kit | clvl 12 floor in script, 11 in index; kit by band above | V (floor), U (typical) |
| Merc | Sorc Holy Freeze, Necro Might (Poison: Holy Freeze, Griefmancer: Blessed Aim) | V |
| Potions carried | Belt columns and buffers above; Rejuvenation rule found only for Necro | V / U |
| Respec level and target | 26 into Stepping/Leveling; Sorc again at 63; final at 75 plus Diablo plus items | V |

## 6. What was not read
- Point and stat tables of the ten final builds (only headers, merc and respec gates). `Core/AutoBuild.js` mechanics (stat allocation order logic) and the `MercData` table. The Config files were grepped (not read end to end). Rune word and gear files (`BuildFiles/Runewords`, NTIP tiers) belong to P006. Classic-branch numbers were skipped. No issue or fix-commit history.

## 7. Proposed register row changes (the sweep card applies them)
- P005: read status becomes V for Sorceress and Necromancer Start, Stepping and Leveling builds, `CharInfo` tables, respec flow and class attack overrides at clone `cf741fd`; the final build tables for both classes stay S (headers only); Amazon, Druid, Barbarian, Assassin and Paladin keep their existing marks. Owner: this note.
- New sub rows: (a) `Core/AutoBuild.js` stat/skill allocation engine, High, unread; (b) `Modules/MercData` hire table, Medium, unread; (c) the ten final build files for Sorceress and Necromancer, Medium, headers only.
- P029 (bhdocs build pages): still S; compare their promised levels against these files.
