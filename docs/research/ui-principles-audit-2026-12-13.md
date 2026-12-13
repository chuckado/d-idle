# d.idle window (ui/): audit against the UI principles proposal

> status: research, 2026-12-13 (card uiprinc). The proposal (owner vault, `Projects/d2-idle/specs/ui-design-principles-proposal.md`) is NOT adopted; this doc only measures the app against it. Tags: V = read in this tree or run (file:line or command named), S = secondary or web snippet, U = not verified. Written by an AI agent; the owner decides. Classic 1.14d is the game; nothing here is D2R-specific.

Read: the proposal, `artifact.md`, `flutter-craft.md`, `philosophy.md`, `tooling.md` of the research handoff (the first and the summary parts in full, the rest by section), ADR 0038, `docs/ui-rc.md`, and `ui/lib` of origin/main (073fb4c32, V: the worktree is that commit). Not run: no Flutter build, no screenshots, no CPU numbers; everything about runtime cost below is read from code (U until measured). Note `docs/ui-rc.md` rows 5, 6, 8 are out of date: the link banner already shows `adviceFor` and a Retry button (V `ui/lib/app.dart:385-448`, `Session.errorKind` at `ui/lib/data/session.dart:53`) and Settings has an About line (V `AboutLine` at `app.dart:367`).

## 1. The eight principles

### P1 Status board first
- Today: the Live section opens first (V `shell.dart:19-28`, `initial = 'live'`). Its card shows the hero header (name, level, area, life/mana/XP bars: `live.dart:188-260`), the activity line (`live.dart:132`), a health strip, quest strip, Needs-you rows (`live.dart:143`), and an 8-row feed (`live.dart:303`). In the wide layout the video and feed sit in the left column and the hero column on the right (`live.dart:150-175`), so the first thing the eye meets is the video, not the "going well? need me?" answer. The bot's own one-line verdict (`glance.sentence` word and reason, parsed at `data/models.dart:64-79`) is rendered only in `hero_panel.dart:117`, and I found no caller of `HeroPanel(` outside its definition (V grep; it may be the Hero-section path, U). Live does not show it.
- Gap: "is it going well" has no single sentence on the home view; "need me" is a list at the bottom of the right column, with no count or badge in the sidebar (V: `Section` has only id, label, glyph, `shell.dart:11-14`; no badge or toast anywhere, V grep).
- Smallest change (S): put the glance sentence (`word: reason`) and the needs count as the first line of the Live card, above the bars; move the video below the fold in the wide layout or make it a toggle.

### P2 Calm by default
- Today, mostly yes: no `AnimationController`, no `.repeat(`; the only tickers are `Glow` (sidebar selected item, `budget.dart:227-262`) and the 30 fps `Timer.periodic` of `RarityGlow` (`glow.dart:184-190`, hover cell and tooltip only). Both stop when the window is unfocused or 5 s after input (`budget.dart:56-62`, `EffectsPolicy.glowIdleAfter`), and `TickerMode` gates every descendant (`budget.dart:177`). Reduce-motion is read from `MediaQuery` (`budget.dart:167`).
- Gap: the always-selected sidebar item glows (`shell.dart:225`) whenever the user has moved the pointer in the last 5 s, so chrome pulses for routine navigation; the proposal reserves glow for rare events. Two classes named `EffectsBudget` exist (`effects/glow.dart:48` and `effects/budget.dart:72`) with a `BudgetScope`/`EffectsScope` pair (`glow.dart:117-121`), which is a maintenance hazard. Rarity glow fires on hover for any magic-or-better cell (`vault.dart:495-520`), not on rare events.
- Smallest change: remove the sidebar glow (use a static gold bar); merge the two budget classes (separate card).

### P3 Decisions as a queue
- Today: `/api/needs` rows (text, severity, action buttons) render in Live only (V `live.dart:271-312`, model `live_view_model.dart:88-95`); vault, quest-start and merc decisions each live in their own section (`vault_actions.dart`, `quests.dart`, `merc_bar.dart`). The stream topics are `glance`, `vault`, `quests`, `alerts` only (V `internal/watch/hub.go:187-193`).
- Gap: no cross-section queue, no sort by attention, no persistent badge, no toast for notable events, and error text sits in the banner (not fading, good) but warnings in Live are plain lines. `bad` text fails contrast on panels (section 2.5).
- Smallest change: a badge count on the Live and Vault and Quests sidebar items fed by `needs.length` plus the vault/quest "awaiting" counts the models already hold (U which fields); a toast needs a new widget.

