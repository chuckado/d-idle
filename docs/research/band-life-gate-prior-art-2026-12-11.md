# Life gate for the Tamoe Highland + Pit 2 farm band: what the existing art says (2026-12-11)

> status: research, docs only, nothing applied, nothing run. Owner asked "what does the existing art say, follow it". Tags: V = read in a file this turn (file:line), S = SME advice quoted from a doc, U = unverified or my reading. Paths marked [held] are outside this tree: `~/.cache/tick/held/` (bandfix, past30b) and branch `agent/w-farmgates2` 6ff2b95a2. Classic 1.14d, Normal.

## 1. The documented rule

| Item | What it says | Where | Tag |
|---|---|---|---|
| Rule text | "Life (clvl 31 to 45): Normal Act 4/5 caster 9 x clvl, melee 12 x clvl; Nightmare Act 1 (clvl 38 to 44) 10 x clvl caster, 13 x clvl melee" | `docs/research/clvl31-45-sme-answers-2026-12-10.md:48-51`; band row `:63` "life at least caster 9 x clvl or melee 12 x clvl" | V quoted; numbers U by the doc itself (`:67` "U for the life numbers (class and gear dependent; calibrate from the first soak)") |
| Who decided | the d2-sme role (advice, "recommendations; all U numerically", `:44`, status banner `:3`). No owner decision: `docs/decisions.md` has no line on it (grep 9 x / sme3145 / life rule: 0 hits) | | V |
| Carried into the farm-band plan | gap doc table "31-35 ... life 9 x clvl caster / 12 x clvl melee ... U life" | `docs/research/farmband-past30-gap-2026-12-10.md:27`; schema proposal `lifePerClvl {"caster":10,"melee":13}` at `:19` | V |
| Nightmare rows built from it | past30b [held]: Sorceress 38 gives 380, 40 gives 400; Paladin 38 gives 494, 40 gives 520 (10x / 13x at the row's FIRST level); doc says "life 10 x clvl (Sorceress) or 13 x clvl (Paladin) at the row's first level" | past30b.patch `:577,:597,:621` (minLife), README table | V |

So the 9x / 12x rule is an SME rule written for clvl 31-45. It was never written for clvl 10-30. Convention in use by the held patches: value = factor x the row's first clvl.

## 2. What existing rows use at clvl 10-30

- Shipped Normal farm bands (`internal/plandata/farmband.json` on main and on 6ff2b95a2): ZERO `minLife` (grep count 0; the `Gates` schema with `MinLife` exists only on 6ff2b95a2, `farmband.go:20,32`). Black Marsh, Stony Field, Tamoe, Catacombs, Jail etc. have no life gate: V.
- Only gated farm rows anywhere: bandfix (two rows, 126 / 168) and past30b (four Nightmare rows, clvl 38+). None between clvl 14 and 37 except bandfix. V.
- Road admission rows (not farm bands; `internal/plandata/admission.json`, evidence tag "SME ballpark 2026-11-26 (U)"): Act 2 sewers melee 120 / caster 130 (`:12`, clvl 14 / 16); halls, palace cellar, maggot lair melee 160 / caster 90 (`:13,15,16`, clvl 20 / 22); claw viper temple 180 / 100 (`:14`); ancient tunnels 200 / 120 (`:18`); tombs and arcane 220 / 150 (`:17,19`); Duriel lair 220 / 220 (`:20`). No fixed ratio to clvl: the caster numbers are lower than melee except Duriel. V numbers, U meaning.
- Knob `route.towerMinLife` 150 (no merc, clvl 15): "U: SME number" (`docs/knobs.md:489`). Barracks floors default 0 (`:495-496`). V.
- Level-plan proposal (research, unmerged cards): `minLife` = table (no-gear) life at the band's entry clvl, rounded down to 5 (`docs/research/levelplan-four-classes-2026-12-11.md:157,169,181,193`); table life at clvl 15 is Sorceress 208, Necromancer 180, Druid 196, Assassin 243, Amazon 258 (`:99-108`, V arithmetic, start life U). That doc says a table-life floor "catches only an off-plan hero" (`:75`). A competing rule, proposed not adopted.

There is no per-row-id list of minLife for Catacombs, Black Marsh, Stony Field: those rows carry no gate (above). Martial no-gear life at clvl 14 is not tabulated in the repo (U).

## 3. Is the bandfix patch consistent?

Patch [held] `bandfix-farmband.patch:120,141`: `minLife` 126 caster, 168 martial, band clvl 14-17, `why` cites "life 9 x 14 ... 12 x 14 (sme3145 life rule, U)" (`:123`). 9 x 14 = 126 and 12 x 14 = 168: arithmetic V. Consistent with the documented rule and with the held convention (factor x first clvl). Two honest caveats:

1. Extrapolation: the rule was written for 31-45; applying it at 14 is my/the patch author's step (U). 126 is about 64 percent of a Sorceress's no-gear table life at clvl 14 (about 196 by interpolating 172 at 12 and 208 at 15, `levelplan...:104-105`; U), so it is a low floor, which fits "insurance, not the answer" (`:75`).
2. Single value for a 4-level band: at clvl 15, 16, 17 the rule applied at the hero's own clvl gives caster 135 / 144 / 153 and martial 180 / 192 / 204. The held convention (past30b) fixes the floor at the row's first level, so 126 / 168 stays for all four levels (a slightly easier gate later in the band). Both readings are in the rule's spirit; the first-level one is what the held patches do.

## 4. The SME's new advice against that rule

Per the brief (150 caster / 220 martial, tome, 6 potions, 60 mana; I only have this from the brief, not a file: recollection, U):

- 150 and 220 are about 10.7x and 15.7x clvl 14; they are NOT 9x / 12x. They match no clvl-31-45 rule. 150 equals `route.towerMinLife` (`docs/knobs.md:489`) and the Necromancer Andariel floor (`docs/andarielsme.md:8`, number from the diagnostic run, U); 220 equals the tombs / Duriel melee floor (`admission.json:19-20`), a clvl 24+ road. They read as boss-road floors reused for a clvl 14 field.
- Item and mana gates: no farm band has one. `Gates` holds only minFire, minCold, minLightning, minPoison, minLife (`levelplan...:71`); supply and mana are listed as gaps the schema cannot express (`:81`, "Gates has no supply field"). Admission rows and the Andariel gate do carry a kit (`admission.json:8-20`, "kit": healing, portal; `docs/andarielplan.md:110` "kit 8 healing ... mana, tome"), and the past30b tests use `FullKit`, but that is the road and boss layer, not `gates`. A tome, 6 potions and 60 mana need a Go card (new Gates fields), not a data edit.

## 5. Conclusion

The existing documented rule (SME, U, clvl 31-45 extended downward) gives 126 for casters and 168 for martial at clvl 14, and, taken at the hero's own clvl, 135-153 / 180-204 at 15-17 (held convention: 126 / 168 at the first level for the whole band). The bandfix patch is consistent with it: no change required.

If the owner prefers the SME's newer 150 / 220: replacement numbers would be `"minLife": 150` (caster family) and `"minLife": 220` (martial family) in the two `tamoe_pit2_late` objects and the `why` text and test thresholds (150 / 220 enough, 149 / 219 low), but that departs from "follow the existing rule" and the tome / potion / mana parts cannot ship as data. The held patch was not edited.
