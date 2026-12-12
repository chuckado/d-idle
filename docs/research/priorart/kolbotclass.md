# kolbot per-class attack files: Necromancer, Barbarian, Druid, Amazon, Assassin (register P001)

> status: research note, card `kolbotclass` (TASK-2005), 2026-12-12. Idea source only: kolbot (blizzhackers/kolbot, branch `restructure`) has no detected licence, so it is all rights reserved; nothing is copied, every line below is a paraphrase with a file and line pointer. Rules: `docs/process/prior-art-sweep.md`.

Tags: V = read in the local clone this session (clone of blizzhackers/kolbot, branch `restructure`, commit `f74106d`; paths below are under `d2bs/kolbot/libs/`). S = snippet or secondary. U = not read or inferred. D2R: the engine targets D1.14d and D2R both; no D2R-only fact is used here, and I note where a mechanic is data-driven rather than game-verified. Whether any rule matches real 1.14d behaviour is not checked here (U): this note says what the bot does, not what the game does.

## 0. Shared frame (V: `core/Attacks/*.js` doAttack/doCast; `core/Attack.js` 2338, 2693, 2477)

Every class file implements the same skeleton, so the "timed and untimed skill pair" answer is one structure with class twists:
- Config holds seven attack slots (V, `config/<Class>.js` 559-565): 0 pre-attack skill, 1 main skill for bosses, 2 its untimed partner, 3 main skill for ordinary monsters, 4 its untimed partner, 5 fallback if the monster is immune to the timed main, 6 fallback if immune to the untimed main. "Special" monsters (champions, uniques, minions of a unique) or players use the boss pair (index 1); the rest use index 3.
- Timed means the skill has a casting delay or cooldown (Skill.isTimed; for example Lightning Fury, Poison Nova). The file casts the timed skill when the player is not in skill delay, and the untimed skill otherwise or in addition. If neither slot yields a valid skill the result is "cannot attack".
- Immune fallback (V, Necromancer 209-229, Druid 55-75, Assassin 80-104, Amazon 22-42): a slot is used only if the monster's resist for that skill's element is under the cap (`Attack.checkResist`, 100 by default) AND the target spot is valid for that skill; if not, the immune slot (5 or 6) replaces it, with the same two tests. A custom per-monster attack table can override the pair (`getCustomAttack`). The Barbarian file has no slots 5 and 6: it falls to the untimed partner of the pair instead (V, Barbarian 59-68).
- Resist check subtleties (V, `core/Attack.js` 2338-2410): Lower Resist on the player or Infinity or an aura of Conviction is credited as lowering the monster's resist (so "immune" monsters become attackable), and a config list `ImmunityException` can force an element to always count as ok. The static-field special case checks the target's HP percent against a config floor. Idea for us: a skill is "usable on this target" only after the resist number is adjusted for our own debuffs, not by a flat immune flag.
- Low-mana swap (V, same files): if the chosen skill costs more mana than the player has, a configured low-mana skill replaces it (timed and untimed separately), if the target is not resistant to it.
- Pre-attack (V, `core/Attack.js` 2693-2725): before the real attack, the slot 0 skill is cast once per target while the target is not already under the skill's state, with the cast made from range.
- Positioning (V, `core/Attack.js` 2477 and class files): to attack, the file closes to the skill's range (or backs into range) through `getIntoPosition`, which tries a fan of angles (0, +-15 ... up to 180 degrees) to find a reachable spot; for short-range skills (range under 4) it may walk the last stretch instead of teleporting (class files, "allow short-distance walking", under 10 units and no wall). Ranged skills need a clear line (the "Ranged" collision mask); whirlwind-type use a wall-only mask.
- Retreat and dodge step (V, `core/Attack.js` 365, 661, 910, 1208): the dodge is not in the class files. The clear loops call a deploy step when `Config.Dodge` is on and the player's HP percent is at or below `Config.DodgeHP`, moving to keep `Config.DodgeRange` from the target; the Assassin config comments warn not to dodge with short-range attacks (V, `config/Assassin.js` 620). Defaults in the sample config are dodge off, range 15, HP 100 (V, same lines).
- Merc-stomp fallback (V, class files): if the attack result is "cannot attack" (all skills blocked) and TeleStomp is on, the player teleports away, lets the hireling kill the immune target, and meanwhile attacks the nearest other monster; the loop gives the merc one town revive. Needs Teleport and a merc, so mostly a late-game idea; it is never reached by a character without Teleport (V, `core/Attack.js` 279).

## 1. Necromancer (V: `core/Attacks/Necromancer.js`, 579 lines, read in full)

