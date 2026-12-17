# Watch API for native clients: query, kinds, codes, formatting

> status: current, 2026-12-11 (cards A2, A6, A8, A11 of `docs/research/flutter-client-api-gaps-2026-12-10.md`). Additive reference for `docs/watch.md`; nothing here changes a reply. Each table is checked by a test in `internal/watch/apidocs_test.go`, which fails when code and doc drift. Tags: V = read in code this session (file named), U = not traced.

## Vault list query (A2, G1)

`GET /api/vault` takes these parameters (V `vaultapi.go` `parseVaultQuery`). An unknown parameter is ignored; a bad value is 400 with a sentence. Shapes of the replies are fixed by `internal/watch/testdata/contract/*.shape` (a reply may add paths, never lose one).

| Parameter | Meaning | Default and range |
|---|---|---|
| `offset` | rows to skip | 0, 0 to 1073741824 |
| `limit` | rows per page | 60 (`vaultPageLimit`), at most 200 (`vaultMaxLimit`) |
| `ilvlMin`, `ilvlMax` | item level bounds | none, 0 to 200 |
| `sockets` | exact socket count | none, 0 to 6 |
| `eth`, `identified`, `pinned` | flag filters | none; `1`/`true` or `0`/`false` |
| `facets` | `1` adds the type facet counts | off |
| `tab` | a vault tab id (tabs knob on) | none, at most 16 characters |
| `q` | name contains | none, at most 64 characters |
| `type` | item type | none, at most 16 characters |
| `quality` | comma list of quality words | none |
| `kind` | one of the `kinds` the reply lists | none; unknown is 400 |
| `state` | comma list of record states | none |
| `sort` | `new`, `old`, `value`, `ilvl`, `quality`, `name` | `new` |

## Needs-you kinds (A6, G6)

`needs[].kind` of `GET /api/glance` is one of these strings. A client treats an unknown kind as plain text with its `actions` (the actions are posted verbatim, never composed by the client).

| Kind | Producer | Meaning |
|---|---|---|
| `question` | `glance_questions.go` | an open question or confirmation (`thought:N`) |
| `info` | `cmd/d2bot` training hold, pause notes | information, usually no action |
| `stuck` | `cmd/d2bot/glancewire_reset.go` | the hero looks stuck; action: reset |
| `journey_blocked` | `cmd/d2bot/glancewire_blocked.go` | a quest step is blocked |
| `merc_hire` | `cmd/d2bot/mercrows.go` | the free Rogue is claimable and not yet claimed; the bot claims her by itself after Blood Raven (owner 2026-12-14, ADR 0039 proposed), so the row is a short window; action: Take her (`POST /api/merc/claim`) claims earlier. Paid hire has no row (V `cmd/d2bot/mercrows.go`: no hire route exists) |
| `merc_revive` | `cmd/d2bot/mercrows.go` | the mercenary is dead; action: Revive (`POST /api/merc/revive`) when affordable |
| `playcap` | `cmd/d2bot/playcapwire.go` | the play cap parked or will check in |
| `points` | `cmd/d2bot/pointswire.go` | unspent points |
| `respec` | `cmd/d2bot/respecwire.go` | a respec waits for the player |
| `farm_reset_off` | `cmd/d2bot/glancewire_farmoff.go` | the farm reset is off |
| `vault_keep` | `cmd/d2bot/vaultkeep.go` | a Keep waits |
| `vault_sell` | `cmd/d2bot/vaultkeep.go` | a sell prompt waits |
| `gear` | `cmd/d2bot` repair wiring | gear is worn down |
| `quest_auto` | `internal/questboard` | an auto-start countdown |
| `quest_away` | `internal/questboard` | the while-you-were-away card |
| `quest_blocked` | `internal/questboard` | a quest chunk is blocked |
| `quest_choice` | `internal/questboard` | an item choice waits |
| `quest_gaveup` | `internal/questboard` | the bot gave up on an optional quest (spend cap) |
| `quest_handin` | `internal/questboard` | a hand-in waits for the tap |
| `quest_handin_failed` | `internal/questboard` | a hand-in failed |
| `quest_offer` | `internal/questboard` | a quest is on offer |

## Refusal codes (A8, G8)

A write refused by a gate or a desk answers `{ok:false, code, error}`; the HTTP status is in the table. Branch on `code`, show `error`.

Gate (every POST route, V `http_answer.go`, `policysheet.go` `policyGate`):

| Code | Status | Meaning |
|---|---|---|
| `method` | 405 | not POST |
| `origin` | 403 | a foreign `Origin` header (a native client sends none) |
| `token` | 401 | missing or wrong bearer token |
| `route` | 404 | no such POST route |
| `content-type` | 415 | not `application/json` |
| `body` | 400 | not one small JSON object with known fields |

Answer routes (V `http_answer.go`):

| Code | Status | Meaning |
|---|---|---|
| `bad-request` | 400 | a required field is missing |
| `not-found` | 404 | no such thought |
| `already-answered` | 409 | answered before |
| `faded` | 410 | the question faded after `fadeSec` |
| `bad-choice` | 400 | the answer is not one of the offered |
| `wrong-kind` | 400 | the thought is not of that kind |
| `bad-order` | 400 | the order body is not valid |
| `charter-needed` | 402 | the order needs the charter payment |
| `insufficient` | 402 | not enough ether |
| `order-state` | 409 | the order is not in a state that allows it |
| `internal` | 500 | an unexpected failure |

Characters (V `internal/charsel`, shape `{code, error}` through `charReply`):

