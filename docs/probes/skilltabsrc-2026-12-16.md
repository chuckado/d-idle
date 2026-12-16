# skilltabsrc: where the in-game skill tab titles come from (2026-12-16)

> status: research, docs only (card skilltabsrc, TASK-74675). Tags: V read from the real 1.14d tables on the worker host (read-only throwaway probe, not committed), U unverified. Classic 1.14d, no D2R facts used.

## Result in one paragraph
The string tables hold the tab titles as the two-line strings `StrSklTree6` to `StrSklTree34` (V). Nothing in the tables (charstats, skills, skilldesc) names them: no column holds a `StrSklTree` key and `Game.exe` holds no `StrSklTree` or `StrSklTab` key text (V, grep of the binary: 0 hits), so the page-to-key selection is code. What the tables do prove (V): the keys come in class blocks in the order Amazon, Paladin, Necromancer, Barbarian, Sorceress, Druid, Assassin, and inside every block the three titles are fixed by their wording. For the Paladin that leaves "Combat" (key 15) for page 1 by elimination, because pages 2 and 3 are "Offensive Auras" and "Defensive Auras" by their own `StrSkillTab` text and skills (V). Game.exe or d2d decomp would be needed only to prove the selection rule itself (J: not needed for the Paladin row if elimination is accepted).

## Facts read from the tables (V)
1. `charstats.txt` has `StrAllSkills`, `StrSkillTab1..3`, `StrClassOnly` per class. The values are item-property keys `StrSklTabItem1..21` (texts "+%d to X"), not titles. Paladin `StrSkillTab1` = `StrSklTabItem6`, text "+%d to Summoning Skills"; `StrSkillTab2` = Item5 "Offensive Auras", `StrSkillTab3` = Item4 "Defensive Auras".
2. Item key order is per class (Amazon 1-3, Paladin 4-6, Necromancer 7-9, Barbarian 10-12, Sorceress 13-15, Druid 16-18, Assassin 19-21), not page order.
3. `skilldesc.txt` has `SkillPage`, `SkillRow`, `SkillColumn`, `IconCel`, `str name/short/long/alt/mana` and no tab-title column. `skills.txt` has none either.
4. `StrSklTree1..5` are "Skill", "Choices", "Remaining", "Skills", "Spells" (panel label words, U for their placement). `StrSklTreea..c` are "Skill Tab 1..3" (placeholders, U). `StrSklTree6..34` are the titles, one or two lines each.
5. Other tab-like strings: `ModStre8*`/`ModStre9a,b` (" to Combat Skills" at 8m and 8r, " to Summoning Skills" at 8n and 8w) are item-mod suffixes, no class page by any table.

## Title strings by key (short evidence quotes)
| Keys | Lines | Class block (U: by order) |
|---|---|---|
| 6-7, 8-9, 10-11 | "Javelin"/"and Spear", "Passive"/"and Magic", "Bow and"/"Crossbow" | Amazon |
| 12-13, 14 (+13), 15 | "Defensive"/"Auras", "Offensive" (+ "Auras"), "Combat" | Paladin |
| 16, 17-18, 19 | "Summoning", "Poison"/"and Bone", "Curses" | Necromancer |
| 20, 21, 22 | "Warcries", "Combat", "Masteries" | Barbarian |
| 23, 24, 25 | "Cold", "Lightning", "Fire" | Sorceress |
| 26, 27-28, 29 | "Summoning", "Shape"/"Shifting", "Elemental" | Druid |
| 30, 31-32, 33-34 | "Traps", "Shadow"/"Disciplines", "Martial"/"Arts" | Assassin |

The block order equals the item-key order (Amazon, Paladin, Necromancer, Barbarian, Sorceress, Druid, Assassin), V as text order. "Auras" at key 13 is shared by both Paladin aura titles (U: Offensive reuses it; key 14 has no second line).

## Class and page to title
Page = skilldesc `SkillPage`; first skill read from the tables (V). "Table text" is `StrSkillTab[page-1]`.

| Class | Page | First skill | StrSkillTab text | Shown title (proposed) | Tag |
|---|---|---|---|---|---|
| Amazon | 1 | Magic Arrow | Bow and Crossbow | key 10-11 | V text, U selection |
| Amazon | 2 | Inner Sight | Passive and Magic | key 8-9 | same |
| Amazon | 3 | Jab | Javelin and Spear | key 6-7 | same |
| Sorceress | 1/2/3 | Fire Bolt / Charged Bolt / Ice Bolt | Fire / Lightning / Cold | key 25 / 24 / 23 | same |
| Necromancer | 1/2/3 | Amplify Damage / Teeth / Skeleton Mastery | Curses / Poison and Bone / Summoning | key 19 / 17-18 / 16 | same |
| Paladin | 1 | Sacrifice, Smite | "Summoning Skills" (Item6) | Combat, key 15 | V that 12-14 are taken by pages 2 and 3, U that the game selects 15 |
| Paladin | 2 | Might | Offensive Auras | key 14 (+13) | V text |
| Paladin | 3 | Prayer, Resist Fire | Defensive Auras | key 12-13 | V text |
| Barbarian | 1/2/3 | Bash / Sword Mastery / Howl | Combat / Masteries / Warcries | key 21 / 22 / 20 | V text |
| Druid | 1/2/3 | Raven / Wearwolf / Firestorm | Summoning / Shape Shifting / Elemental | key 26 / 27-28 / 29 | V text |
| Assassin | 1/2/3 | Fire Trauma / Claw Mastery / Tiger Strike | Traps / Shadow Disciplines / Martial Arts | key 30 / 31-32 / 33-34 | V text |

20 of 21 `StrSkillTab` texts match the page's first skill (V). The one exception is Paladin page 1: the Paladin item key 6 carries the Necromancer/Druid wording "Summoning Skills" (V), so the item-property text for Paladin Combat Skills is wrong in the tables; the tab title is a different string family and does not use it.

## What is proven and what is not
- V: titles exist as `StrSklTree6..34`; no table or binary key text selects them; Paladin has exactly one title left for page 1, "Combat" (key 15), once pages 2 and 3 are fixed by their own texts.
- U: the exact in-game wording (a trailing "Skills" or "Spells" from `StrSklTree4/5`, line breaks) and the selection rule. Per-class key order is not uniform: Amazon, Paladin, Necromancer list titles page 3, 2, 1 by ascending key; Barbarian lists page 3, 1, 2; Sorceress 3, 2, 1; Druid and Assassin 1, 2, 3. So no formula from page number gives a key; selection is code (game.exe or d2d decomp) or a per-class table. The Paladin "Combat Skills" the game shows is the owner's observation (brief), not read here.
- The tables settle the Paladin row only by elimination. A decomp of the skill-panel tab-title draw (Game.exe, class id and tab index to `StrSklTree` key) would prove the rule for all 21 pages; it belongs to the decomp lane.

## Consequence for skilltabnames
Reading `StrSklTree` by an explicit per-class page-to-key table (data, built from this doc) would show "Combat" for Paladin page 1 and drop the `tabWithheld` row. That table is U until the decomp or a screen check confirms it; no code is written here.

## Method
Throwaway probe on the worker host: `data.LoadInstall` over the MPQs (class, first skill per page, `StrSkillTab` text), the raw `charstats.txt` and `skilldesc.txt` headers from the MPQ, `strings.tsv` keys of an existing cache (`StrSklTree*`, `StrSklTabItem*`, `ModStre*`), and a binary grep of `Game.exe`. Probe code deleted, nothing game-derived committed beyond keys and short titles.
