# Flutter client API gaps (card apigaps, TASK-55700)

> status: research, 2026-12-10, docs only. Consumer: the week-one Flutter cards in [flutter-decision-pack-2026-12-10.md](flutter-decision-pack-2026-12-10.md) section 5 (window shell, Live view, Vault grid and tooltip, quest strip, SSE client, needs-you rows, character switcher). Builds on [native-client-api-inventory-2026-12-10.md](native-client-api-inventory-2026-12-10.md) (AI) instead of repeating it: read it for the full route list and the JS-logic table. Tree: origin/main `fb67e64cb`. Route table: `internal/watch/testdata/routes.tsv` on `agent/w-routetable` `4f61342ed` (RT; 255 rows: 151 GET, 97 POST, 5 PUT, 1 GET+POST; not yet on main, so row counts are S until it merges). Tags: V = read in this tree this session (file:line), S = secondary (a doc or branch I did not re-derive), U = unverified or my estimate. Classic 1.14d is untouched; nothing here is about D2R. No code, no game, no Mac.

## 0. Summary

1. The API already carries most of the data the seven week-one screens need as JSON. The gaps are not missing endpoints but (a) decision logic that exists only in the page JavaScript (AI section 2: about 1,350 lines for the first slice), (b) an SSE stream that carries no data, so the client must re-poll every URL (V `http_view.go:178-204`), and (c) auth: token mode works for a native client today, passcode mode does not (V `gate.go:62-70`, AI section 3).
2. Correction to AI: `GET /api/glance` DOES carry a schema string, `watch.glance/1` (V `glance.go:25,36,223`). AI section 4.1 and 5 marked it U. The honest gaps in schema strings are narrower (section 4, G9).
3. No route returns an HTML fragment as its data. The HTML the page shows is built client-side from JSON; the three HTML-served surfaces are the shell page `/watch`, `/login` and a few server-rendered pages such as the points page (V `pointsui.go:16`), none of which a native client needs (section 3, "HTML-only data").
4. The new-hero path and the switcher are fully API-driven (`GET /api/characters`, `POST /api/characters{,/switch}`), but a switch restarts the game under the client (V `manager.go:269-299`, section 7), so the client needs a reconnect state the API describes only in part.
5. Proposed additions are 11 small cards (section 6); the owner-visible ones are marked OV. Nothing renames or removes a shape (compat promise, section 5).

## 1. Transport and auth, once (applies to every row)

| Fact | Evidence |
|---|---|
| Viewer listener (GET and HEAD only) default `127.0.0.1:8891`; answer listener (every write) default `127.0.0.1:8892`. Both loopback by default; a non-loopback bind is refused without a token or passcode record | V AI 1.0, `ladder.go:144-145,179`, `serve.go:75-78` |
| The client learns the answer port from `GET /api/config`: `{schema, answerBase, answerPort, fadeSec, frameUrl, palfeedUrl, build, currency}` | V `views.go:455-466` |
| Token location: the app launcher starts `d2bot play` with `D2BOT_WATCH_TOKEN_FILE=<dataDir>/watch.token`; the launcher opens `base + "/watch?t=" + token`. So a native client that the launcher spawns gets (1) the address, (2) the token read from `<data>/watch.token` | V `cmd/d2bot/play.go:41`, `cmd/didlebundle/plan.go:264-271` |
| The file holds the token; the access record `access.json` holds only `Kind` and `SetAt` for the token kind | V `internal/access/access.go:43` |
| Presenting it, token mode: `Authorization: Bearer <token>` is read before the cookie on the viewer and on the answer listener. A request with no `Origin` header passes the answer listener's origin check; one with a foreign `Origin` is 403. A native client sends no `Origin` | V `serve.go:236-238`, `http_answer.go:91-93,123-134` |
| Presenting it, passcode mode: session cookie only (`access.SessionCookie`); an API call without it gets 401 text, a page load redirects to `/login`. No bearer path, no JSON login | V `gate.go:62-70` |
| "Local only": the listeners bind loopback; the token never needs to leave the machine. The rule for a spawned client is environment variable or inherited descriptor, never argv (the standalone plan says so; S AI section 3 item 3) | V/S |

