# Barbarian 0.1.9 data: veteran SME review (held branches w-barb019, w-barb019b, w-barb019c)

Author: d2-sme agent (advice only, docs only). Classic 1.14d, offline. Tags: V = read in a repo file this run (named), S = standard veteran knowledge, EXP = veteran experience not looked up, U = unsure. Nothing here ran live. Read: barb-level-plan-proposal, barb-sololeveling-read, class-audit-barbarian, barbarian-0.1.9-card-spec, decomp80-barb-dual-wield, docs/sme/class-barbarian.md, and the branch data (farmband.json, build-barbarian_melee_normal30.json, data/gearTiers/barbarian.json, actgates.json). Gap in docs/sme: no Barbarian per-level damage table and no Andariel Normal damage table (queue research).

## Verdict

Sensible with four fixes: the route and the skill legality are fine; the weak spots are Double Swing being unusable on the kit the bot really holds at clvl 12 to 17, 12 points in Double Swing, Battle Orders delayed to 30, and an Andariel gate about one level thin.

## 1. Leveling route (V rows read from the branch, EXP judgement)

- Order B (caves 6-9, stony_field 7-10, black_marsh 9-11, dark_wood 9-12, tamoe 10-14, jail 13-16, catacombs 14-19) matches what a human Barbarian does: Cold Plains and Cave to clvl 6, Stony Field at 7 to 8 for Rakanishu and the Cairn waypoint, Blood Raven at 8 to 9, Black Marsh and Dark Wood at 9 to 12, Cellars and Catacombs from 13. Sensible (EXP).
- Where humans differ: Tristram (Cain) at clvl 11 to 13 and the Countess (Forgotten Tower) at 12 to 16 are the big Normal XP and rune sources for a melee class. The data has no Tristram band and starts forgotten_cellars at 16. Not wrong for a bot (the quest board owns quests), but Countess at 13 to 16 is the natural slot between jail and catacombs (EXP; U that the board already schedules it).
- Mana-free skills: Double Swing and Frenzy are nearly mana-free (V docs/sme/class-barbarian.md section 3: Double Swing free from about level 9, Frenzy 3 per sequence), Bash costs about 2 (U exact). A Barbarian has about 19 mana at clvl 10 and 29 at clvl 20 (V same file), so Bash runs dry; the fall-through to plain Attack is exactly what a human does. Do not buy mana potions; use belt columns for health (3 of 4) and antidotes for Andariel.
- Potions: 4 minor healing from the start, then light/regular; keep 3 columns of health from clvl 12, 6 in the kit is the floor (V gate row). Stamina potions help below clvl 18 (Barbarian stamina is small, S) but need Go (BA9); skipping Increased Stamina is right (S: a skill point for it is a poor trade).
- Merc: the Rogue only appears after Blood Raven (Kashya reward), so Blood Raven at clvl 7 to 8 is fought alone: 4+ healing potions, two weapons if possible, stand outside her arrow line and fight at the corpse pile (EXP). After the Rogue, keep her until the Act 2 Desert Mercenary (Prayer or Defiance in Normal, V docs/sme/class-barbarian.md section 5). Rogue vs none: take the free Rogue (S).

## 2. Frenzy at 24 and the kit (V decomp80, EXP)

- Rule is correct: Frenzy and Double Swing both need a melee item in each hand (V decomp80 Q3/Q4, game.exe run). A shield, one weapon or a two-hander gives a plain Attack.
- What a real clvl 20 to 24 Barbarian holds (EXP): two one-handers bought or found: Crystal, Broad, Long or War swords, War or Double Axes, Military Picks, Flails. Magic or rare is common by then; the fixed kit uses normal Double Axe x2 (T18) and Military Pick x2 (T24, T30), both one-handed (S, 2ax is Double Axe, not a great axe). Strength 43 and 49, dexterity 33 for mpi (S, EXP numbers): the build gives Str 45 at 18 and 60 at 24, Dex 35 (V table sums), so they are wearable. Whether mpi counts as an axe for Axe Mastery: I believe yes (EXP, U); check live with the character panel.
- Throwing / Double Throw: not an alternative. It needs a thrown weapon in both hands (V decomp80), quantities and restocking each trip, Throwing Mastery points; a Frenzy-first bot should not go there. Keep the single Double Throw point as the Frenzy prerequisite only (S).
- Giving up the shield costs about 25 percent block and some defense. At Normal Act 1 and 2 that is acceptable; humans do it from clvl 6 to 12 because Double Swing and Frenzy double the hits (EXP). Real cost is the potion rate; watch it in the first soak (verify: potions used per area in the ledger).
- Frenzy first point is mostly the unlock; the damage comes from the weapon and mastery. See rank 3 for the point budget.

## 3. Andariel gate: clvl 15 / 14 with merc (V actgates diff, V table sums)

