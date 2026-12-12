# Readiness floors: safety review of the resist double-count fix (2026-12-11)

> status: advice (d2-sme role), docs only, nothing run, no game. Reviews branch `agent/w-resistpen` (75befa35d, card 57700) against `docs/research/player-resist-raw-vs-displayed-2026-12-11.md` (card 57500). Classic 1.14d, offline. Tags: S = repo doc or code read this run (path given), EXP = veteran experience, U = unsure. No number here is invented: every value is quoted from a file or marked EXP/U.

## 1. Verdict

Mostly SAFE, with two gaps the fix does not touch. The fix makes the NM/Hell resist inputs correct on d2d; it does not lower the Normal-to-Nightmare entry floor at all, and the floors it exposes are the SME's own displayed numbers. What a human would do instead of relying on it: keep the fix, but (a) raise the Hell life floors (placeholders, section 4), (b) decide whether Hell keeps NO resist term (section 5), (c) fix the same basis in the damage model before anyone relies on in-NM aggression (section 6).

## 2. Where the double count bites (S, grep of non-test callers on main and the branch)

| consumer | file | live caller? | unit of the floor | before the fix on d2d | after |
|---|---|---|---|---|---|
| diffready Nightmare entry, `res_post_min` 20 (poison 0) | `internal/diffready/difficulty_ready.json`, `diffready.go:160` | yes (`bot/diffready.go:135`) | displayed after the NM penalty | hero is in Normal: penalty 0, so displayed = raw: NO double count; needs raw 60 (poison raw 40) | unchanged |
| diffready Hell entry | same file | yes | none: "Hell has NO resist field by user decision 2026-11-27" | no resist test | no resist test |
| `leveler.ResistGate` (NM floor 20, Hell floor 25, poison 0) via `task.ReadyForNext`, `Plan.EntryAllowed/DifficultyFor` | `leveler/resistgate.go` | NO non-test caller of `ReadyForNext` or `DifficultyFor`; `EntryAllowed` gets nil resists from `goal.go:1238` | displayed after the target penalty | NM hero shows raw-40, gate subtracts 100 again: Hell needs raw 165 | raw 125 (see the cap problem, section 5) |
| `ReadinessHero` / readiness model (meter, `/api/readiness`, risk meter `ResistGap`) | `bot/readinessfacts.go`, `readiness/checks.json` | yes, read-only light | displayed: NM warn below 10, fail below -20; Hell warn below 25, fail below 0 | in NM a hero reading displayed D is judged D-40: warn below D=50 (raw 90), fail below D=20 (raw 60); in Hell nothing under 100 passes | warn below D=10 (raw 50), fail below -20 (raw 20); Hell warn 25 / fail 0 displayed (raw 125 / 100) |
| questboard kit `minResist` nm 10, hell 30; actgates `minResist` 0 | `data/questboard/readiness.json`, `plandata/actgates.json` | yes | displayed (they compare `p.Resist`) | correct on d2d already | unchanged |
| geargate `MinResist`, `power/hero.go`, `combat` `PlayerResists.Effective`, `combat/hard.go:30` | various | yes | mixed | `hard.go:30` itself says "applied twice" on d2d; `power/hero.go:121` reads "as shown, U" | NOT fixed by 75befa35d |

Conversion (S, research doc section "Where game.exe applies the penalty"): displayed = clamp(raw + pen, -100, 75 + max bonus, cap 95), pen 0 / -40 / -100. Inverse exact only strictly inside the clamp.

So the brief's "gate opens about 40 points less gear" is true for the readiness light and the (unwired) `ResistGate`; it is NOT true for the live Normal-to-Nightmare door (S, `diffready.go:160` with pen 0). Verify live: `ops why` difficulty line reads "<element> resist N after the nightmare penalty, need 20" (`diffready.go:171`), and the readiness reason must read "numbers as shown" after the fix (`readiness/model.go:380`).

## 3. Normal to Nightmare: transition point (S repo, EXP)

- Today's door (`difficulty_ready.json`, tag S per its note, copied from `docs/sme/class-*.md` "Enter Nightmare"): Baal quest done, merc alive, at most 1 death in the last hour, clvl 38 for all seven classes, fire/cold/lightning displayed +20 after the NM penalty (raw 60), poison displayed 0 (raw 40), healing 4, mana-or-rejuv 4, portal 1, per-class life and key skill (table, section 4). Baal kill itself is expected at clvl 31 to 34 (class docs rows "Baal"), so 38 means roughly four more levels of Normal Act 5 farming first: sensible for a fixed-kit hero (EXP: humans often go earlier, but they swap gear; this bot does not), and matches the SME "start Nightmare at 38 to 42 after Baal" (S, `docs/research/clvl31-45-sme-answers-2026-12-10.md`, branch `agent/w-past30b`).
- Raw 60 is the right size for NM Act 1 to 3: displayed +20 (EXP: the usual "Act 3 NM needs about +20, lightning lowest"; S in the same SME doc, Act 1 needs only -10, Act 2 0). The door is deliberately above the Act 1 need, so the hero is not at the edge on arrival. Fine.
- Missing at the door (U gaps, not added by the fix): merc is only "a MercSheet was read" (`diffready.go:141`); a Normal Act 2 Desert merc (Prayer/Defiance) is weak in NM; the SME asks for merc level at least clvl-6 or a rehire at NM entry (S, same doc; hire-level rule in 1.14d is U, `docs/sme/mercenary.md` line 41: read the hire window "Lvl" live). Defence is not measured anywhere in the gates (readiness rows skip, S `docs/readiness.md`). Recommend: add a "merc level" term or a rehire step before the hop (build change, main agent).