How a Flutter client gets and keeps the token (proposal, U): the launcher that spawns `didle-ui` passes `D2BOT_WATCH_ADDR` and the token through the environment (not argv, which `ps` shows); when started by hand the client reads `<data>/watch.token` itself (path from a `--data` flag or the platform default) and re-reads it on every 401, because the token file is rewritten if the owner resets access (U: when the file changes was not traced). It keeps the token in memory only; it never writes it to its own config. A 401 means "reread the file, retry once, then show the Login-needed state".

## 2. Screen-by-screen table

Columns: data the screen needs, the endpoint (method, path, schema, poll or event), auth (all rows: Bearer token on both listeners in token mode; writes go to the answer listener), and the gaps. "SSE" below always means the one event stream `GET /api/events`: events `hello` then `change`, body exactly `{"schema":"watch.event/1","seq":N}`, `: keepalive` every 15 s, and nothing else (V `http_view.go:178-204`). There are no per-screen event names today; the client re-fetches on any `change`.

### 2.1 Live

| Data | Endpoint | Gaps |
|---|---|---|
| Hero card, meters, state, goal, why | `GET /api/hero`, `watch.hero/1`, 2 s poll in the page (V AI 1.2; fields V `hero.go:26-59`; 19 top-level fields frozen by `testdata/compat/hero-v1.txt`) | No SSE topic for hero, so the client polls on a timer AND on `change`. Time and number formatting is the client's (AI row 12). |
| Band, needs list, health (gear, life, merc, readiness, supplies) | `GET /api/glance`, `watch.glance/1` (V `glance.go:25`); `needs[]` rows are `{id, kind, sev, text, sub, actions:[{label, post, body?}]}` (V AI 1.2, fixture `testdata/glance/view-needs-paladin.json`) | Already a view model; the best-shaped endpoint. Gap: `kind` values are a free string set (the producers listed in the standin doc: `farmreset:off`, `journey:blocked`, `paused-for`, `playcap:*`, `stuck`, `vault:keep`, `vault:sellprompt`, `points`, `thought:N`; S `earned-run-player-standin-2026-12-10.md` section 1). No published list, so a new kind is a surprise (G6). |
| Activity log | `GET /api/log` (page polls 3 s, V AI 1.8); `GET /api/journal?limit=&kind=` (limit 1 to 1000, default 200, V `http_view.go:101-107`) | Reply shapes not read for this card (U). `GET /api/alerts?since=<seq>` is the only feed with a cursor, which is what a native tail needs; `/api/log` has none that I found (U, G7). |
| Tally, currency, orders, order queue | `GET /api/tally` (`watch.tally/1`), `/api/currency` (404 when none), `/api/orders`, `/api/orderqueue`, `/api/commands` (V AI 1.2, 1.5) | 404 is a normal answer for currency; the client must treat 404 as "panel absent", as the shell does (V `shell.js:240-300`, AI 1.0). |
| Start, pause, orders | `POST /api/pause`, `POST /api/orders {kind, area, minutes, until, level, replace, approve}`, `POST /api/orders/cancel {id}` on the answer listener; `GET /api/pause` for state | A write reply is `{ok, code, error}`; the page decides what happened from the NEXT GET (V AI 1.4 on quests, and `http_answer.go:42-52`). Pause and orders replies are not shaped alike (U: `policyReply` on some routes, `answerReply` on others). |
| Game picture (optional) | `GET /stream` (MJPEG), `/shot.jpg`, `/stream.pfeed` + `GET /api/palfeed` (V `serve.go:121-130`) | Not in the week-one list; the first window can skip it. A Flutter MJPEG decoder is real work; `shot.jpg` polling is the cheap fallback (U). |

### 2.2 Vault

