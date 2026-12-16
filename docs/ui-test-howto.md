# Testing the d.idle window (owner test kit)

> status: current. Build 0.1.8 from main at b36379383 (ad hoc signed, not notarized), card uitestkit4; screenshots in docs/ui/window-rc3/. Gaps at the end.

## 1. Get the app
- The dmg lives on the lab Mac at `~/maclab/uitestkit4/dist/d.idle-ui-0.1.8.dmg` (9.3 MB, 9335457 bytes). sha256
  `8c923b0331fc50cbddfc281862c5ed2331c95239c55c16aedb8db509856cd7cd`.
- Copy it to your Mac yourself (the lab Mac login is `MACLAB_M4_SSH` in `~/.config/d2lab/labmac.env`):
  `scp "$MACLAB_M4_SSH:maclab/uitestkit4/dist/d.idle-ui-0.1.8.dmg" ~/Downloads/` or from a repo checkout
  `UI_MAC_DIR=maclab/uitestkit4 ui/tools/mac.sh pull-dist d.idle-ui-0.1.8.dmg ~/Downloads/`, or send it with LocalSend.
- Check it: `shasum -a 256 ~/Downloads/d.idle-ui-0.1.8.dmg`. Open the dmg, drag `d.idle-ui` to Applications.
- Rebuild any time: `UI_MAC_DIR=maclab/uitestkit4 ui/tools/mac.sh sync && ... dmg` (lab Mac only).

## 2. First launch (Gatekeeper)
Ad hoc signed, not notarized: double click is refused once. Right-click the app, Open, Open again (macOS 15: System Settings, Privacy & Security, Open Anyway). Do not strip the quarantine attribute with `xattr`: it hides exactly the check that tells you the file came from outside. Launched from Finder it reads the token and address from
`~/Library/Application Support/d.idle/ui-token` and `ui-addr` (the bot writes both; with no bot you see the "bot not running" banner).

## 3. With data and no bot (fixture server, vault art)
Needs a repo checkout with Go, python3 and the app in /Applications. In the checkout:
`ui/tools/testkit.sh` (Ctrl-C stops it). It starts the fixture viewer in `tabs-art` mode plus an SSE proxy on a free loopback
port, writes a dummy token to a 0600 temp file and prints a ready line, in another terminal:
`open -n --env DIDLE_UI_ADDR=http://127.0.0.1:PORT --env DIDLE_UI_TOKEN_FILE=/tmp/.../token -a /Applications/d.idle-ui.app`
(`open --env` needs macOS 13+; else run `.../d.idle-ui.app/Contents/MacOS/didle_ui` with the same two variables.) No Go on your Mac:
run it on the lab Mac (`--bin ~/maclab/uitestkit4/bin/uishots`) and tunnel the port: `ssh -N -L PORT:127.0.0.1:PORT "$MACLAB_M4_SSH"`.
The data is fixture data: a Sorceress "Simmy", Den of Evil quest, a vault of 29 items. Item art is PLACEHOLDER colored tiles (the
real D2 icons need a bot with the game install). Video says "paused" (no game).

## 4. Against a real bot
On the machine that runs the bot: `d2bot --ladder --watch --watch-video --watch-token-file <dir>/watch.token` (viewer
`127.0.0.1:8891`, answers 8892; loopback by default). On your Mac: `ssh -N -L 8891:127.0.0.1:8891 -L 8892:127.0.0.1:8892 <bot host>`,
copy the token file's first line into `~/Library/Application Support/d.idle/ui-token` (mode 600), then launch from Finder. Or
by hand: `DIDLE_UI_ADDR=http://127.0.0.1:8891 DIDLE_UI_TOKEN_FILE=<path> open -n --env ... -a ...`. The token is never an argument.
Env: `DIDLE_UI_ADDR`, `DIDLE_UI_TOKEN`/`DIDLE_UI_TOKEN_FILE`, `DIDLE_UI_ADDR_FILE`, `DIDLE_INITIAL_SECTION` (live, vault, quests,
alerts, journal, settings).

## 5. Keys
Up/Down or Tab move through the sidebar, Enter selects, Ctrl/Cmd+B folds the sidebar. Vault: arrows move to the nearest item,
Home/End, Enter/Space activate, Escape clears; the tooltip follows after 0.4 s.

