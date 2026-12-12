# Idle Mode: trends and design (card idlemode, TASK-55900)

> status: research, 2026-12-10, docs only. Question: a small corner window with the game feed and a data strip, so a run can be watched without the whole screen. Consumer: the Flutter window-shell and Live cards ([flutter-decision-pack-2026-12-10.md](flutter-decision-pack-2026-12-10.md), [ui-toolkit-landscape-2026-12-10.md](ui-toolkit-landscape-2026-12-10.md)). API facts come from [native-client-api-inventory-2026-12-10.md](native-client-api-inventory-2026-12-10.md) (AI) and `agent/apigaps` `docs/research/flutter-client-api-gaps-2026-12-10.md` (not on main yet; S). Tags: V = read in a source this session (URL given), S = search snippet or secondary, U = unverified or my estimate. Classic 1.14d only; no D2R claim is made. Nothing quoted at length.

## 0. Summary (the three findings)

1. The market shape that matches this feature is the "desktop companion" idle subgenre, not the classic incremental. Steam Page Analyzer counts 136 Desktop Companion releases so far in 2026 against 19 a year earlier, and the whole Idler tag grew about 150 percent (S, [steampageanalyzer.com/niches/idler](https://www.steampageanalyzer.com/niches/idler); its own counts, inflated in part by a May 2026 tag overhaul). Games like Rusty's Retirement, Tiny Pasture and Ropuka's Idle Island sit at the bottom of the screen (V, [gamepressure.com](https://www.gamepressure.com/newsroom/from-rustys-retirement-to-tiny-pasture-the-new-wave-of-desktop-bu/z679b4)). Players expect "small, low-attention, bottom edge". Whether any of them is always-on-top or click-through the article does not say (U).
2. Always-on-top is a solved problem on Windows, macOS and Linux X11, and a platform risk on Wayland. `window_manager` lists macOS, Windows and Linux for every API we need and documents the Wayland caveats we must design around: click-through without hover forwarding on Wayland, no keyboard grab (V, [window_manager README](https://raw.githubusercontent.com/leanflutter/window_manager/main/README.md)). On GNOME-on-Wayland there is no sanctioned always-on-top for ordinary clients (S, [wayland_layer_shell](https://pub.dev/packages/wayland_layer_shell), [GNOME discourse](https://discourse.gnome.org/t/any-way-to-set-window-always-on-top-programmatically/31579)).
3. macOS over full-screen apps needs a panel-class window, not just a high level. The forum recipe is a non-activating panel, `canJoinAllSpaces` plus `fullScreenAuxiliary`, a raised level and `orderFrontRegardless` (S, [Apple forum thread](https://developer.apple.com/forums/thread/826308), [Qiita](https://qiita.com/a_jike/items/7eb5240b5ecb9a0c4fd7)); one user still failed to get over another app's full-screen space (S, [Xojo forum](https://forum.xojo.com/t/have-a-global-floating-window-follow-to-other-spaces-desktops/65293)). The Flutter plugins cover part of it; a small native Swift shim is likely (section 3.2).

Recommended layout in one line: a 360 by 232 window (16:9 game feed 360 by 202 plus a 30 px strip, section 4) in the bottom-right corner, strip always visible, hover to expand the strip into a two-row panel, a "ghost" mode that is click-through at 55 percent opacity, one global hotkey to toggle.

## 1. How current idle games and tools handle background play

What I could and could not read. The search tool returned nothing specific for Idle Champions, Melvor Idle, NGU Idle, Realm Grinder or Cookie Clicker mini modes (S, one search; I did not open their wikis, so "has no mini mode" is NOT established, only "not found": U).

| Pattern | Evidence | Relevance to d.idle |
|---|---|---|
| Browser idle games depend on tabs staying alive; players report pause on minimize or tab switch, and a separate window keeps running | S, itch.io posts via search ([devlog](https://nemphisgames.itch.io/idletree/devlog/454814/problems-with-playing-on-the-web)) | d.idle is a native process, so the game runs regardless; the window only needs to stay visible |
| Offline progress is computed on return from the elapsed time; Clicker Heroes had no 24 h cap | S, [Clicker Heroes blog](https://blog.clickerheroes.com/offline-progression-in-clicker-heroes/embed/) | We have a real game, not a simulation, so the analogue is a "while you were away" summary built from the journal (section 4.7) |
| Desktop companions: Rusty's Retirement, Ropuka's Idle Island, My Little Life, Tiny Pasture, ZM Desktop Elf live at the bottom of the screen | V, gamepressure link above | Confirms the bottom edge as the idiom; no detail on interaction |
| Bongo Cat, the most played idle title on Steam per one report | S, [dlcompare](https://www.dlcompare.com/gaming-news/bongo-cat-hits-210k-players-as-idle-games-take-over-steam) | Proof that "tiny, transparent, always there" has an audience; no layout facts |
| Diablo companion overlays: Mobalytics (hotkey in-game overlay), D4Builds on Overwolf (auto-launching overlay), Diablo4Companion (open source, preset overlay), th.gl apps | S, [1v9.gg roundup](https://1v9.gg/blog/best-diablo-4-overlay-and-companion-apps), [Overwolf D4Builds](https://www.overwolf.com/app/d4builds-d4builds), [GitHub](https://github.com/josdemmers/Diablo4Companion) | These overlay INSIDE the game; our case is a window about the game. Shared conventions: hotkey toggle, auto-launch with the game |
| D2 stat trackers meant for OBS window capture (a Diablo II mod tracker whose author warns not to minimize it) | S, [itch.io tracker](https://arkl1te.itch.io/stat-tracker-for-diablo-the-hell-2-mod) | A strip window must be capturable: keep it a real top-level window, not click-through-only in the only mode (U) |
| Stream overlay packs are decorative frames, not live stats | S, [streamspell](https://www.streamspell.com/post/best-stream-overlays-for-diablo-iv-lord-of-hatred) | Not a model |

Three current examples (the brief asked for three): the Steam desktop-companion wave (Tiny Pasture, Rusty's Retirement, Ropuka's Idle Island, V gamepressure), Bongo Cat (S dlcompare), and the Overwolf-hosted Diablo IV overlays (S Overwolf, 1v9). None is a monitoring strip for a bot, so the data-strip layout below is our design, informed by convention, not copied from a product (U).

Gaps I did not close: system tray and menu-bar widgets, dock or taskbar badges, toast milestones in named idle games. These are OS features; the platform notes in section 3.4 are from memory (U).

## 2. What mini modes show and how they behave

The research above gives almost nothing on exact numbers or layouts of named products (U). What follows is design convention I am proposing, tagged U, not an observed fact:

- Numbers that matter for an unattended run: is it alive and progressing (state), how fast (rate), what went wrong (deaths, needs-you), and what it just found (last event). Four numbers, one word.
- Layouts: strip (one row, fixed segments), ticker (scrolling last-event text), corner HUD (a stacked block). We pick strip plus a one-line event ticker; scrolling text costs repaint and is hard to read, so the ticker is a fade between events, not a scroll (U).
- Interaction conventions on the platforms: hover-to-expand, pin or unpin (always-on-top toggle), click-through toggle, opacity slider, global hotkey. `window_manager` provides `setAlwaysOnTop`, `setOpacity`, `setIgnoreMouseEvents(forward)`, `setPosition`, `setSkipTaskbar`, `setAsFrameless` (V README). Overlay-style apps use a hotkey to summon because a click-through window cannot receive clicks (S, Mobalytics hotkey above).

## 3. Platform behaviour in Flutter desktop

### 3.1 Plugin matrix

| Plugin | Facts | Source |
|---|---|---|
| `window_manager` (leanflutter) | Lists macOS, Windows, Linux for every API in the README table. `setAsFrameless` on macOS keeps legacy transparent background and shadow defaults. `setVisibleOnAllWorkspaces` honors `visibleOnFullScreen` on macOS. `setIgnoreMouseEvents(forward)` keeps hover events on macOS, Windows and Linux X11, not on Wayland (ignores the mouse without forwarding). `setPosition` honors `animate` on macOS, immediate on Linux. Transparent shadow with hidden title bar needs an RGBA visual on X11 or XWayland. `grabKeyboard` returns false on Wayland. Server-side decorations depend on the window manager | V, README raw link above |
| `window_manager` fork notes | One fork says always-on-top and always-on-bottom need X11 and that position calls return silently on Wayland (Wayland keeps clients out of placement) | S, search result summary of the `multi_window_manager` fork; not read in full |
| `macos_window_utils` | Can set the NSWindow level and reorder within it, make the window transparent with alpha, and ignore mouse events. Collection behavior: not mentioned on the page | V, [pub.dev](https://pub.dev/packages/macos_window_utils) (summarized by the fetch tool) |
| `bitsdojo_window` | Always-on-top, click-through and opacity: not listed. Has screen-relative positioning (center, corners). Linux supported | V, [pub.dev](https://pub.dev/packages/bitsdojo_window) (summarized) |
| `wayland_layer_shell` | Wraps gtk-layer-shell; works on KDE Plasma, not on GNOME-on-Wayland nor X11 | S, [pub.dev](https://pub.dev/packages/wayland_layer_shell) |

Decision input: `window_manager` is the only one with the full verb set; `bitsdojo_window` is not needed for Idle Mode. Whether `window_manager` is compatible with our final toolkit choice is the bake-off's question, not this doc's (the toolkit bake-off was still open on 2026-12-10, U).

### 3.2 macOS Spaces and full-screen apps

- Apple's collection behavior flags: `canJoinAllSpaces` shows the window in all Spaces; `fullScreenAuxiliary` allows it in the same Space as a full-screen window (S, [Apple docs](https://developer.apple.com/documentation/appkit/nswindow/collectionbehavior-swift.struct.md) and the search summary).
- The flags alone were reported as not enough; the working recipe combined a raised level (`floating`, `statusBar` or `screenSaver`), `canJoinAllSpaces`, `fullScreenAuxiliary`, `stationary`, and `orderFrontRegardless` (S, Apple forum thread 826308). A Japanese post says the style mask must include non-activating panel (S, Qiita).
- Consequence: a plain Flutter `NSWindow` may stay behind another app's full-screen Space even with `setAlwaysOnTop` (U: not tested). Budget a small Swift step (convert the window class to an `NSPanel` or set the behavior bits in `MainFlutterWindow`) in the macOS card, and test with a full-screen browser and a full-screen game, both on a Mac (we have a Mac mini and a MacBook, no test run yet).
- Mission Control: `stationary` keeps the window fixed when Spaces are shuffled (S, same forum thread); `Exposé` hiding behavior is not covered by what I read (U).
- Notarization and entitlements: window level and collection behavior are plain AppKit properties, not capabilities; I expect no entitlement change and no effect on notarization (U, no source found). The app is not sandboxed for these calls; if the Mac App Store were ever a target, re-check (U).

### 3.3 Windows

Always-on-top, layered click-through and opacity are standard Win32 behaviors the plugin wraps (V README lists support; the Win32 mechanics themselves I did not fetch: U). Full-screen exclusive games can cover any topmost window; borderless windowed games do not (U, general knowledge). The d.idle game itself runs under Wine on Linux or similar on the lab host, so the primary desktop for the owner is macOS (U, decision pack context).

### 3.4 Linux

- X11: works as for Windows (V README says RGBA visual needed for transparent shadows).
- Wayland: no portable always-on-top; click-through without hover forwarding; positions may be ignored. KDE can use layer-shell; GNOME cannot, except via a Shell extension (S, links in section 0 and [wanderlay](https://github.com/tilacog/wanderlay), whose GNOME claim conflicts with pub.dev and was not verified).
- Design rule: Idle Mode must be usable when "always on top" silently fails. The UI shows a one-line note "Always on top is not available in this session" when the platform reports failure or the session is Wayland (U: how to detect failure is unknown; the API returns no error).

### 3.5 Multi-monitor and remembering position

Store, per monitor identity, the window frame as fractions of the monitor's work area plus the preset name. On launch, if the saved monitor is missing, fall back to the primary monitor's bottom-right preset. Plugin APIs for monitor enumeration are not covered by what I read; `window_manager` has `setPosition` and screen-relative alignment is in `bitsdojo_window` (V above); monitor enumeration needs a check (U: a `screen_retriever` package is the usual companion, not verified this session).

## 4. Proposed Idle Mode for d.idle

### 4.1 Window

| Item | Proposal |
|---|---|
| Corners | `bottom-right` (default), `bottom-left`, `top-right`, `top-left`; margin 16 px from the work area edge (menu bar and taskbar respected) |
| Size presets | S 288 by 186, M 360 by 232 (default), L 480 by 306. 16:9 picture at the top (S 288 by 162, M 360 by 202, L 480 by 270), strip below (S 24, M 30, L 36 px, 12 to 14 px type) |
| Chrome | frameless, rounded 8 px, 1 px outline, no shadow on Linux X11 unless an RGBA visual is present |
| Picture | from the existing feed (`/stream`, `/shot.jpg`, `/api/palfeed`, AI 1.2). First cut uses `shot.jpg` at 1 fps, not MJPEG (S, apigaps notes `shot.jpg` as the cheap fallback). The picture is optional; strip-only mode (height 30) is a size preset "Strip" |

### 4.2 Strip contents (priority order, left to right; the strip drops items from the right when narrow)

1. State dot and word (running, town, parked, stuck, paused, dead) with color AND text.
2. Hero name and level, area short name.
3. XP per hour (`xpPerHour` in `watch.hero/1`, V AI 1.2).
4. Deaths this session, potions or belt, gold, last drop or event, needs-you count, effects-paused icon.

Data source reality check against what the API already exposes (V AI 1.2 unless stated):

| Strip item | Source | Gap |
|---|---|---|
| hero, level, area, XP/h, gold, state, goal | `GET /api/hero`, `watch.hero/1` (`name, level, area, xpPerHour, gold, state, stateLabel, activity, goal`) | none |
| life, mana, merc, supplies (potions), readiness | `GET /api/glance`, `watch.glance/1` `health{gear,life,merc,readiness,supplies{light,word,detail}}` | belt counts are a word and detail string, not numbers (U: not checked for numeric fields) |
| needs-you count | `needs[]` of glance (`kind, sev`) | count by `sev`; the `kind` set is unpublished (apigaps G6, S) |
| park or stuck | glance `needs[]` kinds `stuck`, `paused-for`, `playcap:*` (S apigaps section 2.1) | derive; no dedicated field |
| deaths | not found as a field in the sources I read | U: probably derivable from the journal or alerts; needs a card (counter in the hero reply) |
| last drop or event | `GET /api/alerts?since=<seq>` is the only cursor feed (S apigaps); `GET /api/journal?limit=` for the log | pick the newest row by severity |
| effects paused (power saving) | client-side state | none, local |

Transport: poll plus SSE. `GET /api/events` carries no payload, only `{"schema":"watch.event/1","seq":N}` (V AI 1.1), so on `change` refetch hero and glance; keep a 5 to 10 s timer as a floor because hero and glance changes are not on the event stream (V AI 1.1 "Not on it"). In Idle Mode lengthen polling: hero 5 s, glance 5 s (the web page uses 2 s; V AI 1.2), alerts on `change`. 404 on `/api/currency` is normal (V AI).

### 4.3 States

- Collapsed (default): picture plus one strip row, items 1 to 3 plus needs-you badge.
- Expanded (hover for 400 ms, or the hotkey, or a click on the strip): the strip grows upward over the picture into a two-row panel with all items and the last three events; collapses after 3 s of no hover. Expanded is the only state with buttons (pause, open full app, set click-through).
- Attention: when needs-you goes from 0 to more, or state becomes dead or stuck, the strip border turns the severity color and the window flashes once (a 600 ms outline pulse, no continuous animation). A system notification is sent only for dead, stuck for more than N minutes, or needs-you with `sev` high (U: thresholds are knobs, decided in a spec).
- Ghost: opacity 55 percent, click-through on (`setIgnoreMouseEvents(true, forward: true)` where hover forwarding exists, V README). A global hotkey and the tray or menu-bar icon leave Ghost mode, because a click-through window cannot be clicked.

### 4.4 Interaction

| Control | Behavior |
|---|---|
| Pin | `setAlwaysOnTop`; default on in Idle Mode; fails quietly on GNOME Wayland (section 3.4) |
| Click-through | toggle; default off; auto-off whenever needs-you is raised so the player can act (U, design choice) |
| Opacity | 100, 80, 55; the picture and strip share it |
| Drag | by the strip's left grip; snaps to the four corner presets within 24 px; the frame is saved per monitor (3.5) |
| Hotkey | one global hotkey (default proposed `Ctrl+Alt+I` or `Cmd+Opt+I`) toggles Idle Mode on and off. Global hotkeys on macOS, Windows and X11 need a plugin (`hotkey_manager` is the usual one; not verified: U). On Wayland a global hotkey is generally not available to normal clients (U), so the tray item is the fallback |
| Taskbar or dock | `setSkipTaskbar` in Idle Mode on Windows and Linux (V README lists it); macOS keeps the dock icon unless the activation policy is changed (U). A dock badge for needs-you is a nice-to-have (U) |

### 4.5 Accessibility

State is never color only (word plus shape). Strip text 12 px minimum at size S, 14 px at M and L. Respect the OS "reduce motion" flag: no pulse, just a static border. Contrast: use the app's palette tokens with at least 4.5:1 against the strip background even at 55 percent opacity (the strip background stays solid; only the picture fades, U). Screen readers: the strip is one live region with a summary string ("Paladin level 31, Blood Moor, running, 2.1 million XP per hour, 1 needs you") updated at most once a minute, not on every tick (U).

### 4.6 Power budget (it runs for hours)

- The "effects off" rule: Idle Mode disables glow, particles, blur and any animation except the one-shot attention pulse. This also keeps the 3 percent glow gate trivially met: the 3 percent budget is stated in the brief; I did not find its definition in the files I read, so the figure is cited, not verified (U).
- Repaint only on data change: no 60 fps loop. Picture at 1 fps, strip text updated per poll. The Flutter engine can idle between frames when nothing animates (U, general knowledge).
- Network: two small JSON polls every 5 s plus one image per second on loopback; pause the picture when the window is occluded or minimized (U: occlusion callback availability per platform not verified), and stop all polling when the engine reports the bot is stopped.
- Measure, do not assume: a gate card should record average CPU of the Flutter process over 1 hour in Idle Mode M, on the Mac, as a number (target is the owner's to set; U).

### 4.7 Away summary and notifications

When the owner returns (window focused after at least 15 minutes of idle input, or Idle Mode closed), show a "while you were away" card built from the journal and alerts since the last seen `seq`: XP gained, levels, deaths, drops above a threshold, needs-you raised and resolved. This mirrors offline-progress summaries in idle games (S, Clicker Heroes blog above) but is derived from real events. Notifications are limited to dead, stuck, and needs-you high severity, with a quiet-hours knob (U).

### 4.8 Risks and open questions

1. macOS full-screen Spaces need a test; the plugins may not set `fullScreenAuxiliary` (3.2).
2. Wayland and GNOME: no always-on-top; document it, do not fight it (3.4).
3. Deaths and numeric belt counts have no confirmed API field; a small view-model card is likely (4.2).
4. Hover-to-expand conflicts with click-through; Ghost mode removes hover on platforms without forwarding (Wayland).
5. Screen recording or OBS capture: keep Idle Mode a real top-level window; do not rely on click-through alone (S, tracker note).
6. Not found: any product that is a monitoring strip for a bot; the layout is original, so it needs the owner's look on a real desktop before the sizes are frozen.