| Data | Endpoint | Gaps |
|---|---|---|
| Grid page | `GET /api/vault?offset=&limit=&<filters>&sort=`, `watch.vault/1`, gzip; server cap 100 per page (V `docs/research/flutter-decision-pack` section 5 "API it consumes", via the spike; 503 `{code:"off"}` when no desk, V AI 1.3). Top level: `schema, mode, exists, hero, total, offset, limit, items[], capacity, upgrade, kinds[], types[], anomalies?, equip?, carry?, keep?, act?, autoTrim, missed?, marked?, tabs?` (V `vaultapi.go:583-609`) | The query parameter list is documented only by `parseVaultQuery` and the page's `toQuery` (`vault-logic.js:18-42`), not in a doc (G1). No golden of the list reply exists (AI section 0 item 4). Every sub-block may be absent. No SSE topic: the client re-fetches after its own POSTs and on `change`. |
| Hover tooltip | `GET /api/vault/item/<id>`: record with `tip`, `props`, and per-record actions as `{can, why}` pairs (V AI 1.3) | The coloured-line decision (name colour class, sell or keep badge, exact versus floor price wording) lives in `web/inventory-tip.js:14-77` (AI row 1). The server sends a game `tip[]` for items read from the game and the client builds the rest. A native client would copy about 180 lines of JS logic or get a `tipView` (card C3 of AI, here G2). |
| Capacity banner, tab usage words | `capacity` block of the list reply | Words and thresholds are in `vault-logic.js:147-181,556-585` (AI row 4, about 110 lines). |
| Sell and reveal | `POST /api/vault/{sell,sellquote,reveal,keep,pin,unpin,discard,...}` (V AI 1.3, `vaultapi.go:36-53`) | Eligibility plans, gold arithmetic and confirm text are JS (AI row 5, about 330 lines). The player-owned families here are in section 4. |
| Tidy | `POST /api/vault/tidy {}` returns a plan, then `{ver, confirm:true}` runs it; the server enforces two steps (V `vaultapi_tidy.go:11,45,62,83-97`, S AI 0 item 6) | A single-press change was mentioned in a brief and I did not find it on main (U). |

### 2.3 Quests (strip and board)

| Data | Endpoint | Gaps |
|---|---|---|
| Quest list, offers, auto-start, next, hand, choice | `GET /api/quests`, `watch.quests/1`, polled 2 s (V AI 1.4, fixtures `testdata/quests/*.json`) | State words, button per state, strip text, hand-in read-back and the 6-minute "handing" stale rule are JS: about 450 logic lines (AI row 10); item-choice words 309 lines (AI row 11). The Flutter card 54416 says the strip shows "the quest list from the API (fixture text until the endpoint serves it)": the endpoint serves the data, but not the strip's wording (G3). |
| Verbs | `POST /api/quests/<quest>/{start,try,handin,cancel,retry,auto,choose,choose/cancel,choose/skip}` body `{chunk, confirm, on}`; `POST /api/quests/mode {mode: train|idle|farm}` (V AI 1.4; `try` is the owner-only try-anyway start, refused in a measured run) | `try` must not be offered by a client in any lab run; see section 3. |
| Story context | `GET /api/questlog`, `/api/risk`, `/api/chronicle`, `/api/voice`, `/api/reveals`, `/api/unlocks/next` (V AI 1.4) | Not week-one. |

### 2.4 Needs-you

| Data | Endpoint | Gaps |
|---|---|---|
| Count and rows | `GET /api/glance` `needs[]` (above) | Same endpoint as Live; the needs-count and needs-you panels are two views of it (V manifests, AI 1.2). |
| Questions and thoughts | `GET /api/thoughts`; `POST /api/answer {thought, answer}`, `POST /api/confirm {thought, yes}`, `/api/revoke`, `/api/revoke-all {confirm}` (V AI 1.2, `http_answer.go:58-69`) | `thought:N` rows carry their own actions in glance; the answer body names a thought id. Answers expire: reply code `faded` after `fadeSec` (V `http_answer.go:42-52`, `config.fadeSec`). A client must show the countdown from `fadeSec`, the field is already in `/api/config`. |
| Action buttons | `needs[].actions[]`: `{label, post, body?}` where `post` is the write route and `body` the exact JSON to send (V AI 1.2) | `post` is a path on the answer listener; the client must prefix `answerBase` (V `views.go:464-467`). Whether `body` is always an object the client can send verbatim is U. |
| SSE | none per kind | A needs row appears on the next poll; there is no "needs changed" topic (G5). |

### 2.5 Character switcher and new hero