- Life by table without gear: clvl 14 is 221, 15 is 243, 16 is 265, 18 is 309 (V computed from build-barbarian_melee_normal30.json at 4 life per Vit, 2 per clvl, base 55). The SME file wants life at least 260 for Andariel (V docs/sme/class-barbarian.md section 10, U). So clvl 15 is under 260 and 14 with merc is about 220: thin. Arena evidence (0 of 6 at 14, 2 of 8 at 18) came from a shield kit that could not cast, so it says nothing about the new kit (V actgates why text).
- Andariel Normal (EXP, U numbers): physical melee plus a poison hit and a poison nova; Barbarian phys damage is fine against her; the killer is poison plus a long fight. Resist is not the issue in Normal, minResist 0 is correct. Poison length is the danger: 3 antidotes in the kit is good (S), 4 is safer.
- Recommend: gate clvl 16 no merc / 15 with merc AND life at least 260 AND 6 health potions AND 3 antidotes AND two weapons equipped (so the main attack is not a plain swing). Defense: no number worth gating; at clvl 16 with a breast plate it is about 120 to 160 (U) and Andariel hits a Barbarian most of the time anyway; do not gate on AC. Verify live: log line of the gate decision, `life` from memory at the gate, antidote count, potions used in the fight.
- The G1 row for the Barbarian (w-barb019b) at 15/14 is fine as a first measured cell; if 8 of 10 fails, step to 16/15 before touching anything else (S: the gate rule moves one level at a time).

## 4. Illegal or silly in the data

- Illegal: nothing found. Reqlevels hold (Bash 1, Double Swing 6, Double Throw 12, Frenzy 24, Battle Orders 24 with Shout 6, Howl 1; V data/capabilities/capabilities.json). Frenzy 24 with Double Throw 14, Battle Orders 30, and 33 points by clvl 30 all legal (V card spec pre-check).
- Silly 1: Double Swing 12 points by clvl 24. Double Swing's per-level gain is attack rating and mana, not damage (V docs/sme/class-barbarian.md: +10+5*slvl% AR, free mana); the two hits come from the skill itself. Six or more points are wasted. The damage lever is weapon mastery (Axe Mastery 4 in the table; a human reaches 8 to 10 by 24). Move Double Swing points 4 to 12 into Axe Mastery (S principle, U exact split). The test pin `TestBarbarianMeleeSingerRoute` (Double Swing 6 at 11) can stay; the later 6 points are what to move.
- Silly 2: Battle Orders at 30. One point is about +35 percent life and mana (V sme file: 32+3*slvl) and lasts only 30 s, 7 mana per cast. It is the best single defensive point from 24 on, and Duriel (clvl 22 to 26) is the first fight it matters. Keep Battle Orders at 24, Frenzy at 25 (the shipped order), or take both at 24 and 25 and delay Frenzy 2. A one-point Frenzy is a small gain (S). Owner direction was "Frenzy from 24": say so if kept, but life matters more.
- Silly 3: Double Swing in main_attack from 12 while T10 (shield) is the kit until T18: Double Swing falls to plain Attack silently (V decomp80 Q5), and the bot counts it as Double Swing (V decomp80 B1). Tiers T18 and up are fixed in the branch; the clvl 12 to 17 window is not. Needs the dualWield rule to cover Double Swing (Go, BA4), or leave Bash until 18.
- Iron Skin: no point before 30 in the table. One point at 18 to 20 (+30 percent defense, V sme file) is cheap and a prerequisite of Natural Resistance; fine to add in the first extension rows (S). Do not buy more.
- Increased Stamina, Find Item: correctly absent (S). Find Item needs a corpse-targeting swap the bot cannot do (V capabilities). Increased Speed is not worth a point.
- Frenzy synergies: capabilities.json says none, the SME file says Taunt feeds Frenzy; real 1.14d synergy list not checked (U). Do not buy Taunt on that basis.
- Howl at 12 and Shout at 13: one point each, prerequisites only (V). Fine.

## 5. Ranked changes (S standard, U unsure)

1. (S) Add Double Swing to the two-weapon rule (dualWield), so it is not cast with a shield and the log does not count a plain swing as Double Swing; until then keep main_attack Bash until the kit has two weapons.
2. (S) Raise the Andariel row to 16 no merc / 15 merc, require life at least 260, 6 potions, 3 antidotes, two weapons equipped; keep it provisional until a fresh earned run.
3. (S principle, U split) Move Double Swing points 7 to 12 (clvl 12 to 24) into Axe Mastery; then recheck the lint pins.
4. (S) Battle Orders back to clvl 24, Frenzy 25 to 30. If the owner keeps Frenzy first, put Battle Orders at 25.
5. (EXP) A Countess slot at 13 to 16 and a Tristram slot at 11 to 13 if the board does not already run them; Rogue after Blood Raven stays.
6. (U) Iron Skin 1 point at clvl 18 to 20 once the table is extended past 30.
7. (S) Stamina potions below clvl 18 (needs Go, BA9); not a data change.
8. (U) Check live that mpi and 2ax get Axe Mastery (character panel, damage line).
9. (EXP) Take fewer clvl 12 to 17 risks: keep a shield kit with Bash until the second weapon is owned, rather than two cheap weapons earlier.
