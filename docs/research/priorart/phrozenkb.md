# Phrozen Keep knowledge base: what exists for monster AI, hit recovery and formulas (register P003)

> status: research note, card `phrozenkb` (TASK-2008), 2026-12-12. Facts and ideas only; every line is my own wording of what a page says, with a pointer. No text copied (site terms are unknown, so nothing beyond a few words is quoted). Rules: `docs/process/prior-art-sweep.md`. Supersedes the thin section 4 of `reading-round2-2026-12-05.md`, which used a summarising fetch tool (S); this round fetched the raw pages.

Tags: V = I fetched the page itself with curl (browser User-Agent, no login wall, `https://d2mods.info/forum/kb/viewarticle?a=<id>`) and read it this session; "V (ours)" = the statement also matches a table or doc already in this repo. S = one source, unchecked against game data. U = not read or inferred. Target: classic 1.14d. The KB is modder documentation for the 1.10 to 1.14 data files; D2R has its own category ("Tutorials (D2:R/1.15)") that I did not open, so nothing here is D2R.

## 1. What the knowledge base holds (V: index page `https://d2mods.info/forum/kb/index`, 433 article rows)

- It is a phpBB article section grouped by game version: File Guides (1.10 - 1.14), File Guides (1.09x), (1.00-1.06x), Tutorials by area (Unit, Skill, Item, Map, Graphic and Sound, UI, Cube, Code Editing), plus Humor, Naming and Mod Concepts.
- For 1.14d the useful rows are the file guides. Monster-related ones: MonStats (a=360), MonStats2 (359), MonLvl (354), MonSeq (395), MonUMod (161), SuperUniques (162), MonType (420), MonEquip (365), MonSounds (418), Monprop (453), DifficultyLevels (160), Hireling (285), PetType (355), States (452/344), Missiles (364/352), Skills (440/350), TreasureClassEx (356/368). Tutorials: Formulae Guide (371), Calculating Missile Distance (463), Matching New Monster Animations to an AI (286), Advanced Monster Modding (172, 1.09x category), Monster Sequence (19).
- There is no article titled for monster AI behaviour, aggro, hit recovery, attack rating or damage formulas (V: title list). The MonStats guide points readers to a separate "AI Compendium" for what each AI does; that document is not in the KB and I did not look for it (U).

## 2. Answers to the card's questions

### Q1. Which write-ups exist for 1.14d
Only the file guides above; see section 1. They describe columns, not engine algorithms. Last-modified stamps seen: Missile Distance 2018, DifficultyLevels 2019 (V: page headers). The guides are mostly 1.10-era text with additions; I cannot say which columns were re-checked on 1.14d (U).