- Curse order (V 168-207, canCurse 66-107): curses are cast only on "curseable" monsters, once per target (a state check skips a target that already carries it). Order: a per-monster custom curse first (by class id or name, optional spectype filter), else Curse[0] for special monsters, else Curse[1] for ordinary ones. So there are two curse slots, not a priority list. Each curse is skipped where it cannot work: Dim Vision on Oblivion Knights (V 75-79); Terror, Confuse and Attract only when the target is "scareable", which excludes special monsters (V 86-94). A curse needs a cast distance of at most 25 and a clear line, else the bot repositions first; a curse cast ends that attack call (the attack follows on the next call).
- Summons (V, setArmySize 27-37, raiseArmy 397-475): skeleton, mage and revive counts are configured; "max" resolves to the skill's own cap. After a successful attack call, when ActiveSummon is on, the army is topped up between attacks; otherwise it is raised in afterAttack (after the spot is clear) (V 289-293). Raising goes over corpses within 25 units in up to three passes, in the order skeleton, then mage, then revive, each waiting up to 200 ms for the minion count to rise. No explicit golem code here: golems are precast (not in this file, U).
- Corpse use (V, explodeCorpses 478-532, checkCorpse 561-577): the explosion radius is computed from the skill level (soft points plus 7, divided by 3). If the army is full (or not wanted) it explodes every corpse near the target in random order until the target dies; if the necro is a summoner it blows only two per call to keep corpses for resummoning. A corpse is usable if it has a corpse-select flag in monstats2, within 25 units with a clear line, and not in a frozen, shattered, revived, rest-in-peace or no-draw state. Revive additionally excludes special monsters, two base ids (312, 571) and, optionally, large unstackable bodies. Before committing to an attack, a non-summoner necro looks for corpses near the target and explodes first (V 312).
- Poison Nova (V, doCast 316-329): a separate timed branch: cast only when `PoisonNovaDelay` seconds (default 2) have passed since the last one, and the rest of the call waits out the delay. The Pure Summoner case just moves into range and waits 300 ms.
- Trap layout: not applicable (U beyond this file: no traps).
- Positioning: default branch moves into the timed skill's range; short-range skills (range under 4) first require a valid spot; the necro never teleport-stomps differently from the shared frame (V 250-283).
- Timed and untimed pair: the timed slot is Poison Nova or the main bolt skill; the untimed is its pair (V 209-243). The class file adds no per-class default pairing; sample config slots are all -1 (V, `config/Necromancer.js` 560-569). Real values live in SoloPlay build files (P005), not here.

## 2. Barbarian (V: `core/Attacks/Barbarian.js`, 303 lines, read in full; the first 200 lines were already V in barbsl)

- Curse/summon: none (V). Warcries are not in this file: `Config.UseWarcries` (V `config/Barbarian.js`, default true) is read by precast code (not read here, U); a source TODO says Howl is not implemented (V 22-25).
- Skill choice (V 59-82): boss or special pair first; if the main skill hits the immune test, the next slot of the pair is used. Low mana swaps to the low-mana skill. Double Throw with 3 or fewer throwing weapons in either hand falls to the second skill.
- Whirlwind (V 114-127): the only special branch: get within range using a wall mask only (so monsters in the way do not block), then call a whirlwind routine; the source notes it sometimes struggles to position because of monsters it could whirl through.
- Town trips mid-fight (V 38-46): a repair need or merc loss triggers a town visit, then the fight resumes if the target is still alive.
- Find Item (V findItem 185-268, checkCorpse 276-301): after a spot is cleared (`afterAttack`, range 20, 60 at Travincal) the bot walks to corpses within range of where it stood and casts Find Item on each, up to three passes; before doing so it clears monsters within 5 units, optionally switches to the second weapon slot, and picks up what falls. It skips normal-rank corpses (except the Council), water-watcher corpses, and corpses whose states are unusable. Whether Find Item gives value in our bot (item drop value against time) is U.
- Positioning and dodge: shared frame. Charge-cast skills (V 48-50): a configured charged skill is cast first against champions or bosses by spectype mask.

## 3. Druid (V: `core/Attacks/Druid.js`, 215 lines, read in full)

- Buff upkeep (V 29-36): before each attack the bot recasts Hurricane and Cyclone Armor if they have dropped (state check). Summons (raven, animal, spirit, vine) are configured in `config/Druid.js` 646-649 and cast by precast code (not read, U).
- Tornado (V 154-164): the one special timed skill: get in range, then cast at the target's position with a random x offset of about two tiles each cast to vary the path and stop it missing a moving target.
- Pair and immune fallback: the shared frame (V 55-91). Form (Wereform config) and other shapeshift handling are not in this file (U).
- No corpse, trap or curse logic.

## 4. Amazon (V: `core/Attacks/Amazon.js`, 279 lines, read in full)

