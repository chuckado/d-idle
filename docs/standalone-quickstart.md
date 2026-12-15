# d.idle player guide

> status: THE player guide (UX decision 2026-12-03, Q8): the one page for someone who wants to run d.idle and play along. Audience: players. Developers read [running.md](running.md); the other first-run pages are banner-marked with their audience (quickstart.md, first-session.md, first-hour.md, onboarding*.md). Written from the code of `cmd/didlebundle` and the slice docs ([standalone-bundle.md](standalone-bundle.md), [standalone-bundle2.md](standalone-bundle2.md), [standalone-windows.md](standalone-windows.md)). The clean-machine drill (`docs/probes/bundle-drill-2026-11-30.md`) has not been read into this page yet: anything marked UNVERIFIED depends on it and must be re-checked against that record before release. Windows is partly verified (see its section).

At first the hero asks you to decide most things. Each unlock hands one more decision to the bot.

## How it plays

d.idle plays a classic Diablo II hero for you while you watch on a local web page. The contract (ADR 0036, 2026-12-09): the hero fights and survives on its own; the choices are yours until you earn the automation that makes them.

- **The hero does alone:** fights and skills, potions, retreats, town portals, dying and fetching its corpse, repair and the other town chores, spending stat and skill points from your plan (or the class default plan if you pick none; Auto-spend can be turned off), and the free Rogue after Blood Raven.
- **You do:** what to wear (equip, swap, empty slots, merc gear), the Start tap on every quest, and every action on a vault item (keep, sell, identify, discard).
- **You earn the automation for:** auto-equip (kill Baal on Nightmare with a hero) and quest auto-start (kill Baal on Normal in this build; the owner decided Andariel on 2026-12-14, ADR 0040 proposed, not yet shipped). The same feat on 3 heroes unlocks it for the whole account, every hero including new ones; a hardcore hero counts double. Once earned, each is a switch per hero in Settings, default On. Until then it stays locked (the catalog carries the unlock text; U: how Settings words it was not hand-checked). Tags: V that the build ships these two as unlocks (`data/unlocks/automations.json`); U that the Baal feat was never checked against a hero that really killed Baal.
- **What parks it:** after 60 minutes (V: `data/playcap/playcap.json`) without any action of yours the hero checks in: it waits in town and shows "Parked: waiting for you". Tap Start on a quest or give any order (or use Resume on that row) and it carries on; a quest it was running is kept. A hero you tend does not park; the clock restarts on any tap.

## Your first hour

The dashboard opens with a welcome card and a short "first 30 minutes" list. In order:

1. Create your hero (pick a class). Pick a plan on the Plan page, or take the class default plan the hero gets by itself (change it any time).
2. Equip your starter gear on the Inventory page. It suggests; you decide. A low Strength is lifted so that body armor is wearable. Once auto-equip is earned, a hero that equips by the gear score is meant to leave what you equipped by hand alone (U: not checked against the code yet, ADR 0036 gate).
3. Look at the Policy sheet. Each row is a rule the hero follows; the defaults are safe.
4. Watch the first fight on the video, or read the Thoughts feed.
5. Open the Quests tile and tap Start on the quest you want done. Nothing starts until you tap Start, until quest auto-start is earned. If none is ready the Journey says "No quest available. Next: ..." and the hero trains meanwhile.
6. Mark junk in the inventory; the hero sells it on its next town visit.

Good drops are kept in the **Vault** (its own page), so nothing is lost when the pack is full. Open an item to see it, equip it or discard it. **Identify** shows an unidentified item's properties (a scroll, gold or Ether pays). **Pins** protect items you want to keep; **Ether** is the account currency the Vault spends. Deaths happen: the bot recovers its body and carries on; if they repeat, make the Policy safer. The Help button on the dashboard brings back the welcome card and the list, and links to this guide.