| Data | Endpoint | Gaps |
|---|---|---|
| Hero list | `GET /api/characters`, `watch.characters/1`: `{schema, active, caps{create,switch,delete,restore,why?}, switch?{from,to,creating?,since}, characters[], deleted[], unsaved?[]}` (V `internal/charsel/manager.go:85-108`) | `Entry` carries `name, class, className, level, ...` (V `store.go:42-45`; the rest of the struct not read, U). |
| Class table and name rule | `GET /api/characters/rules`: `{schema, classes[{id,name}], name{min,max,separators,foldCase}, hardcore}` (V `rules.go:17-34`, route V `charactersapi.go:20`) | Static, served even before a desk is bound. The client validates names locally from this, so the name rule is not duplicated. |
| Switch | `POST /api/characters/switch {name}` | Refusals are `{code, error}` with their own status: `not_found` 404, `already_active` 409, `damaged` 409, `dead_hardcore` 409, `corrupt` 409 (V `manager.go:269-299`). No reply lists these codes in one place (G8). The switch restarts the game; see section 7. |
| New hero | `POST /api/characters {name, class, plan, hardcore}`; `plan` names a build plan | `GET /api/plans?class=` lists plans for a class (V AI 1.6). Create refusals are in `manager.go` (not all read, U). |
| Delete, restore | `POST /api/characters/{delete,restore}` with `confirm` or `archive` | Delete archives first; confirm string is the hero name (S `charactersapi.go:96-110`, behaviour of `confirm` U). A stray field is refused 400 `body` (V `charactersapi.go:83-91`). |

### 2.6 Settings

| Data | Endpoint | Gaps |
|---|---|---|
| Automation switches | `GET /api/automation` (plus `/watch/automation.json` string table), `POST /api/automation/...` e.g. `/api/automation/switch` (V AI 1.6, RT) | Forms over JSON that carries labels (AI row 14); needs an audit when scheduled, not week-one. |
| Loot rules and filter | `GET/PUT /api/lootrules`, `/api/lootrules/export`, `/api/lootrules/shadow`, `/api/lootfilter` | PUT has its own body limit (V AI 1.0). |
| Policy, loadout | `GET/POST /api/policy`, `/api/policy/preview`; `GET/PUT /api/loadout` + `/words,/preview,/advisor,/survival` | `loadout/words` is already a server-side string table. |
| Playcap, pause | `GET /api/playcap`, `POST /api/playcap/resume`; `GET/POST /api/pause` | `playcap` is a needs-you source too. |
| Layout | `GET /api/layout`, `POST /api/layout` (own size gate), presets `/watch/layouts/{cockpit,stream}.json` | A native shell may keep its own layout; the promise only covers web files (section 5). |

### 2.7 Updates

| Data | Endpoint | Gaps |
|---|---|---|
| State and settings | `GET /api/update`, `GET /api/update/status` (page polls 5 s, V AI 1.6), `GET /api/update/settings` (V RT) | Reply shapes not read for this card (U). |
| Actions | `POST /api/update/{check,download,apply,cancel,rollback,inbox,seen,setting}` (V RT answer rows) | `apply` swaps the signed bundle; with a Flutter `.app` inside the bundle the extractor change (card 54412) decides whether the client survives it (S flutter pack section 3b). The client must treat `apply` as "this process will be replaced". |

### 2.8 Logs and support

| Data | Endpoint | Gaps |
|---|---|---|
| Live log, journal, history | `GET /api/log`, `/api/journal`, `/api/history`, `/api/history/export`, `/api/drops` (V AI 1.8) | As in 2.1: no cursor on `/api/log` that I found (U, G7). |
| Support bundle | `GET /api/support`, `POST /api/support/{bundle,send}`, `GET /api/support/{download,file}` (V AI 1.6, RT) | `send` posts out of the machine; a native client must not call it without a visible owner click (it is a write with a side effect outside the box). |
| CPU profile | `/api/debug/cpuprofile*` (V RT) | Developer routes; not in a shipped client. |

### 2.9 HTML-only data and fragment endpoints (the question asked)

- Routes that return HTML: `/watch` (the shell page), `/login`, `/logout`, and server-rendered sub-pages such as the points page, whose `<link>` tags are generated in Go (V `pointsui.go:16`). Everything else under `/api/` is JSON (V RT: listener and path columns; content types not checked per route, U).
- Static files a native client can reuse as data, not code: `/watch/vault.json` (UI strings with `{placeholder}` slots, 903 lines), `/watch/characters.json`, `/watch/onboarding.json`, `/watch/automation.json`, `/watch/nav.json`, `/watch/layout.json`, `/watch/panels.json` (V AI 1.9). The per-panel `panel.js` and `panel.css` are web-only.
- Data that exists only as rendered output: the item tooltip lines, the quest strip text, capacity words, sell plans (AI section 2 rows 1 to 11). These are the real gaps; they are logic, not markup.

## 3. What a native client must NOT do