- Debuffs on the target (V 94-118): Inner Sight when the target is at 3 to 13 units and not already marked; Slow Missiles when the target is 3 to 13 units away (or lightning enchanted at any closer distance) and not marked; against bosses and the Cow King it casts Inner Sight instead, because the source states act bosses are immune to Slow Missiles and it is not worth it on Hell Bovines. Both are guarded by the Config toggles (V `config/Amazon.js` 647-648).
- Lightning Fury (V 207-222, 270-274): a timed skill with `LightningFuryDelay` (default 10 s); cast when the delay has elapsed, else fall through to the untimed skill (the delay itself is waited out only if no untimed skill is set).
- Ammo (V 192-201): a bow or crossbow check; if the matching quiver is not equipped it visits town. Repairs are used mainly to restock arrows (V 174-175).
- Valkyrie, Decoy: the merc-stomp fallback casts Decoy when attacking the next monster fails (V 152-157); Valkyrie is a config flag (V 650); the cast itself is in precast code (U).
- One oddity (V 36 vs 25): the untimed validity check omits the class id argument that the timed check passes, so spot validity for untimed skills is checked more loosely. Do not copy.

## 5. Assassin (V: `core/Attacks/Assassin.js`, 298 lines, read in full)

- Trap layout (V, placeTraps 262-296, checkTraps 242-253): five traps in an X: the four diagonal tiles around the target plus its own tile (the loop keeps only offsets where the absolute x and y offsets are equal, which includes the centre). The sequence of skills is configured: default `Traps` is three of one skill and two of another, `BossTraps` is five of the same (V `config/Assassin.js` 647-648). Against Duriel, Mephisto, Diablo, Baal or another player the boss list is used (the source comment asks why not Andariel). The loop ends early if the target is dead.
- When to place traps (V checkTraps): none if traps are off; five if there are no traps alive or the target is more than 15 units from the last trap placement; else five minus the number still alive. Placement requires the target within trap range 20 and a clear line (else it repositions; it fails the attack if the target is on a wall tile) (V 63-69).
- Cloak of Shadows (V 50-58, 74-78): two modes: aggressive (move to 20 units from the target, cast) or defensive (cast only when already within 20 units); both only when not on cooldown or already active, because the source says it is useless pre-cast.
- Whirlwind appears as a timed branch in the Assassin file (V 181-190), which is copied from the Barbarian; not meaningful for the class (U).
- Shadow summon, Fade, Burst of Speed, Venom, Blade Shield: all config flags (V 650-656) applied in precast (U, not read).
- Dodge note: the Assassin config warns that close-range Poison Dagger or claw skills should not be combined with dodge (V 620).

## 6. Answers table

| Question | Where | Answer | Tag |
|---|---|---|---|
| Curse order | Necromancer 168-207 | custom per-monster, then boss slot, then other slot; one curse per target; ranges and scareable rule | V |
| Summons | Necromancer 397-475; Druid, Amazon, Assassin config | necro: skeleton, mage, revive over corpses; others are config flags cast in precast | V (necro), U (precast) |
| Corpse use | Necromancer 478-577; Barbarian 185-301 | explosion radius by skill level, summoner keeps corpses; Barbarian horks | V |
| Trap layout | Assassin 262-296 | five in an X; boss list for four named bosses and players | V |
| Positioning | core/Attack.js 2477 | angle fan around the target; walk the last stretch for melee | V |
| Immune fallback | each class file | slots 5 and 6, resist tested after own debuff credit | V |
| Retreat and dodge | core/Attack.js 365 etc. | HP percent threshold, deploy to a range | V |
| Timed and untimed pair | shared | slot 1-2 boss, 3-4 other; timed only if not in skill delay | V |

## 7. Ideas for our bot (not decisions; no code was reviewed for reuse)

- Resist usability test that credits own debuffs and has an exception list; a single `usable(skill, target)` function used by every class (their duplication of this block in each file is the cost to avoid).
- Timed versus untimed skill pair with a per-skill cooldown field in the combat profile, instead of class code (fits the build-data rule in AGENTS.md).
- Trap pattern and boss trap list as data in the class traits table; an X of five placed once per cluster, re-placed only when the target moves more than 15 units from the last pattern.
- Necromancer: corpse-explosion radius from skill level and "keep corpses while summons are missing" as two data-driven rules.

## 8. What was not read

Config slot values (all -1 in the sample config; the real values are in SoloPlay build files, P005). Precast for buffs, summons, warcries, Fade and the other shapeshift code. `core/Attack.js` clear loops beyond the dodge call sites, `deploy`, `findSafeSpot`, the whirlwind routine and `getIntoPosition` after its first lines. `libs/manualplay/config` copies. The `core/Skill.js` timing data. Paladin and Sorceress attack files (P001 earlier reads). Real 1.14d behaviour of any rule above (U).

## 9. Proposed register row changes (the sweep card applies them)

- P001: read status S becomes V for the Necromancer, Druid, Amazon, Assassin attack files in full, and Barbarian attack file in full (the earlier lines 1-200 note is superseded). Owner: this note. Remaining unread under P001: none among the five named files; the Paladin and Sorceress files stay as marked in the register.
- New rows: P001a precast and warcry/summon code (`core/Precast.js`, relevance High, N, question: summon and buff upkeep rules); P001b `core/Attack.js` clear loops, `deploy`, `getIntoPosition` (High, S). Both are named by this note and not read.