A hero that plays 60 minutes from scratch is around character level 7 (UNVERIFIED for your machine; the project's own measure is in [first-hour.md](first-hour.md), a developer page).

## What you get

One folder you can unpack anywhere. Run `didle` in it and a bot plays a Diablo II hero for you while you watch on a local web page. There is no installer and no Docker. Inside: the launcher (`didle`), the bot, a viewer helper, the game engine the bot drives, the licence texts and `SOURCE.txt`. A folder without the licence files and `SOURCE.txt` is refused on purpose.

## What you must supply

- Your own copy of classic Diablo II Lord of Destruction at version 1.14d (not Diablo II Resurrected, which does not work). A folder or a `.zip` of that folder. We never ship or download game files.
- The launcher only reads your game folder. A zip is unpacked into a new folder under `data/game`; your zip is not changed.
- Optional: if your folder is not 1.14d, the setup can offer to download the official 1.14d patch from the game vendor's own server. This happens only if you start with `--offer-patch` and then type the word `download` yourself. The file is checked against a fixed SHA-256 before it is kept, and is saved as `data/patch/LODPatch_114d.exe`. The vendor server has no https, so the hash check is the only protection. If the download fails the launcher prints the address, size and hash so you can fetch it by hand and save it at the path it names. Nothing else is ever downloaded.

## First run

1. Unpack the bundle (for example `tar xzf didle-0.1.0.tar.gz`) and open a terminal in the folder.
2. Run `./didle --check` for a verdict on the bundle and your game folder; it starts nothing. (Pass `--game "/path/to/Diablo II"` if you already know the folder.)
3. Run `./didle`. On a terminal the first run asks, in order: your game folder (it lists installs it found, or you type a path or a `.zip`), a hero name (2 to 15 letters, an inner `-` or `_` is fine), the class for a new hero, and who may open the dashboard (default: this computer only). A hero that already has a save is loaded and the class is not asked.
4. The launcher prints `dashboard (this computer only): http://127.0.0.1:<port>` and then an `open:` link. The link holds your access token: do not share it. `./didle --open` also opens it in your browser.
   If the bundle carries the app (`bin/didle-ui/`, or `bin/didle-ui.app` on macOS) the launcher opens that window instead of a browser tab. It falls back to the browser when there is no app, no display on Linux (`DISPLAY` or `WAYLAND_DISPLAY`), a missing library, or a window that exits within 3 seconds of starting. `DIDLE_UI=browser` never starts the window (`DIDLE_NO_UI=1` does the same), `DIDLE_UI=app` starts only the window and never falls back, `DIDLE_UI=auto` (default) is the behaviour above.
5. Your choices are remembered, so later starts need no arguments. `./didle --setup` asks again (change game folder, hero or class). `./didle --dry-run` shows the commands it would run with tokens masked.


## Where things live

Everything the launcher makes goes in `data/` inside the bundle folder (move it with `--data DIR` or the `DIDLE_DATA` variable):

- `didle.json`: your remembered settings.
- `instances/...`: the engine's own files and game config under it. On Windows the engine saves heroes (`<name>.d2s`) to `Documents\My Games\d2d\save` of the Windows user, not into the bundle folder (VERIFIED LIVE 2026-12-01, [drill 2](probes/bundle-windows-drill2-2026-12-01.md)): back that folder up too.
- `logs/`: one log per helper (`d2bot.log`, `d2dview.log`, engine log).
- `watch.token`: the dashboard token. `patch/` and `game/`: only if you used the download or a zip.
- `didle.lock`, `state.json`: present only while running.

On Windows the hero save is not in `data/`: d2d writes it to `Documents\My Games\d2d\save` of your Windows user (`<name>.d2s`); back up that folder, and `data/` for the rest. On Linux back up `data/`. The launcher itself never writes into your game folder.

## The dashboard and who can reach it

By default the dashboard listens on this computer only (`127.0.0.1`). Other devices cannot see it.

You can widen it with `--access lan` or `--access tailscale` (or the last setup question). Only the dashboard moves; the video helper and control sockets stay local.
- `tailscale` binds your Tailscale address and is the recommended way to reach it from a phone: traffic between your own devices is encrypted. It needs Tailscale installed and signed in.
- `lan` binds your home network address. The page is plain http: anyone on that network who gets the link can read the token and open the dashboard, including the bot's controls. Use it only on a network you trust. Never forward the port through your router. If several private interfaces exist, name one with `--iface NAME`.
- Because of that, any non-local start needs a token of at least 32 characters. The launcher creates `data/watch.token` for you and refuses a shorter stored one. To cancel a leaked link: stop the app, delete `data/watch.token`, start again.


## Stop and restart

Press Ctrl+C in the terminal. The launcher stops the bot, which saves the hero and quits the engine, then stops the viewer helper. It waits up to 45 seconds (`--grace` changes this) and then ends them. Do not close the terminal window or kill the launcher with SIGKILL: you may lose progress since the last save. Start again with `./didle`; a saved hero is loaded, not recreated. Only one launcher can use a data folder at a time.

**The tray icon.** On Windows (and on Linux with a desktop session) d.idle puts a small icon in the notification area; it is a helper of the same program, shown as `didle.exe --data <folder> tray run`. Its menu shows the status and offers Start d.idle, Stop d.idle (saves the hero first), Open the dashboard, Open the logs folder, Start at login and Quit d.idle. Stop d.idle (or `didle stop`) stops the bot only: the icon and its helper keep running, so you can Start again from the menu. To end the helper too, choose Quit d.idle (it saves the hero, stops d.idle, then the icon leaves). `didle tray off` hides the icon without stopping anything. Windows may keep a new icon under the `^` arrow.

If the engine grows past 3 GB it is stopped and the bot restarts it (`--d2d-rss-mb`, 0 turns this off).

## Common messages

Real messages from the launcher (prefixed `didle:`). Exit code 64 means your setup needs a change, 1 means a run failed (look in `data/logs/`).

| Message (shortened) | What to do |
|---|---|
| `the bundle is incomplete: <file> is missing; unpack the whole folder again` | Unpack again; do not copy parts of the folder. |
| `<file> is not executable; run chmod +x on it` | Run the `chmod +x` it names. |
| `no game folder: pass --game with the folder of your classic Diablo II 1.14d install` | Pass `--game`, or run on a terminal for the questions. |
| `no hero name: pass --name (2 to 15 letters)` | Pass `--name`. |
| `the hero has no save yet: pass --class with a class name such as Sorceress to create one` | Pass `--class Sorceress` (or another class name; the first-run questions list them). |
| `No Diablo II archive (.mpq) files in the folder...Diablo II Resurrected files do not work.` | Point at the classic install folder, the one with the `.mpq` files. |
| `Problems with: <file>...` / `... is missing` / `looks incomplete` | Copy the named file again from your classic install. |
| `Patch_D2.mpq is not a known 1.14d file. Patch the game to 1.14d...` | Patch your own game, or use `--offer-patch`. `--ignore-version` continues at your own risk. |
| `All required game files are present, but the version cannot be confirmed.` | A warning; you may continue. Quote the fingerprint it prints in a bug report if the hero misbehaves. |
| `the bundle folder path is too long for Windows` | Unpack the bundle in a shorter folder, for example `C:\didle`. The engine cannot start when a file path passes about 259 characters. |
| `another didle is already running on this data folder` | Stop the other one, or use `--data` for a second. |
| `access "tailscale": no Tailscale address ... was found` | Install Tailscale and sign in, or use loopback. |
| `access "lan": several private interfaces found: ...; pick one with --iface NAME` | Add `--iface NAME`. |
| `the socket path ... is too long ...; set XDG_RUNTIME_DIR to a shorter folder` | Set `XDG_RUNTIME_DIR` to a short folder, or unpack to a shorter path. |
| `d2bot exited: ... (logs in <data>/logs)` | Read the log; include it in a report. |
| `d2dview exited unexpectedly` | Same. |

## Reporting a bug

Open an issue on the project's public repository and say: what you did, the exact `didle:` message, your distro and `./didle --check` output. Attach the end of `data/logs/` after you have read it: remove anything personal. Do not post your access link or `watch.token`. The dashboard also has a "Send support bundle" button that shows exactly what would be sent (redacted logs and status, no keys, no tokens) before anything leaves your machine (see [support-bundle.md](support-bundle.md)); UNVERIFIED until the drill: that the button is present and works in the portable bundle.

## GPL and source

The bundle contains GPL-3.0-or-later software, and the game engine in it is built from a public source tree. `SOURCE.txt` in the folder says where the exact source for this build is and which commits it was built from; the `licenses/` folder holds the licence texts, including those of the third-party libraries. This page makes no legal claim. The reasoning and the open questions for a lawyer are in [research/standalone-licence-checklist-2026-11-30.md](research/standalone-licence-checklist-2026-11-30.md). The project is unofficial, not affiliated with Blizzard, and contains no Blizzard files.

## What is verified

Verified by soak: a real start reaches a hero playing in the field, and stop and restart keep the hero (8 hours on Linux, 5.3 hours on Windows, 0.1.4 bundle). The Windows run left the game files unchanged (file hashes before and after were equal). Not yet verified: a start with a lan or Tailscale address and the dashboard from a second device, that the 3 GB engine restart works and that 3 GB is the right limit, how long the first start takes on your system, and whether the engine needs a display on every system.

## Windows (soaked; hands-on checks pending)

The Windows zip has run on a Windows 11 PC. The 0.1.4 bundle ran 5.3 hours (not the full 8 hours) from a scheduled task with no console: the hero carried on after a stop and restart, a killed launcher left no stray processes, and no login-link token reached a log ([soak record](probes/bundle-windows-soak-0.1.4-2026-12-03.md), [earlier drills](probes/bundle-windows-drill3-2026-12-01.md)). Still pending, because they need someone at a Windows desktop: the browser setup page, the tray icon and its notices, closing the console window, autostart across a log-off, a double-click start, and a PC without the Visual C++ runtime. Caveats from [standalone-windows.md](standalone-windows.md): the unsigned program will trigger SmartScreen ("More info", "Run anyway") and possibly antivirus warnings; stop with Ctrl+C (closing the console window ends the engine without saving); the memory limit has not been seen working on Windows; unzip to a short path such as `C:\didle`.