Binding sources: ADR 0036 item 2 and item 7 (S, quoted in `earned-run-player-standin-2026-12-10.md` section 0), the CRUTCH RULE in `AGENTS.md`, and the owner's idle-versus-play split. The player-owned families are: gear choices, quest Start, farm route, every vault-item action (keep, sell, identify, discard, cube), merc hire and gambling (Orders) (S, same doc, section 1).

1. Never decide for the player. The client renders offers and sends the click the player made. It has no auto-equip, auto-sell, auto-hire, auto-start, auto-answer, no "recommended action" that it presses itself, and no timer that confirms a question when the player is away. A `needs[]` action is posted only after the player presses that action's button.
2. Never start a quest, equip gear, hire or pick a merc, choose a farm route or sell for the player. Those are the families in the list above; the engine's own scored equip and its own automation switches (`/api/automation`) are the only automation, and the player sets those.
3. Never post a body it composed from its own rules where the server offered an action: a `needs[].actions[]` row is sent verbatim (route plus body as given). The client does not add or remove ids from a sell offer. (A scripted stand-in in a lab run is the `d2scenario` tapper, a separate program with its own rules; S standin doc sections 2 and 4.)
4. Never offer or send `POST /api/quests/<q>/try` (owner-only try-anyway) unless the player explicitly asks in a non-measured session; the engine refuses it in a measured run (V AI 1.4).
5. Never write game state or touch the game. The client is an HTTP client of the two loopback listeners; no memory access, no input to the game window (CRUTCH RULE, V `AGENTS.md`).
6. Never decide what happened from a POST reply. Re-read the matching GET (V AI 1.4, comment in `panels/quest-board/panel.js:3-6`). A POST reply is only an acknowledgement or a typed refusal.
7. Never hold the token anywhere but memory, never put it on a command line, never send it to a non-loopback address, and never call `POST /api/support/send` without a visible owner click.
8. Never cache a lock as permanent. "Locked is a state, not an absence" (V `docs/ui-design-system.md` principle 6): render the server's locked and `{can:false, why}` states as given; do not derive availability from the hero level.
9. Never invent a client-side rule for a number the server owns (knob defaults, gates, prices). Display what the reply says; formatting is the client's (AI row 12).

## 4. Gaps by size (ids G1 to G11, used by the cards in section 6)

| Id | Gap | Evidence | Screens it hits |
|---|---|---|---|
| G1 | No documented query parameters for `GET /api/vault` and no golden of the list reply | AI 0 item 4, `vault-logic.js:18-42` | Vault |
| G2 | Item tooltip decisions only in JS (about 180 lines); no `tipView` on item replies | `inventory-tip.js:14-77`, AI row 1 | Vault, Live (inventory) |
| G3 | Quest strip and board wording only in JS (about 450 lines); choice words (309 lines) | `panels/quest-board/panel.js`, AI rows 10-11 | Quests |
| G4 | SSE `change` carries no data or topic; every URL is re-polled | `http_view.go:178-204` | all |
| G5 | No "needs changed" signal; the count appears on the next poll | `glance.go:223` (S: no Hub bump traced, U) | Needs-you |
| G6 | `needs[].kind` values are not an enumerated list | standin doc section 1 (S) | Needs-you |
| G7 | No cursor on `/api/log`; `alerts` has `since=<seq>` | `alerts-feed.js:40` (S AI 1.2) | Logs, Live |
| G8 | Typed refusal codes are not published in one place (`not-found`, `already-answered`, `faded`, `bad-choice`, `charter-needed` 402, `order-state` 409; characters: `not_found`, `already_active`, `damaged`, `dead_hardcore`, `corrupt`, `off`, `body`) | `http_answer.go:42-52`, `manager.go:269-299`, `charactersapi.go:83-91` | all writes |
| G9 | Schema strings are missing on some replies; `watch.config/1` exists but there is no top-level contract version (below) | `views.go:455-466` has `schema`, no `contract` | handshake |
| G10 | Passcode mode locks native clients out; there is no scoped or revocable client token | `gate.go:62-70`, AI section 3 | auth |
| G11 | The reconnect story for a hero switch or an update apply: the engine goes away, `GET /api/characters` carries `switch{from,to,since}` but nothing says "the engine is restarting, wait" on the other endpoints | `manager.go:94-98,269-299` | switcher, updates |

## 5. Versioning and compatibility story

