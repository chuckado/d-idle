# Mercenary is player-managed until the Andariel kill: spec and card set (2026-12-10)


> status: CORRECTION 2026-12-11 (card mercprice): the "360" Desert price quoted below is impossible (the live hire paid 350; prices step 350, 402, 455, 507 ...), and the bot's "1000 gold" for the Act 2 hire is a purse gate, not a price (real Desert price 350 to 875 at clvl <= 20). Real ranges per act and difficulty: docs/research/merc-hire-price-correction-2026-12-11.md (V run of the hire reader's table model, docs/research/merc-hire-reader-2026-12-11.md). The rest of this doc stands.

> status: spec, docs only (card mercspec, TASK-51500). Nothing built, nothing run live. Decision: owner 2026-12-10 "Mercenary, player manages at first, unlock auto revive at Andariel" (memory `d2-merc-player-managed-until-andariel`, S: outside the repo). Tags: V = read at the cited file:line in this tree or fetched, S = secondary doc or source, U = unverified. Classic 1.14d, not D2R; D2R-only facts are flagged. Companions: `docs/research/merc-and-sellprompt-2026-12-10.md` (#2819), `docs/research/earned-hero-broke-2026-12-10.md` (#2820), `docs/research/earned-run-player-standin-2026-12-10.md` (#2817).

## 0. Summary and what the decision does not say

The player decides who is hired, when, and when a dead merc is revived; the bot executes (it is the only thing that can click in the game). The bot's own merc handling (free Rogue claim, Act 2 hire, auto revive, replace, rehire) turns off in the packaged app and comes back as one earned automation, `auto_merc`, at the Andariel kill. Nothing in the repo today is a player Hire action; revive already is one.

Three things the decision text does not settle, listed again in section 9: the free Rogue (ADR 0036 item 1 lists "the free Rogue from Blood Raven" as always automatic, V `docs/adr/0036-idle-vs-play-balance.md` item 1; the decision says the bot "does not auto-claim"), and which later feat unlocks the automated buy-best hire (section 4.1). The grandfather question is closed (owner 2026-12-10, option B, section 6).

## 1. The player's actions and the game's rules

### 1.1 Who hires what in Normal (classic 1.14d)

| Act | NPC | Merc | Gate to hire | Aura or skill at hire | Source |
|---|---|---|---|---|---|
| 1 | Kashya | Rogue Scout (Fire or Cold Arrow, Inner Sight) | clvl 8, or the second Act 1 quest done (V Arreat Summit via Wayback, `docs/sme/mercenary.md` section 2); the "9" claim is S | arrow type only, no aura | V sme section 1 |
| 1, free | Kashya | one Rogue as the Blood Raven reward, only if no merc is employed (hiring one for gold first forfeits it) | Blood Raven dead | as above | V AB (Amazon Basin Rogue page), sme section 2 |
| 2 | Greiz, Lut Gholein | Desert Mercenary, one aura by type: Normal Combat = Prayer, Defensive = Defiance, Offensive = Blessed Aim | arrival, no quest | the three above | V hireling table, sme section 1 |
| 3 | Asheara, Kurast Docks | Iron Wolf (Fire, Cold, Lightning caster) | arrival; the free Iron Wolf as a quest reward is S and D2R-sourced | none | S, sme section 2 |
| 5 | Qual-Kehk, Harrogath | Barbarian | after the Rescue on Mount Arreat quest | none (Bash, Stun) | V ARR |
| 4 | Tyrael | none to hire; revive only | n/a | n/a | V ARR |

Ormus (Act 3) is not a hireling NPC: the brief's guess does not hold (V against the table above). The five NPCs the revive code talks to are Kashya, Greiz, Asheara, Tyrael and Qual-Kehk (V `docs/merc-wire.md`, Reviver row). Only the Normal tiers matter for this spec; Nightmare and Hell tiers have different auras (Desert Nightmare: Thorns, Holy Freeze, Might; Hell: back to the Normal three) and are not offered before the player reaches them (V sme section 1). The merc's offered level follows the player within 5 levels since 1.11 (S AB); the exact rule is U and needs a live read of the window.

Acts 3 and 5 hires are out of scope for the first cut: the bot has no hire step beyond Act 2 (the knob `campaign.hireGoldAct2` has Act 3 and Act 5 siblings at 1500 and 20000, V `internal/env/tuning_route.go:15,54`, but only the Act 2 step exists in `internal/task/act2.go:436`). The API takes an `act` so they can be added without a new route.

### 1.2 Price, revive, dismiss (game rules)

- Hire price: factor x (15 d + 100)/100 with d = offered level minus the row's level (S, `internal/merc/formulas.go:11-14`, `docs/sme/mercenary.md:44`). One live datum: Normal Desert factor 350 showed 360 at clvl 13 and paid 360 (V live, `docs/town.md:63`). The Rogue's Normal factor is 100 (Fire) or 150 (Cold) (V table). The window always shows the real price; nothing is quotable before the window is open (section 5).
- Revive price: `min(level^2 / 2 x 15, 50000)` is S (D2R page, assumed the same in 1.14d; `docs/sme/mercenary.md` section 3); the cap 50000 is V ARR. The payment is whatever the NPC takes (`docs/merc-wire.md`, policy section). U: no revive quote was ever read live.
- **Dismiss does not exist in the game**: "No dismissal ... Replacing = hire a new one (old retires, its worn items are gone: remove them first)" (V ARR via `docs/sme/mercenary.md` section 3). So there is no Dismiss action. The only way to lose a merc is to replace him with a hire, which destroys his gear and level. This spec offers no Replace verb in the first cut (open question Q6); a hire request while a merc is owned is refused with a reason.

### 1.3 The three player actions

| Action | Route | Exists today | Notes |
|---|---|---|---|
| **Revive** | `POST /api/merc/revive {}`, `POST /api/merc/cancel {}`, `GET /api/merc` (`watch.merc/1`) | yes, built offline, not verified live (V `docs/merc-revive.md`, `internal/watch/mercapi.go:14-15,69-71`, `internal/merc/playerrevive.go`) | Request, bot walks home at a safe moment, the existing revive step pays. The gold bar is the policy's (`merc.reviveGoldMult`, reserve, hourly cap), so a request can be refused for gold. Keep as is. |
| **Claim the free Rogue** | `POST /api/merc/hire {"npc":"kashya","free":true}` | no | Same verb as Hire with the free flag; the bot talks to Kashya and the game grants her (V-d2d: grant on opening Kashya's menu, `docs/merc-wire.md`, claim section). Allowed only while no merc is owned and Blood Raven is dead. |
| **Hire** | `POST /api/merc/hire {"act":2,"aura":"defiance","maxPrice":N}` | no (V: `grep -i hire internal/watch/*.go` finds only card text, `internal/watch/cardtext.go:156`, per #2819) | See 1.4. |

Revive is the existing desk; the new work is Hire and the gating of the bot's own handling.

### 1.4 Hire as two steps (proposal, U)

The price is only visible in the hire window (section 5), so a one-shot "hire now with a price cap" works only if the player types a cap blind. Proposal: two-step, same request model as revive (one request at a time, queued, doing, done, failed, cancelled; V pattern `internal/merc/playerrevive.go:14-40`):

1. `POST /api/merc/hire {"act":2}` with no aura: the bot walks home at a safe moment, opens Greiz's window, reads the rows, closes it, and stores `offers[]` (name, level, aura, price, life) in `GET /api/merc` (`offers`, plus `offersAt`). A needs row "Greiz offers three mercenaries" appears.
2. `POST /api/merc/hire {"act":2,"row":<index from offers>}` hires that row if it is still at the same price and the purse covers price plus the kit reserve; the order of rows changes between visits (V `docs/town.md:63`), so the bot re-reads the window and matches by aura and level, never by index alone; a mismatch fails with "the offer changed" and keeps the stored offers fresh.

Cheaper variant for the first cut: step 2 only, `{"act":2,"aura":"defiance"}`, the bot picks the best matching row (reusing `merc.AuraPrefs` and `ShouldHire`, V `cmd/d2bot/mercwire.go:612-625`) and refuses above the purse. Open question Q4.

## 2. Needs-you rows (names, text, when)

A needs row is a `watch.GlanceNeed{ID, Kind, Sev, Text, Sub, Actions[]}` with each action a `{Label, Post, Body}` verb (V pattern `cmd/d2bot/vaultkeep.go:258-270`, which also gives the mute: "Not now" posts a dismiss that mutes about 30 minutes, `internal/vaultkeep/sell.go`, U exact constant). Rows appear only while `merc.auto` is 0 (before the unlock); after it the bot handles the same cases and the rows stay silent.

| id | kind | Raised when | Text (draft) | Verbs |
|---|---|---|---|---|
| `merc:dead` | `merc_revive` | merc known dead (reader Alive false, Owned true: `internal/d2dmerc` reader, V `docs/merc-wire.md` Reader row), Sev warn | "Your mercenary is dead. Revive costs about {price} gold; you hold {gold}." (price is the quote the desk already computes, `GET /api/merc` `price`; U live quote) | "Revive" (POST `/api/merc/revive`), "Not now" |
| `merc:claim` | `merc_hire` | Blood Raven dead and no merc ever owned, Sev info | "Kashya offers a free Rogue for killing Blood Raven. Take her now?" | "Take her" (POST `/api/merc/hire {"npc":"kashya","free":true}`), "Not now" |
| `merc:hire` | `merc_hire` | no merc owned, Act 2 reached, gold at or above the estimate (Normal Desert factor 350 gives about the live 360, V live `docs/town.md:63`; the estimate is the formula S, level uncertain, U) | "You have no mercenary. A Desert Mercenary at Lut Gholein costs about {est} gold." | "Look at offers" (step 1 POST), then after the scout "Hire <aura> level L for P gold" per row (step 2), "Not now" |
| `merc:hirewait` | `merc_hire` | the scouted offers are older than one town visit (U) | none; the row is replaced by `merc:hire` | n/a |

Rules: one merc row at a time (dead beats claim beats hire), never while a request is queued or doing, and `Sev` never above warn: a missing merc does not stop the hero (section 3). The row must not repeat after "Not now" until the state changes (death, level up, new act).

The existing `Merc` health light (alive, dead, none; V `internal/watch/glance.go:110`, `cmd/d2bot/glancewire.go:83-95`) stays as is. The stand-in doc already counts rows 12 and 13 of its action table as the merc surface (V `earned-run-player-standin-2026-12-10.md`, table).

## 3. Bot behaviour

### 3.1 Before the unlock (`merc.auto` 0)

The bot never claims, hires, replaces, rehires or revives by itself. Gates, one predicate `mercAuto()` read at each:

| Place | Today | Change |
|---|---|---|
| Free Rogue claim step | `claimNodes`, `Need: ClaimNeeded(w)`, optional (V `internal/task/claim.go:63-87`) | `Need` false unless a player claim request is open; the request runs the same `MercClaimer.ClaimFreeMerc` |
| Act 2 hire step | `mercNodes` Need `ItemMercenary == 0 && Act >= 2`, ready at `hireGold(w,0,1000)` (V `internal/task/act2.go:436-446`) | `Need` false unless a hire request is open; Do reads the player's row or aura instead of `DefaultMercAura` (`act2.go:456-465`) |
| Legacy chore | `mercLegacy` returns "hire" at gold >= `bot.MercHireMinGold` (V `internal/bot/resource.go:403-420`) | returns "" |
| Town chores | `mercTown.Chores`: HireStep, ReviveStep (V `cmd/d2bot/mercwire.go:1019-1024`); `ReviveFirst` before the shop (`mercwire.go:741-750`); `mercReviveHook` after repair (`mercwire.go:~1030`, U exact line); `rehireStep` (`mercwire.go:840`) | each step runs only for an open player request; the request path already reaches `reviveStep` (V `docs/merc-revive.md`, "What it is") |
| Gold-farm detour | `bot.MercGoldFarm` limits areas while the merc is dead or missing (V `docs/merc-wire.md`, policy section) | off while `merc.auto` is 0: the bot must not change its route to earn a revive the player has not asked for (U: confirm it is not reached with `merc.enabled` 1 and auto off) |

`merc.enabled` stays 1: the reader, the route-guard hook and `GET /api/merc` must keep working with the policy off (V `docs/merc-wire.md`, ON table). Only the actions go behind `merc.auto`.

### 3.2 Without a merc: floors and survival (V, with the Andariel caveat)

- No merc is a supported state, not a fault. The route guard raises the Andariel floor only for a known-dead owned merc, never for none: `task.MercAlive` answers only for an owned merc, so none leaves the floor at the no-merc value (V `docs/merc-wire.md` Route-guard row; `internal/task/gate.go:93-99`; `internal/bot/routeguard.go:114-116`; `internal/task/route.go:133-146`, `routeMercOK` at :210).
- Floors in Normal: Andariel 11 without a living merc, 10 with one (V `internal/env/tuning_boss.go:7-10`, user 2026-11-24); a dead or unknown merc counts as none (V `internal/task/gate.go:99`). The Monastery, Countess and Imbue guards have the same two-column shape (V `internal/task/world.go:171-202`, knobs `route.monasteryMinLevel` and `...Merc`, `internal/env/tuning_route.go:30-32`). The boss hold line prints `merc=none|dead|alive` (V `gate.go:179`, `route.go:144`).
- The earned runs did have a merc (the free Rogue, claimed at Blood Raven), and still died on the Andariel road: #2820 found the merc dead for most of the Andariel window, so those attempts already ran at `merc=none/dead` (V #2820, section 3). A hero that never claims her is the same state from the start, with the loss of her damage and decoy before then. Whether a Normal Paladin or Sorceress still reaches clvl 11 without her at the pace of the earned runs is U: it needs a stand-in run with `merc.auto` 0 and no tap (section 7).
- Nothing in the bot waits for a merc: the claim step is Optional so it can never block the campaign (V `claim.go` `Optional: true`), and the hire step is not marked blocking in the route data (U for the Act 2 chain, check that `mercNodes` does not gate Act 3 travel).

### 3.3 After the unlock (`merc.auto` 1, hero or account earned)

- Auto revive: the existing step, within the existing policy: `merc.reviveGoldMult` (1), `merc.reviveReserveLow/High/Clvl` (0, 50, 13), `merc.reviveMaxPerHour` (2), `merc.stopDeathsPerHour` (3), `merc.stopGoldMult` (5) (V defaults `internal/env/tuning_merc.go:31-33`). #2820 shows that cap still allowed 22 revives for 19,380 gold in one run (V #2820 section 1). The unlock must therefore not ship the revive loop unchanged: add a purse guard, `merc.reviveMaxPursePct` (proposed name; no value invented here, the owner or a probe sets it from #2820's ledger), so a revive may not take more than that share of the held gold (carried plus stash) in one go. Q3.
- Hire stays a manual player activity after this unlock (owner follow-up 2026-12-10). The automated "buy best" hire is a LATER, separate unlock (section 4.1, card 9, Q2); until it exists no flag turns the bot's own hire step back on, `merc.auto` 1 covers revive only (and the claim per Q1).
- The free Rogue claim after the unlock: see Q1.
- The player verbs stay available after the unlock. A player Revive request still goes through the same desk, so they never disagree (V `docs/merc-revive.md` first paragraph).

## 4. The unlock record

- **Entry**: a fourth catalog row in `data/unlocks/automations.json`: `id: auto_merc`, title "Mercenary care", text "The hero revives his mercenary by himself within a gold limit.", `unlock_text` "Kill Andariel to unlock mercenary care", `feat {kind: boss_killed, boss: andariel, difficulty: 0}`, `knobs {"merc.auto": 1}` (V shape of the three rows, `data/unlocks/automations.json`). Catalog validation accepts only Baal (V `internal/automation/automation.go:87`), so the validator takes a boss list (baal, andariel) and the detector generalizes `quest.BaalDead` (V `internal/automation/gate.go:192`) to a per-boss reader.
- **Feat detection**: Andariel dead in Normal, from the quest word of `sisters_to_the_slaughter`. The quest table row is tagged U and `internal/quest/dialog.go:101` says its Cond is wrong ("U fix: sisters_to_the_slaughter bit 0", decomp67, `docs/research/decomp67-act-hop-2026-12-10.md`, S). Needs its own live or save check, as `docs/automation-unlocks.md` says of the Baal word (U, not run).
- **Hero and account scope**: hero unlock on the first kill; the account rung (same feat counting 3, hardcore weight 2, `account_heroes` 3 in the catalog) is copied by default; the owner may want a lower rung for a care feature (Q5). Ledger: `<data dir>/account-feats.jsonl`, switches `<instance state dir>/automation.json` (V `docs/automation-unlocks.md`, "Where things live").
- **Shown**: `GET /api/automation` lists every catalog row, locked with progress or unlocked with the hero's switch (V `internal/watch/automationapi.go:12-20`); a new row appears there and in Settings, Automation with the "unlock_text" while locked. `release/features.json` marks it `unlock` and `effcfg --app` lists it locked (V `docs/automation-unlocks.md`).
- **Lab**: Proving Ground and measured runs keep `merc.auto` 1 by default (the lab lays every unlock, row `app.preset-fresh-andariel`; `DIDLE_DEV=1` unlocks all), so G1 rows and the Andariel table do not change (V `docs/automation-unlocks.md`, last bullets). Earned stand-in runs set `merc.auto` 0 on purpose (section 7).

### 4.1 Future unlock: automated buy-best hire (separate card, not 0.1.9 scope)

A second catalog row, `auto_merc_hire` (knob `merc.autoHire`, default 0; the lab lays 1 like every unlock so G rows keep today's behaviour), turns the bot's Act 2 hire step (later Acts 3 and 5) back on in place of the manual verb.

- **What "best" means (proposal, U)**: from the offers of the open hire window in the current difficulty (offers differ per difficulty: Normal Desert Prayer, Defiance, Blessed Aim; Nightmare Thorns, Holy Freeze, Might; Hell back to the Normal three, V `docs/sme/mercenary.md` section 1), take the best aura by the existing rank (`merc.AuraPrefs`, `merc.AuraRank`, V `internal/merc/policy.go:101-123`), then the highest level, subject to price <= gold held minus the kit reserve (`merc.kitReservePct`, V `docs/merc-wire.md` policy section) and the hero owning no living merc (replacing through `merc.swapGainPct` stays out of this cut, Q6). The tier order across acts is a data table, not a Go literal (build-flexibility rule); the owner confirms it.
- **Candidate unlock points (owner picks, TBD)**: (a) Duriel killed (Act 2 boss, where the Desert Mercenary is what a player buys); (b) Mephisto killed (Act 3, when Iron Wolf and Act 5 hires matter); (c) first Nightmare entry (the aura table changes there and a bad automatic pick costs far more); (d) Baal on Normal, the rung of quest auto-start and vault tidy (V `data/unlocks/automations.json`). Recommendation (a): it follows the revive unlock in play order and the price is still small (live 360 gold, V `docs/town.md:63`).
- **Needs** a working `Offers()` (section 5, card 4), otherwise "best" cannot be chosen, and a feat detector for the chosen boss (U, same class of live check as the Andariel word). Hash-changing; a later release.

## 5. The hire window reader

What a player Hire needs from the game, and what exists:

| Need | State | Source |
|---|---|---|
| Open Greiz's window from town | works by hand: Talk / Hire / Cancel menu, `MercMenu`, `PickLine(1,3)`, hover x 400, click row | V live `docs/town.md:63` |
| Read rows (name, level, life, defence, cost, type text) | the window shows seven rows "Name - Lvl - Life - Def - Cost" with the type text under the name; **the type is not in memory** and the row order differs per visit | V live `docs/town.md:63` |
| `Offers()` in the bot | `d2dmerc.Reader.Offers()` always errors (no window reader on d2d); no `merc.Reader` for Game.exe | V `docs/merc-wire.md` (Reader row, Plan for the original game) |
| Price before paying | Kashya's menu "hire" line may carry no price; the quote may only appear in the window (U) | `docs/merchire.md` Risks |
| Own merc state (alive, class, level, life) | `d2.FindMerc` over the unit table (classes 271, 338, 359, 561); level stat 12, life stats 6/7: never read live; a dead merc has no unit in town, only a client flag (address U) | S/U `docs/merc-wire.md`, Plan for the original game |

So the reader is the main unknown. Options, ranked:

1. **Read the window text from the screen layer the bot already uses for NPC menus** (the "Resurrect %s" line is read from menu text, not memory, per `docs/merc-wire.md` Plan item 2). For the hire window this needs an OCR or a string read of the seven rows; U that the game exposes them as text objects. This is a Game.exe probe, not a decision: card mercwin (section 8).
2. **Memory**: the 1.14d client holds the hire rows in a client merc record fed by a packet (0x81 for the own merc; the offer list structure is U). `docs/d2-1.14d-memory.md` lists the Merc panel `0x24`, `MercLayout` `0x3BCD4C` and the NPC menu `0x08` (V `docs/d2-1.14d-memory.md:210`, `:439`), which give where the panel is drawn, not what the rows are. U for anything beyond layout.
3. **Blind pick (fallback)**: click the first row whose type text matches by hover tooltip; the gold delta after the click is the only price proof (V live: gold 20000 to 19650 for a row that said 360).

Whatever the source, the reader records per row: name, class, aura, level, price, row index (the `merc.HireOffer` fields, V `internal/merc/types.go:105-112`), and never hires on a read it could not verify (price above purse, unknown aura): the existing `ShouldHire` verdicts already fail closed on that (V `mercwire.go:612-625`).

## 6. Knobs, hash, migration

| Knob | Meaning | Default | Notes |
|---|---|---|---|
| `merc.auto` (new) | 1: the bot claims and revives by itself; 0: only player requests act. Hire is manual in both states until the buy-best unlock (`merc.autoHire`, 4.1) | Tuning 1; the app preset lays 0 in `DIdleTuning`; `auto_merc` lays 1 when earned | follows the `gearDecisions` pattern (V `internal/apppreset/apppreset.go:44-57`, comment: earned automations are not in the preset) |
| `merc.reviveMaxPursePct` (new, name proposed) | most of the held gold one revive may take, once auto | owner or probe, not set here | Q3; a [dark-launch] knob if shipped off |
| `merc.enabled` | 1 | unchanged | reader, hook, status stay on |
| `merc.reviveMaxPerHour`, `merc.reviveGoldMult`, `merc.reviveReserve*`, `merc.stop*` | unchanged | unchanged | the policy the auto path and the player request share |
| `campaign.hireGoldAct2`, `bot.mercHireMinGold` | gold floors of the bot's own hire | unchanged | read only under `merc.auto` 1; a player hire uses the purse and `merc.kitReservePct` |

- **Config hash**: hash-changing. The hash covers every knob value and the three automation rows (id, unlock text, knobs; V `docs/research/config-scope-2026-12-10.md` section 1.3, file `internal/effcfg/effcfg.go`), so a new knob and a fourth catalog row change it. Ship in 0.1.9 with the other hash-changing Group 2 work (V release split, `docs/decisions.md` 2026-12-10 release-split line); not Group 1.
- **Migration, existing saves (closed: owner 2026-12-10, option B, no grandfathering)**: the rule applies to every hero from the next build. A hired merc is part of the save file (V, game rule), so there is no data to migrate; the question was whether to dismiss him. The game has no dismiss (V ARR), so a migration could only destroy him by forcing a replacement, which would also lose his gear and level. Decision of this spec (recommended, least surprising for the single playtester): **do not dismiss; only stop the bot managing him.** The hired merc stays, keeps working, and is treated like any other: no auto revive before the Andariel unlock; if he dies the `merc:dead` row asks the player to Revive (one tap, existing desk). No migration code, no per-hero flag. The claim and Act 2 hire steps are already not needed for a hero that owns a merc (V `act2.go:436-446` Need, `claim.go` ClaimNeeded), so nothing else changes for him.
- **Release notes**: the preset change is user-visible ("your mercenary is yours to manage") and needs a CHANGELOG line at release (generated, not written here).

## 7. The earned-run stand-in

- Earned and measured runs lay `merc.auto` 0 on purpose, then the tapper plays the player's part, as for quest Start and the vault prompt (V #2817 design: `needs` pass over `/api/glance`, answer the row's own `post` and `body`, key taps by `needs[].id` plus body hash; `cmd/d2scenario/tap.go`). Rows the stand-in may tap, by #2817's classes:
  - `merc:dead` "Revive": earned-neutral, when the desk row is enabled (the desk already enforces the gold bar, reserve and cap). Caveat from #2820: unlimited revive taps reproduce the drain of 22 revives for 19.4k gold, so the tapper carries its own cap per game hour from its row config (a config field, no value here).
  - `merc:claim` "Take her": earned-neutral (free, the game's reward). Class assigned by the owner (Q1).
  - `merc:hire` (scout, then a row): strategy class, NOT allowed in an Earned row until the owner answers D1 of #2817 (V `earned-run-player-standin-2026-12-10.md`, owner decisions D1). A run that taps it is reported "Earned, scripted strategy: merc hire".
- Label: unchanged. A stand-in that taps a row the app itself offers is the same label with the taps declared (V #2817 section on comparability). The change that matters is that `merc.auto` 0 changes what an Earned run is, so old Earned evidence (auto merc) and new (player merc with taps) must not be mixed in one comparison; the ledger line "merc taps: N claim, N revive, N hire" goes into the run record (U field name).
- Without taps and `merc.auto` 0 a hero has no merc; that run is a different row, not a stand-in. Its purpose is the section 3.2 question (U).

## 8. Tests plan (two classes) and cards

Tests, each run for the default Sorceress and one non-caster (Paladin), per the build-flexibility rule in AGENTS.md; all offline with `mem.Fake`, fake `merc.Reader`/`Actor`, recorded dump fixtures (V pattern `internal/d2dsrc/testdata/dump_head_*.json`):

1. `merc.auto` 0: no claim, no hire, no revive across a full town visit with a dead merc and enough gold; the claim and Act 2 steps report not needed; the legacy chore returns "".
2. `merc.auto` 1: today's behaviour unchanged (golden of the chore report; the lab hash and G1 rows unchanged when the knob stays 1).
3. Player Revive request with `merc.auto` 0 still revives (existing `TestMercRoutesGatesAndGoldens`, V name in `docs/merc-revive.md`), and a request refused for gold produces the `merc:dead` row text with "need N more gold".
4. Hire request: state machine (queued, doing, done, failed, cancelled), refused when a merc is owned, refused above the purse, "offer changed" on a reordered window (fake window with shuffled rows).
5. Needs rows: raised and cleared per section 2 conditions, never while a request is open, mute after "Not now" until the state changes; rows silent once `merc.auto` 1.
6. Unlock: `auto_merc` locked until Andariel Normal dead on save evidence, hero and account scope, hardcore weight, switch off persists; catalog validator accepts andariel and still rejects unknown bosses.
7. Route guard: no merc yields the no-merc floor (11), dead owned merc the same, living merc 10 (V constants), for both classes through the table, no class literal in Go.
8. Stand-in: tapper taps `merc:dead` once per id, honours its hourly cap, refuses `merc:hire` unless the config allows it.

Live (not part of this spec's cards except mercwin): hire window read on Game.exe and the revive quote, in a hidden instance on a fresh-created character (`docs/probes/test-characters.md` rule), no cheat except the one allowed `d2cheat gold` for the quote (V `docs/merc-wire.md` probe item 4b).

### Cards (hand-written ids are suggestions; the coordinator creates them with `tools/backlog/new_task.py`, ids unique across worktrees)

Size in agent-hours (U, estimates; no code has been written).

| # | Card | Owns | Size | Order | Release |
|---|---|---|---|---|---|
| 1 | `mercgate`: `merc.auto` knob, gate the claim step, Act 2 hire, legacy chore, town chore steps, gold-farm detour; app preset lays 0 | `internal/env/tuning_merc.go`, `internal/task/act2.go`, `internal/task/claim.go`, `internal/bot/resource.go`, `cmd/d2bot/mercwire.go`, `internal/apppreset/` | 5 to 7 h | 1 | 0.1.9 |
| 2 | `mercrows`: needs rows `merc:dead`, `merc:claim`, `merc:hire`, route-guard and no-merc tests | `cmd/d2bot/glancewire.go` (or a new `mercrows.go`), `internal/watch/cardtext.go`, tests | 3 to 4 h | 2 (after 1) | 0.1.9 |
| 3 | `merchireapi`: `POST /api/merc/hire`, request model, two-step offers in `GET /api/merc`, goldens | `internal/watch/mercapi.go`, `internal/merc/`, `cmd/d2bot/mercplayer.go`, `internal/watch/testdata/merc_*` | 6 to 8 h | 2 (parallel to 2) | 0.1.9 |
| 4 | `mercwin`: hire window reader probe then implementation (source per section 5) | `internal/d2dmerc/`, `internal/d2/`, `docs/probes/` | 8 to 14 h, live | 1 (probe can start now; blocks the live part of card 3) | 0.1.9 or later |
| 5 | `mercunlock`: `auto_merc` catalog row, Andariel feat detector and quest word check, validator, features.json, settings text | `data/unlocks/automations.json`, `internal/automation/`, `internal/quest/`, `release/features.json` | 4 to 6 h | 2 | 0.1.9 |
| 6 | `mercpurse`: `merc.reviveMaxPursePct` purse guard on the auto path (value from #2820 ledger), dark-launch row | `internal/merc/`, `internal/env/tuning_merc.go`, `data/darklaunch/` | 2 to 3 h | 3 (after 5; needs the owner value) | 0.1.9 |
| 7 | `mercstandin`: tapper `needs` rows for revive and claim, per-hour cap, run ledger line | `cmd/d2scenario/` | 3 to 4 h | 3 (after 2) | harness only, hash unchanged (S, #2820 option 1) |
| 9 | `merchirebest` (future): `auto_merc_hire` row, `merc.autoHire` knob, buy-best chooser over per-difficulty offers (tier order in data), feat detector for the owner's chosen point | `data/unlocks/automations.json`, `internal/merc/`, `internal/env/tuning_merc.go`, `internal/task/act2.go` | 6 to 9 h | after 4 and 5 and the owner's Q2 answer | later release |
| 8 | `mercdocs`: update `docs/merc-wire.md`, `docs/automation-unlocks.md`, `docs/merc-revive.md`, ADR 0036 consequence line (the ADR text only through the coordinator) | the three docs | 1 to 2 h | last | with the code |

Total about 32 to 48 agent-hours for cards 1 to 8 (card 9 adds 6 to 9 later), of which card 4 (live) is 8 to 14 and may slip past 0.1.9; everything else is offline.

## 9. Open owner questions

- **Q1 (free Rogue)**: is the claim a player action too? ADR 0036 item 1 says the free Rogue is always automatic "(the game hands her over)", the decision says the bot does not auto-claim. Recommendation: player action (a `merc:claim` row, one tap), because the claim also forfeits the free reward if any paid merc is hired first, and the stand-in can tap it as earned-neutral.
- **Q2 (buy-best hire unlock point)**: hire is manual at first; auto revive unlocks at the Andariel kill (decided). Where does the separate buy-best hire unlock go? Candidates in 4.1; recommendation the Act 2 boss (Duriel) kill, U. This is the one open owner question that remains besides the smaller ones below.
- **Q3 (revive purse guard)**: #2820's 22 revives for 19.4k gold says the current cap is not enough. May the unlock ship with a share-of-purse limit, and what share?
- **Q4 (hire UX)**: two-step (scout, then pick a row) or one-step (aura name, bot picks)? The two-step needs the window reader (card 4) before anything works live.
- **Q5 (account rung)**: does `auto_merc` use the same "feat on 3 heroes" account rung, or hero-only?
- **Q6 (replace)**: allow a Replace verb (hire over an owned merc; loses gear and level), or never?
- **Q8 (earned label)**: do Earned rows keep `merc.auto` 0 with taps (recommended), or does the lab keep auto merc as before and only the app change?

## 10. What is verified and what is not

- V by reading code in this tree: where the bot hires, revives and claims today, the knob defaults, the route-guard floors, the revive request API, the catalog shape and its Baal-only validator, the needs-row pattern.
- V live (older records only): the Greiz window layout and one hire at 360 gold (`docs/town.md:63`).
- S: hire and revive formulas, NPC and merc facts from Arreat Summit and Amazon Basin via `docs/sme/mercenary.md`.
- U: the hire window reader, the revive quote and the revive click on 1.14d, the Andariel quest word, whether a mercless hero reaches clvl 11 at the earned pace, every effort figure.
- Not run: no game, no Go, no test in this task.
