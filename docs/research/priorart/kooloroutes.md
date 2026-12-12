# Koolo leveling routes and paladin_leveling.go: act steps, bail-outs, Paladin per-level choices (2026-12-12)

> status: research, offline (card `kooloroutes`, TASK-2007, register row P008). Docs only: no Go changed, no game run, nothing pushed or posted.

Tags. **V** read in the fetched source at the cited file and line. **S** secondary or snippet. **U** unverified, inference or from memory. Source: `dulingzhi/koolo`, files fetched from the repository's main branch on 2026-12-12 with `curl` from raw.githubusercontent.com (head commit 91a04550a, 2023-11-27 by the API; the repo is MIT licensed, V `LICENSE` first lines). It is a Go bot for **Diablo II Resurrected** reading game memory through the d2go library: every fact about its screen coordinates, `d2go` areas, D2R-only items and respec is D2R. Ideas only: no code or text is copied, all steps below are restated in our words. Line numbers are of the fetched files where given (checked by grep); elsewhere the function name is the cite.

Not read: the 2026 fork files (leveling_sequence, its Andariel, Sorceress and Necromancer files), the other class `*_leveling.go` files, `leveling_act4` beyond what is below, and the Tristram, Countess, Council, Mephisto, Diablo and Baal run files that the routes call. The register row's "2023 clone ... 2026 fork read" text comes from the earlier surveys, not from this note.

## 0. Answer in plain words

1. The bot has no stored progress. Each act is a function that runs once per game (a `running` flag per act) and only when the hero stands in that act's town. It asks the game's quest bits and the inventory what is missing and returns ONE job: V `leveling.go:19-27` (acts 1 to 5 in a list), the `act1` to `act5` functions. The same idea as SoloLeveling and SoloPlay (see `sololeveling-act2-5-paths-2026-12-07.md`), just far thinner.
2. Bail-outs are almost absent. There is no retry counter, no "back off a difficulty", no death handling in these files. A step that cannot find its object or tomb returns nothing and the game ends (V `leveling_act2.go` duriel, "Could not find the real tomb" returns an empty list). Our bot has more here (gates, supply, danger), so these files are a checklist of quest objects and areas, not a model for control flow (I).
3. The one level gate in act 1 is clvl 13 before Andariel: below it the hero repeats the Countess run, which also feeds the Cain key (V `leveling_act1.go` `act1`). Our Andariel gate is a per-class data row, 16 or 17 floor, 17 or 18 recommended (V `docs/act-plan.md` table). Koolo's 13 is lower than our Paladin floor of 16 (V same table); the bot assumes it then walks Catacombs 2 to 4 with a town trip first.
4. The Paladin file is a Hammerdin leveler: Holy Fire to clvl 20, one forced respec at 21, then Blessed Hammer plus Concentration. Its point order and attack rules are in section 3.

## 1. Per act steps, order and bail-outs

"Quests[n]" is the n-th entry of the bot's `GetCompletedQuests(act)` result; which index is which quest is not shown in the files read (U, only the comments and names around them suggest it).

### 1.1 Act 1 (V `leveling_act1.go`)

| order | rule | step |
|---|---|---|
| 1 | quests[0] not done | Den of Evil: walk to Blood Moor, buff, enter, clear the whole area. No hand-in is coded here: Akara's reward is taken elsewhere or by the next run (U). |
| 2 | clvl under 13 | run the shared Countess run. |
| 3 | Cain not in town and quests[2] not done | Rescue Cain: waypoint Dark Wood, buff, walk to the Inifuss tree, interact until the scroll is in the inventory, pick up, town portal, hand to Akara (skips the key check if the Cairn Stones key is held), full town chores (stats, skills, corpse, identify, stash, refill, bindings, heal, merc), then the shared Tristram run. |
| 4 | otherwise | Andariel: waypoint Catacombs 2, buff, down to Catacombs 4, town trip, refill, buy antidotes from Akara (4, or 8 when the merc is alive), drink the first four and give the rest to the merc, portal back, buff, walk to a fixed start position, kill, return, talk to Warriv to go east. |

Notes. Blood Raven is commented out: the bot does not do the Rogue quest in this version. The antidote hand-feeding uses inventory clicks and merc-avatar coordinates, so it is D2R UI only (I).

### 1.2 Act 2 (V `leveling_act2.go`)

Order of checks: cube present anywhere in inventory or stash, else fetch it; if the staff quest flag (quests[4]) is set, below clvl 18 repeat Tal Rasha's tombs, else Duriel; otherwise staff of kings or the assembled staff, then the viper amulet or the assembled staff, then Summoner.