## 4. Per class: floors today, effective, after the fix, verdict

Resist is the same rule for all seven classes (character-wide penalty, `docs/sme/resist-floors.md` section 3, V Arreat). They differ in life, key skill and how they reach raw 60. Life/skill columns are `difficulty_ready.json`; "class doc" columns are `docs/sme/class-*.md` section 10 (S).

| class | NM: clvl / life / key skill (door) | NM resist effectively demanded today | after fix | Hell door life (placeholder, U) vs class-doc Hell life | verdict |
|---|---|---|---|---|---|
| Paladin | 38 / 560 / BH 15 | raw 60 (unchanged) | raw 60 | 784 vs 1100 | NM fine. Easiest class to reach 60 (EXP: shield, Salvation not bot-used, `resist-floors.md` section 3). Hell life too low |
| Sorceress | 38 / 370 / 15 | raw 60 | raw 60 | 518 vs 900 | NM life 370 is thin: the repo's own rule of thumb is 10 x clvl caster = 380 at clvl 38 (S, clvl31-45 SME doc), so the door is at or below the rule. Raise to at least 380 (EXP: and Sorceress in NM Act 3 lives on lightning resist) |
| Necromancer | 38 / 330 / Mastery 14 | raw 60 | raw 60 | 462 vs 900 | 330 is BELOW the 10 x clvl caster rule (380). Raise; summoner relies on the merc and golem, so low life is a real risk (EXP) |
| Druid | 38 / 440 / 17 | raw 60 | raw 60 | 616 vs 900 | fine |
| Barbarian | 38 / 690 / 18 | raw 60 | raw 60 | 966 vs 1500 | NM fine (13 x clvl melee = 494). Natural Resistance helps (S doc) |
| Amazon | 38 / 640 / 0 | raw 60 | raw 60 | 896 vs 1500 | fine; no key-skill term (0) is a gap if the build is not bow/lightning-fury (U) |
| Assassin | 38 / 620 / 20 | raw 60 | raw 60 | 868 vs 1100 | fine; Fade (clvl 30) is the NM survival skill (S SME doc) |

In-NM readiness light (the only place the fix changes numbers), same for all classes: today red below raw 60 and amber below raw 90, after the fix red below raw 20 and amber below raw 50. Compare with the door (+20 displayed = raw 60): after the fix a hero admitted at the door is GREEN at once and stays green down to displayed 10; before the fix it was RED right at the door (displayed 20 reads 20-40 = -20 is "not below -20", amber), i.e. the old light contradicted the door. After the fix the light is consistent with the door but looser than the SME act rows for Act 3 (needs +20) (EXP): one flat NM line cannot be right for Act 1 (-10) and Act 3 (+20).

Kit: door `healing 4`, `mana_or_rejuv 4`, `portal 1` (all classes). That is below the class docs' own entry kits (paladin 6 health + 2 mana, sorceress 6 mana + 4 health, druid/assassin/necromancer 6 mana or health, barbarian 4 health; S section 10 rows) and well below the SME belt of four columns at NM Act 3. Raise to the class-doc numbers per class (data, not Go). Potion count is the thing that keeps a fixed-kit bot alive when the resist is only at the line (EXP).

## 5. Do the post-fix floors keep the same safety margin?