## 6. Known gaps
- Live video: policy from uivideopolicy; the fixture has no feed, so it reads "Connecting to the game video...".
- Not notarized (section 2). No auto update.
- Window-size matrix (2026-12-16, lab Mac mini, fixture viewer, own window, `ui/tools/shotmatrix.sh OUTDIR [WxH ...]`; it calls `mac.sh` only, fails closed on a locked console, refuses an OUTDIR inside the repo; images are never committed). Sections Live, Hero, Vault, Builds, each LOOKED at as a PNG (Live and Hero at every size; Vault and Builds at 560, 700, 900, 1000x800, 1800; the rest only by file size, not by eye). All 9 sizes were captured on main at dd3758f82, which already contains the uiresp8 change (native minimum 560x480, tip 69384a43e); on main without it the D2_SIZE test aid clamps to 800x560, so 560x480 and 700x560 exist only with that change, and the check of the minimum itself is live only once uiresp8 merges. Sizes: 560x480, 700x560, 900x600, 1000x640, 1000x800, 1280x800, 1300x800, 1600x900, 1800x1000 (the Mac screen clamps this to 1800x928).
  Findings (observation only, nothing fixed here; U = my reading, not a measured gate):
  | Size | Live | Hero | Vault | Builds |
  |---|---|---|---|---|
  | 560x480 (Compact, hamburger) | one column, no clipping sideways; the video box stops at about 80 % of the card width and is cut at the bottom (scrolls) | stats grid fits, Loadout cut at the bottom edge (scrolls) | 7 columns, grid centred, last row cut (scrolls) | fits, scrolls |
  | 700x560 | as 560; video box about 76 % of the card width, left aligned, not filling | Loadout and Codex reached by scroll | 9 columns, centred, last row cut | fits, scrolls |
  | 900x600 | icon rail only; video fills the card; bars and rows fit; card cut at the bottom (scrolls) | fits; Codex heading cut at the bottom (scrolls) | 10 columns, centred, 7 rows fully visible | loaded, scrolls (build 37a4e14ea) |
  | 1000x640 | one column, Next unlock line, video fills width, cut at the bottom | not looked at | not looked at | not re-shot (earlier shot was the load race) |
  | 1000x800 | video 540 px high, fully inside; journal below the fold (scrolls) | the whole page fits, Codex included (3 rows); nothing cut | 10 columns, all 10 rows fit, centred | not re-shot (earlier shot was the load race) |
  | 1280x800, 1300x800 | two columns with the full sidebar; everything fits (1300: journal and quest card fully visible) | two columns, large empty area below (about half the height) | not looked at | 1300: loaded, column about 760 px left aligned, empty right side (1280 not re-shot) |
  | 1600x900 | not looked at | not looked at | not looked at | not re-shot (earlier shot was the load race) |
  | 1800x928 | content column capped at about 1400 px, centred, margins left and right; the last journal row is cut by the card edge (the card is clipped, not scrolled in the shot) | not looked at | content column capped about 1400 px, 21 columns, large empty area below the grid | loaded, column about 760 px left aligned, cut at Community orders (scrolls) |
  Gap statement: 800 px height is no longer untested. At 1000x800 and 1280x800 Hero fits with nothing cut; the earlier "Codex cut at the bottom edge" was the fixture without its Codex data (the viewer binary on the Mac was old; the current one serves it). Content cut at the bottom in Live and Hero at 600 px height and below is scrolled, which the stills cannot prove (not tested by scrolling).
  Builds (re-shot after the fix, build 37a4e14ea, rebuilt on the Mac from that commit, fixture viewer cross-built from the same tree; LOOKED at 900x600, 1300x800, 1800x928): the page is loaded at all three. Current build card, the Skills block (three tree columns, 33 skills), the Plan line and the Plans list with their Change buttons are all there. 900x600 fits the content width and scrolls at the bottom; at 1300x800 and 1800 the content column is capped near 760 px, left aligned in the window, with a large empty area to its right; at 1800x928 the list is cut at "Community orders" (scrolls). Other widths and 1000x640, 1000x800, 1280x800, 1600x900 were not re-shot.
  Cause of the earlier "Builds stuck on Loading builds..." (uiresp9, uibuildsload): not a stale binary and not a Builds bug. The in-app shot fired as soon as Live had hero, quest board and feed, while Builds still had its four GETs in flight, and `SHOT_DELAY_MS` was only read by `shootWhenReady`, which main never calls, so the variable did nothing (the byte-identical shots at 4 s and 6 s). The 560 and 700 shots rendered the trees only because the timing happened to differ. The 760+ "Loading builds..." entries of the uiresp9 table are therefore a shot race, not a finding about the app.
  Fix (card uishotwait): `shoot()` in `ui/lib/shot.dart` now waits for the window size, then `SHOT_DELAY_MS`, then until no `Loading...` text is on screen for three polls in a row (at most 15 s, then it prints `SHOT timed out waiting...` and shoots anyway). `SHOT_FORCE_MS` still shoots at once without the wait (connection-failed banners). `shotmatrix.sh` and `mac.sh shot` pass both variables through.
- Re-run: `mac.sh sync; mac.sh pub; mac.sh build` first (the fixture viewer binary on the Mac must be current: cross-build `tools/uishots` for darwin/arm64 into `$UI_MAC_DIR/bin/uishots`), then `UI_MAC_DIR=... UI_FAKE_PORT=... ui/tools/shotmatrix.sh ~/.cache/d2lab/shots`. Default sizes are the nine above; `SECTIONS="live hero"` narrows it.
- Fixture quirks left: Live says "Level 6" next to "Level 7 to 8" (frozen sim hero against a recorded progress line), every journal row reads 00:30 (frozen clock), life 36/120 against "72%" in the why line. The Sorceress hero with Paladin loadout, the Characters list and the quest class are fixed for the app (section 8).

