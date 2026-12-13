# Testing the d.idle window (owner test kit)

> status: current. Build 0.1.8 from main at 18b4c7ad2 (ad hoc signed, not notarized), card uitestkit3; screenshots in docs/ui/window-rc2/. Gaps at the end.

## 1. Get the app
- The dmg lives on the lab Mac at `~/maclab/uitestkit3/dist/d.idle-ui-0.1.8.dmg` (9.3 MB, 9333638 bytes). sha256
  `6ee913873ff3d3f89f1d98328587e9195b37b33aa68b4bd6fe47acb2ad535b3e`.
- Copy it to your Mac yourself (the lab Mac login is `MACLAB_M4_SSH` in `~/.config/d2lab/labmac.env`):
  `scp "$MACLAB_M4_SSH:maclab/uitestkit3/dist/d.idle-ui-0.1.8.dmg" ~/Downloads/` or from a repo checkout
  `UI_MAC_DIR=maclab/uitestkit3 ui/tools/mac.sh pull-dist d.idle-ui-0.1.8.dmg ~/Downloads/`, or send it with LocalSend.
- Check it: `shasum -a 256 ~/Downloads/d.idle-ui-0.1.8.dmg`. Open the dmg, drag `d.idle-ui` to Applications.
- Rebuild any time: `UI_MAC_DIR=maclab/uitestkit3 ui/tools/mac.sh sync && ... dmg` (lab Mac only).

## 2. First launch (Gatekeeper)
Ad hoc signed, not notarized: double click is refused once. Right-click the app, Open, Open again. If macOS still blocks it:
`xattr -dr com.apple.quarantine /Applications/d.idle-ui.app`. Launched from Finder it reads the token and address from
`~/Library/Application Support/d.idle/ui-token` and `ui-addr` (the bot writes both; with no bot you see the "bot not running" banner).

## 3. With data and no bot (fixture server, vault art)
Needs a repo checkout with Go, python3 and the app in /Applications. In the checkout:
`ui/tools/testkit.sh` (Ctrl-C stops it). It starts the fixture viewer in `tabs-art` mode plus an SSE proxy on a free loopback
port, writes a dummy token to a 0600 temp file and prints a ready line, in another terminal:
`open -n --env DIDLE_UI_ADDR=http://127.0.0.1:PORT --env DIDLE_UI_TOKEN_FILE=/tmp/.../token -a /Applications/d.idle-ui.app`
(`open --env` needs macOS 13+; else run `.../d.idle-ui.app/Contents/MacOS/didle_ui` with the same two variables.) No Go on your Mac:
run it on the lab Mac (`--bin ~/maclab/uitestkit3/bin/uishots`) and tunnel the port: `ssh -N -L PORT:127.0.0.1:PORT "$MACLAB_M4_SSH"`.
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
- Hero panel scrolling at 800 px height is untested on your screen; the fixture shows the Codex cut at the bottom edge.
- Fixture quirk: the hero is a Sorceress but its loadout text says Paladin.

## 7. Reporting a bug
Screenshot the window: Cmd+Shift+4, Space, click the window. Paste into the report: the screenshot, what you did, and the
first line of Settings (build, commit), plus the bot's last lines if a bot was running.
