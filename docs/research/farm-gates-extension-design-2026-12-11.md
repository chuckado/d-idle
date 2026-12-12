# Farm band gates: readiness extension design (2026-12-11)

> status: design note, docs only, no code, nothing run, nothing pushed. Tags: V = read in a file this turn (file:line or branch:path), S = secondary (a doc's claim), U = unverified or my reading. Classic 1.14d, Normal. Consumer: the 0.1.9 stack (branch `agent/w-farmgates2` 6ff2b95a2: `Gates`, `HeroStats`, `FarmBand.PickWith`, `farmHero`; held bandfix row `tamoe_pit2_late`). Owner decision 2026-12-11: keep minLife 126 / 168 (`docs/research/band-life-gate-prior-art-2026-12-11.md`, branch `agent/lifegate`). Nothing below changes those numbers.

## 1. Question

An SME advised, for the new Tamoe Highland + Pit 2 row: a Tome of Town Portal present, at least 6 healing potions, a mana floor for casters (60), merc alive, and a stricter Pit 2 split (U: recollection, `~/.cache/tick/ready-queue.md` "SME ON TAMOE/PIT 2 GATE"). Which of these should become `Gates` fields, given the bot already guards much of it?

## 2. What the bot already enforces (so a gate would duplicate it)

| SME condition | Existing guard | Where | Verdict |
|---|---|---|---|
| Town portal (scroll or non-empty tome) | `Input.HasTP` from `hasPortalSource` (`combat.PortalSource`: first scroll or non-empty tome; an empty tome is never a source; tp-debounce) | `internal/bot/resource.go:498-514`, `internal/combat/portal.go:11-30` (V) | exists, but only as part of `fullKit` and trip rules; "tome" specifically is not asked, a scroll counts |
| Healing potions count | `healingOf(in)` = belt HP+RV + pack HP+RV | `resource.go:112` (V) | exists as a count |
| Kit for a farm row | `Band.KitLevel` ("below this clvl only with a full kit") feeds `Step.KitLvl`; `fullKit(s)` = `healing >= campaign.FullKitPotions` AND `HasTP` (knob 4) | `plandata/farmband.go` Band, `bot/goal.go:327-333`, `docs/knobs.md:476` (V) | the row-level kit gate EXISTS: one data field `kitLevel` already says "this row needs 4 potions + a portal". Gate rows `kitLevel: 14` would express "tome/portal + N potions" with N from the knob, no new schema |
| Few potions: stay in the first field | `kitFloorWhy`: Normal, from clvl `kitFloor.fromLevel` 8, fewer than `potionsBelow` 4 healing potions: first field only, tiers open more (2 potions: 2 fields; farBelow 6 from clvl 10) | `bot/povertyfarm.go:178-200`, `admission.json:31-33` (V) | already blocks Tamoe (not the first field) below 4 potions |
| No portal + few potions (lean hero) | `leanHero`: Normal, no TP, `< noPortalLean.potionsBelow` (4) potions; `homeReach` then holds the hero to the first field and, from clvl 13 (`leanFarFromLevel`, constant), to the areas the kitFloor tier opens; `leanEntryWhy` holds entry below 60 percent life | `povertyfarm.go:99-108,111-134`, `resource.go:224-240`, `admission.json:34` (V) | a hero with no portal never gets Tamoe/Pit unless the tier opens it; redundant with a tome gate for the no-portal case |
| No potions at all | `povertyAreaWhy`: area monster level must be <= clvl - 3 (`noPotionGap`) when no healing potion | `povertyfarm.go:62-72` (V) | covers 0 potions |
| Town trips per hour | `resource.tripBudget` 3 per `tripWindowMin` 10 min: after 3 trips in 10 min a thin belt no longer sends the hero home | `docs/knobs.md:554-555`, `resource/beltplan.go:37` (V) | a rate LIMIT, not a farm-row verdict (see section 5) |
| Merc alive | `mercUp()` -> `task.MercAlive` is already passed to the picker as `PickOptions.Merc`; `town.mercReserve` keeps the revive price | `bot/plan.go:101-107`, `resource.go:516`, knobs 216 (V). `task.MercAlive` is assigned in production: `cmd/d2bot/d2dwire.go:100` (`guardMercHook`, every d2d build) and `cmd/d2bot/mercwire.go:158` (`w.AliveHook()` when `merc.enabled=1`), both from the d2d dump `merc.present` and `merc.dead` (`internal/d2dmerc/d2dmerc.go:84-98`); the dead flag is V on fixtures, live U. The memory backend never sets it (`mercwire.go:134-140`). Used as a row-selection input (`Merc`), not a gate. Real gap: `mercUp()` reads an unknown merc (`known=false`) as DEAD, because it drops the `known` bit (see section 6) | V (assignments by `git show` on the cited main lines; dead flag V fixtures, live U) |
| Mana | `Input.MaxMana`, `Mana`; mana potion belt rules (`resource/manaheavy.go`) and the tower guard's "route.towerKitMana" | `resource.go:28`, `knobs.md:487` (V) | no farm-row mana gate |

Result: tome/portal and potion counts are already enforced by the kit rules at the SAME numbers the SME asked for or close (4 vs 6 potions). A new `Gates.MinPotions: 6` would be a SECOND potion rule beside `kitFloor.potionsBelow` 4, `lean.potionsBelow` 4 and `campaign.fullKitPotions` 4: three knobs already, a fourth number that nobody keeps in sync. Recommended: do not add potions or portal to `Gates`; set the row's `kitLevel` and let the knob own the number. If the owner wants 6 for this row only, that is an argument for a per-row override (`minPotions`, below), not a global change.

## 3. What is missing

1. A MANA floor for a caster row: no farm-row mana rule exists. (Is it needed? U: a belt rule `manaheavy` keeps mana potions for caster builds; a max-mana floor says the build can cast, which `MinLife` does not.) Gap: V.
2. A TOME as opposed to a scroll: the kit tests accept a scroll. Whether a scroll-only hero should be refused Tamoe (a scroll is one cast; the hero can then not portal back) is a judgment: the lean-hero rule already treats "TP present" as the line. Not a gap in enforcement; a gap in intent (U).
3. An item/readiness gate on Pit 2 SPECIFICALLY (stricter than Tamoe): none; `kitLevel` and `Gates` are per row, so a split row works, but the stricter number is not yet known (section 8).
4. Merc alive as a farm-row gate: `Merc` only changes which plan row Pick takes, not whether a band row opens (U on exact semantics; band rows carry no merc field in the schema read, `farmband.go` Band: V).
5. Trips per hour as a row verdict (retire a row that costs too many trips): nothing; the budget only throttles a trip. It is a measured outcome, not a precondition (section 5).

## 4. Schema sketch (additive, default off)

New optional fields on `Gates` (all `omitempty`, absent or 0 means no minimum, like the existing five):

```json
"gates": {
  "minLife": 126,
  "minMana": 60,
  "minPotions": 6,
  "needTome": true,
  "needMerc": true
}
```

| Field | Type | Meaning | Reader |
|---|---|---|---|
| `minMana` | int | `MaxMana >= minMana` (the build can cast; 0 = none; a martial row simply omits it, so class specificity is per FAMILY row, as `minLife` already is: `families` split caster and melee) | `Player.MaxMana` |
| `minPotions` | int | healing potions (belt+pack, HP and RV) at selection time | `healingOf` |
| `needTome` | bool | a non-empty Tome of Town Portal (not a scroll) | pack scan; `combat.PortalSource` returns the item, its class says tome |
| `needMerc` | bool | merc present and alive | `mercUp()` / `d2.FindMerc(s)` |

Validation (extends `farmband.go:163` which already rejects an all-zero `Gates{}` and negatives): negative `minMana`/`minPotions` rejected; `needMerc`/`needTome` false is the zero value so an empty gates object is still rejected; `DisallowUnknownFields` already rejects typos (V, `ParseFarmBand`).

Defaults = off. A row that sets none of the new fields is byte-identical to today. Note the existing `Met` compares with `>=` on every field including the untouched ones (`h.Fire >= g.MinFire` with MinFire 0 passes for fire >= 0 only: a hero at -40 raw would FAIL a `minLife`-only row, because `-40 >= 0` is false). That is a latent bug in `Gates.Met` (V by reading `farmband.go` as printed: it compares every element unconditionally): a Nightmare hero with negative displayed resist (d2d basis, section 6) would fail the gate of a row that asked only for `minLife`. Fix in the same card: skip a field whose minimum is 0 (U that today's rows are unaffected: Normal rows with minLife only and displayed resist at 0 pass; a d2d Normal hero with a negative resist from gear is rare but possible).

## 5. HeroStats additions: what the readers provide

`HeroStats` today: `Fire, Cold, Lightning, Poison, MaxLife` (V, `farmband.go:36`, built by `farmHero(s)` from `Player.Resist` and `MaxLife`, `plan_farmband.go:113-121`, nil when `MaxLife <= 0`).

| Wanted | Source in the snapshot | Memory backend | d2d backend | Tag |
|---|---|---|---|---|
| MaxMana | `Player.MaxMana` (stat `StatMaxMana`, `d2/player.go:195`) | yes | yes (`d2dsrc/player.go`) | V memory read; d2d U (assumed same struct) |
| Healing potions | `resInput(s)` via `supplyCount(s)` from `s.Inventory.Items` in belt and inventory, needs `r.d.Catalog` | yes | yes (Inventory from the d2d dump) | V code path; known-ness: `known=false` when Catalog or Inventory is nil, then counts are 0: must fail closed, NOT read as "no potions" |
| Tome | pack item whose catalog class has `Tome` and a quantity stat 70 > 0 (`combat/portal.go:11-30`); `UnitStats` is the stats source (`r.e.Read.UnitStats`) | yes | yes (d2d sets stat 70 only when qty > 0, `portal.go:12-14`) | V (comment cites live i4 and d2d) |
| Scroll count | same scan, scroll class | yes | yes | V |
| Merc alive | `d2.FindMerc(s)` -> `Merc{Present, Alive}`; `task.MercAlive` (set in production, see section 2) | yes (units list) | `Snapshot.Merc *MercSheet` is "d2d dump only" (`snapshot.go:23`); d2d `merc.dead` flag feeds `task.MercAlive` | memory: V read; d2d: V on fixtures (`d2dmerc.go:84-98`), live dead-merc U |
| Resist | `Player.Resist` | RAW (stat sum) | DISPLAYED (panel, with penalty and clamp) | V per `player-resist-raw-vs-displayed-2026-12-11.md`: floors on resist are only meaningful once the basis is fixed; Normal has penalty 0 so a Normal row is basis-safe, a Nightmare row is not |

HeroStats extension (struct, not JSON): `MaxMana int`, `Potions int`, `Tome bool`, `MercAlive bool`, plus an `Known` bitmap or per-field `*int`/`bool` pairs so "not read" differs from zero. Today's `nil`-means-fail-closed is per whole reading; with several sources that can fail independently (Catalog nil, no stats reader, merc not read) one nil is too coarse. Proposal: `HeroStats` carries `Have uint8` flags (`HaveLife|HaveMana|HavePotions|HaveTome|HaveMerc`); `Met` fails closed when a gate field is set and its flag is missing; it never reads a stat the row did not ask for. `farmHero` builds the stats from `resInput(s)` so it reuses the bot's one supply count (no second inventory scan: `healingOf` is "the one healing count of the bot side", `resource.go:111`).

## 6. Fail-closed behaviour

- Row with a field set and the reading missing: the row is skipped, a one-time `slog.Warn` names the band and the missing field (as `plan_farmband.go:94` does today for nil hero).
- Row with the field absent: unaffected by missing readings of that field (today a nil hero skips only gated rows: V `plan_farmband.go:91-96`).
- Potion count from an unknown supply (`supplyCount` known=false) is "missing", not 0.
- Dying merc or a merc not yet read right after a load: skip for this pick, the pick runs again each loop (no latching), so a transient unknown does not strand the hero; the existing kit/poverty guards still apply.
- Real gap (V, `mercUp()` in `bot/plan.go:101-107`, `guardMercHook` in `cmd/d2bot/mercwire.go:1227-1245`): `AliveHook` returns `(false, false)` for an unhired, unread or dump-less merc, and `mercUp()` keeps only the alive bit, so unknown is read as DEAD and the stricter row is taken. A `needMerc` gate must read the `known` bit too (`HaveMerc` flag), or it will skip heroes whose merc was never read.
- Selection-time versus run-time: Gates decide whether the row is offered; they are not re-checked while the hero stands in the area (the trip and flee rules do that). A gate on potions would therefore only act at the moment of picking, and `kitFloorWhy` already acts every loop. This is the main reason potions belong to the guards, not to `Gates`.

## 7. Tests (runtime-red, two classes)

Per AGENTS.md (build flexibility) and the held runtime-red pattern (`plan_farmgates_runtime_test.go` via `FarmBandOverride`, V):

1. `plandata`: table test of `Gates.Met` for each new field: at the limit passes, one below fails, field absent never reads the stat, missing flag fails closed, `Gates{}` still rejected, negative rejected, zero-minimum no longer compares (the `Met` latent bug, section 4) with a hero at resist -40.
2. `bot` runtime-red: an embedded-override farmband with a gated row; build a real `Runner` snapshot (not a hand-set `HeroStats`) for a Sorceress (caster family) and a Paladin (martial family), each with: tome and 6 potions (row offered), no tome (skipped), 5 potions (skipped), merc dead (skipped), mana 59 vs 60 for the caster. The test must be RED on the branch without the `farmHero` wiring: set only `HeroStats` fields the real `farmHero` leaves zero. This repeats the `FarmBandOverride` trick of 6ff2b95a2.
3. Basis: a Nightmare row with a resist floor on both basis values (the test the resist doc already names, section "Test the gates branch should add"); out of scope unless the extension carries resists for a Nightmare row.
4. Interaction test: with `kitFloor` and `lean` active (4 potions, no TP) the gated row is not offered; with the gate off and `kitLevel` set the result is identical to today (guards against a duplicate rule that disagrees).

## 8. Data versus Go

| Change | Data | Go |
|---|---|---|
| Tamoe/Pit 2 row exists (areas, window, minLife 126/168, kitLevel 14) | `farmband.json` | none |
| Per-row numbers (`minMana`, `minPotions`) | `farmband.json` `gates` | field exists |
| New `Gates` fields, `HeroStats` fields, `Met` fix, `farmHero` wiring, validation | | `plandata/farmband.go`, `bot/plan_farmband.go` (small) |
| Knob-owned numbers (4 potions, kit) | knobs | unchanged |

Go work is small (about 60 lines plus tests, S) and sits on the stack that owns `farmband.go`: one owner per wave (`rules-short.md` 2), so it follows the w-farmgates2 merge, not a parallel branch.

## 9. Config hash impact

The config hash covers knobs and plan tables (`docs/process/ship-digest.md`: "identifies the knobs and the plan tables"; whether `farmband.json` rows count: U, to check with `go run ./cmd/effcfg --app` before and after). New fields are `omitempty` and unset on every shipped row, so a build with no row using them has identical JSON (V by construction of `omitempty`) and an unchanged hash. The hash moves only when a row sets one; the Tamoe/Pit 2 row itself already moves it. The ship digest (a separate identity) changes with any Go change: expected and report-only (`docs/process/ship-digest.md`). The constant `leanFarFromLevel` was kept out of data for this very reason (`povertyfarm.go:111-113`): do not repeat that, put `minPotions` in the row.

## 10. Effort

- Go: new fields, Met fix, farmHero + tests: about half a day for a worker (S, 1 card, owns `internal/plandata/farmband*.go`, `internal/bot/plan_farmband*.go`).
- Data: 2 rows (Tamoe, Pit 2 split) a few lines.
- Live measurement (below): 2 to 3 night runs (U).
- The cheaper path with no Go: ship the row with `minLife` plus `kitLevel` 14 and add nothing else until the measurements say the guards are not enough.

## 11. Measure live BEFORE adding Pit 2 gates

Setup: genuine played characters (no cheat writes: provenance rule), Normal, one caster and one martial, class and build as parameters; record in the run record with `writes after start: 0`. Per Pit 2 clear and per hour:

1. Life (current and max) at area entry, and the lowest life reached in the area; potions in belt and pack at entry and exit; potions USED per clear (healing and mana separately).
2. Town trips per hour (finished trips; compare with `resource.tripBudget` 3 per 10 min, whose breach means a thin belt is already throttled) and gold per trip against potion cost.
3. Deaths and flees per hour, merc deaths and revive spend (`town.mercReserve`), and whether the hero entered with a tome or scrolls.
4. Same numbers for Tamoe (SME: low danger) as the control, and the same hero at clvl 14 versus 17, since 126/168 is fixed at the first level (`band-life-gate-prior-art`: "126 / 168 for the whole band").
5. The SME's claim that casters are 150-200 life at clvl 14-17 (U): record real max life at entry for the first 10 runs; if the median caster sits at or below 150, 126 admits weak heroes and the number is wrong; if above 200, it is a no-op.
6. Fail criteria to write BEFORE the run: more than 3 trips per hour fails the row (SME suggestion, U); define "potions per clear" at which 6 potions is not enough (e.g. a hero entering with 6 and leaving with under 2).
7. Resist basis: record `Player.Resist` and the panel value on the memory and d2d backends for one Normal hero (penalty 0, so equal; confirms nothing breaks before Nightmare rows).

Do NOT add `minPotions: 6` or `needTome` until items 1 and 2 show the guards (`kitFloor` 4, `lean` 4) let heroes in who then burn out.

## 12. Questions for the coordinator

- Resolved (V, probe `docs/probes/merc-alive-wiring-2026-12-11.md` on branch `agent/mercalive`): `task.MercAlive` is assigned in production (`cmd/d2bot/d2dwire.go:100`, `cmd/d2bot/mercwire.go:158`), so a `needMerc` gate is not dead code. Open question: whether `mercUp()` should keep the `known` bit before any merc gate ships (section 6).
- Should the `Gates.Met` zero-minimum bug be fixed in the held stack even if no new fields ship? (a one-line fix; no shipped row affected; U.)
- Glossary: "raw resist" versus "displayed resist" (proposed by the resist doc), not edited here.