What exists (V `docs/ui-design-system.md` section 0, lines 7-30):

- Layout manifest `schema: "watch.layout/N"` (the shell refuses another value for layouts it cannot read), panel manifest `schema: "watch.panel/N"` plus an integer `version`, data attributes, `--d-*` token names, and endpoint replies whose `schema` field names the version (`watch.hero/1`, `watch.quests/1`, `watch.vault/1`, `watch.glance/1`, `watch.tally/1`, `watch.characters/1`, `watch.event/1`; V grep of the sources above).
- Rule 1: additive or migrated. Rule 2: old manifests keep loading and loaders ignore unknown keys. Rule 5: no endpoint shape change without a bump of its `schema`; fields only added. Enforced by `internal/watch/compat_test.go` over the goldens in `testdata/compat/` (S `ui-design-system.md:559`: manifests, layout export, token names, the 19 v1 fields of `/api/hero`). Memory `d2-ui-compat-promise.md` (the owner's 2026-11-09 request) is the origin.
- The web promise has one limit that matters here: it covers files and shapes, not "the client understands the server". There is no handshake. `GET /api/config` returns `build` (the viewer's build id) but no contract or API version (V `views.go:455-466`), and I found no manifest version field for the API as a whole.

What a native client must do (proposal; U until the cards below exist):

1. Per-reply rule. Read the `schema` string of every reply. A known `<name>/N` is rendered; a higher N than the client knows renders the panel as "update the app" or falls back to the last good shape; a missing `schema` on a route that should have one is logged once and the known fields are tried. Unknown fields and unknown enum values are ignored, never an error (compat rule 2).
2. Handshake rule (needs card A1): add `contract: "watch.contract/1"` and `contractMin` to `GET /api/config`. `contract` is a monotonic integer-valued string that moves only when a shape the native client reads changes incompatibly (which the compat promise says should never happen); `contractMin` is the oldest client the engine still serves. The client sends its own contract in a header (`X-Didle-Client: <name>/<contract>`), which the server may log. On start the client calls `/api/config`: unknown `contract` higher than its own, or its own below `contractMin`, shows "this engine is newer than the app" with the update path, and the client disables writes (read-only mode) rather than guessing a body.
3. Unknown engine detection. Three signals, in order: `/api/config` has no `contract` field (an engine older than the handshake: treat as contract 0 and run the web-compat shapes only); `contract` unknown (newer: read-only); unreachable or 401 (not our engine, or token stale: reread the token file once, then "not connected"). A non-JSON reply or a `schema` the client has never seen is treated as a different program.
4. Additive changes only. New data lands as new optional fields (e.g. `tipView`, `board`, `quote`, `topics`), new routes, or new `schema` majors on new routes; old routes keep answering (rule 5). A removed panel leaves a stub (rule 4); a removed endpoint is not allowed without a bump and an alias.
5. Fixtures are the contract (S AI section 5, proposal for the coordinator): a `testdata/contract/` directory plus schemas generated from Go types, validated in CI; a PR that changes a fixture other than by adding fields fails. The Flutter project tests against the same fixtures offline (S AI 4.3, flutter pack section 3).
6. Layout and panel manifests: a native shell may read `watch.layout/1` and `watch.panel/1` directly with a registry from panel id to widget and a placeholder for unknown ids (S standalone plan section 3.4, quoted in AI section 5). Unknown panel ids render nothing and log once (as flutter pack section 3 states).

## 6. Smallest API additions, as cards

All propose `owns` under `internal/watch` unless noted; the coordinator fixes ownership. All are config-hash-neutral and NOT ship-digest-neutral (V AI section 0 item 5, `docs/process/ship-digest.md` lines 7-8): land them while the digest is report-only. Sizes S about half a day, M about a day, L two or more (U; same convention as the flutter pack). OV marks an owner-visible change (the owner sees different words or behaviour in the web UI, or a new setting or credential); the rest is invisible wire detail. Card ids are placeholders to be assigned (check across all worktrees).

| Card | Title | Owns | Acceptance (short) | Size | OV |
|---|---|---|---|---|---|
| A1 `apiconfig-contract` | Contract handshake in `/api/config` | `internal/watch/views.go`, `internal/watch/views_test.go` | `ConfigView` gains `contract` and `contractMin` (optional, omitempty absent for old fixtures); a test fixes the strings; a client header is logged at debug and ignored otherwise; `docs/watch.md` line (owns it) names the rule | S | no |
| A2 `apifix-golden` | Goldens for `/api/vault` (tabs on and off), `/api/vault/item/<id>`, `/api/hero`, `/api/config`, `/api/events` transcript, plus the query-parameter list of `/api/vault` (G1) | `internal/watch/contract_test.go`, `internal/watch/testdata/contract/`, `docs/contracts/watch-api/vault-query.md` | one golden per route and class; a test fails on a dropped required field; the doc lists each parameter of `parseVaultQuery` with default and range, cited | M | no |
| A3 `apisse-topics` | SSE `topics` on `change` (G4, G5) | `internal/watch/http_view.go` and the call sites that bump the Hub (coordinator to confirm owners) | `change` event gains `topics: ["hero","glance","quests","vault","orders","alerts"]` (the enum of AI 4.2), `seq` unchanged; at minimum `glance` is bumped when `needs[]` changes; a transcript test; old clients ignore it | M | no |
| A4 `apitip-view` | `tipView` on `/api/vault/item/<id>` and inventory items (G2) | `internal/watch/tipview.go`, `vaultapi.go`, `invapi.go` | `{cls, title, lines[{k,t}], badges[]}` with colour as a role (`q-unique`, `k-prop`), not a hex; ports the cases of `testdata/vault_tip.mjs` and `itemtip/*` to Go; JS unchanged | M | no (the web page keeps its own until switched) |
| A5 `apiquests-board` | `board`, `strip`, `caption`, `boss`, `choice` view model next to `QuestsView` (G3) | `internal/watch/questsview.go`, `questsapi.go` | strip text and tone, per-quest `word` and `buttons[{verb,label,enabled,why}]` match `panel.js` outputs on every `testdata/quests/*.json`; the hand-in read-back rule is written in the doc, not computed server-side | L | no; if the web page is later switched, then OV |
| A6 `apineeds-kinds` | Publish the `needs[].kind` enum and its action labels; add `schema`-level doc (G6) | `docs/contracts/watch-api/needs-kinds.md`, `internal/watch/glance_test.go` | a test walks the producers' kind strings and fails when one is missing from the doc; adds a `kind` index to the glance fixture; no change to replies | S | no |
| A7 `apilog-cursor` | `since=<seq>` cursor and `seq` on `/api/log` rows (G7) | `internal/watch/logtab.go` | rows carry a monotonic `seq`; `?since=N` returns newer rows; old response shape keeps its fields | S | no |
| A8 `apicodes-table` | One table of write refusal codes per route family (G8) | `docs/contracts/watch-api/codes.md`, a code-walk test | a test greps the `policyReply{Code:` and `no(...)` sites and the doc lists each; clients can branch on the table | S | no |
| A9 `apiclient-token` | Bearer in passcode mode (G10); optionally a scoped, revocable client token | `internal/watch/gate.go`, `internal/watch/session.go` (new), `internal/access/` | bearer works in passcode mode; `POST /api/session` (login body as the form takes it) returns a bearer; no-Origin write passes, cross-origin write is refused, a read-scope token cannot write; the credential stays out of argv | M (S if bearer only) | YES (a credential and a login behaviour the owner sees in setup) |
| A10 `apiengine-state` | An `engine` block on `GET /api/characters` and `/api/config`, or a header on the viewer, saying `restarting {reason, since}` (G11) | `internal/watch/charactersapi.go`, `internal/watch/views.go`, `internal/charsel` (if it owns `Intent`) | during a switch or create the client can show "switching to X" without guessing from connection errors; the field is optional, absent when running | S | no |
| A11 `apiformat-doc` | Formatting conventions: numbers are JSON numbers, gold integer, times RFC 3339 UTC, durations in seconds, no pre-formatted strings except those named phrasing (S AI row 12, card C7) | `docs/contracts/watch-api/formatting.md` | one page, every claim cited to a producer | S | no |

OV list: A9 only is clearly owner-visible. A5 and A4 become OV if the web page is switched to the new view models (AI section 5 calls that the risky step; do it per panel behind the same fixtures). No card here changes what the owner already sees.

Order (all independent of the Flutter code): A1 and A2 first (they let the Flutter client run against fixtures with no bot), A3 with A10 next (the client then needs fewer timers), A4 and A5 for the Vault and Quest cards 54416 and 54417, then A6 to A8 and A11 (docs), A9 only if the owner wants passcode users on the native client.

## 7. The switcher and "last played hero" (agent/w-lastchar 68f5c6e02)

What the branch does (V `git show 68f5c6e02`): the supervisor writes `<data>/instances/<inst>/active-char` on every Character Select switch (`ActiveFile = "active-char"`, V `internal/charsel/state.go:229`). `cmd/didlebundle` gains `ActiveHero(data fs.FS)`: it globs `instances/*/active-char`, accepts a name only if `ValidName` passes and a save exists under `<data>/save`, and the plain-start path uses it when no `--name` flag is given (`main.go` hunk, `settings.go` hunk). Before this, `didle.json` `name` held the first hero typed into the wizard and was never updated by a switch, so every reopen played the first hero. Card TASK-54700 is held ("queue after 0.1.8 group 1"; S `backlog/tasks` on that branch; not on main at `fb67e64cb`, U on whether it has since merged). Not verified on a Mac (its own `result:`).

Interplay with the native client:

1. Single source of truth. `GET /api/characters` `active` is the engine's live answer (V `manager.go:102-103`); `active-char` is the launcher's persisted answer; both come from the same switch path, so they agree after any switch the engine completed. The client shows `active` from the API when the engine is up, and never reads `active-char` itself (it is a launcher-and-supervisor file). When the engine is down the client has no hero name to show except from the launcher's environment (the launcher decides the hero; the client displays "starting <name>" only if the launcher told it, otherwise "starting").
2. The switcher is not a launcher setting. `didle.json` `name` stays the first-hero seed; the client must not write it and must not rely on it for "last played". After this fix a switch survives an app restart through `active-char`, which the client already causes by calling `POST /api/characters/switch` (V `charactersapi.go:108-112`). So the client needs no extra call to persist the choice.
3. Switch is an engine restart: `Switch` calls `m.leave(...)`, which "leaves the current game at once and starts name" (V `manager.go:269-299`). The viewer and answer listeners may drop and come back, and an SSE `change` stream breaks. The client's reconnect loop (SSE retry 2000 ms is already in the stream, V `http_view.go:188`) must treat the gap after a switch as expected, not as an error, for a bounded time (U: 60 s is my guess; the manager's `SwitchView.since` timestamp is the right clock). Card A10 makes this explicit.
4. Damaged or dead heroes: `damaged`, `dead_hardcore` and `corrupt` are 409 refusals from `Switch` (V `manager.go:285-300`); a hero whose save was refused will not become `active-char`, so a refusal cannot corrupt the last-played record. The client shows the refusal text (`error`) and keeps the old hero.
5. New hero. `POST /api/characters {name, class, plan, hardcore}` creates and switches in one step (the Create path calls `leave` with `Create: true`, V `manager.go:262-265`); until the first save exists the hero appears under `unsaved` (V `manager.go:107-108`), and `ActiveHero` ignores a name without a save (V the `HasSave` check in the diff). So for the first minutes of a new hero the launcher's last-played fallback would still be the previous hero: that is a window where an app restart reopens the old hero (U: how long until the first save, not measured). The client should show a "not yet saved" line for `unsaved` heroes and not promise that a restart returns to them. This is a launcher-side edge, not an API gap, but it is the one visible seam between the fix and the switcher.
6. Multi-instance: `ActiveHero` takes the last matching glob result, so with more than one instance directory the winner is the last in glob order (V the loop in the diff; `got` is overwritten per file, U that more than one instance dir exists in the packaged app). The client talks to one instance's listener and is unaffected.

## 8. Open questions

1. Is a single-press Tidy planned? It would remove AI row 6 and one JS plan (V AI 0 item 6, S).
2. Does the owner want passcode users on the native client at all (A9), or does the launcher always hand its own token to its child? If the second, A9 shrinks to nothing and passcode mode stays web-only.
3. SSE payloads (push data, not just topics) are out of v1 (S AI 4.4); is poll-on-topic enough for the Flutter pacing gates (flutter pack section 5b idle CPU 3 percent)? U until card 54415 measures.
4. The route table RT is not on main; its rows are the best source for G8's route list. The coordinator should merge it before A2 starts.
5. `GET /api/log` and `/api/update*` reply shapes were not read this session (section 2.1, 2.7, 2.8 say U); read them when those screens get cards.