### P4 Two-level disclosure
- Today: mostly flat summary-then-section (nine sections, `shell.dart:19-28`); item tooltips are the second level (`vault.dart:540-615`). The Live quest strip links to nothing deeper. No expanders.
- Gap: Live is already dense (header, health, progress, quest strip, needs, feed, video); there is no summary mode.
- Smallest change: none urgent; keep controls fixed (they are, V: PanelButton positions in `_PauseBar`). Revisit after P1.

### P5 Inspectable bot
- Today: Journal lists the bot's thoughts (`journal.dart`, `/api/journal`); Orders shows blocked reasons (`orders.dart:64`); Live shows only `h.activity`.
- Gap: the app never calls `/api/explain` (what the hero decided lately and what refuses it now, V `internal/watch/explainapi.go:1-30`) or `/api/whyline` (held reason line plus 5-entry history, V `whyline.go:25-60`); V grep of `'/api/...` in `ui/lib` lists 34 routes and neither is among them.
- Smallest change: a "Why?" line under the activity in Live from `/api/whyline` (one GET, the history in a tooltip), then an Explain drawer from `/api/explain`.

### P6 Earned automation visible
- Today: Settings has an Automation block: locked rows show `unlockText` and `(have of need)` progress, unlocked rows a switch (V `settings.dart:65-80, 683-737`, `/api/automation`, Go status at `internal/automation/gate.go:25-36`). Alerts also carries a locked-teaser (`alerts_model.dart:43`).
- Gap: it is buried in Settings as text, not a bar, and sections are never hidden or revealed one at a time; all nine are in the sidebar from the start (`shell.dart:19`). `internal/watch/unlock*.go` (atlas, bestiary, chronicle, quest log, alerts, voice, risk) have unlock states the app does not show except Alerts (U which of them have routes).
- Smallest change: draw progress as a bar and show the next locked item on Live as one line (data `/api/unlocks/next` exists, V route list; UI use U).

### P7 Death as content
- Today: only the counter `deaths ${uptime.deaths}` in `hero_panel.dart:122`; Characters shows `died` (`panel_models.dart:68`, `characters.dart:45`). The feed shows whatever the log carries.
- Gap: no ceremony, no post-mortem. See section 4 for the API: death is in the away log and hall ledger, but with no "what would have helped" field.
- Smallest change: a one-time banner on `uptime.deaths` increase with the last 5 feed lines before it (client-only, no Go); the post-mortem text needs Go.

### P8 Welcome-back digest
- Today: none. The bot has `/api/return` and `/api/away` (V route list; `returnscreen.go` `BuildReturn`, `AwayAfter = 20 min`, `returnscreen.go:31`) that power the web dashboard's return screen; `ui/lib` calls neither (V grep).
- Gap: opening the window after hours shows the same Live card as always.
- Smallest change: call `/api/return` on first connect when the last-seen time is older than 20 min and show 1 to 3 headlines plus a collapsible list (needs the JSON shape of `ReturnData`, U not read in full).

## 2. Flutter rules check

### 2.1 Tickers and repeat
- `AnimationController` / `.repeat(`: zero hits in `ui/lib` outside `probe/` (V grep). Tickers: one, `_GlowState` (`budget.dart:228-241`), throttled to `glowFrameInterval` and disposed when the budget says stop. `Timer.periodic` uses: `RarityGlow` 30 fps (`glow.dart:187`, only while allowed), `PauseModel` every 5 s (`pause_model.dart:24,40`) and `MercModel` every 10 s (`merc_bar.dart:32,48`) regardless of the SSE stream, and a measurement-only `D2_POKE` timer (`vault.dart:649`). ADR 0038 numbers (0.17 to 0.30 % unfocused, S) agree with this reading.
- Verdict: passes. The two polls are the only idle wake-ups besides SSE; they could ride the `glance` topic (S).