## 7. Reporting a bug
Screenshot the window: Cmd+Shift+4, Space, click the window. Paste into the report: the screenshot, what you did, and the
first line of Settings (build, commit), plus the bot's last lines if a bot was running.

## 8. Action fixtures
The buttons that POST (Repair now, Go now, Order, merc Claim and Revive, Settings switches, Quests, Vault Sell, Equip, Identify, pin, Discard)
answer 404 or 405 on a plain fixture. Start the fixture with a scenario and they answer like the real handlers, statefully (V: the real
`internal/watch` handlers over small desks; unit tests in `tools/uishots/fixtures_actions_test.go`, `ui/tools/test_replay.py`).

    go run ./tools/uishots serve -addr 127.0.0.1:18941 -scenario ok [-merc none|dead|alive]     # or env UISHOTS_SCENARIO, UISHOTS_MERC
    python3 ui/tools/replay.py ui/test/fixtures 18942 --scenario ok [--merc none]                # or env UIREPLAY_SCENARIO

- `ok`: every verb works and moves state. A sale removes the item and pays the stash (5300 start), Equip moves it out of the vault and the worn
  piece comes back, Identify costs 80 stash gold, a switch flips, Repair now fixes the gear and drops the "Weapon broken" row, Go now clears the
  Blood Raven row, a merc revive or claim stays queued 4 s then settles (`-merc dead` shows Revive, `none` shows Claim), a charter order
  (Dark Wood 20 tally, Black Marsh 40) answers 402 `charter-needed` until the body carries `approve`, the quests desk is the real one (start, hand-in,
  mode, auto, and a waiting Imbue pick with its nonce).
- `refuse`: each verb answers with the bot's refusal words: 409 `state` ("the free Rogue is not on offer...", "need N more gold"), 402 `insufficient`
  (charter, 5 tally), 409 `order-state` (five open orders), 409 `pact` (repair), 409 `locked` (automation), 409 `not_ready`, `paused`,
  `auto_never`, `list_changed` (quests), Sell "no room in the stash", Equip "only a Paladin can use it", Identify "the stash holds N gold".
  Wording that is not copied from the Go source is tagged U in the code.
- The Unlocks panel reads `GET /api/automation` and `GET /api/unlocks/next`; both answer in every mode, scenario or not (On, Off and Locked rows with
  unlock condition and have-of-need, and the next-unlock teaser; a request with a Referer keeps the old 404). Under `ok` the switch POST flips what the GET serves.
- Characters (card uireplaychar; mirrors `tools/uishots/fixtures_chars.go`): `GET /api/characters/rules` and `GET /api/plans?class=<class name>` answer in every
  mode. Under a scenario `GET /api/characters` without a Referer is the stateful desk (Holy active, Zapp, Arrow) and `POST /api/characters` (create: `name`,
  `class` id, optional `plan`), `/switch`, `/delete` (archives; `confirm` = the name) and `/restore` (`archive` id) change the next list; a request with a Referer
  keeps the frozen `?chars=` picture. `ok` refuses only what the real desk refuses (`bad_name`, `bad_class`, `bad_plan`, `exists`, `hardcore_unbuilt`,
  `not_found`, `already_active`, `active`, `confirm_mismatch`, `bad_archive`; 400 `body` for a field of another verb). `refuse`: caps all false and every verb
  answers 409 `measured_run`. Wording copied from `internal/charsel`; the plan facts block is a short stand-in (U), the ids and names are the real ones.
- Build (card uireplaybuild; mirrors `tools/uishots/fixtures_build.go`, a Sorceress at level 14 in town): `GET /api/hero/build` (and `?detail=<card id>`)
  without a Referer is the stateful desk, `POST /api/hero/build` (choose) and `POST /api/respec`. `ok`: no plan yet (respec says "No plan is chosen yet"),
  a choose locks it and turns Auto-spend on, a second choose answers `already` or 409 `locked`, a respec answers 409 `confirm` until `confirm` is true
  (409 `changed` when `spend` is not the free one), then stores the order and the next GET shows "A respec is already running" (no engine: the plan
  does not change). `refuse`: the hero follows a locked plan with the free respec used, so choose answers 409 `locked` and respec 409 `not_now`.
  Words and codes copied from `internal/points`; the card summaries other than Fire Ball are a stand-in (U).
- Skills (card uireplayskills; mirrors `tools/uishots/fixtures_skills.go`): `GET /api/skills` answers in every mode with the same three-tree page the fixture viewer
  serves (schema `watch.skills/1`, a level 18 hero with 2 unspent points; the data was dumped from the Go fixture, V). `--class sorceress|paladin` (or `UIREPLAY_CLASS`,
  default sorceress) picks the hero and the three plan skills of the second tree; an unknown class is a Paladin, as in the viewer. `allocate` is false (no POST).
- No scenario: nothing else changes (pictures stay byte-identical). Only requests without a page query (the native app) get the stateful answers.
- The app needs the answer address: `DIDLE_UI_ANSWER_ADDR` for the Go fixture behind a proxy; the replay server rewrites `answerPort` itself.
  The vault the app sees under a scenario is the `act` state (40 items on tabs); replay uses `vault_grid.json` when the recorded vault is empty.