| step | route (areas by name) | check for done |
|---|---|---|
| cube | waypoint Halls of the Dead 2, Halls 3, walk to the cube chest, clear 15 yards around, open it, pick up | chest no longer selectable |
| staff | waypoint Far Oasis, Maggot Lair 1 to 3, chest, clear, open, pick up (88-107) | chest no longer selectable |
| amulet | waypoint Lost City, Valley of Snakes, Claw Viper Temple 1 and 2, altar, open (109-127) | altar no longer selectable |
| Summoner | the shared Summoner run, then the journal object, the portal object to Canyon of the Magi, take the waypoint, town, Atma (129-146) | |
| staff assembly | `prepareStaff`: if the finished staff is in the stash, pull it with a control-click; else put the staff and amulet in the cube and transmute (148-197) | |
| Duriel | scan the seven tombs through the map data for the one with the orifice, buy and use stuff, walk, place the staff in the orifice and wait 20 s, town, revive merc, refill, buy Thawing from Lysander (4, or 8 with a living merc) and drink, portal, Duriel's lair portal, kill, pick up, talk to Tyrael at fixed coordinates (199-end) | |

Differences from SoloPlay: cube first (same), amulet and staff before Summoner is NOT true here, the order in the code is cube, staff, amulet, Summoner, amulet after staff. The bot skips both finds if the Horadric Staff is already assembled. Radament is absent. The tomb scan before Duriel reads map data, a trick our map layer may already cover (U).

### 1.3 Act 3 (V `leveling_act3.go`)

Order: Khalim's Will in inventory or stash, then open Mephisto's stairs; quests[2] set, then Mephisto and the hellgate; otherwise fetch eye, brain, heart in that order from the inventory-or-stash check, then open the stairs.

| step | route | note |
|---|---|---|
| Eye | waypoint Spider Forest, Spider Cavern, chest 3 | clear 15 yards, open |
| Brain | waypoint Flayer Jungle, Flayer Dungeon 1 to 3, chest 2 | no clearing step before opening |
| Heart | waypoint Kurast Bazaar, Sewers 1, find the stairs object to Sewers 2, wait 3 s, take the stairs, chest 1 | clear 15 |
| open stairs | shared Council run, pick up 40 yards, town, cube eye, brain, heart and flail, take the Will to the Compelling Orb, wait 12 s, step through the stairs object to Durance 1, Durance 2, take the waypoint | the Will is picked by screen coordinates (D2R UI) |

### 1.4 Acts 4 and 5

