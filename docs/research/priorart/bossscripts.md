# Kolbot and SoloPlay boss scripts (register P007)

> status: research note, card `bossscripts` (TASK-2004), 2026-12-12. Idea source only: kolbot (no licence, all rights reserved) and Kolbot-SoloPlay (GPL-3.0) are read-only references; nothing here is copied, every statement is a paraphrase with a file pointer. Rules: `docs/process/prior-art-sweep.md`.

Tags: V = file read in the local clone this session; S = snippet or secondary; U = not read or inferred. Clones (studied outside this repo): kolbot branch `restructure` at `f74106d` (`d2bs/kolbot/libs/scripts/`), Kolbot-SoloPlay at `cf741fd` (`Scripts/`; the card's `libs/SoloPlay/Scripts` path does not exist at this commit). Line numbers are per file and approximate to a few lines because I read each file whole; the statement is what is V. D2R: none of these scripts is D2R-specific; the only version branch is `me.classic` vs expansion, and I note it. Target is 1.14d expansion. Coordinates are map-space positions in Act areas (game data, not code).

## 0. How the two families are built (V)

- kolbot scripts are small `Runnable` objects with a `startArea` and optional `bossid`: go to a waypoint, `Precast.doPrecast(true)`, walk to the boss with `Pather.moveToExit`, kill through one generic call (`Attack.kill(id)` or `Attack.clear(range,0,name)`), pick up, done. The real fight logic (target order, kiting, potions, curses) lives in `Attack` and `ClassAttack[class]`, which these files do not contain (not read here; see register P010 parent reads). So "opener" and "back-off" below are mostly a property of that layer, not of the boss script.
- SoloPlay scripts are plain functions that start with `Town.doChores(false, {fullChores: true})` (heal, repair, buy, stash), then do quest and prep logic the generic kolbot ones lack (resistance top-ups, quest NPC turn-ins, act change). SoloPlay's `Attack.killTarget(name)` is its generic kill call.
- Neither family has per-boss mercenary or belt kit logic in the script itself; kit is decided by Config and the build (spbuilds note), and the boss script only tops up potions in town.

## 1. Andariel

kolbot `Andariel.js` (V, 51 lines):
- Route: Catacombs 2 waypoint, precast, walk exits to Catacombs 4 (error if it fails), then walk to a fixed point (22549, 9520) with an early-exit callback that stops when Andariel is already recorded dead (lines 25 to 35).
- Stand point and opener: ordinary classes call the generic `Attack.kill` from that point. A Sorceress in classic (`me.sorceress && me.classic`, a classic-only branch, not our 1.14d expansion) uses a custom loop: attack with the class routine up to 300 times, and when Andariel is within 10 tiles, step to one of two fixed x positions (22535 or 22560, y 9520), choosing the side opposite to the current x (lines 11 to 23). That is a kite between two points on one line.
- Leave line: none; after the kill it waits 2 s for minions to die, then picks up (line 40). No poison-resistance gate, no town trip.
- MFLeader: if configured, opens a portal and announces the kill id to a party (not relevant offline).

SoloPlay `andariel.js` (V, 108 lines):
- Preconditions: Normal already completed (quest Sisters to the Slaughter at "reward waiting") means skip straight to the act change (lines 13 to 17); Nightmare/Hell with the quest unfinished sets a `questBug` flag (line 20). Waypoint to Catacombs 2, precast, walk to level 4.
- Gate: below clvl 12 it prints "too early" and returns without fighting (lines 28 to 31; this is the clvl 12 floor the spbuilds note quotes).
- Kit: if poison resistance is under 75 it makes a town trip for an antidote potion (and a thawing potion if cold res is under 75), returns by portal, and precasts again (lines 33 to 38). 75 is the displayed-resistance threshold they use, which is the max-resist cap in expansion.
- Pack handling: pickup range is shrunk to 5 (or off under questBug) so the hero does not wander (lines 40 to 47). Without teleport it walks a five-point zigzag of fixed positions in the throne room (22572,9635 down to 22554,9566), at each point killing Dark Shaman group members first, and stops walking as soon as Andariel is within 15 tiles (lines 49 to 69). With teleport it jumps straight to a single point (22571, 9590) (line 56).
- Fight: merc watch is turned off for the kill (line 71), then the generic `Attack.killTarget`.
- Quest-bug trick: in Nightmare/Hell with the quest not rewarded, after the kill it disables town-check, merc, heal and potion thresholds, switches act and quits the game when it lands in Act 2 (lines 75 to 98). That is an exploit of the 1.1x quest-flag behaviour and does not apply to us (U for whether it still works in 1.14d).
- Escort and poison: no escort; the poison answer is the antidote trip. Nothing about Andariel's own poison cloud shape.

## 2. Blood Raven (SoloPlay only)

SoloPlay `bloodraven.js` (V, 90 lines); kolbot has no Blood Raven script in the cloned tree for this branch (the card names none either).
- Gate and flow: town chores first. If Nightmare, the quest state is "reward waiting", and Kashya hands it over, it returns (a reclaim path, lines 13 to 16).
- Precondition on the way: if the Stony Field waypoint is not known it fetches it, and below clvl 6 also kills Rakanishu first (lines 18 to 24). In the other branch, in Hell with teleport and clvl below 74 it grabs an experience shrine across four Act 1 outdoor areas, else walks Cold Plains and below clvl 5 clears the Cave or the level until clvl 5 (lines 25 to 39).
- Stand point: it moves to Burial Grounds and either to the preset monster spot of Blood Raven, or for a non-Normal Sorceress to within 20 tiles of it (line 45 to 47), then calls the generic kill by name.
- After the kill: on Normal, if the quest reward is outstanding and a town portal is possible, talk to Kashya and stop (lines 51 to 53); a caster Paladin without teleport also stops (line 54). Otherwise it clears the Mausoleum (and in Hell, under conditions on clvl and the right-hand weapon tier, the Crypt) for item farming (lines 58 to 87). The Mausoleum and Crypt clears are farming, not boss logic.
- Kit: no potion or resistance logic here beyond the town chores.

## 3. Countess

kolbot `Countess.js` (V, 42 lines): Black Marsh waypoint, precast, `moveToExit` through the five tower cellar levels in one call, then locates the end-room preset super chest and picks one of two fixed stand points from the chest's coordinates (room x times 5 plus x equal to 12565 or 12526; stands 12578,11043 or 12548,11083, lines 13 to 22), and clears radius 20 around, targeting the Countess by locale name. Optional chest opening after. No gate, no resistance check. (The chest-keyed layout choice is the useful idea: two room orientations.)

SoloPlay `countess.js` (V, 70 lines): a farming script ("runes and Terror keys"), with quest flag `forQuest` read from the Forgotten Tower quest (line 21). Below clvl 15 it clears each floor as it walks (a clear mask on every `moveToExit`, lines 29 to 33) and from clvl 15 it takes the whole chain in one call (line 35). It then stands at the super chest preset, kills the Countess by name, and when the quest is not complete it waits for the drop to settle: it listens for item-drop events and polls up to 5 s until no new item has appeared for a poll period (lines 40 to 62). A comment says a low-level scenic route past the hawk nests is a todo (line 23, U beyond that). Any failure is logged and swallowed, then it picks up (line 64 to 67).

## 4. Summoner

kolbot `Summoner.js` (V, 81 lines): waypoint to Arcane Sanctuary, precast, optional "Fire Eye" clear first via a portal (lines 14 to 21, only if configured, and only if not already killed), recover if it is standing in the Palace Cellar 3 by taking the sanctuary portal back (lines 23 to 28). If the Summoner is already recorded dead it returns. Stand point: the Journal preset object with an offset of (-3, -3) (line 35), then a plain clear of radius 15 around the Summoner. To leave it re-uses the red portal if it is already up, else interacts with the journal up to five times, polls for the portal for 2 s, cancels the dialog, and takes the Canyon of the Magi portal (lines 41 to 66). If it arrived by a Duriel chain it skips the waypoint town hop.

SoloPlay `summoner.js` (V, 166 lines):
- Teleport pad solver: if the hero cannot teleport and the path to the journal is blocked, it identifies which of four sanctuary layouts it is in from the journal's absolute x (and y for the shared x), and walks a hard-coded list of offsets from the waypoint, stepping on every telepad at the matching position five times per offset (lines 10 to 80; I did not retrace the offset arithmetic). The code comment says the pads are Telekinesis-able and unhandled. This is the one place in these files that handles Arcane geometry.
- Gate: first, the Jerhyn quest talk if the Arcane quest flag shows he has not been spoken to (lines 89 to 91). Waypoint is fetched if unknown (line 93).
- Kill: move to within 10 of the journal, with a retry to an offset position; any kill failure returns false (lines 100 to 115).
- Portal: it reads the journal to open the portal. While the scroll is up it turns town-chicken off (a town trip in that window loses the portal) and restores it after (lines 124 to 150). Then portal to Canyon, fetch its waypoint if new, waypoint to Lut Gholein and talk to Drognan if the quest is not recorded done (lines 154 to 166).
- No potion or resistance prep.

## 5. Radament

kolbot `Radament.js` (V, 31 lines): sewers level 2 waypoint, precast, `moveToExit` to level 3 and to the scroll chest preset (the Horadric Scroll chest), kill by id, pickup, open chests radius 20.

SoloPlay `radament.js` (V, 40 lines): chores, waypoint or first-visit walk (town, move to sewers 1, take the level 2 waypoint, lines 12 to 16), precast, clear along the way to the exit, move to the chest preset, kill by name, pick up the Book of Skill from the floor if it dropped, otherwise try the kill again (lines 24 to 26); if the quest is at "reward waiting" it talks to Atma and uses the book immediately (+skill points, then re-runs its auto-skill allocator, lines 28 to 37). No resistance gate; the kill is the generic call.

## 6. Duriel

kolbot `Duriel.js` (V, 89 lines): from Canyon (waypoint plus chores if not already there), precast, walk to the correct tomb (the game exposes the true tomb via the room data; `getRoom().correcttomb`, a bot-API call, so the real-tomb determination belongs to the quest state, U for how we would read it), walk toward the Horadric Staff holder preset with an offset and a callback that stops once the lair portal object is within 20 (lines 38 to 47). Entry: a Sorceress with Telekinesis uses it on the lair portal from range (line 52 onward); everyone else walks in, and if the entry fails it clears 10 and retries; a failed entry throws. Fight: the classic Sorceress variant (classic only) kites in a loop, attacking up to 300 times and stepping to a fixed x (22638) and a y above or below Duriel when he is within 10 (lines 11 to 27); other classes use the generic kill. No gate and no potion logic.

SoloPlay `duriel.js` (V, 83 lines):
- Pre-tasks: `Quest.preReqs()` (not read) and cubing the Horadric Staff from the shaft, amulet and the cube (lines 9 to 10 of the function).
- Stand point and clear: after reaching the staff holder it runs `Attack.securePosition` (range 30, 3 s, skip blocked cells; uses Redemption in Hell for a Paladin, line 21) and then places the staff.
- Kit: it makes a town trip for a thawing potion if cold resistance is under 75 before taking the lair portal (lines 26 to 28), turns the merc watch off for the fight, and restores it after (lines 29 to 31, 79).
- Entry: Telekinesis for Sorceress, else the unit use, with a clear-10 retry (lines 41 to 56).
- Fight: Non-Normal Sorceress uses a special `Attack.pwnDury` (not read, U); others the generic kill.
- After: `Quest.tyraelTomb` if the quest flag is not set, then a bounded loop (3 tries) of talking to Jerhyn to complete the quest, then act change (lines 61 to 79). No explicit leave-line inside the fight.

## 7. Mephisto

kolbot `Mephisto.js` (V, 170 lines):
- Route: Durance 2 waypoint, precast, `moveToExit` to Durance 3 (error if it fails).
- Optional council clear: three corner points around the Durance 3 ring (17600,8125; 17600,8015; 17643,8068), clear nearby council members at each (a config switch, lines 100 to 110).
- Stand points: with "take red portal" configured (the bridge activator, 17590, 8068, then a 400 ms delay) else the point 17566, 8069 (lines 121 to 127).
- Moat trick (a Sorceress with teleport and the config on): it moves to a point, then walks a recorded series of positions along the moat with specific delays so that Mephisto follows or stays, clears monsters around the final point and checks that the distance to Mephisto is over 27, repeating the lure up to five times before throwing (the `moat` function, lines 49 to 98; `Skill.usePvpRange` is toggled on for the kill). The point is to hit Mephisto from across the moat so he cannot reach and uses ranged attacks only.
- Kill: generic. A hand-written `killMephisto` that steps along an arc at distance 18 when he is in the "Attacking2" mode (the ranged lightning/ice attack) exists but is flagged unused by a lint comment (lines 12 to 47; U for why it was abandoned).
- After: pick up, optional chest opens at three fixed points, optional red-portal use: wait up to 2 s for the bridge collision to clear, then step across and take the portal (lines 143 to 160).

SoloPlay `mephisto.js` (V, 84 lines):
- Route and gates: chores; waypoint or first-visit; if teleport is available it sets the clear-path range to 0 so it does not stop to clear (restored in a `finally`, lines 28 to 38), else it clears to the Durance 3 exit. If it does not arrive, it returns false.
- Kit: resistance top-up in town if cold under 75 or poison under 75 (thawing and antidote potions), then portal back and re-precast (lines 45 to 51).
- Stand point: when the quest says Mephisto is already killed, step to 17587, 8069 first to activate the bridge tile, else go to 17563, 8072 (lines 56 to 63), then the generic kill. Pickup, then (only if already killed and not Hell) the council clear (three points, with a range test that skips a point with no monsters near it, lines 9 to 20). Then to 17581, 8070 and the red portal to Act 4, polled for 30 s (lines 72 to 83).
- No merc or pickup-range change in the body, although it saves and restores both (lines 53 to 54, 66 to 67; U for whether another module sets them in between).

## 8. Answers by question (summary, all V from the above unless marked)

- Stand points: Andariel fixed point 22549,9520 (kolbot) or zigzag/teleport spot 22571,9590 (SoloPlay); Countess two chest-keyed spots; Summoner the Journal preset minus (3,3); Radament the scroll chest preset; Duriel tomb holder preset plus lair portal; Mephisto 17563,8072 or 17566,8069 (moat/bridge variants).
- Opener: precast on the waypoint and again after any town return (both families); beyond that the opening is inside the generic attack layer (U, not read here).
- Back-off and leave: classic-Sorceress kite loops for Andariel and Duriel (classic branch), a lure-from-across-the-moat trick for Mephisto, the clvl 12 floor for Andariel, and no hard leave line in any script; potions and town-trips are in the config layer (U).
- Pack handling: Andariel zigzag kills Dark Shamans first; Duriel `securePosition` 30 for 3 s before placing the staff; Countess clears radius 20; Radament, Summoner clear nothing special.
- Escort/poison rules: only SoloPlay Andariel (poison res under 75 means antidote trip), Mephisto (cold or poison under 75), Duriel (cold under 75).
- Gates: Andariel clvl 12 (SoloPlay, V); other scripts gate through `SoloIndex.js` (read by slpaths, P073; not re-read).
- Kit: town chores at start of every SoloPlay script; the resistance top-ups above; Mephisto bridge and Duriel staff are quest prep.

## 9. Not read and open questions

- Not read: kolbot `Izual.js` (named in P007 but not on this card); `Attack.kill`, `Attack.killTarget`, `Attack.clear`, `Attack.securePosition`, `Attack.pwnDury`, `Precast.doPrecast`, `Town.doChores`, `Quest.preReqs`, `Pather` movement; the `ClassAttack` routines; `Config.js` knobs for potions; SoloPlay `SoloIndex.js` (covered by P073). All Common.* modules.
- The 85-script tree beyond the nine files read; Hell-only and farming scripts.
- Whether the Andariel quest-bug path still works in 1.14d: U.
- Whether Mephisto's lure holds in 1.14d (the same monster AI in classic and 1.14d is U).

## 10. Proposed register row changes (not applied; the sweep card edits the register)

- P007: read status S (thin) to V for the nine files named on this card (kolbot Andariel, Countess, Summoner, Radament, Duriel, Mephisto; SoloPlay bloodraven, summoner, radament, mephisto, countess), owner `bossscripts`, card TASK-2004. Keep a note: boss scripts hold route and prep only; fight logic is in the generic Attack layer.
- New sub row P0xx: kolbot `Attack.js` / `ClassAttack` / `Precast.js` kill and kit layer (the fight logic these scripts delegate to), High, N.
- New sub row P0xx: kolbot `Izual.js` and SoloPlay Act 4 and 5 boss scripts not yet read, Medium, N.
- Idea candidates for our design (not decisions): chest-keyed layout selection (Countess), clvl 12 floor and poison-antidote gate (Andariel), cold/poison resistance top-up before Mephisto and Duriel, disable town-chicken while the Summoner scroll is open, reclaim quest reward instead of re-killing (Blood Raven, Radament).