### 2.2 Blur and filters
- `BackdropFilter`, `ImageFilter`, `ImageFiltered`: zero hits (V grep). The one blur is `MaskFilter.blur` on the selected-sidebar glow (`budget.dart:286`) and on the fragment shader path `glow.frag` for hover glow (V `pubspec.yaml` shaders list, `glow.dart:152-155`). The shader is built per paint (`prog.fragmentShader()` and `dispose`, `glow.dart:222-239`), acceptable at one cell.

### 2.3 What rebuilds on a `change` event (V by reading)
- `Session` is a `ChangeNotifier` that notifies only on link/error changes (`session.dart:164-170`); stream changes go through a broadcast `Stream<Change>` (`session.dart:57-58`), so no root `setState`. `Shell` calls `setState` only on selection or sidebar toggle (`shell.dart:70-82`); `DidleApp` has none per poll. 43 `setState` calls in `ui/lib` outside probe, none in a root widget that wraps data (U per-call review).
- Per-topic filtering exists for `ReadModel` (`read_model.dart:41`: `topics.any(c.has)`, 300 ms debounce), Alerts (`has('alerts')`), Journal (`glance`), Vault (`vault`), Quests (`quests`).
- NOT filtered: `LiveModel` reloads on every change of any topic after a 150 ms debounce (`live_model.dart:75-78`) with three GETs (`hero`, `glance`, `uptime`, `live_model.dart:95`); each reload creates a new `HeroStatus`, which makes `LiveViewModel._onBase` see `fresh` (`live_view_model.dart:56-60`) and run `refresh()`: three more GETs (quests, log, needs). So one `change{topics:["vault"]}` costs 6 GETs and notifies twice (`live_view_model.dart:63,76`). `ProgressModel` also re-reads on every change after a gap (`progress_model.dart:119-120`, minGap throttle).
- Widget scope per event: `LivePanel` is a `ListenableBuilder` on the view model (`live.dart:45`), so the whole Live card (header, bars, health strip, quest strip, feed, and the `progress` and `video` children it was handed) rebuilds. The video and progress widgets are constructed in `app.dart:313-321` inside the `Shell` content callback, so they are rebuilt (as new widget instances with a new `HttpFrameSource` from `makeVideo!()`) whenever `Shell` builds: on section change, sidebar toggle or a width change through its `LayoutBuilder` (`LayoutBuilder` in `Shell.build`). Whether `VideoPanel` reconnects on that is U (no `didUpdateWidget` in `video_panel.dart`, V grep, so the first source is probably kept).
- Fix: filter `LiveModel` by topic, wrap the video and progress parts in their own `ListenableBuilder` / `RepaintBoundary`, create the `FrameSource` once.

### 2.4 Fonts, weights, tabular numbers, Flutter pin, Material
- Font assets: none. `pubspec.yaml` declares only `assets/tokens.json` and the shader; no `fonts:` section, no ttf/otf in `ui/` (V `find`). All text uses the system default face. `FontWeight.w600` is requested in places (`live.dart:228`), so weight depends on the system font. No `FontFeature.tabularFigures` anywhere (V grep `FontFeature|tabular`): life, mana and gold numbers will jitter as digits change.
- Flutter pin: `ui/.flutter-version` is 3.50.3 (V), above the proposal's "3.47 or newer"; `pubspec.yaml` `sdk: ^3.14.2`. Passes. (The proposal's Impeller-by-default claim is S from the research file.)
- Material: zero imports of `package:flutter/material` and no Scaffold, InkWell, Icons or Tooltip widgets in `ui/lib` (V grep); the app uses `WidgetsApp` (`app.dart:281`) and its own primitives (`PanelButton` in `section_bits.dart`, `Shell`, `_Meter`). Passes. `OverlayPortal` for tooltips: not used (the tooltip is a card inside the vault panel, `vault.dart:473`, U whether it clips).
- Tokens: JSON data (`assets/tokens.json`, read by `Tokens.parse`, `theme/tokens.dart`), not a `ThemeExtension` (the proposal asks for one; the owner rule of 2026-12-11 says data, V `tokens.json` `_note`). Not a conflict, but the proposal text needs the exception.
- Frames: no `centerSlice`, `DecorationImage` or nine-slice anywhere (V grep); panels are `BoxDecoration` with a 1 px `line` border. The proposal's `Frame` component does not exist yet; there is no art to slice either (placeholder palette, `tokens.json` `_note`).