Act 4 (V `leveling_act4.go`): if quests[0] is open run Izual (Outer Steppes, Plains of Despair, walk to Izual, kill, town, Tyrael), else the shared Diablo run. Act 5 (V `leveling_act5.go`): if quests[4] is set, Baal run, then raise the config difficulty when the throne room is empty and the hero is clvl 46 or more (Normal to Nightmare) or clvl 65 or more (Nightmare to Hell); else Anya (waypoint Crystalline Passage, Frozen River, free her, town chores, talk to Malah, again to Anya, Malah again and use the resistance scroll) when Drehya is not in town, otherwise Ancients (waypoint Ancients' Way, Arreat Summit, town chores, portal back, altar, kill elites one by one, door to Worldstone Keep 1 and 2, take the waypoint). Nihlathak, Pindleskin and Shenk are not part of the quest chain in these files.

## 2. What differs from our chain

(Our side: `docs/progression/acts.md`, `docs/act-plan.md`, `internal/plandata/`; I did not re-read them for this note beyond the gate table.)

- Koolo clears gates by quest bit and inventory checks; so do we (V `docs/progression/quests.md` heading names, S). No new idea.
- Act 1: Koolo skips Blood Raven, Cairn Stones only at clvl 13 and up, Andariel only with antidotes for the hero and merc. The antidote count (4, or 8 with a merc) is a concrete number that matches the SoloLeveling and SoloPlay antidote step already noted in `sololeveling-act2-5-paths-2026-12-07.md` section 0.3. Our supply profile lists antidote and thawing lines as not applied (V per that note); this is a third source for the same gap.
- Act 2: Koolo goes to Duriel with a rebuilt staff and buys Thawing at the Duriel door. Same "pots at the door" idea as the sibling note.
- Act 3: lazily fetches the three parts right before Council, same as SoloPlay (sibling note).
- Difficulty ladder: clvl 46 and 65 after Baal (V `leveling_act5.go:32` and `:36`). Ours is the class-and-resist gate in `docs/progression/difficulty.md`; these two numbers are far lower than the SoloPlay caps (33 Normal, about 65 to 70 Nightmare) and Koolo has no resist check, so I would not adopt them (I).
- No Radament, no Tal Rasha tombs beyond a clvl 18 loop, no Nihlathak or Hellforge in the quest chain.

## 3. Paladin file, `paladin_leveling.go`

Fact table. D2R specific: bindings, the respec rule (D2R gives free respecs; classic gives Akara's one respec per difficulty from Den of Evil, U for D2R text, S for classic).

| topic | what it does | where |
|---|---|---|
| stat targets | clvl under 21: Strength 0, Dexterity 25, Vitality 150, Energy 0; clvl 21 to 29: Str 35, Vit 200; clvl 30 to 44: Str 50, Dex 40, Vit 220; clvl 45 and up: Str 86, Dex 50, Vit 300; Energy always 0. The values are totals the bot works toward. | V `StatPoints`, line 198 |
| skill order, clvl under 21 | Might, Sacrifice, three Resist Fire, nine Holy Fire, Zeal, then Holy Fire to the end of the list (about 22 points). Zeal comes after Sacrifice as the prerequisite. | V `SkillPoints`, line 233 |
| skill order, clvl 21 and up (after the reset) | Holy Bolt, Blessed Hammer, Prayer, Defiance, Cleansing, Vigor, Might, Blessed Aim, Concentration, six more Blessed Aim, Blessed Hammer, Concentration, Vigor, more Hammer up to about 20, Smite, Charge, Holy Shield; then a long Vigor tail, then Concentration to 20, then Blessed Aim | V `SkillPoints` |
| respec | `ShouldResetSkills`: true when clvl is 21 or more and Holy Fire is above 10 (V `ShouldResetSkills`, line 378). So the bot spends all points on Holy Fire, then resets once at 21 into the Hammer plan. Which NPC or token pays for it is not in this file (U). | V |
| key bindings | Hammer replaces Zeal as the main attack once clvl 18 and Hammer is learned (`GetKeyBindings`, line 353 on); Concentration is the aura from clvl 18 and Hammer, else Holy Fire or Might on the aura key ; Vigor and Holy Shield have their own keys . | V |
| attack loop | a monster is attacked in 10 rounds at most before the sequence gives up (line 159); each round is 5 attacks (Hammer: at range 2 to 7, with a random move between rounds on the same target) or 1 attack (Zeal) or 5 plain attacks at range 1 to 3, always with the aura key ensured (lines 165-188). | V |
| boss kills | each boss is one `killMonster` by monster id (Countess uses the super unique type, Council members are sorted nearest first, Diablo repeats the kill three times after a 20 s search timeout, Ancients kills elites one by one). | V `KillCountess` to `KillBaal`, `KillDiablo` line 96 |
| buffs | Holy Shield is the only listed buff. | V `BuffSkills` |

What differs from our Paladin plan (S, from `internal/plandata/build-paladin-normal30.json` and `docs/palprofile.md`):

- We spend the early points on Holy Fire as well (our `holyfire_first` build file exists), but our Normal30 table uses Holy Bolt, Hammer, Blessed Aim and Concentration WITHOUT a respec "rows 20-30 assume no respec" (S, table text), while Koolo respecs at 21 (D2R, free respec). Under classic rules the respec is the Akara token and is available once per difficulty, so this is an open design question for us, not a copy item.
- Koolo takes three points in Resist Fire at the start and no Prayer until the respec; ours does not list Resist Fire early (S).
- Stat plan: 100 Vitality earlier and Strength 35 by clvl 21, 86 by 45 (above). Ours is a Strength-then-Vitality table by gear requirements; a numeric comparison per level was not done.
- No Charge, Smite or Holy Shield use in the attack rules beyond the buff and bindings. Our profile also demotes Smite (V `docs/palprofile.md`).

## 4. Pickit files

V `config/pickit_leveling/leveling.nip` (50 lines) and `quest.nip` (13 lines): extra rules used only during leveling. They pick up gold of 200 or more, all runes from El to Pul by name, all healing and mana potions, specific socketed bases (Crystal Sword, shield, polearm, armor, helm with the exact socket counts named for Spirit, Ancient's Pledge, Insight, Treachery, Stealth and Lore), and quest items (Jade Figurine, Inifuss scroll, cube, amulet, staff, Khalim parts). Gloss: D2R pickit syntax from the old Kolbot NIP family (U); our loot rules live in `docs/gear.md`.

## 5. Proposed follow-ups (for the coordinator, not done here)

1. A register row change for P008 (do not edit it from this card): read V for `leveling.go`, acts 1 to 5 and `paladin_leveling.go`, and the two pickit files; the 2026 fork and the other class files remain open. Owner of the follow-up: the next prior-art sweep.
2. Nothing here is a bug. Candidate data ideas only: a pre-boss antidote or thaw count of 4, or 8 with a living merc (act 1 and act 2 in section 1), already tracked in the sibling note; the open question is whether our Paladin plan should respec (section 3), a design question.
3. Queue note: this card carried no `branch:` key; added `branch: agent/kooloroutes` to the card only.

## 6. What was not read or verified

- The 2026 fork (leveling_sequence, Andariel, Sorceress, Necromancer files), the Amazon, Druid, Barbarian and Assassin leveling characters, the shared Tristram, Countess, Council, Mephisto, Diablo and Baal runs, and `GetCompletedQuests` (so the quest index meanings are U).
- Nothing was run in the game; no claim here is a measurement of the bot or of Koolo.
