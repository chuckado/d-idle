# spgear: Kolbot-SoloPlay gear scoring (register row P006), 2026-12-12

> status: research, docs only (card `spgear`, TASK-2003). Nothing here is a decision. Author: research agent (Claude).

Source: `blizzhackers/kolbot-SoloPlay` at `cf741fd` (shallow clone, read-only, outside this repo), GPL-3.0. IDEAS ONLY: every rule below is restated in my words; no code or comment text is copied. Paths are relative to the repo root (the repo has no `libs/SoloPlay/` prefix at this commit; the card's path `libs/SoloPlay/Functions/DynamicTiers.js` is `Core/DynamicTiers.js` here). Target: classic 1.14d; SoloPlay runs expansion first and has `me.classic` branches, those are noted. D2R-only facts: none used.

Tags: **V** read in the source at the cited file and line; **S** secondary/derived by me (method stated); **U** not verified or not read.

## 0. Owner rule check

The owner rule (memory `d2-gear-player-only`, 2026-11-10) says our bot never equips, swaps or buys gear; only the player does. SoloPlay is the opposite: its score drives an automatic equip loop. So the part usable for us is the SCORE as an advisor (upgrade advice text, TASK-213 style, and respec scoring), never the equip loop. Section 7 marks usable vs not usable. The card does not contradict the rule; it asks what is usable.

## 0.1 Files read

| file | lines | read |
|---|---|---|
| `Core/DynamicTiers.js` | 721 | V whole file |
| `Core/ItemOverrides.js` | about 1100 | V lines 95 to 400 (main equip), 600 to 700 (switch slot), 850 to 940 (merc); the rest S (grep) |
| `Core/CharmEquip.js` | 800 | V lines 8 to 35 and 405 to 445 and 675 to 705; rest S (grep of structure) |
| `Core/NTIPOverrides.js` | 807 | V lines 700 to 807 (tier-keyword parsing); S for 20 to 200 (grep) |
| `Config/Sorceress.js`, `Config/Paladin.js`, `Config/Barbarian.js` | | V the tier line blocks only |
| `BuildFiles/paladin/paladin.HammershockBuild.js` | | V lines 140 to 190 only (final-gear and merc tier lines) |
| `Core/Mercenary.js`, `Modules/MockMerc.js` | | not read (only referenced) |
| per-build final-gear `.nip` files | | do not exist at this commit: tier lines are JS strings inside Config and BuildFiles (V, `git ls-files`, no `*.nip`) |

## 1. Architecture: how a score becomes an equip decision

1. Tier lines are pickit-style strings with three parts split by `#`: a base filter, a stat filter, and a third part that holds `[tier] == <expression>` (or `secondarytier`, `charmtier`, `merctier`, `invoquantity`, `maxquantity`). V `Core/NTIPOverrides.js:771-780` compiles the expression to a function of the item. Example lines: `Config/Sorceress.js:57-77`.
2. Four independent tiers per item: main hand/armor `tier`, switch-slot `secondarytier`, `charmtier`, `merctier`. V `NTIPOverrides.js:130-142` (lookups return the highest matching line's value, or -1 if none, `:66-116`).
3. An item with several matching lines gets the highest value. V `NTIPOverrides.js:70-75`.
4. The numeric expression is usually the scorer (`tierscore(item)`, `mercscore(item)`, `charmscore(item)`), or a fixed big constant for hand-picked final gear (for example 100000 for a named runeword armor on the merc, 50000 plus `mercscore` for a lesser one). V `BuildFiles/paladin/paladin.HammershockBuild.js:142-190`. So "final gear" always outranks any computed score.
5. `NTIP.MAX_TIER = 100000` (V `NTIPOverrides.js:20`). In `tierscore`, an item whose computed score is between 1 and 50000 and that also matches the build's final-gear list gets MAX_TIER added, so wanted final gear beats everything generic. V `DynamicTiers.js:630-634`.
6. The equip loop (`Item.autoEquip`, V `ItemOverrides.js:190-380`): collect inventory/stash items with tier above 0 (unidentified items pass when tier is nonzero), sort by tier descending among items we can currently wear (levels, strength, dexterity, class), and for each item try each body slot it fits: equip when its tier is STRICTLY greater than the tier of what sits there. After each successful equip it re-scores and re-sorts. Ties never swap (V `:327`, `:318`).
7. A final guard in the equip primitive refuses to put a lower-tier item over a higher one even if called directly. V `ItemOverrides.js:381-391`.

## 2. Questions: per stat weights per class and merc

### 2.1 Main gear score (`tierscore`, V `DynamicTiers.js:356-640`)
Score = 1 (start) + general + resist + build (melee damage) + skills + chance-to-cast + charged-item score. Floor 1. Quest items and items with no body slot score -1.

Weights are one table built once per session (V `:215-343`). Notable values (the file's own numbers; per-point unless noted):
- Resist (single): fire 3, lightning 3, cold 1.5, poison 1 softcore; hardcore 5, 5, 3, 5. Max-resist stats 5, 5, 3, 3 (both modes). Percent damage reduction 2 (hc 5), percent magic reduction 3 (hc 6).
- Absorbs: percent absorb 1.5 (hc 3) for fire, lightning, magic; cold half of that. Flat absorbs about half.
- General: FHR 3, FRW 1, FBR 1, block 1, defense 0.05, life and mana 1 each, life regen 2, strength and vitality and energy 1, dexterity 1 (3 on Amazon), magic find 1, gold find 0.5.
- IAS 4 for non-casters, 0 for casters except Assassin (kept 4). FCR 5 for casters (2 for Assassin), 0.5 for others. Mana recovery 2.5 caster / 1 other.
- Melee-only damage terms: average weapon damage times 3, elemental damage 0.5 (halved again on rings and amulets), crushing blow 4, life leech 4, mana leech 2 (1 on Barbarian), deadly strike 1.5, open wounds 1, ignore target defense 50, repair-per-time 15, Sanctuary aura 25. For casters this whole block is halved if they also melee, or zero otherwise. V `:495-535`.
- Skills: +all skills 200, +class skills 175, +skill tab 125 (tab id from the build's tab; non-casters get weapons' skill score divided by 4); single wanted skill 40 per point, useful skill 35 per point; Spirit runeword on a non-caster is penalised 400. V `:537-563`.
- Cannot-be-frozen: 100 for non-casters, 25 for casters, only when the character has no source of it already and cannot teleport. V `:374-383`.
- Belt: slot count times 8, but a belt smaller than the current one gets -50 so the bot does not make a town trip for a worse belt. V `:385-393`.
- Sockets: 10 per socket on non-runeword items. Per-level life/mana: stat/2048 times char level times weight. V `:399-403`.
- Chance-to-cast skills: per-skill table (Frozen Orb 8, Decrepify and Life Tap and Bone Armor and Fade 10, Static Field 5, Nova 2, and so on) times level times type weight. Returns 0 on classic (chance to cast is not in classic per the file). V `:565-620`.
- Charged skills: only Teleport (2 per max charge, and only if the character cannot teleport), Enchant, Inner Sight, Slow Missiles (10 per level, conditional on build and class). V `:147-213`.

Per class: classes differ only through a few conditionals (caster flag from the build info, Assassin special cases, Amazon dexterity and replenish-quantity 50, Barbarian leech and two-hand rule); there is no separate weight table per class. The per-build part is `usefulStats` (added unweighted), `tabSkills`, `wantedSkills`, `usefulSkills` (V `:395-397`, `:537-563`). S: so "weights per class" is one table plus build metadata.

Barbarian two-hand rule: a strictly two-handed item scores 0 in the damage block unless the build is Whirlwind. V `:495-499`.

### 2.2 Mercenary score (`mercscore`, V `:27-140`)
A separate table. Notable: damage weights 3 each (min, max, secondary min/max), IAS 3.5, life leech 8, crushing blow 3, open wounds 3, FHR 3, life 2, strength and dexterity 1.5, resists 2 / 2 / 1.5 / 1 (fire, lightning, cold, poison), +all skills 60, magic and physical damage reduction 3 and 2. Auras dominate: Conviction, Meditation, Concentration, Holy Freeze on a merc weapon add 5000 plus 100 per level (Conviction and Treachery's Fade add 1000 per point), so a merc with an aura weapon is never replaced by a plain high-damage weapon. V `:56-67`. Damage inputs depend on the merc type: Act 2 (Desert Mercenary, one-hand min/max), Act 5 barbarian (one-hand unless it is a two-hand weapon, then secondary), Rogue and Act 3 (bow-style secondary stats). V `:101-122`. Chance-to-cast Amplify/Decrepify on a weapon scores only for non-caster players (V `:124-135`; S: the reason is that casters curse themselves). Merc score is 0-based plus 1.

### 2.3 Charm score (`charmscore`, V `:662-720`)
Skill-tab on a charm 300, class skills 175, all-skills 180; per-level life and mana, resist 3 / 5 / 2 / 1, FHR 2 (4 Barbarian), life 1.75, mana 1; non-casters also count damage (3 per point of min/max) and 0.5 per attack-rating point. Uniques are scored by known stats (Annihilus all-skills and experience, Gheed's gold and magic find, Torch class skills). A plain Grand Charm with no skill tab for this build scores -1 (not kept). Charms already assigned to the final-build list score 1000. V `:662-720`.

### 2.4 Switch-slot score (`secondaryscore`, V `:641-660`)
Skill weights times level for the precast skills of the final build (50 each), FCR 5, FHR 3, and the all-skills / class / tab weights.

## 3. Slot rules (sockets, runewords, never replace)

- Unsocketed bases that are the exact base and socket count of a planned runeword score -1 (main score only above level 10) so they are never worn while waiting for the runeword. V `DynamicTiers.js:362-368` and merc `:132-137`. A runeword item itself skips the socket bonus.
- Two-hand weapon vs one-hand plus shield (non-Barbarian): a two-hander is worn only if its tier is at least the SUM of the main-hand and off-hand tiers; likewise an item for the off-hand slot is rejected if the equipped weapon is two-handed and the candidate's tier is below that weapon's. V `ItemOverrides.js:327-345`, `:127-136`.
- Rings are scored per finger (score computed with the slot passed in, because resist caps depend on what the other finger gives); a post-pass swaps fingers if the higher score ended on the wrong hand. V `:279-290`, `:313-320`. Ties among rings: not specified (strictly greater only).
- Resist scoring is capped: a resist point counts only up to the cap (80 on Hell; in earlier difficulties 80 plus the next difficulty's penalty minus the current one, so the bot plans for the next difficulty), and computed against the character's resist with the replaced item's resist removed. V `DynamicTiers.js:416-470` (cap at `:428`). This is the most valuable idea for our advice text (section 7).
- "Never replace": Khalim's Will is never swapped out (V `ItemOverrides.js:304`, `:654`); a lower-tier item is never equipped over a higher one (V `:381-391`); a build's final-gear match sits above every generic score (V `DynamicTiers.js:630-634`).
- Unusable items (level, strength, dexterity or class too high) sort behind usable ones; they are kept in the stash only if they are wanted final gear or close (level needed within 5, strength and dexterity within 10; or a runeword whose requirements the final build reaches), and only if no better storage item exists, else only when the stash is under 65 percent used. V `ItemOverrides.js:150-185`.
- Switch weapon slot: the same strictly-greater rule with `secondarytier`. V `:650-670`.
- Merc slots: the same loop with `merctier`; an Insight runeword the merc cannot yet wear is kept. V `:850-935`.

## 4. Tie breaks

- Equip: strictly greater tier wins; equal tier never swaps. V `ItemOverrides.js:327`. Order of trying: higher tier first among wearable items. V `:206-218` sortEq.
- Several lines match one item: the highest line value. V `NTIPOverrides.js:70-75`.
- Charms: sort descending by charm tier; of equal tier, keep by arbitrary inventory coordinate comparison, which the source itself calls "super hacky". V `CharmEquip.js:690-701`. The number kept per charm type comes from the line's `invoquantity` (default 2). V `:419-421`.
- Rings of equal score: no tie rule beyond strictly greater (V as above).

## 5. How the score drives auto-equip beyond the main loop

- Pickit: an item is picked up only if some line has a tier above 0 (or the generic pickit wants it); while holding unidentified items they pass with a nonzero tier and are scored after identify. V `ItemOverrides.js:105-112`, `:201-203`. S: so the tier doubles as the loot filter.
- Charms: a separate pass (`CharmEquip`), per type small/large/grand, keep the top N by tier where N is the line's `invoquantity` for the build phase (leveling vs final), sell the rest; backups are compared when a final charm is short. V `CharmEquip.js:8-35`, `:405-445`; rest S. Not a no-op on classic: expansion only (`me.expansion` guard, V `ItemOverrides.js:1100`, grep `:149`).
- The tooltip text shows the tier numbers to a human. V `ItemOverrides.js:1027-1034` (grep).
- A debug command prints all four scores for an item. V `Threads/ToolsThread.js:371-377` (grep).

## 6. Weaknesses worth knowing before borrowing

- All weights are hand-tuned constants with no stated derivation; hardcore vs softcore differ only in resist and absorb rows. U whether the numbers hold up (not tested).
- The score is additive and item-local, except resist (which looks at the whole character) and cannot-be-frozen. There is no comparison of the whole equipped set and no breakpoint logic (its own `@todo` at `DynamicTiers.js:354`: breakpoint scoring).
- The first line of the file admits that stat checks are wasteful (checks stats that cannot exist on the quality). Irrelevant for us.
- Strictly-greater with no hysteresis: two nearly equal items can flap if scores move with character level (per-level stats use `me.charlvl`). S, my inference from `:399-403`.
- Charm tie-break by inventory position is arbitrary (V above).

## 7. Usable for us

| piece | for the bot to ACT | for ADVICE TEXT / upgrade advisor (TASK-213) | for respec scoring |
|---|---|---|---|
| per-stat weight idea, one table plus build metadata | no (violates player-only rule) | yes, as the sort key for "better than what you wear" with the numbers shown | partly: tab and wanted-skill weights map to our plan data |
| resist cap relative to character (replace-item resist removed, cap plus next difficulty penalty) | no | yes: advice "this ring adds 0 effective resist, you are capped" | yes: respec can ask whether a stat swing is worth it |
| two-hand vs one-hand-plus-shield sum rule | no | yes, as a comparison rule | no |
| final-gear constants above all computed scores | no | yes as "this build's named upgrades" list in plan data (build data, not Go) | no |
| merc score with aura weapon dominance | no (we do not buy merc gear) | yes for Act 2 merc advice | no |
| charm top-N per type | no | yes ("you carry a worse charm than ...") | no |
| runeword base protection (score -1 for an unsocketed planned base) | no | yes (warn before selling a planned base) | no |
| hand-tuned numbers | not to copy: they are SoloPlay's tuning, not ours | derive our own from our plan data and tests | same |

Build flexibility note (AGENTS.md): any of this ships as data per class and build, with an error for an unknown class; no skill ids in Go.

## 8. Not read, and open questions

- Not read: `Core/Mercenary.js`, `Modules/MockMerc.js`, the rest of `CharmEquip.js` (about 600 lines), `Item.canEquip` internals, `SoloWants.js`, cubing/runeword configs, the other five classes' tier blocks and almost all `BuildFiles`. Each of the 7 `Config/*.js` has 3 to 7 tier lines; only Sorceress, Paladin and Barbarian were read.
- Not tested: whether the numbers produce sensible gear. U.
- Classic specifics seen: chance-to-cast scoring skipped (V `:567`), charm equip expansion only (S), staff and shield lines for classic in `Config/Sorceress.js:60-63` (V).
- Question for the sweep: the card named `libs/SoloPlay/Functions` and `NTIPOverrides` plus `.nip` files; the real layout differs, so the P006 URL in the register is stale.

## 9. Proposed register row changes (sweep card applies them)

- P006: URL to `https://github.com/blizzhackers/kolbot-SoloPlay/blob/main/Core/DynamicTiers.js`; read status S (thin) to V for `DynamicTiers.js` and V for the tier lines of three Config files; keep as sub rows: `ItemOverrides.js` auto-equip (V partial, owner none), `CharmEquip.js` (V partial lines 8-35, 405-445, 675-705, rest S), `Mercenary.js`/`MockMerc.js` (N), other classes' Config tier lines (N), BuildFiles final-gear lines (S, one file).
- New sub row: `Core/NTIPOverrides.js` tier-keyword compiler (V lines 700-807, S rest), relevance Medium.
- Owner for the remaining sub rows: a card "spgear2" (merc and charm and other classes) if the upgrade advisor needs them.
