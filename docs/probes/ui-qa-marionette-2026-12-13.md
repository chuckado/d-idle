# UI QA with Marionette, 2026-12-13 (card uiqa)

> status: probe result. Tags: V = seen in this run, S = from reading the code (suspect), U = not tested.

## Setup (V)
- Debug entrypoint `ui/lib/main_marionette.dart` on the lab Mac, own dir `maclab/uiqa`, console not locked (`mac.sh locked` exit 0). The Marionette MCP was not exposed to this session, so the shell client `marionette --uri ... <cmd>` ran over ssh (tap by text/key/coordinates, press-key, swipe, take-screenshots, get-interactive-elements).
- Backends: `uishots serve` in `tabs-art` mode behind `ssproxy.py` (1280x800 run, token `testkit`, `DIDLE_UI_ANSWER_ADDR` set to the viewer, else every action says "answer address not known"), then `replay.py` (recorded real replies; with `--token secret` for the wrong-token run; 800x592 via `D2_SIZE`).
- Everything started on the Mac was stopped (flutter run, app, replay, viewer, proxy; `ps` empty).
- Fixture limit: `uishots serve` answers 404/405 to the Live alert verbs, quest mode/auto-start and `/api/orders` POSTs, and "no instant sale" to Sell. Those are fixture gaps, not app bugs; they hide the success paths, so the success paths of Repair, Go now, Order, Sell, Equip, Identify and Quest start are U. `replay.py` answers every POST 200: only the Live Start verb was run against it (passes: "Start: sent").

## Counts
Pass 27, fail 13 (P1 1, P2 4, P3 8), not tested 9.

## Pass (V)
Sidebar click and Up/Down/Tab/Enter; Cmd+B fold; Live render and Retry; Vault tabs, arrow-key cursor, tooltip, Sell/Equip/Identify enable state, "Sell" quote error line; Quests Stop and Try anyway two-step confirms; Hero scroll to the Codex at 1280x800 and at 800x592 (the earlier "cut off at the Codex" is not reproduced: the panel scrolls to its end); Orders cancel confirm ("Yes, cancel / Keep it"); Characters, Alerts, Journal render; connection banner on server stop ("Cannot reach the bot", stale data kept, "Disconnected: showing the last data") and recovery within 16 s of restart; wrong token banner ("The bot refused the access token"); sidebar auto-collapse to icons at 800 wide; Live scrolls at 800x592; Settings render; Live Start verb on replay.

## Findings

### P1
1. Vault verbs cannot be used with the mouse (S for the leave event, V for no click selection). Cells have only hover (`MouseRegion` onEnter/onExit) and no tap: a click on a cell selects nothing (V: tap at a cell kept "Pick an item with the arrow keys."). The verb bar acts on `_cursor`, and leaving the cell clears it, so moving the pointer to Sell/Equip/Identify disables them. Only keyboard (arrows, then a button) works. Suspects: `ui/lib/panels/vault.dart:1217-1220` and `:773-776` (onExit -> `_setCursor(null)`), `:365-380`, `:497-505` (bar keyed by cursor), no onTap on `_CellView`. Fix idea: click sets a sticky selection; hover only moves the tooltip.

### P2
2. Vault grid ignores arrow keys right after opening the section (V): after a click on "Vault" the first arrows did nothing until a click in the grid. `vault.dart:606,662` autofocus is not winning against the sidebar focus.
3. Raw exception text in the video note (V): "Game video failed. video: SocketException" when the server is down. `ui/lib/state/video_model.dart:358-388` (`${e.runtimeType}`) shown at `ui/lib/panels/video_panel.dart:206`. Say "the bot is not reachable".
4. Settings says "The bot speaks a newer API; a newer app exists" against every current bot (V, both fixtures, contract 1.5): `ui/lib/data/client.dart:16` `clientContract = '1.2'` is below the shipped contract, so the hint always shows (`settings.dart:504`). Misleading for the owner's first test; bump the floor or drop the hint for additive minors.
5. Live shows the wrong-token state as "Bot not reachable. Retrying..." (V, `ui/lib/panels/live.dart:89`) under the correct token banner; the card has no data and says nothing about the token.

### P3
6. Action errors say "refused (404)/(405)" (V; `ui/lib/live/action_api.dart:57`); fine for debugging, poor for a player. A stale line ("Not yet: refused (405)") also stays on screen after the link drops and returns (V).
7. The line "Sell: ..." under the verb bar pushes the grid down 20 px (V, `vault_actions.dart`): layout jump.
8. Item names break mid-word in 1x1 cells ("Amule/t", "Fortifi/ed R...") (V, `vault.dart` cell text; screenshots vault1).
9. At 800 wide the Live card stays a 520 px column on the left, 200 px empty on the right (V; `ui/lib/panels/live.dart:55-62` clamp 520).
10. Quests and Orders have no panel card frame, unlike Live and Vault (V, visual).
11. Readiness line appears twice on Live ("Readiness: Lightning resistance..." and "Readiness: Blood Moor: Lightning resistance...") (V; `ui/lib/panels/health_strip.dart:101` plus the glance text).
12. Failed order ("Trash Cracked Helm / Failed") has no dismiss (V, Orders).
13. Vault header "29 items" while the API total is 40 (the number counts only the open tab; label is ambiguous) (V; S for cause).

### Fixture data or app (the brief's question)
The fixture hero is a Sorceress, the Hero panel loadout says "Your Paladin fights with Zeal" and the Characters list says "Holy (playing now), Paladin 24" (V). This is fixture data: loadout and characters come from a different fixture class, not from an app mapping; fix in `tools/uishots` (`fixtures_loadout.go` class, `fixtures_chars.go`). Other fixture-only mismatches: Live "Level 6" vs "Level 7 to 8" and "Progress: not available" next to a progress line; Merc "Iron Wolf" on Live vs "Mercenary: none hired." on Hero; "Weapon broken" next to Gear "sound"; Life 36/120 vs "my life is 72%"; Mal Rune tooltip shows Cap stats (`fixtures_vault.go:110-120`, a rune with a base item template); every journal row at "00:30". The "Progress: not available" next to a real progress line is also worth a look in `ui/lib/panels/progress_panel.dart:79` (P3, U whether the app or the fixture).

## Not tested (U)
Merc claim/revive (no fixture state shows the buttons), charter 402 flow (no fixture route over the app's POST), Settings automation switches and "Turn on"/"Check now" (no `/api/automation` in the fixture; Settings shows none), vault Sell/Equip/Identify success and confirm sheets, Quests start and hand-in, Live video "paused" state (the fixture serves no /stream), hover tooltip by mouse (Marionette has no hover), window resize live (size set at launch via `D2_SIZE`; below 800x560 is blocked by `MainFlutterWindow.swift:10`).

## Method notes
Marionette sees `Text`, `PanelButton` (keys such as `vault-sell`, `video-retry`) and sidebar `Semantics`; painted vault cells and the sidebar in icon mode have no text (tap by coordinates). `press-key` goes to the focused widget. Screenshots are the Flutter render, 800x592 or 1280x800, no window frame.
