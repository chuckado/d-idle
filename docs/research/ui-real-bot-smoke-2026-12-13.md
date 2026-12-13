# UI against a real Proving Ground bot (2026-12-13, card uireal)

> status: record of one run; fixtures are in `ui/test/fixtures/*_real.json`, test `ui/test/realbot_test.dart`.

V: Proving Ground scenario `board.sm.stop-cascades`, Paladin, seed 11 (registered in its matrix), setups CHEATED (mechanics only, no balance claims), on the builder long lane with the lab d2d (no game.exe, no desktop game). The bot serves the watch API on loopback (port 9300 for slot 0) with the scenario's token; `ui/tools/botsample.sh` sampled every route the app reads every 5 s while the bot ran (about 90 s wall, 30 virtual minutes). The Flutter window itself was NOT pointed at this bot (the bot lives about 90 s and sits behind the builder; U): the recorded replies were run through the app's own parsers and panels in widget tests.

| Section | Against the real bot |
|---|---|
| Live: hero, glance, uptime | real data: name, class, level, area, life, xp, gold, activity, the need "Den of Evil is ready: Start" with its Start post. Fixed: "kills N" was always 0 (the app read only `goal.kills`, and a bot without an order sends `goal: null`); it now shows only with an order |
| Live: health strip | real lights, resists, defense, damage |
| Live: quest strip | real offer and meter line |
| Live: progress | real 26-sample history and points (0 and 0) |
| Live: video | the bot has no game picture: `GET /stream` answers 404, the app maps it to its "No game video" state (V status 404; existing test covers the mapping) |
| Vault | real reply, empty (`exists: false`, capacity 400): empty state |
| Quests | real offers, meter, quests list, stopped list |
| Alerts | real reply, locked (`open: false`, no rows): the teaser state |
| Journal | real 10 lines |
| Hero | loadout and codex parse (`loadout_real`, `codex_real` from the earlier run) |
| Characters, Orders | real one hero, no orders (empty states) |
| Settings | `/api/config` real (contract 1.5, answer port 9301); `/api/update/*` answers 404 on a bare bot, the Updates section is hidden (existing behaviour; the updater lives in the app bundle supervisor, U) |
| Events | `GET /api/events` sends hello then `change` events with topics (V first bytes) |

Wire mismatches found by reading the struct tags and the replies: none in the parsers; the one data fault is the kills line above. Fixture viewer gaps found: no codex route (Hero shows "Codex unavailable" in the gate shots), Orders goldens missing on the Mac (fixed in `mac.sh sync`, card uigates9).

## Start action and the Settings toggle (item 3, 2026-12-13)

V (same Proving Ground bot, board.sm.stop-cascades, Paladin, seed 11, CHEATED setup): the glance offered "Den of Evil is ready: Start" with the verb `POST /api/quests/den_of_evil/start {"chunk":"clear_den"}`. `botsample.sh` posted exactly that verb to the answer port with the bearer token and a JSON body, as `HttpLiveApi.post` does (Python client, not the Flutter window): HTTP 200 `{"ok":true,"reason":"Den of Evil started.","state":"accepted",...}`. So the verb the bot serves and the app posts is accepted by a real bot. The window itself was not clicked on a real bot (U: no Accessibility on the Mac mini, and the bot lives about 90 s behind the builder); the reply is covered by a parse test in `ui/test/realbot_test.dart`.

Settings toggle: `POST /api/update/setting {"check_on_start":true}` to the answer port answers 404 `{"ok":false,"code":"route"}` on this bot, as `/api/update/status` and `/api/update/settings` do. A lab bot cannot serve the updater routes (they belong to the app's own supervisor, U), so the check-on-start toggle could not be exercised live and the Updates section stays hidden against it. What is covered: the 404 reply parse and the existing fake-server tests of the toggle.