### 2.5 Rarity cues and contrast
- Rarity second cue: rarity is colour-only for text (feed lines `live.dart:327-332` and tooltip title `vault.dart:565-575` use `rarityColor`); in the Vault cell the rarity colour is the border at 0.7 alpha plus the glow on hover (`vault.dart:495-520`). The glow adds a shape cue (halo strength 0.62 to 1.0, `glow.dart:34-41`) but only for the hovered cell; the border cue is again colour. No text label ("Magic", "Rare") or icon/shape cue was found (V reading; `VaultTip` has `badges` which may carry the quality, U). Magic (#6F7FE6) and set (#4FBF68) are the pair most at risk for colour-blind users (S).
- Contrast: WCAG 2.x ratios computed with `/tmp`-only script below on `ui/assets/tokens.json` (V run). `*` = below 4.5 but at least 3, `!` = below 3.

| token | bg | panel | inset | cell |
|---|---|---|---|---|
| text #EDE3D3 | 15.64 | 14.63 | 15.42 | 14.23 |
| textDim #B3A590 | 8.23 | 7.70 | 8.12 | 7.49 |
| textMute #7D7262 | 4.22* | 3.94* | 4.16* | 3.83* |
| gold #C9A24B | 8.28 | 7.75 | 8.16 | 7.53 |
| good #5FA05A | 6.30 | 5.90 | 6.21 | 5.73 |
| warn #D39A2E | 7.98 | 7.46 | 7.86 | 7.26 |
| bad #C8493F | 4.24* | 3.97* | 4.18* | 3.86* |
| life #B8322A | 3.34* | 3.12* | 3.29* | 3.04* |
| mana #3A62B8 | 3.42* | 3.20* | 3.38* | 3.11* |
| rarityMagic #6F7FE6 | 5.54 | 5.18 | 5.46 | 5.04 |
| rarityRare #E8D45C | 13.25 | 12.39 | 13.06 | 12.05 |
| raritySet #4FBF68 | 8.50 | 7.95 | 8.38 | 7.73 |
| rarityUnique #D49A4A | 8.06 | 7.54 | 7.95 | 7.33 |
| rarityCrafted #E08A3C | 7.45 | 6.97 | 7.34 | 6.77 |
| line #3A2E24 | 1.51! | 1.41! | 1.49! | 1.37! |
| focus #EDE3D3 | 15.64 | 14.63 | 15.42 | 14.23 |

Meter fill against its own track: life/lifeDeep 2.19!, mana/manaDeep 2.25!, xp/inset 8.16 (V run).

Findings (V):
- `bad` as 12 px text on `panel` is 3.97:1: it fails 4.5:1. Used for danger needs (`live.dart:283`, `hero_panel.dart:133`), blocked quest state (`quest_strip.dart:62`), tooltip bad lines (`vault.dart:554`), settings errors (`settings.dart:423`). A text size 12 is "small", so the large-text 3:1 exception does not apply.
- `textMute` fails 4.5:1 on every background (3.83 to 4.22). Used as body text for tooltip req/meta/note lines (`vault.dart:558`), alerts and journal time columns (`alerts.dart:138`, `journal.dart:125`), disabled buttons (`section_bits.dart:172`), quest counts (`quests.dart:311,693`), and the `low` quality colour (`glow.dart:29`). Disabled controls are exempt under WCAG, the rest is not.
- `life` and `mana` fills are only 3.0 to 3.4:1 against bg: acceptable as UI components (needs 3:1) but the tracks (`lifeDeep`, `manaDeep`) are 2.2:1 against the fill; the bars also print numbers beside them, so the number carries the meaning (V `live.dart:345-380`).
- `line` borders 1.4:1: decorative separators are exempt; as the only edge of a focusable cell they are not. The focus ring is a 2 px `focus` outline (`shell.dart:217`), 14 to 15:1: passes.
- Text scale: no `textScaler` or user text-size option (V grep `TextScale|MediaQuery` shows only the disable-animations read). Colour-blind palette option: none.

Script (stdlib, `python3 -I contrast.py ui/assets/tokens.json`, lives outside the repo): linearise sRGB, `L = 0.2126 R + 0.7152 G + 0.0722 B`, ratio `(L1+0.05)/(L2+0.05)`.

## 3. Ranked fixes (max 10)

| # | Fix | Effort | Principle | Tripwire? |
|---|---|---|---|---|
| 1 | Live opens with one verdict line (glance sentence + needs count) above the bars | S | P1, P3 | no |
| 2 | Filter `LiveModel` by topic, scope the video/progress rebuild, create `FrameSource` once | M | Flutter rules | idle frame count |
| 3 | Darken or lighten `bad` (>= 4.5 on panel) and `textMute` (>= 4.5), add a rarity text label or edge shape | S | Look | contrast check |
| 4 | Sidebar badges for pending decisions (Live, Vault, Quests) | M | P3 | no |
| 5 | Why line from `/api/whyline` in Live (Go exists) | S | P5 | no |
| 6 | Welcome-back digest on first connect after 20 min away from `/api/return` | M | P8 | no |
| 7 | Bundle a display and a text font with declared weights, tabular figures on every number | M | Look | font lint |
| 8 | Death banner from `uptime.deaths` increase plus pre-death feed rows; post-mortem later (needs Go) | M/L | P7 | no |
| 9 | Remove the sidebar glow, merge the two `EffectsBudget` classes | S | P2 | no repeat() grep |
| 10 | Automation unlock bars outside Settings; reveal sections one at a time | L | P6 | no |

CI tripwire sketches (each runs under `ui/tools/mac.sh check`, V that the check path exists, `ui/tools/README.md`):
- No looping tickers: a Dart test or shell step greps `ui/lib` (excluding `probe/`) for `\.repeat\(|AnimationController|BackdropFilter|ImageFilter\.blur` and fails on any hit not in an allow-list file (`effects/`). One line of grep; stops regressions at review time.
- Contrast: a `flutter test` (or `python3 -I`) that loads `assets/tokens.json`, computes the ratio of every text token on bg, panel, inset, cell, and fails below 4.5 (except tokens on a short allow-list, e.g. `line`, `lifeDeep`), 3 for the two bars. The table above is the expected output; 20 lines.
- Idle frame count: a widget test with the live shell and fake models: pump, advance a fake clock 30 s with no input and no events, assert `tester.binding.hasScheduledFrame` is false and count frames via `SchedulerBinding.instance.addPersistentFrameCallback` stays 0 (U that Live's `ListenableBuilder` tree stays quiet; the sidebar glow ticker is already off after 5 s, `effects_budget_test.dart`). The measured gate (`gates.sh`, CPU <= 10 %) stays the real check (V ADR 0038 item 6).
- A "no whole-tree rebuild per event" check: count `build` calls of a probe widget under `Shell` while a fake `Session` emits a `vault` change; assert it is 0 for the Live subtree after fix 2.

## 4. What the death, welcome-back and locked-automation panels need from Go

V by reading `internal/watch` (route table from grepping string literals; not every route was opened).
- Welcome back: `/api/return` and `/api/away` exist (`returnscreen.go`: `BuildReturn` is pure over journal lines plus away events; kinds `kill, drop, death, level_up, area_change, potion, quest, close, gold, reward_paid`, `returnscreen.go:63-73`; schema `watch.return/1`). The JSON output of `ReturnData` is what the Dart client needs to parse; I did not read its fields (U). Missing: a "last seen" the client can send or read, so the UI knows to ask (the 20 min `AwayAfter` is server-side for the web page).
- Death: `AwayDeath` events (V above) and the hall ledger (`hall.go:165-170, 393-396`: deaths count, cause, `HallFacts.Cause`) record that a death happened; `uptime` gives a count (`models.dart:88`). Missing: a structured death record (where, killer, life curve before, potions left, what the plan would change); `/api/explain` covers decisions, not post-mortems. That field set needs a new route or an extra kind payload in the away event.
- Locked automation: exists and sufficient for a progress bar (`/api/automation`: id, title, text, unlockText, unlocked, have, need, V `automation/gate.go:25-36`). The other unlock routes (`/api/unlocks`, `/api/unlocks/next`) exist but are unread by the UI; whether `/api/unlocks/next` carries progress is U.
- Decision queue: `/api/needs` plus per-section awaiting lists; no single endpoint ranks them. Client-side merge is possible; a server `attention` field would be better.
- Stream topics: only `glance, vault, quests, alerts` (V `hub.go:187-193`), so `return`/`death` changes ride `glance`. A `death` topic would let a toast fire without polling.

## 5. Tooling check (web, README level only; nothing installed, no config changed)

- Marionette MCP (`github.com/leancodepl/marionette_mcp`, V fetched README): Apache-2.0 (V). Adds the `marionette_flutter` binding to debug builds, then MCP tools to tap, type, scroll, read logs, hot reload and screenshot against a VM-service URI from `flutter run`. The README lists Android and iOS for its native lane and does not say whether macOS desktop is a target; custom-painted widgets are not discussed, and custom design systems need a configuration step or buttons are invisible to it (S/U). Our app is `WidgetsApp` plus own primitives, so that config step applies. The handoff's own caveat (semantics) stands. Verdict: possibly usable on the lab Mac mini; a half-day spike to see whether `get_interactive_elements` lists our `PanelButton`s. Note: debug build means a second binary flavour outside the release gates (U). The lab rule that GUI work runs only on the lab Mac mini through `ui/tools/mac.sh` (ADR 0038 item 4) would apply.
- Dart and Flutter plugin (Flutter docs and Claude marketplace listing, S via search results, not README of the repo): bundles Flutter/Dart skills, hot-reload rules, an accessibility agent and the Dart MCP server (experimental, needs Dart 3.9 or newer, our SDK constraint is ^3.14.2, V `pubspec.yaml`). Plugin rules are not auto-loaded in Claude Code, they must be copied into CLAUDE.md. The install string in the handoff (`dart-and-flutter@anthropic-plugin-directory`) differs from the one in the Flutter docs (`claude plugin marketplace add flutter/agent-plugins`, `claude plugin install dart-flutter@dart-flutter`): check before use. Licence of `flutter/agent-plugins` not read (U; the Flutter repos are BSD-3, S). It needs a Dart SDK on the machine that runs the agent: the small agent box probably has none (U), the lab Mac does. The Dart MCP server is platform-neutral analyzer/test tooling, so macOS is fine (U); it needs a reconfiguration of agent runs, which this audit did not touch.
- Alchemist (`github.com/Betterment/alchemist`, V fetched README): MIT. Two golden kinds: platform goldens (real text, host-specific) and CI goldens (text replaced by Ahem squares, identical everywhere). Its docs note macOS vs Windows/Linux differences for platform goldens and recommend CI goldens in CI. Flutter version support is not in the README (U; its CI uses FVM). Fit: our existing goldens (`test/goldens/<os>/`, `matchesGoldenFile`, V `live_golden_test.dart:33`) are already per-OS; Alchemist's CI-mode would not check real text, so it complements the pixel rows rather than replacing them; `gates.conf` still has pixel tolerance unset (V `ui/tools/gates.conf`, INFO only). No font assets means platform goldens differ across hosts, so fix 7 comes first.

## 6. Open questions for the owner

1. P1: is the video the hero of the Live view, or the status line? That decides fix 1.
2. Is the tokens-as-JSON rule (2026-12-11) an accepted exception to "hand-written `ThemeExtension`"?
3. Colour-blind palette and text-scale option: in the RC, or after?
4. Death post-mortem and `/api/return` JSON: who owns the Go side, and which card?
5. Does the proposal's "10 % idle CPU" stay a measured gate only (V ADR 0038 item 6), with the grep tripwires as early warnings?