| Code | Status | Meaning |
|---|---|---|
| `bad_archive`, `bad_class`, `bad_name`, `bad_plan` | 400 | a field is not valid |
| `confirm_mismatch` | 400 | the confirm text is not the hero name |
| `not_found` | 404 | no such hero |
| `active`, `already_active` | 409 | the hero is the one playing |
| `corrupt`, `damaged` | 409 | the save cannot be read or is damaged |
| `dead_hardcore` | 409 | a dead hardcore hero cannot be played |
| `exists` | 409 | the name is taken |
| `hardcore_unbuilt` | 409 | hardcore is not built into this run |
| `measured_run` | 409 | a measured run allows no change |
| `no_plan_store`, `no_supervisor` | 409 | the backend cannot do it |
| `save_failed` | 409 | the save could not be written |
| `switch_in_progress`, `switch_unready` | 409 | a switch is under way or not yet possible |
| `delete_failed`, `intent_failed`, `list_failed`, `plan_failed`, `restore_failed` | 500 | a step failed |
| `unsupported` | 501 | not supported on this backend |
| `no_save_dir` | 503 | no save folder |

Other route families (vault, quests, orders) carry their own codes documented next to the route (`docs/questboard.md`, `docs/vault.md`); they are not in this table (U: not walked).

## Engine restart (A10)

While a switch or create has left the game and the supervisor starts the next hero, `GET /api/characters` and `GET /api/config` carry `engine: {state:"restarting", reason:"switch"|"create", to, since}` (`since` is RFC 3339). The block is absent while the engine runs. A client shows "switching to <to>" and keeps retrying; the viewer drops for a moment when the process restarts. U: how long the gap lasts.

## Update status (contract 1.5)

`GET /api/update/status` is the `selfupdate.Status` body (snake_case keys: `state`, `running`, `last_check`, `check_enabled`, `kind`, ...). Contract 1.5 adds `channel`: `"stable"` or `"rc"`, the bundle updater's release channel (V `TestAdapterStatusChannel`); absent for the container updater. No data-directory field exists on purpose: it would put a home path on a LAN-reachable endpoint.

## Hero build plan id (card apibuildcur, additive)

`GET /api/hero/build` `state` gains `planId` and `planName`. `planId` is the plan table the hero follows (the name
`POST /api/hero/build` takes, the same id the plan list uses); `planName` is its name in words (`road.plan`). Both are
empty strings when the hero has no plan or the app picked the class default for it (`state.source` is `default`). Every
other path is unchanged. V `TestBuildStatePlanID`; shape goldens `app-hero-build-<class>.shape` (`TestContractShapesHeroBuild`).
The id comes from the stored choice (`state.build`), so no bot change is needed.

## Hero stamina and attack rating (card herostatapi, additive)

`GET /api/hero` `stats` gains three optional ints: `stamina`, `maxStamina` (stats 10 and 11, whole points; both only when the bot read the maximum) and `attackRating` (stat 19). Each is omitted (`omitempty`, a pointer in `watch.HeroStats`), never zero, when the bot did not read it. `attackRating` is the raw stat 19 without the dexterity share, so it can differ from the character screen (U). The second Damage and second Attack Rating rows are not served (U, empty). V `TestHeroStatsSheetFields` (Sorceress and Paladin rigs), shape goldens `hero-<class>.shape` (`TestContractShapes`). The bot side is `HeroSheet` (herostatbot); the mapping lives in `cmd/d2bot/readywire.go`.

## Mercenary view fields (card mercfieldsapi, additive)
`GET /api/merc` (schema `watch.merc/1`) adds four optional fields after the existing ones, all omitted when `state` is `none` (V `internal/watch/mercapi_test.go` goldens `merc_view_fields_*`): `name` (string, the unit name; U live, may be empty), `level` (int, omitted when 0), `lifePct` (int 0 to 100; a dead merc sends 0, an unread or alive-reading-0 merc omits it) and `kind` (string: `Rogue`, `Desert Mercenary`, `Iron Wolf`; omitted when the item tables are absent). Existing paths do not move; the POST reply shapes are unchanged. Source of the values: `merc.PlayerView` (`internal/merc/playerrevive.go`), lifted by `mercViewWire` in `internal/watch/mercapi.go`.

## Skill tree tab name (card skilltabapi, additive)

`GET /api/skills` `trees[].name` (string, omitempty) is the game's tab name ("Fire Skills"), read from charstats `StrSkillTab1..3` and the string table (`skilltree.Tree.Name`). It is served for every class page the tables or the override data can name: a `skilltree` tab override row (class, page, name; today Paladin page 1, "Combat Skills", owner decision 2026-12-16, in-game wording U) wins over the table text, which gives the other pages. It is absent only when neither names the page. Clients fall back to their own label. Shape goldens: `internal/watch/testdata/skills_*.json` (fake tables, V `TestSkillsViewGolden`). The real bot sets the keys in `cmd/d2bot/skillswire.go` (`skilltree.TabKeysOf(db.Classes)` + `skilltree.CheckTabs`; on a failed check the tab names are left off and the rest is served).

## Formatting conventions (A11)

- Counts and gold are JSON integers; hero `gold` and `stashGold` are `int` or `null` when unknown (V `hero.go:43-44`).
- Times that name a moment on the clock of a run are seconds as JSON numbers on the Hub's clock (`t`, V `views.go`, `unlockalerts.go`), and ages are `ago` in seconds (V `logtab.go`, `dropsfeed.go`).
- Wall-clock times are RFC 3339 strings (V `vaultapi.go` `found`, `charsel.Intent.At`, `questboard` `since`).
- Durations are seconds (`remainingSec`, `fadeSec`).
- Pre-formatted strings are sentences meant to be shown (`text`, `sub`, `words.*`, `tip`); a client never parses them.
