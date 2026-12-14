---
status: accepted
date: 2026-12-12
decision-makers: user
---
# 0038: Dart and Flutter as the second toolchain, for the d.idle native UI only

Source: owner, 2026-12-10 ~23:00 ("I want a flashy ui", popup "Commit to Flutter"), re-confirmed 2026-12-11 ~10:50 ("Ok, Flutter is the decision") after asking what a later switch to Raylib would cost, and 2026-12-12 ("File the adr") (V, owner statements). Gates set by the owner 2026-12-10 ~23:10 (RSS 250 MB) and 2026-12-11 ~10:35 and ~10:55 (CPU 10 % for idle and background only) (V). Relates to [ADR 0032](0032-standalone-app.md) (stand-alone app, Go module stays stdlib-only and cgo-free). Amends the AGENTS.md rule "Go standard library ONLY" by one scoped exception (the AGENTS.md text itself is edited by the coordinator, not by this ADR's card). Tags: V = read in this repo or owner statement; S = measured in a doc or card result I did not re-run; U = unverified or an estimate. Scope is the bot's own app window; classic 1.14d and D2R are not involved.

Amended (proposed, 2026-12-13) by [ADR 0043](0043-ui-cpu-gate-with-video.md) (item 6: the idle CPU gate is 10 % of one core without live video and 25 % while the live video plays).

## Context

- The owner wants one self-contained app with a natively drawn UI: no Electron, no bundled Chromium, no system webview for the app window (V, docs/research/standalone-native-ui-plan-2026-12-10.md).
- A one-week bake-off drew the same slice in Flutter, Slint and Gio; the owner chose Flutter for animation and shader headroom (V, docs/research/flutter-decision-pack-2026-12-10.md section 1, docs/research/bake-off-flutter-2026-12-10.md).
- AGENTS.md: Go standard library only; a second toolchain needs an ADR. This is that ADR.
- The UI is a thin client of the bot's loopback JSON/SSE API and imports no Go code (V decision pack).

## Decision Outcome

1. **Scope.** Dart and Flutter are allowed under `ui/` and nowhere else. The Go module stays standard-library only and cgo-free; no Go file imports Dart output and `go.mod`/`go.sum` do not change for the UI.
2. **Separate program.** The UI (`didle-ui`) is a client of the local API only. The web dashboard stays as the phone, stream and remote view and as the fallback when `didle-ui` is missing or fails.
3. **Toolchain pin.** The exact Flutter SDK is `ui/.flutter-version` (3.50.3 on main, V). `ui/pubspec.lock` is committed and checked with `flutter pub get --enforce-lockfile`; a lock change needs a card. One shared SDK on the lab Mac at a fixed path (`ui/tools/mac.sh`), not one per agent. Pub packages come from pub.dev at build time (U that the runner can reach it; a vendored pub cache is the fallback).
4. **What CI and agents run.** `ui/tools/mac.sh check` (pub get with enforced lockfile, `dart format --set-exit-if-changed`, `flutter analyze`, `flutter test`) and `ui/tools/gates.sh [--fast]`, one table, exit 1 on a HARD fail (V, ui/tools/README.md). GUI work runs only on the lab Mac mini through `mac.sh`, in its own window, never on the owner's desktop or the MacBook Neo.
5. **Platforms.** Mac first. Linux (GTK 3) and Windows are planned in docs/research/flutter-windows-linux-plan-2026-12-12.md (see [the plan](../research/flutter-windows-linux-plan-2026-12-12.md); written, not built). Nothing about Windows is measured (U).
6. **Gates (owner values, V).** Idle CPU (window focused, nothing moving) <= 10 % of one core; unfocused or background CPU <= 10 %; RSS <= 250 MB (peak of the two idle scenarios). Foreground active use (hover, glow, scroll, animation) is measured and recorded in every UI report but is not a gate. A hard-gate scenario that did not run counts as FAIL.
7. **Updater.** The signed-update extractor now admits safe relative in-bundle symlinks on darwin, gated, with a second-agent security review: commit a2e3172a9 (branch uiextract, merged as 3b099e60b), hardened by be6bb4a6f (refuse a link over an existing path by Lstat) in `internal/didleupdate/extract.go` (V, git log). APFS behaviour was checked in that card.
8. **Licence.** Flutter, Dart and the engine are BSD-licensed inside a GPL-3.0-or-later combined work (V decision pack, first lines of the LICENSE files). Whether that is compatible and what notices ship is OPEN (legal reading). THIRD_PARTY.md rows and a legal-note line are needed before the first release that ships `didle-ui`.
9. **Compatibility.** The UI follows the versioned-manifest promise (additive API changes, aliases for renames).
10. **Revert path.** Delete `ui/`; the web dashboard is the fallback and the Go core is untouched.

## Open items (not decided by the owner)

- Package allow-list with licence per package (`ui/DEPENDENCIES.md`, proposed in the tripwires doc, not in the tree).
- Whether the Mac CI job is added as a separate non-required job (`continue-on-error`, promoted after two weeks of green runs, per the ui/tools/README.md proposal) or stays manual. Main CI stays judged by the existing workflow either way.
- The licence legal reading (item 8).
- The pixel-diff tolerance (unset; pixel rows are INFO in `ui/tools/gates.conf`).

## Consequences

- A second toolchain exists, on the lab Mac mini only for now. The Mac runner is a single machine, so any CI job on it must not be a required check until proven stable.
- Measured on the real app (S, release build on the lab Mac, 60 s settle, 30 s window): focused-idle CPU 0.23 % and RSS 141.8 MB, unfocused 0.27 % and RSS 141.8 MB (card TASK-69112 uishell result); the flashy slice read RSS 145 to 176 MB and idle or unfocused CPU 1.1 to 1.3 % (card TASK-55100 result, docs/research/flutter-tripwires-and-gates-2026-12-11.md). All inside the gates. Foreground active-use CPU of the shell is not measured. Newer wired app (shell with Live and Vault over one session, cards TASK-71914 and uiwire, 2026-12-12): unfocused CPU 0.17 to 0.30 %, focused idle 0.27 %, RSS 142.8 to 142.9 MB, foreground active 0.27 % (S). These ran against a fixture viewer or fake data, not the live game feed (S).
- Effects stop animating when unfocused and 5 s after the last input (knob `D2_GLOW_IDLE_S`, V uishell result); redrawing every vsync was measured at 47 % CPU in the spike, which is why.
- A later switch costs the Dart UI layer only (owner-facing estimate 2026-12-11, "roughly 1x UI effort", U). Design tokens as data, specs, the API and the pixel harness carry over.
- Cost: a Dart reviewer is needed; SDK disk use on a Mac whose disk was at 97 to 98 % earlier (S decision pack).

## Alternatives considered

- Slint (Rust): exact cross-OS pixel identity, 114 MB, simpler bundle; lost on effects and text-input ceiling by owner decision; GPLv3-only combination in the UI binary (S decision pack).
- Gio (Go, cgo): needs cgo, which ADR 0032 forbids; no desktop screen reader, pre-1.0 (S decision pack).
- Raylib: a Raylib spike was measured then removed; docs/research/ui-mac-window-raylib-2026-12-10.md keeps the numbers (about 97 to 100 MB RSS, S). The owner did not choose it.
- Electron, bundled Chromium, CEF, system webview: ruled out by the owner (V).

## Tripwires

Early one-day tests on the real Mac app, not a reopening of the decision (docs/research/flutter-tripwires-and-gates-2026-12-11.md). Probe results are in [flutter-tripwire-probes-2026-12-11.md](../research/flutter-tripwire-probes-2026-12-11.md) (lab Mac mini, release build, 1x display, fake data). Nothing was tested with a real keyboard, a retina panel or the game feed.

| Tripwire | Status |
|---|---|
| T1 text input (IME, paste, dead keys) | partly: only simulated text-input channel tests (typing with accents, emoji, 1000 characters, composition, paste, undo, word and line jumps; 5 tests pass, V); real keyboard, IME, dead keys, selection toolbar and drag-select NOT tested (U); one Option+Left oddity, likely harness-only (U) |
| T2 2x and fractional scaling | partly: ratios 1, 1.5 and 2 simulated on a 1x display at 4 window sizes; layout identical, no overflow, the 1 px divider renders as expected (V); real Retina panel and mixed-DPI drag NOT tested (U) |
| T3 VoiceOver / semantics | untested |
| T4 glow and shaders under load | partly: the budget stops the glow about 4.95 s after input, settled idle CPU 1.0 % (15.8 to 18.0 % without the budget), RSS about 148 MB, 0 frames over 16.7 ms (V); the load test is weak (4 busy loops on 10 cores left the app uncontended), and real pointer input and game-sized load are NOT tested (U); the glow there is a painter, not a fragment shader |
| T5 Linux GTK 3 packaging, font edges | partly: spike `ldd` 76 libraries none missing, text edges 3.0 to 3.8 % pixels differ Mac vs Linux (S); clean-distro test untested |
| T6 codesign and notarization with in-bundle symlinks | spike ad-hoc `codesign --verify --strict --deep` passed, extracted copy passed (S); real bundle, Developer ID, notarization untested |
| T7 window chrome, menus, tray | untested |
| T8 memory and startup with the game feed | partly: week-one numbers on fake data, idle or unfocused CPU 0.17 to 0.33 %, RSS 137 to 153 MB (S, cards above); the live game feed and startup time NOT measured (U) |
| T9 custom painting freedom | partly: shader glow built in the flashy slice (S); five-idea test untested |
| T10 this ADR | filed |

If a tripwire trips, the pre-agreed response in the tripwires doc applies first; only a pattern of failures on T9 reopens the toolkit question.

## Status

accepted (owner, 2026-12-12, "File the adr"), with the open items above.