### Q2. What they say that we use or that could contradict our tables
- `aidist` (V, a=360): the column is the distance at which a monster's AI activates; blank means 35, which the author calls "about one screen" and measures in "cells". V (ours): `docs/d2d-gaps.md` and `docs/d2d-fidelity.md` read the same default as 35 subtiles, about 7 to 8 tiles, from the d2d source plus a 1 s wake probe. The PK wording of "cells" and "one screen" is looser than the measured number; treat the PK unit as unreliable, our 35 subtiles stands (the fidelity probe is the source, not PK).
- `aidel` (V, a=360): a per-difficulty delay between AI ticks; lower means faster swings and casts, and some AIs add their own delays on top. We have no table that models it as such (U: grep of `docs/d2d-fidelity.md`, `docs/decomp-queue.md` shows aidist but not aidel). Candidate decomposition check, see section 3.
- `aip1`-`aip8` (V, a=360): per-difficulty percentage parameters handed to the AI routine; meaning depends on the AI id and lives in the missing AI Compendium. Not usable without that document (U).
- `threat` (V, a=360): a rank the targeting code uses to choose between candidate targets; higher is targeted first, the author's example being Maggot Eggs for a mercenary. Matches the round-2 reading (S there, V now). Whether our merc and pet target selection (decomp-queue item 8) uses it: U, worth one grep when that card is next touched.
- `Level`, `Level(N)`, `Level(H)` plus the boss flag (V, a=360): monster level follows the area level on Nightmare and Hell unless the Boss column is 1, in which case the three level columns win. V (ours) in spirit with the super-unique notes; I did not diff the numbers.
- `DamageRegen` (V, a=360): life regained per frame is the column times max life divided by 4096; with 25 frames per second the page's worked example (200 life, value 10) gives about 12 life per second. The arithmetic checks out. I found no regen formula in our tables (U); only relevant if the bot ever reasons about regenerating bosses.
- `ToBlock`, `Crit`, `coldeffect`, `NoShldBlock` (V, a=360): monsters are capped at 75 percent block, `Crit` is a chance to double damage, a lower `coldeffect` slows more and lengthens chill, 0 makes a unit unfreezable, and a monster without a block mode can still block if `NoShldBlock` is set. Not compared to our tables (U).
- `mGH` and the mode flags (V, a=359): a monster only plays modes whose flag is set; the round-2 note says `mGH` 0 gives instant hit recovery (golem style). I read the flag list and it says the flags control which modes exist; the "instant recovery" reading is an inference from "no get-hit mode" and is S, not stated outright. See Q3.
- Missile distance (V, a=463): distance in yards = missile velocity times range in frames divided by 32; subtiles = yards times 2/3 (author statement, not checked in game). Useful only for projectile reach checks; no contradiction with us.
- Formulae Guide (V, a=371): skill and stat columns accept expressions such as `ln`-prefixed linear forms (value = par1 + level * par2), and `ToHitCalc` is listed among the columns that take formulae. No attack-rating or hit-chance derivation (U for the game's actual to-hit formula; this page does not give it).

### Q3. Hit recovery specifically
No article. What the KB does give: the per-monster modes (a=359 flags) decide whether a get-hit animation exists, and animation length plus the engine's recovery rules decide the delay. The rule we need (frames per hit, per monster, with the player-side Faster Hit Recovery table) is not here; our source remains the d2d traced source and `d2-recon` as the register already says. Verdict: P003 is not a hit-recovery source.

## 3. Worth a decomposition check (ranked)

1. `aidel` per difficulty: confirm in the traced re-implementation how the column enters the AI tick and whether our fidelity bench models the per-difficulty change. Consumer: monster fidelity cards (`docs/d2d-fidelity.md`). Cheap: one grep in d2d source plus one row in our monster table loader.
2. `threat` in merc and pet target choice: compare PK's description with decomp-queue item 8 (nearest-target search); if the traced code ignores `threat`, our assumption "nearest wins" is incomplete only for eggs and similar.
3. Nothing else from PK needs game-side checking; the rest is column documentation we can read straight from the data files.

## 4. Proposed register row changes (`docs/research/priorart/REGISTER.md`; I do not edit it, merge generates shared files)

- P003: read status S to V for the KB articles listed above (raw pages, this note); keep "no AI, aggro or hit recovery article" and cite this note; owner TASK-2008 closed; relevance High to Medium (it is column documentation).
- New rows to add: PK "AI Compendium" (location unknown, referenced by the MonStats guide; High if found because `aip1`-`aip8` meanings live there; status not read) and PK Formulae Guide (a=371, Medium, read here).

## 5. What I did not read

- Forum threads and the forum search (only the KB was fetched); the AI Compendium; MonLvl, MonUMod, SuperUniques, DifficultyLevels, Hireling, MonSeq, Missiles and Skills were fetched and only keyword-searched (AI, recovery, delay, aggro), not read in full; MonStats, MonStats2, Formulae and Missile Distance were read for the cited columns; the D2R/1.15 KB category; the Wayback copy.
- Cleanup: temporary files in the scratchpad `/tmp/pkb` only; no processes left running.