- Normal to NM door: no change, no margin lost (S). Nothing to raise because of the fix.
- In-NM light: it was accidentally 40 stricter; the post-fix numbers are the SME's displayed intent. As a LIGHT (read-only, `docs/readiness.md` says no gate reads it; U whether the risk meter's `ResistGap` now drives retreat or town trips, check `riskfacts.go` consumers) it is safe. To keep a protective margin without the accident: set NM `warnBelow` 20 and `failBelow` 0 (the door value and zero), or make the row act-staged with the SME numbers (Act 1 -10, Act 2 0, Act 3 +20, poison -40/-20/0). Recommendation, EXP/S.
- Hell: the old numbers were unreachable on d2d (never green), so the Hell light was dead and fail-closed; after the fix it asks displayed 25 / fail 0 (raw 125 / 100). 25 is the SME "Enter Hell raw 125". EXP: for an unattended fixed-kit bot that is the minimum, not a comfortable margin (humans want displayed 75 on three elements by Act 3 and no negative on any in Act 1).
- CAP PROBLEM (I, from the formula, not run): `ResistGate` reconstructs raw as displayed - pen and passes max bonus 0. A hero in NM with raw 125 displays the cap 75, reconstructs to 115, and Hell post = 15 < 25: the Hell floor of 25 can NEVER pass from a Nightmare reading unless max-resist gear lifts the cap. Fails closed (no harm), but it is a dead gate and a reader of the card will think it works. A testable proxy is "displayed 75 in NM on all three" (raw at least 115, Hell displayed at least 15), or read the stat list raw on the memory path. Do not claim the Hell resist floor is enforced.
- NO RESIST TERM AT THE HELL DOOR (S, user decision 2026-11-27): the only live gate into Hell is clvl 75, life, key skill, Baal dead, merc, kit. EXP: a clvl 75 hero with one resist at displayed -100 (raw 0) is a one-shot from the first elite; the clvl floor does not protect against that. I recommend the owner revisit that decision with data (a `res_post_min` fire/cold/lightning displayed 25 matching `ResistGate` and the class docs, poison 0) instead of leaving it open; I cannot change a user decision (U owner call).
- Hell LIFE floors are U placeholders (NM life x 1.4, per the file's `_note`) and sit far under the class-doc Hell numbers (table above: sorceress 518 vs 900, necromancer 462 vs 900, barbarian 966 vs 1500, amazon 896 vs 1500). With no Hell resist term, life is the only guard; raise them to the class-doc values (S) before Hell is reachable.

## 6. What the fix leaves inconsistent

- `combat.PlayerResists.Effective`, `combat/hard.go:30` and `power/hero.go:121` still treat the d2d value as raw or "as shown, U". After 75befa35d the readiness light and the danger/power words disagree in NM and Hell. The damage model is over-pessimistic on d2d (safe side: retreats and refuses too much); when it is fixed the bot gets bolder, so it needs this same safety review first. Recommend one reader function `DisplayedResists(p)` as the research doc already proposes, and a hero-level `Basis` from the backend, applied everywhere in one change.
- Farm-gate rows on branches `agent/w-farmgates2`, `agent/w-past30b` written as "raw 30 / displayed + 40" compare against a displayed value on d2d: they demand displayed +30 (raw 70) and never open (research doc B4). Re-express them as displayed -10 / 0 / +20 and poison -40 / -20 / 0 (SME doc).
- Hell clamp: at displayed -100 the raw is lost; gate Hell on displayed only.

## 7. Hardcore: stricter variables, same system (memory d2-hardcore-same-system-own-variables)

Today (S) `data/modevars/hardcore.json` holds 12 combat/town knobs (chicken 45, Hell chicken 50, `bot.resupplyPotions` 4, `boss.brPotions` 6, ...) and NONE for the difficulty door: diffready is not mode-keyed. Add mode-keyed overrides of the existing diffready fields (a `modes.hardcore` block, one system, no new routing), values from the repo and EXP:

- NM `res_post_min`: displayed +35 on fire/cold/lightning (raw 75, the cap before NM; S `docs/sme/play-safety.md` section 3: "a human caps fire/cold/lightning at 75 raw before entering NM"), poison displayed 0.
- Hell `res_post_min`: displayed 25 or more AND a second resist rule: no element below 0 (S same page: ">= 0 net in Hell" is the human minimum). Whether HC Hell should be reachable at all for a fixed-kit unattended hero: EXP says almost never; making the HC Hell door open only on the owner's go plus a displayed 75 on three is defensible (U owner call).
- `deaths_last_hour_max` 0 in hardcore (one death ends the run; one is already 1 in softcore).
- Kit: raise the healing floor to the class-doc numbers or the belt-full count, `portal` at least 2 (EXP: one scroll in the belt, one spare); merc alive AND merc level near clvl.
- Life: class-doc NM life rows plus the 10 x / 13 x clvl rule as a floor; HC value is U, calibrate from the first soak (record clvl 35 and 40 life per class, SME doc open item 4).
- Verify live: the hop line (`ops why`) shows the active mode's value; test table over `{softcore, hardcore} x {NM, Hell}` and two classes (build-flexibility rule).

## 8. Recommended changes (for the main agent; I change nothing)

1. Merge the fix; it is correct. Add the doc caveat that the Normal-to-NM door is unchanged and `ResistGate` Hell is unreachable at the cap.
2. Raise to class-doc values (data): necromancer NM life 330 and sorceress 370 toward 380 or more; kit per class; Hell life floors.
3. Owner decision: give Hell a displayed resist term (my recommendation) or accept life-only.
4. NM readiness line: warn 20 / fail 0, or act-staged SME rows.
5. One `DisplayedResists` reader for combat, power, geargate; then re-review aggression.
6. Mode-keyed hardcore overrides for the door (section 7).
7. KB gaps for the SME base: a per-class NM/Hell life-at-clvl table measured from a fresh soak; Act-by-act NM merc table and hire-level rule; no sourced "safe resist at clvl N" exists (`resist-floors.md` section 4).
