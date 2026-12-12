# Flutter: gates, early tripwires, switch cost, start order (2026-12-11)

> status: research, docs only (card fluttertrip, TASK-61800). Nothing was built or run for this doc. It updates the CPU gates in [flutter-decision-pack-2026-12-10.md](flutter-decision-pack-2026-12-10.md) (the pack's 3 % glow gate and ~150 MB figure are superseded by section 1 here). Tags: V = read in this repo or owner statement; S = secondary or earlier measurement quoted from another research doc; U = unverified estimate. Target: the classic bot's own app window; no game art is committed anywhere in this plan.

Related docs: [flutter-flashy-slice](flutter-flashy-slice-2026-12-10.md), [ui-mac-window-flutter](ui-mac-window-flutter-2026-12-10.md), [ui-mac-window-raylib](ui-mac-window-raylib-2026-12-10.md), [flutter-client-api-gaps](flutter-client-api-gaps-2026-12-10.md), [flutter-codesign-recipe](flutter-codesign-recipe-2026-12-10.md), [native-ui-next-steps](native-ui-next-steps-2026-12-10.md).

## 0. Decision state

The owner decided Flutter on 2026-12-10 and re-confirmed it on 2026-12-11 after asking what a later switch to Raylib would cost (V owner statements). The tripwires below are not a reopening of the decision. They are the list of things we test early on the real Mac app, so that if one trips we find out in a day and not in month three.

## 1. Gate table (as the owner set it, 2026-12-11)

| Gate | Limit | Kind | Measured (lab Mac M4, release build, Impeller Metal) | Status |
|---|---|---|---|---|
| Idle CPU (window focused, nothing moving) | <= 10 % | gate | 1.1 % | pass (S: measured on the spike, rerun on the real app) |
| Unfocused / background CPU | <= 10 % | gate | 1.3 % | pass (S) |
| Memory (RSS) | <= 250 MB | gate | idle 151 MB, unfocused 149 MB, everything on 176 MB; earlier window runs 120 to 146 MB | pass (S) |
| Foreground active use (hover, glow, scroll, animation) | no limit | measured and reported, NOT a gate | glow at 30 fps with pointer active 19 %; glow redrawn every vsync 47 %; everything on 18 % / 176 MB | information |

Owner rule (V, 2026-12-11): the 10 % limit covers idle and background only. There is no hard limit for foreground active use, but we keep measuring and stay aware. Every UI report records the active-use numbers next to the gate numbers; a rising trend is a finding even though it cannot fail a gate.

Notes:
- The 47 % every-vsync glow figure is the reason the effects budget still matters: it would be unacceptable if a glow kept running while the window is idle or unfocused. Rule kept from the pack: effects pause when unfocused and stop animating a short time after the last input (U exact delay; a knob, not a literal in code).
- The gate numbers come from the spike build, not the production app. They must be re-measured on the real app with the embedded game feed (tripwire 8) before they count as passes for the product.
- Where the numbers live: the gate values belong in `docs/contracts/` for the UI once the UI card set exists (a contract change needs the owner's approval line; the owner gave it for these values in the 2026-12-11 statement).

## 2. Tripwires: test early on the real Mac app

Method for all: one agent-day on the real `didle-ui` window (not the spike), on the lab Mac through its documented runner, never on the owner's desktop. "Pass line" is the condition to carry on unchanged; "if it trips" is the pre-agreed response so nobody has to argue it at the time. Order below is the order to run them; 1, 5 and 9 first because they are the cheapest to fail late.

### T1. Text input (the Quests board)
- Risk: Flutter draws its own text fields. IME composition, paste, selection, key repeat and focus traversal are re-implemented by the framework (S: general Flutter knowledge). A Quests board with a note or search field that mishandles dead keys or paste is a visible regression against the web page.
- One-day test: a field in the board with type, paste (large paste, multi-line), select-all, undo, arrow-key navigation, Tab order, dead keys (option-e then a), Japanese or Chinese IME composition, and emoji. Run on the real window.
- Pass line: every case behaves as a native macOS text field would for the features we ship; no lost or doubled characters over a 1000-character typed run.
- If it trips: keep text entry minimal (single-line, plain), move rich editing to the browser dashboard through an "open in browser" button, and file the exact failing case upstream. Not a reason to switch alone.

### T2. 2x / retina scaling
- Risk: the spike pictures were taken on a headless Linux display and a Mac window; fractional scale factors (1.5x on some Linux, 2x retina, mixed-DPI monitors) change text edges, 1 px borders and shader coordinates (S: the Slint pack measured a 2x first-frame cost; Flutter's number is U).
- One-day test: run the window at 1x, 2x and a fractional scale, drag it between a retina and a non-retina display if two exist; screenshot all views; check hairlines, glow shader coordinates (devicePixelRatio handling in the fragment shader) and the tooltip position.
- Pass line: no clipped or doubled borders, shader effects scale with the window, pixel-compare against the 2x reference within the tolerance rule (same layout, fonts, colours; anti-aliasing differences allowed).
- If it trips: fix tokens to logical pixels and pass the ratio into every shader; if shader scaling is not fixable, ship effects at a fixed logical size and drop the effect on mixed-DPI moves.

### T3. Accessibility and screen reader
- Risk: Flutter builds its own semantics tree. VoiceOver works if widgets carry labels (S); custom painted widgets expose nothing unless we add `Semantics`. This was one of the reasons Gio was dropped (V decision pack 1b), so we must not lose it by painting everything by hand.
- One-day test: turn VoiceOver on, walk Live, Vault grid, tooltip and quest strip with the keyboard only; check focus order, labels, the grid's item announcements and that status changes (needs-you appears) are announced.
- Pass line: every interactive element is reachable and labelled; the Vault grid announces item name and key properties; a status change is spoken.
- If it trips: a `Semantics` pass is cheap (hours per panel) if painters are wrapped from the start, so the rule is that every CustomPainter widget gets a Semantics wrapper in the same PR. Expensive only if we find the grid cannot expose per-item nodes; then fall back to a hidden list-style semantics tree.

### T4. Glow and shader cost under load
- Risk: 19 % and 47 % are active-use numbers on an otherwise idle machine. Under load (the game, the bot, a stream encoder running) frame pacing may degrade, and a glow can steal time from the game (the app runs 8 hours, V pack ADR item 5).
- One-day test: run the real app next to a running game session (or a CPU burner standing in for it) for one hour with glow, vault scroll and quest animation on; log CPU, GPU time per frame, dropped frames and thermal state; repeat unfocused.
- Pass line: idle and unfocused stay <= 10 % (gate); foreground active numbers are recorded; no frame over 16.7 ms during vault scroll (S: the spike had 0 over 16.7 ms in a scroll test).
- If it trips: the active numbers are not a gate, so the response is the effects budget: lower the glow frame rate (30 fps is already the measured step), stop after input idles, drop the shader to a pre-rendered animation sheet. A gate trip (idle over 10 %) means the effect that ran while idle is a bug, fixed before merge.

### T5. Linux GTK3 packaging and font differences
- Risk: Linux needs GTK 3, epoxy and a GL/EGL driver at run time (S: `ldd` listed 76 libraries on the build host, none missing there; a minimal distro may lack them). Text edges differ 3.0 to 3.8 % of pixels between Mac and Linux CPU renders (S, flutter-decision-pack section 1b), which the owner's tolerance rule accepts.
- One-day test: run the Linux build on a clean container or VM image of two distros (one Debian-family, one Arch-family), without dev packages, headless through the private virtual display; list missing libraries; start the app with and without a GPU driver; compare the Live view against the Mac render.
- Pass line: starts with a documented short package list; software GL fallback works; layout and colours match to the eye, edges within tolerance.
- If it trips: document the package list in the release notes and make the browser dashboard the fallback (already in the pack, item 7: fallback when the UI is missing or fails twice). Linux can ship later than Mac without blocking the decision (Mac first, V owner).

### T6. macOS codesign and notarization with the updater's in-bundle symlinks
- Risk: this is the riskiest packaging fact. `codesign --deep` fails on a stale outer seal (V flutter-codesign-recipe: the app seal recorded an older `App.framework` cdhash); the recipe that verifies signs inside-out (frameworks, then the app, last). The updater today refuses symlinks in archives (V decision pack 3b, `internal/didleupdate/extract.go` tar loop admits only dirs and regular files); the symlink-aware extractor was proven on the spike (V recipe section 3: extracted copy passed `codesign --verify --strict --deep`).
- One-day test on the real bundle: (a) build, sign inside-out with a Developer ID or ad-hoc identity, `codesign --verify --strict --deep`; (b) tar it, extract through the real updater path, verify again; (c) submit to notarization if credentials exist (U: nothing run in the repo's docs for notarization, Apple docs knowledge only); (d) run an update that replaces the UI tree while the app is closed and again while open; (e) a UI-only update at an equal VERSION (the BUILD stamp bug in the pack, tool T3).
- Pass line: verify passes after extraction, Gatekeeper opens the app on a second Mac that never built it, a UI-only update refreshes.
- If it trips: fall back to shipping the UI tree as a separate signed archive that is unpacked by the macOS installer path (no symlink admission in the Go extractor), at the cost of a second update channel for the UI. Keep the symlink extractor change behind a second-agent security review either way (V pack: it is on the signed-update path).

### T7. Window chrome, menus, tray
- Risk: the owner allows chrome to differ per OS (V), but a Flutter window has no native menu bar content unless we add it, no tray icon without a plugin, and no native dialogs for file pick or confirm without a package. The tray is today a Swift helper (V native-ui-next-steps T2: the tray row `open_window` runs `didle ui`).
- One-day test: standard Mac behaviours on the real window: Cmd-Q, Cmd-W, Cmd-comma, minimise, full screen, the app menu, Dock click reopening a closed window, opening from the tray row, single-instance behaviour when opened twice (lock file), closing while a drill runs.
- Pass line: all of the above work without a third-party package that loads native code (pack allow-list rule).
- If it trips: add the single missing piece in a small Swift/AppKit shim inside the bundle (the helper already exists) rather than a pub package; menu bar via the platform menu API Flutter provides.

### T8. Startup time and memory with the embedded game feed
- Risk: the gate numbers come from a spike that did not decode the game feed. The optional game picture (`/stream` MJPEG, palfeed) needs a decoder in Dart; a Flutter MJPEG decoder is real work (V client-api-gaps 2.1) and can raise memory and CPU well past the 250 MB and 10 % gates.
- One-day test: first frame time cold and warm; RSS and CPU idle, unfocused and with the feed visible, over one hour; the 8 hour soak runs later as a night job.
- Pass line: RSS <= 250 MB and idle/unfocused <= 10 % with the feed paused or hidden; with the feed visible the numbers are reported (foreground, not a gate); cold start to first frame measured and recorded (U: no startup number exists yet, so no limit is proposed here; the owner sets it after seeing a measurement).
- If it trips: the feed pauses when the window is unfocused or the panel is hidden (a requirement from the start), updates at a lower rate, or stays browser-only in week one (first window skips the picture, V client-api-gaps).

### T9. Custom painting freedom (the owner's "any idea" concern)
- Risk: the owner chose Flutter for a high design ceiling ("I want a flashy ui", V). The concern is whether any idea, a particle burst, a fog shader, an item-reveal animation, a custom grid, can be built. Flutter has CustomPainter, FragmentProgram (GLSL-like shaders) and an implicit animation system (S: Flutter docs; the flashy slice built a shader glow, V flutter-flashy-slice).
- One-day test: take the five most ambitious ideas on the owner's list (or, lacking a list, five from the flashy slice: item-reveal burst, animated panel transition, particle ember, shader background, a scrolling grid with a custom tooltip) and build each as a throwaway in under two hours; note which need a shader, which need an offscreen layer, which hit a limit.
- Pass line: at least four of five are doable without leaving the Flutter API; the others have a documented workaround.
- If it trips: the specific idea is cut or pre-rendered (a video or sprite sheet shown as an animation). A pattern of "cannot do" across ideas is the strongest signal for the Raylib question below.

### T10. Dart as a second toolchain (ADR needed)
- Risk: AGENTS.md says Go standard library only; `ui/` is Dart. The pack has proposed ADR text (V flutter-decision-pack section 1). Agents never write `docs/adr/*`; the coordinator or the owner's grill session does.
- What the ADR must contain (checklist for the proposed text, not the ADR itself): (1) scope: Dart and Flutter allowed under `ui/` and nowhere else, the Go module stays standard library only and cgo-free; (2) the SDK pin (`ui/.flutter-version`) and lockfile rule (`--enforce-lockfile`, a card to change `pubspec.lock`); (3) the pub package allow-list with licence per package (`ui/DEPENDENCIES.md`) and the ban on packages that load native code or a network service without a card; (4) licence notes (BSD-3 Flutter and Dart inside a GPL-3.0-or-later combined work, OFL fonts, THIRD_PARTY.md rows, a legal-note line before the first release that ships `didle-ui`, all U on the legal reading); (5) the CI cost (SDK about 2.6 GB cached, a Mac runner job, a Linux job for analyze and test) and who reviews Dart; (6) the updater change (relative in-bundle symlinks on darwin only, signed-update security review); (7) the revert path (delete `ui/`; the browser dashboard is the fallback); (8) the UI compatibility promise (versioned manifests, additive changes, aliases for renames); (9) a review-by date for the gates in section 1.
- One-day test: none. It is a paper decision; the day is spent writing the proposed text and getting the coordinator to assign a number (next free number was 0038 when the pack was written, S; check again).
- If it trips (owner rejects a second toolchain): the question returns to the toolkit decision, and Raylib or a Go-native option becomes the fallback; this is the one tripwire that is a policy, not a measurement.

## 3. What a later switch to Raylib would cost (the owner's question)

Answer in engineering terms. The UI is a thin client of the Go API. If we ever switch, the Dart UI layer is lost and rewritten; most of the rest carries over.

What carries over unchanged (S/V by construction, since none of it is Dart):
- the Go API contract and its fixtures (`watch.hero/1`, `watch.vault/1`, `watch.quests/1`, the SSE stream, the compat promise);
- written specs of each screen (layout, states, copy, error and empty states);
- design tokens: colours, spacing, radii, type scale, motion durations, if stored as data (JSON or a table) and not as Dart constants;
- the art pipeline: icons, fonts (OFL), palette handling (never committed game art);
- the pixel-compare harness and its reference pictures (rasteriser-specific goldens must be regenerated, but the harness and the process stay);
- the Go-side cards that are toolkit-independent: `didle ui` command, tray row, BUILD stamp fix, orphan sweep, SSE data, answer credential.

What is lost:
- the Dart widget code, state management, the API client and models written in Dart, the Flutter-specific shaders (GLSL fragments need porting to the target's shader dialect), widget tests and Flutter goldens, and the Flutter CI jobs.
- Some accessibility work (the Semantics wrappers) because Raylib has no screen-reader support (S: ui-mac-window-raylib; check that doc before relying on this).

Estimate: roughly one more UI-sized effort, that is about the same number of agent-days as writing the UI the first time, minus the discovery work already done in specs and tokens. UNSURE (U): no measurement; a rewrite of this kind usually runs a bit faster than the original because the screens are already specified, and slower where Raylib lacks text layout, widgets, text input and accessibility that Flutter gives for free (S).

Guidance to keep the switch cheap, which costs little now:
1. Keep the UI thin: no game logic, no decisions in Dart that the Go side could own. The week-one list in the API-gaps doc moves decision logic out of page JavaScript into server fields for the same reason.
2. Design tokens as data, loaded at start, not as hard-coded Dart.
3. Specs and pixel references (the bake-off and window pictures, taken from synthetic fixtures) in the repo, one file per panel.
4. One file per panel and no cross-panel state beyond the API client (already the layout rule in the pack).
5. Never let a Dart package into the Go side; never let the UI read files the API does not expose.
6. If the T9 tripwire shows a pattern of "cannot do", decide on the first evidence and not after the UI is large.

## 4. What the UI build starts with after the 0.1.7 cut (order of work, no dates)

The owner set "build after the 0.1.7 cut" (V memory of 2026-12-10). Order:

1. Paper first: the proposed ADR text for the Dart toolchain (T10) handed to the coordinator, and the legal-note line. The ADR must exist before `ui/` merges.
2. The toolkit-independent Go cards, in parallel with everything below: `didle ui` command and lock, tray row, BUILD stamp fix over the whole payload, orphan sweep, SSE data events, answer-listener credential for a native client (V native-ui-next-steps section 0).
3. The updater symlink change with its second-agent security review and the inside-out signing recipe (T6): packaging risk comes before the screens because nothing ships if it fails.
4. Move the spike into `ui/` (pinned SDK, lockfile, allow-list), the window shell, the API client and the token handoff through the environment, with fixtures from the real handlers.
5. The first real window with the Live view (hero, meters, status), then the Vault grid with tooltips, then the quest strip, each with its fixture and golden.
6. Run tripwires T1, T2, T3, T7 on the real window as soon as the Live view exists; T4 and T8 as soon as the effects and the feed exist; T5 on the Linux build; T9 alongside step 5.
7. Record the gate numbers of section 1 from the real app in the first UI report (idle, unfocused, memory as gates; active use as information).
8. Only then: the remaining screens, Windows, the 8 hour soak.
