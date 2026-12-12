# Flutter decision pack: everything ready to start (2026-12-10)

> status: decision pack, docs only (card flutterpack, TASK-54400). The owner DECIDED Flutter on 2026-12-10 ("I want a flashy ui", popup "Commit to Flutter"; memory `d2-ui-native-decisions`); Slint and Gio are dropped. Everything below is PROPOSED TEXT: agents never write `docs/adr/*` (AGENTS.md "Agent skills and guard rule"), so the ADR, the AGENTS.md exception and the licence wording are for the coordinator or the owner to adopt. Same six parts as [slint-decision-pack](slint-decision-pack-2026-12-10.md) (SP). Tags: V = read in this tree (file:line) or fetched this run (URL), S = secondary or from a measuring doc I did not re-run, U = unverified, an estimate or from memory. Classic 1.14d is untouched (this is the app window, not the game); D2R is irrelevant here. No code, no game, no Mac touched. No measured number below is new: each is quoted from the doc named next to it.
>
> Short names: RR = [ui-mac-window-rerun](ui-mac-window-rerun-2026-12-10.md) (#2843); MF = [ui-mac-window-flutter](ui-mac-window-flutter-2026-12-10.md) (#2832); FM = [flutter-mac-bundle-options](flutter-mac-bundle-options-2026-12-10.md) (#2813); FP = [ui-fair-pixel-compare](ui-fair-pixel-compare-2026-12-10.md) (#2831); NS = [native-ui-next-steps](native-ui-next-steps-2026-12-10.md) (#2824); BF = [bake-off-flutter](bake-off-flutter-2026-12-10.md); BC = [bake-off-comparison](bake-off-comparison-2026-12-10.md); PL = [standalone-native-ui-plan](standalone-native-ui-plan-2026-12-10.md); SP = the Slint pack. Code of the spike: `experiments/flutter-mac/` (V, on main).

## 0. The decision in one paragraph

Flutter (Dart, Impeller) as a separate program `didle-ui` in a top-level `ui/` project, a client of the loopback JSON/SSE API only, shipped inside the existing Mac bundle. What it buys (V): the highest design ceiling for the owner's "flashy" goal (animation, fragment shaders, implicit animations, the bake-off slice took about 15 agent-minutes, BF "What Flutter gave for free"), the best-tested accessibility story of the three (S, NS item 4), 0 frames over 16.7 ms in a scripted 2000-cell scroll on the M4 (MF "Measurements"), 20 MB arm64 .app, 28 to 32 s warm build, one codebase for Mac and Linux. What it costs: a second toolchain (Dart/Flutter, 2.6 GB SDK; BF), a Mac build only on a Mac, an update-extractor change on a signed-update path (own card, section 3), nested framework signing, about 120 to 150 MB RSS in a real window (RR), and pixel parity only "to the eye": Metal against a CPU golden differs in 57 to 69 % of pixels (edges only) and CPU against CPU across OSes in 3.0 to 3.8 % (RR; FP). The owner accepted that trade by the tolerance rule (section 1b).

## 1. PROPOSED ADR text

Next free ADR number on `origin/main` today: 0038 (V: `docs/adr/` ends at `0037-release-gates-and-night-window.md`); the coordinator assigns the number. Style follows 0037 (V SP section 1). Amends the AGENTS.md line "Go 1.27.3. Module `d2lod-bot`, standard library ONLY" for the directory `ui/` only; does not touch ADR 0032 D1 "no cgo" (Flutter is a separate process, no cgo in the Go module).

```
---
status: proposed
date: 2026-12-10
decision-makers: user
---
# 00NN: The native app window is a separate Flutter program

Source: owner decisions of 2026-12-10 (natively drawn UI, no Electron, no
webview, no CEF; tolerance-based "identical"; any language as a client of the
local API; Mac first; "I want a flashy ui" -> Flutter, Slint and Gio dropped)
and the bake-off and Mac window tests of the same day
(docs/research/bake-off-comparison-2026-12-10.md,
ui-mac-window-rerun-2026-12-10.md). Amends the AGENTS.md rule "standard
library ONLY" for the directory ui/ only.

## Context
The self-contained app (ADR 0032) opens the dashboard in the browser. The owner
wants one natively drawn window on every OS with a polished, animated look.
Three toolkits drew the same slice; Flutter has the highest ceiling for
animation, shaders and effects and the most tested accessibility. Measured on
the lab Mac: 0 frames over 16.7 ms in a scroll test, 120 to 151 MB RSS, 20 MB
arm64 bundle. The UI is a separate process and a client of the bot's loopback
API, so the Go core does not link it.

## Decision
1. A Flutter project in ui/ (own pubspec.yaml and pubspec.lock, outside the
   root Go module and outside the roots of the ship digest) builds the program
   didle-ui. It imports no Go code and talks only to the local API (JSON and
   SSE) with the access token from its environment.
2. The Go core stays standard library only and cgo-free. Dart is allowed under
   ui/ and nowhere else. The Flutter SDK version is pinned in ui/.flutter-version
   (and the Dart SDK range in pubspec.yaml); builds run `flutter pub get
   --enforce-lockfile`; a change to pubspec.lock needs a card that names
   ui/pubspec.lock in owns. Packages: pub.dev packages only by a reviewed
   allow-list in ui/DEPENDENCIES.md; no package that loads native code or a
   network service without a card.
3. Rendering is Flutter's default (Impeller: Metal on macOS). Pixel identity
   with a CPU render is NOT a goal; identity means the owner's tolerance rule
   (same layout, fonts, colours; anti-aliasing differences allowed).
4. The update archive on macOS may carry relative symlinks inside the program
   tree (the Flutter frameworks are versioned bundles). internal/didleupdate
   extracts them only on darwin, only as relative links that resolve inside
   the wrapper, never writes through a link, and the result must pass
   `codesign --verify --strict --deep` on the extracted copy, with the build re-signing frameworks inside-out then the app. Own cards, second-agent security review.
5. Effects budget: animation and shader effects obey the idle and power gates
   of the effects-budget card (idle CPU and GPU, pause when unfocused). The
   app may run for 8 hours.
6. Licence: Flutter, Dart and the engine are BSD-3-Clause; d.idle's own files
   stay GPL-3.0-or-later; the UI binary as conveyed carries the third-party
   notices (THIRD_PARTY.md and the Flutter licence page). The legal reading is
   confirmed through the legal-note process before the first release that
   ships didle-ui.
7. The browser dashboard stays: fallback when didle-ui is missing or fails
   twice in a row or the session is headless, and the phone/stream/remote view.
8. UI compatibility promise (owner 2026-11-09): the panel manifest, layout
   manifest (watch.layout/N), endpoints, data attributes and token names are
   versioned contracts; additive changes, old manifests keep loading, renames
   keep aliases, golden fixtures in tests.

## Consequences
- CI gains the Flutter SDK on the Mac runner and the Linux worker (about 2.6 GB,
  cached). tools/ci/check.sh, ownscheck and leakcheck learn ui/.
- Reviewers need Dart; gofmt and go vet do not cover ui/ (dart format,
  flutter analyze). THIRD_PARTY.md and the shipped licence file gain Flutter
  and font (OFL) notices.
- The Go-side bundle work (didle ui command, tray row, BUILD stamp fix, orphan
  sweep, SSE data and answer-credential cards) is toolkit-independent.
- Linux needs GTK 3 and a GL driver at run time; Windows is week-three work.
- Revert: delete ui/; the helper falls back to the browser.

## Alternatives rejected
Slint, Gio, Ebitengine, system webview: see the pack, section 1b.
```

### 1b. Alternatives rejected, with the measured numbers (outside the ADR block unless the owner wants them)

| Alternative | Why not | Numbers (tag, source) |
|---|---|---|
| **Slint** (Rust, software renderer) | The owner chose flashy effects over pixel purity. Slint gives exact cross-OS identity only with the software renderer (Live 0 px, Quests 0 px, Vault 20 px of delta 1; V FP:75-80) but its ceiling for animation, shaders and text input is lower and the GPU path (FemtoVG) is no more identical than Flutter's (65 to 69 % of pixels differ against Linux; V RR table). GPLv3-only combination in the UI binary (SP section 4); a Rust second toolchain. | Memory 114 MB vs Flutter 120 to 151 MB, first window 142 to 168 ms vs Flutter 193 to 234 ms exec to first frame (V RR). Both ties on pacing at 100 Hz (V RR). Slint's cheaper bundle needs no extractor change (V FM "Slint and Gio"). It was the cheaper and purer path; it lost on effects ceiling by owner decision. |
| **Gio** (Go, cgo) | No desktop screen reader (V NS item 4; BC), no software renderer, pre-1.0, needs cgo which the Go module forbids (ADR 0032 D1). | 7.9 MB macOS arm64 (S SP 1b); 3.41 % of pixels differ Linux vs Mac Metal (S SP quoting PL:51). |
| **Ebitengine / system webview** | No CPU renderer, game-oriented text; the webview violates the owner's "no webview for the app window" decision. | n/a |
| **Electron / CEF** | Rejected by the owner outright (memory `d2-ui-native-decisions`). | n/a |

### Why flashy effects over pixel purity (the tolerance rule applied to the numbers)

The owner's rule (V memory `d2-ui-native-decisions`): "identical" = same layout, fonts and colours; tiny anti-aliasing differences are OK; chrome may differ. Measured against it (all V unless marked):
- Text edges: Mac CPU golden against Linux CPU golden differ in 3.0 to 3.8 % of pixels (2.7 to 3.4 % over 2 levels), glyph-edge crops 5 to 12 % (FP:75-100; RR table third column). Layout and colours match to the eye (MF).
- A real Mac Metal window against the CPU golden differs in 57 to 69 % of pixels, 10 to 14 % over 2 levels, 3 to 5 % over 10 levels, concentrated at shape and glyph edges and shadows; flat fills and gradients are clean (RR "Window vs offscreen"). So "identical" for Flutter is a visual rule, not a hash.
- Consequence for tests: a golden is meaningful on one rasteriser only; window screenshot tests need their own goldens from the GPU path, and a Linux GPU run is not done (U, RR).
- The owner's 3 % figure refers to the first line (text edges across OSes), which is inside the tolerance rule.

## 2. Repo layout proposal

```
ui/                          top-level, NOT part of the Go module d2lod-bot; no .go files inside
  pubspec.yaml               name didle_ui; sdk range; dependencies from the allow-list only
  pubspec.lock               COMMITTED, installs use `flutter pub get --enforce-lockfile`
  .flutter-version           exact SDK pin, e.g. 3.50.3 (V: the spike used Flutter 3.50.3, Dart 3.14; MF)
  analysis_options.yaml      flutter_lints
  DEPENDENCIES.md            allow-list with licence per package (section 4)
  assets/fonts/              Inter, Cinzel + OFL texts (V BF: both OFL 1.1, bundled)
  assets/shaders/            .frag files for FragmentProgram effects (glow)
  lib/
    main.dart, app.dart      window shell
    data/api.dart            JSON + SSE client; token from env DIDLE_UI_TOKEN, address DIDLE_UI_ADDR (names proposed, U)
    data/models/             hero, vault, quests; unknown fields ignored
    theme/                   tokens (ThemeExtension: DTokens, Txt, Space, Radii; V BF "Design")
    panels/                  ONE file per panel (new feature = new panel file + manifest entry)
    effects/                 shader widgets and the effects budget gate (section 5, card 54415)
  macos/ linux/ windows/     platform runners (windows added in week three)
  test/ + test/goldens/<os>/ widget tests; goldens kept per OS, compared on the same OS only
  tools/                     guirun.sh-style headless runner, measure scripts (from experiments/flutter-mac/tools)
```

- Why top-level `ui/` outside the module: same reasoning as the Slint pack (V NS section 2a, PL:333 "outside the three digest roots"); Go tooling skips a directory without `.go` files. Whether `tools/ci/check.sh`, ownscheck and leakcheck accept a Dart tree without change is U; check on the first PR (NS "Separately").
- Start from the spike: `experiments/flutter-mac/` (V: `pubspec.yaml` with `material_ui ^1.1.0`, `flutter_lints ^6.0.0`, fonts Inter and Cinzel; `lib/{bench.dart,data,main.dart,theme,views,widgets}`; `pubspec.lock` present). Card 54411 moves it to `ui/`; the experiments dir stays as history (never delete docs).
- `pubspec.lock` is committed. Pub packages are fetched from pub.dev at build time (U that pub.dev is reachable from the Mac runner; the cache in section 3 covers it). Offline option: `flutter pub get --offline` from a cache, or a vendored `pub-cache` tarball attached to the release as corresponding source (also helps the licence offer, section 4).
- Build commands (V from MF): `cd ui && flutter pub get --enforce-lockfile && flutter build macos --release`; arm64 only needs `flutter config --enable-macos-arm64-only` or the default is x86_64+arm64 at 41.3 MB instead of 20 MB (V MF "Bundle"). Tests: `flutter test`; static: `dart format --set-exit-if-changed . && flutter analyze` (U exact flags).
- API it consumes (V NS section 1 target; V RR/MF): `GET /api/hero` (`watch.hero/1`), `GET /api/vault?limit=100` (server cap 100 per page; the spike asked 200, V MF fixture served it; V SP section 2: 500 refused), `GET /api/events` SSE (events carry only a change signal and no payload today, MF "What was built"; server cards C1, C2 of NS T5 add data and the answer credential), default viewer listener `127.0.0.1:8891` (V SP section 2).
- Compatibility promise applied to the client (V memory `d2-ui-compat-promise`, owner 2026-11-09; same five rules as SP section 2, restated for Dart):
  1. The client sends the manifest version it understands (field U, a server card defines it) and ignores unknown fields and unknown panels (render nothing, log once).
  2. The server never removes or renames a field the shipped client reads; renames keep the old name as an alias for at least one release.
  3. Each endpoint has a recorded fixture under `ui/test/fixtures/` taken from the real `internal/watch` handlers (V MF: `tools/uishots serve` serves them frozen) plus one Go test that the live handler's JSON still contains every key the fixture's client reads.
  4. New features arrive as new panels (new file under `lib/panels/` plus a manifest entry), never as edits to an existing panel's widgets.
  5. UI older than bot: missing fields read as absent; bot older than UI: a version field produces a one-line notice and an "open in browser" button.

## 3. CI and release changes

Existing (V SP section 3, re-read here): job `mac` on `macos-15` in `.github/workflows/didle-release.yml`, off unless `DIDLE_MAC_ENABLED` or the `mac` input (V file lines 40-46); `mac-sign` gated by `DIDLE_MAC_SIGN` in the environment `app-release`; `macsign.sh --sign-only` over `Resources/bundle`; `didlepack --os darwin --tar`; `ci.yml` has Linux and Windows jobs (V SP: `ci.yml:28,50,63`). Workflow files present: `ci.yml`, `didle-release.yml`, `didle-mac-bundle.yml`, `app-release.yml`, `desktop-app.yml` (V `ls .github/workflows`).

| Question | Proposal | Tag |
|---|---|---|
| Where Flutter builds for development and agent drills | The lab Mac (the lab Mac; `flutter build macos --release` 28 to 32 s warm after the SDK download, V MF) for Mac; the Linux worker (`flutter build linux --release` 30 s, V MF) for Linux and `flutter test`. The SDK is 4 GB on disk on the Mac (V MF: 4.4 GB at the spike dir; the lab Mac's disk was at 97 to 98 %, V MF/RR), so the lab Mac needs space first: one shared SDK at a fixed path, not one per agent. | V |
| Where it builds for release | The `mac` job on `macos-15`: `subosito/flutter-action` style install or a pinned tarball from `storage.googleapis.com` (exact action and version pin U, choose by SHA at implementation), `actions/cache` keyed on `ui/.flutter-version` + `ui/pubspec.lock` for the SDK and `~/.pub-cache` (about 4 GB, U against the 10 GB Actions cache limit, check), then `flutter build macos --release` in `ui/`. Keep the Go-only path when `ui/` is absent so the bundle still ships. | design U |
| Cross-build to Mac from Linux | Not possible: desktop builds are per OS (V BF "Toolchain"). | V |
| Linux target | Linux runner or worker: `flutter build linux --release`, 23 MB (V MF). Needs GTK 3 dev packages at build time (U exact list) and at run time GTK 3, epoxy and a GL/EGL driver; `ldd` resolves 76 libraries, none missing on the build host (V MF "Linux half"). | V/U |
| Windows target | `flutter build windows` on `windows-latest`; Flutter supports it (S) but nothing here is measured (U). Week three, after the Mac window is accepted; the order Mac-first for `didle-ui` against ADR 0032 D2's "Mac last" is the coordinator's call (V SP section 3 raised the same). | U |
| `didlepack` | Today it takes named programs (V NS/SP). Flutter ships a tree, not one file: add `--ui-dir <dir>` that packs a directory under `bin/didle-ui.app` and keeps symlink entries (U; not tested, FM). Small Go card. | V design |
| Bundle placement | `Resources/bundle/bin/didle-ui.app` inside the working-copy tree (the same place SP chose for the binary, V MB via SP section 3), not inside the launcher's `Contents/MacOS`, because updates replace the working copy. | V |
| Nested app signing | Not covered by the current `macsign.sh`, which signs bare Mach-O files one by one (V FM: `macsign.sh:175-177`). Needs an inside-out pass: plugin frameworks, `App.framework`, `FlutterMacOS.framework`, then `didle-ui.app`, each with `--options runtime --timestamp` (S FM: Apple notarization docs, not fetched). The Xcode ad-hoc signature of the spike already passes `codesign --verify --strict --deep` (V MF "Bundle facts"). Hardened runtime plus Developer ID plus notarization of a Flutter app is NOT run yet (U, MF "Not done"); a first dry run is week-one card 54418. | V/U |
| Entitlements | Expect none beyond the hardened-runtime defaults (U): the spike is not sandboxed (V MF) and Flutter uses JIT only in debug, AOT in release (S). If a launch dies under hardened runtime, add one key at a time (SP section 3 row "Entitlements"). | U |
| Notarization | One more directory in the same zip (`ditto -c -k --keepParent` keeps symlinks, V FM:macsign.sh:98-100). | V |
| Manifest | `MANIFEST.json` lists whole archives with sha256, size, `unpacked_size` (V `manifest.go:62-69` via SP); the disk-space check sees the larger unpacked size (U). | V |
| BUILD stamp | Must hash the whole payload including the UI tree and link targets, else a UI-only update at equal VERSION never refreshes (V FM section 3, `macapp.sh:91-97`, `install.go:141-146`). Proposed script is in FM section 3; toolkit-independent, do now. | V |
| Ship digest | `ui/` is outside the three digest roots (V PL:333); the Go-side cards move it and ride a release that re-soaks (V NS section 3). | V |
| New checks | `tools/ci/check.sh`, ownscheck, leakcheck learn `ui/`; one CI job on the Linux worker (`flutter analyze`, `flutter test`), one on the Mac runner (build, sign verify). | U |

### 3b. The update-extractor change, as its own card (54412)

Facts (V, read in this tree):
- `internal/didleupdate/extract.go:269-274`: the tar loop admits only `tar.TypeDir` and `tar.TypeReg`; the `default` case refuses with "entry type %q (links, devices, fifos and extensions are not allowed)".
- `extract.go:332-333`: the zip loop refuses `os.ModeSymlink` among other special modes ("link, device or other special entry"). Zip stays refused (the Mac archive is tar.gz, V FM finding 4).
- Real test (V MF "Bundle facts"): a spike .app wrapped under `bin/` and tarred is refused at `bin/didle_ui.app/Contents/Frameworks/App.framework/App` with `entry type '2'`; `ErrArchive` set. The archive has 6 relative symlinks in 3 shapes (`Versions/Current -> A`, `App -> Versions/Current/App`, `Resources -> Versions/Current/Resources`), all passing the proposed rule (0 violations, V MF).
- The launcher's own install copy already keeps relative in-bundle symlinks (V FM finding 2: `cmd/didleapp/install.go:213-237`), but checks only "not absolute and not starting with `..`" without resolving against the link's directory (V FM, `install.go:234`).

Rule (proposal, U until built; V FM section 1):
1. Admit `tar.TypeSymlink` only when the caller sets `Limits.AllowLinks`, set only by the darwin stage path. Hard links, devices, fifos and Linux/Windows archives stay refused; zip stays refused.
2. Target non-empty, relative, no NUL, backslash or drive letter; `path.Join(path.Dir(name), target)` must stay inside the wrapper and its first segment must be in `programItems` (V `extract.go:35-37`).
3. No write through a link: track created links; refuse any entry whose existing ancestor is a link (`bin/x` link, then `bin/x/evil`). Count links toward `MaxEntries`. Create links after the files they point at, or after the whole archive validated.
4. One shared `safeLinkTarget(name, target)` helper also used by `install.go` (fixes the looser check above).
5. Proof: tests `TestExtractSafeFrameworkLinks`, `TestExtractWriteThroughLinkRefused`, `TestExtractLinkLoopAndCount`, changed `TestExtractLinksAndDevices` (V FM section 2 names the existing tests); and on the lab Mac: extract the spike archive, then `codesign --verify --strict --deep --verbose=2` exits 0 (the spike .app was "valid on disk" before extraction, V MF). Also check the swap journal replay with link entries (`journal.go`, `swap_test.go`; U).
6. Second-agent security review before merge (signed-update path). Size M (about 1 day, V FM section 2; with review and the Mac proof I say 1.5, U). Order: independent of the UI lane; needed before the first UI-carrying update, not before the first window.

## 4. Licence: what goes into NOTICE

Facts fetched this run (V): the first lines of the `LICENSE` files of `flutter/flutter` (URL https://raw.githubusercontent.com/flutter/flutter/master/LICENSE: "Copyright 2014 The Flutter Authors ... Redistribution and use in source and binary forms, with or without modification"), `dart-lang/sdk` (https://raw.githubusercontent.com/dart-lang/sdk/main/LICENSE: "Copyright 2012, the Dart project authors") and `google/skia` (https://raw.githubusercontent.com/google/skia/main/LICENSE: "Copyright (c) 2011 Google Inc."). The wording is the BSD redistribution clause; that it is the 3-clause variant and not another BSD form I did not read to the end (U; the Flutter repo is widely described as BSD-3-Clause, S). Impeller is part of the Flutter engine (S), so under the Flutter licence (U that no separate licence file exists for it).

There is no `NOTICE` file in this repo; the inventory is `THIRD_PARTY.md` (V: `THIRD_PARTY.md:5-8`, table format Item | License | Use | Obligation; status line "repo is GPL-3.0-or-later (ADR 0010)"). So "NOTICE" below means new rows there plus the notices file shipped in the bundle.

Proposed new rows for `THIRD_PARTY.md` (U on the legal reading):

| Item | License | Use | Obligation |
|---|---|---|---|
| Flutter framework and engine (Impeller, Skia-derived code) | BSD-3-Clause (V first lines; clause count U) | compiled into `ui/` program `didle-ui` (the `FlutterMacOS.framework`, `App.framework` AOT snapshot, `libflutter_linux_gtk.so`) | ship the licence text and all copyright lines; Flutter generates an aggregated licences page (`LicenseRegistry`, S) that lists every package's licence: expose it in the app's About screen and copy it into `licenses/` in the bundle |
| Dart SDK runtime inside the engine | BSD-3-Clause (V first line) | same | same notice |
| pub.dev packages in `ui/pubspec.lock` (spike: `material_ui`, `flutter_lints` dev only; transitive U) | per package, mostly BSD-3 or MIT (S) | linked into `didle-ui` | `ui/DEPENDENCIES.md` lists each shipped package with its licence read from its `LICENSE` file at adoption (U: not done for `material_ui` or the transitive set) |
| Inter, Cinzel fonts | SIL OFL 1.1 (V BF: both OFL 1.1 with source URLs; per-file confirm U) | bundled assets | ship `OFL.txt` with copyright lines; BF notes the fonts were not committed (about 1 MB) |
| GTK 3 / GLib / cairo / pango and friends (Linux run time) | LGPL-2.1+ (S, from memory) | dynamically linked from the user's system, not shipped | none if not bundled (V MF: the Linux bundle relies on system GTK; `ldd` lists them); if a distro bundle ships them, add the LGPL obligations |

GPL-3.0-or-later bundle compatibility (U, legal reading, not advice):
- Permissive (BSD-3, MIT, OFL for fonts) code inside a GPL-3.0 combined work is the normal direction and is compatible (S, general GPL FAQ knowledge; gnu.org was not fetched). Our own files stay GPL-3.0-or-later; the Flutter code keeps its BSD notice; the combined `didle-ui` binary as conveyed is under GPL-3.0 terms overall, with the permissive notices preserved. Advantage over the Slint plan: no GPL-3.0-only-vs-or-later mismatch and no counsel question about a dual-licence toolkit (compare SP section 4). Because `didle-ui` is a separate process talking HTTP, it is probably a separate work anyway (U).
- Corresponding source: the source offer must cover `ui/`, `pubspec.lock` and the pinned SDK version; whether the Flutter engine source needs to be offered or a pointer plus version suffices is the same question SP raised for crates (U; one counsel question).
- Process: add a line to `docs/research/legal-note.md` (V: file exists in `docs/research/`; content not re-read, U) before the first release that ships `didle-ui`. Per-file header in `ui/`: the SPDX mirror of what Go files do (U that the repo uses SPDX headers).

## 5. Week-one task list (two agents, Mac first)

Two lanes as in NS section 1: Lane A is the UI (Dart), Lane B is the Go and release side. Sizes S/M/L: S about half a day, M about a day, L two or more days (U estimates; NS quotes MB at about 17 agent-days for the whole Flutter path, U). Card ids: 54410 onward, all unique at the time of writing (checked against `backlog/tasks` of every worktree, no `task-544xx` exists; recheck at assignment). `owns` are proposals; the coordinator fixes `docs/OWNERS`. **Day 0 (owner, V RR "Setup"):** a lab-Mac console session unlocked is already shown to work over ssh; a Retina display and Screen Recording for the ssh chain remain owner steps (FP steps 2 and 3). The memory decision says the UI build starts after the 0.1.7 cut (V NS via memory); the owner said "work starts now", so the Go-side cards wait for the coordinator's sequencing, the Dart lane does not.

| Order | Card | Lane | Title | owns | Acceptance (short) | Size |
|---|---|---|---|---|---|---|
| 1 | 54410 `ui-sdk-pin` | B | Pin the Flutter SDK, shared install on the lab Mac and Linux worker | `ui/.flutter-version`, `docs/ui-build.md` | one documented command installs the pinned SDK at one shared path; `flutter --version` equals the pin on both hosts; disk check printed before (lab Mac disk is at 97 to 98 %, V MF/RR) | S |
| 2 | 54411 `ui-scaffold` | A | Create `ui/` from `experiments/flutter-mac`, theme tokens, goldens | `ui/**` (excl. later panels) | `flutter pub get --enforce-lockfile`, `flutter analyze`, `flutter test` pass on the Linux worker; `flutter build macos --release` passes on the lab Mac; the three bake-off goldens regenerate byte-identical on the Linux worker twice (V BF: sha256 identical on rerun) | M |
| 3 | 54412 `ui-extract-symlinks` | B | Update extractor: safe in-bundle relative symlinks, darwin only (section 3b) | `internal/didleupdate/**` (tests included), `cmd/didleapp/install.go` | the rule and the tests of 3b; spike archive extracts and `codesign --verify --strict --deep` exits 0 on the lab Mac; hostile fixtures (absolute, `..`, write-through, loop, hard link, Linux archive) all refused; second-agent security review noted in the result | M |
| 4 | 54413 `ui-sse-api` | A | JSON + SSE client, hero/vault/quests models, reconnect, token errors | `ui/lib/data/**`, `ui/test/fixtures/**` | renders hero from the fake `uishots serve` and from the real viewer; SSE reconnect after server restart; token refusal shows a notice; unknown fields ignored (test) | M |
| 5 | 54414 `ui-window-shell` | A | Window shell: sidebar (Live, Vault, Quests), macOS window, resize, close quits only `didle-ui` | `ui/lib/app.dart`, `ui/lib/panels/shell.dart`, `ui/macos/**` | on the lab Mac resize to 1000x640, 1600x900, 1280x800 reflows (V RR "Interactivity": hooks exist); close exits 0 (V RR); Cmd-Q and a real red-button click are an owner or Accessibility-permission check (U) | M |
| 6 | 54415 `ui-effects-budget` | A | Effects budget: a gate widget that pauses or throttles animation and shaders | `ui/lib/effects/budget.dart` | (a) on window unfocus or minimise all tickers and shaders stop (no frame scheduled, test); (b) a dev toggle "reduced effects" and honour of the OS reduce-motion flag (U how Flutter reports it on macOS, `MediaQuery.disableAnimations`, S); (c) measured on the lab Mac over 30 min idle with the Live view visible: CPU under 3 % of one core and GPU not above the baseline of a static window by more than a recorded figure (gate proposed in section 5b; U the tool for GPU, `powermetrics` needs root: record `ps` CPU and report GPU as unmeasured if not available) | M |
| 7 | 54416 `ui-live-view` | A | Live view: hero card, meters, activity log, Start/pause orders, quest strip | `ui/lib/panels/live.dart`, `ui/lib/panels/quest_strip.dart` | hero name, level, life, mana match the browser page next to it; orders refused without the token (BC G8, as in SP card 5); quest strip shows the quest list from the API (fixture text until the endpoint serves it, V MF: quests were fixture text); semantics labels on hero, meters, buttons | M |
| 8 | 54417 `ui-vault-grid-glow` | A | Vault grid (2000 items, virtualised) with hover tooltip and a rarity glow shader | `ui/lib/panels/vault.dart`, `ui/assets/shaders/glow.frag`, `ui/lib/effects/glow.dart` | scroll bench `BENCH=vault`: 0 frames over 16.7 ms p95 build+raster under 8 ms on the lab Mac (matches V MF: p95 7.0 to 7.8 ms, V RR 7.3 to 7.4 ms); tooltip appears 400 ms after hover (V RR); the glow is a `FragmentProgram` on the hovered or rare cell only, uses card 6's gate, and falls back to a plain border when shaders fail to load; the shader compiles on Impeller Metal and on the Linux software path (U shader compile on both, to be shown) | L |
| 9 | 54418 `ui-bundle-sign-drill` | B | Put `didle-ui.app` in the bundle; `didlepack --ui-dir`; BUILD stamp fix; inside-out signing; dry-run notarization | `tools/macapp.sh`, `tools/macsign.sh`, `cmd/didlepack/**`, `cmd/didleapp/install.go` stamp lines | after card 3: extract of the packed archive then `codesign --verify --strict --deep` passes; hardened-runtime ad-hoc sign of the frameworks and app; a UI-only change at equal VERSION refreshes the working copy (V FM test idea: two bundles differing only in the UI differ in stamp); Developer ID plus notarization stays the owner's signing click (memory: signing approval is the user's) | L |
| 10 | 54419 `ui-owner-drill` | both | Install on the owner's Mac, open window, close, kill -9, open twice, VoiceOver pass over the hero, Retina capture | `docs/research/ui-owner-drill-*.md` | owner acceptance checks 1 to 3 (NS section 4); VoiceOver reads hero name, level, life, mana and the Start button (gate G6, V BC:125; U whether it does); `devicePixelRatio` printed as 2.0 on a Retina display; BC G5 (bot keeps running when the UI is killed, helper restarts within 2 s) | M |
| 11 | 54420 `ui-codesign-verify` | B | Re-sign step and verify gate for the Flutter .app: sign frameworks inside-out, then the app; `codesign --verify --strict --deep` as a build gate | `tools/macsign.sh`, `tools/macapp.sh`, `docs/ui-build.md` | on the lab Mac an EXTRACTED copy of the built app (through the card 54412 extractor) passes `codesign --verify --strict --deep --verbose=2` with exit 0; the build script fails when it does not; a deliberately touched file makes it fail (negative test); the coordinator reports an extracted copy of the lab spike app failing with "nested code is modified or invalid" even untouched (U why: candidates are extraction or tar dropping extended attributes or link metadata, or the spike's ad-hoc signature sealing resources that moved; find the cause first) | M |

Dependencies: 1 before 2; 3 before 11 and 11 before 9's notarization dry run; 2 before 4 to 8; 3 before 9; 5 before 7 and 8; 6 before 8. Two agents: A takes 2, 4, 5, 6, 7, 8; B takes 1, 3, 9, then the server cards C1 and C2 of NS T5 (SSE data and answer credential; `internal/watch/**`, coordinator to confirm the path owner) and the helper `didle ui` command, tray row and orphan sweep (NS T1 to T4; not listed as cards here because they are toolkit-independent and already specified in NS).

### 5b. Gates proposed (all numbers below are proposals; sources are the measurements cited)

| Gate | Proposal | Basis |
|---|---|---|
| Memory (owner decision 2026-12-10 ~23:10) | Steady RSS of the REAL window on the Mac at most 250 MB, measured as `ps -o rss` of the `didle-ui` process after 60 s idle on the live view with SSE, then after the scripted vault scroll (`BENCH=vault`, 5 s). Owner of the gate: card 54415 measures it with effects on; card 54411 records the baseline; the coordinator restates it in the run record. A separate 8 h growth check (more than 10 MB per hour fails) is a proposal, U | Measured 120 to 126 MB steady after a collection, 142 to 146 MB for 35 s, 145 to 151 MB after scroll (V RR table); 135 to 139 MB and 148 to 151 MB after scroll (V MF). Room of about 100 MB for effects. Replaces the old 80 MB (BC:125) and any 150/160 MB proposal |
| Frame time (scroll) | 0 frames over 16.7 ms p95 build+raster under 8 ms on the M4 at 1x | V MF: p95 7.0 to 7.8 ms, 0 frames over; V RR: 0 to 2 frames over in 3 runs, so allow up to 2 per 500 |
| Idle CPU, window visible, SSE every 2 s | at most 1.5 % of one core | V RR: 1.0 % with a 2 s SSE re-fetch; V MF 0.87 % |
| Idle CPU, window focused, no animation running, no events | at most 0.1 % | V MF 0.03 %, RR 0.00 % offline |
| Idle CPU/GPU with effects on | at most 3 % of one core with the glow on one rare cell; no continuous frame callbacks when nothing animates (a `Ticker` that is not running schedules none) | U, to be measured by card 54415 |
| Unfocused or minimised | 0 frames scheduled, CPU below 0.3 % (check `ps`, 60 s) | proposal; U that Flutter macOS stops frame requests when the window is occluded (S; verify) |
| Cold start | exec to first frame at most 400 ms median on the lab Mac | V RR median 223 ms, MF 171 to 188 ms; the slack is for the owner's slower Macs (U) |

## 5c. Decisions the cards embed

- **Effects budget (idle-game, 8 h).** The app is mostly idle: a log scrolls every few seconds and the hero meters move. So continuous animation is the exception. Rules: (1) the only continuous effects are on the hovered or rare cells and one ambient background at 30 fps cap (U that Flutter lets a ticker be throttled; a `Ticker` runs at vsync, so throttle by skipping frames, S); (2) shaders are compiled once and cached (`FragmentProgram.fromAsset`), and no `BackdropFilter` blur over the whole window (it is the GPU-expensive effect in Flutter, S); (3) all effects read one `EffectsBudget` that turns off on window unfocus or occlusion, on OS reduce-motion, on battery saver where the platform says so (S), and after 10 minutes without pointer or key input (U policy, owner may change); (4) every effect has a plain fallback. Gate numbers in 5b; GPU use under Metal has no number from us (no tool without root, U), so the CPU figure and frame count are the proxy until a `powermetrics` run is given by the owner.
- **Accessibility stance.** Flutter exposes a `Semantics` tree to VoiceOver on macOS, Narrator/UIA on Windows and AT-SPI on Linux (S: NS item 4, BF "Accessibility"). Measured here: labels found in `flutter test` and `meetsGuideline(textContrastGuideline)` caught 2 real WCAG AA failures (V BF); no real screen reader was tried (U, BF, MF). Stance: every actionable and numeric widget carries a semantics label (hero, meters, buttons, grid cells, tooltip), contrast guideline test stays in CI, a VoiceOver pass over the Live hero is card 54419's check, and the browser dashboard remains the documented accessible fallback until that pass is done (V SP ADR point 5 parallel). Shader effects are `ExcludeSemantics` (U policy).
- **HiDPI / Retina.** Only 1x was ever measured: the lab Mac's display is 1920x1080 at backing scale 1.0 (V MF, RR), and there is no virtual-display tool on the Mac (V RR "Retina 2x (U)"). What exists (V): the same tree rendered offscreen at pixel ratio 2 (2560x1600) differs from the 1x render in 2.9 % of pixels over 10 levels (text hinting, layout identical; MF), and the 2x golden against the Linux 2x golden differs 1.8 to 2.3 % (FP via RR). Flutter takes density from `NSWindow` backing scale (S; `dpr` printed 1.0 on the lab Mac). Plan: draw at the OS scale; goldens per OS and per scale; card 54419 runs on a Retina Mac and records `devicePixelRatio`, scroll p95 and RSS at 2x; shader cost scales with pixels, so the effects gate is re-measured at 2x before shipping (U).
- **Linux GTK3 dependency.** The Linux build links GTK 3, gdk-pixbuf, glib/gobject/gio, cairo, pango, harfbuzz, atk, epoxy, fontconfig and wayland client libs (V MF `readelf -d`); the user needs GTK 3, epoxy and a GL/EGL driver, X11 and Wayland both work. `Atk-CRITICAL atk_socket_embed` is printed without an accessibility bus (S, harmless there). Do not bundle GTK; document the package names in the release notes and have the helper fall back to the browser when `didle-ui` fails to start (ADR point 7). Also: the Flutter Linux window under software GL measured 326 MB RSS and 22 to 5 fps in the bake-off (V BF, BC), so on a machine without a GPU driver the Linux window may be poor (U on real Linux GPU hardware).
- **Colour management and compositor.** Every comparison is the toolkit's own frame, no compositor screenshot (V RR "Screenshots"); unchanged: accept `RepaintBoundary.toImage` as the truth or have the owner grant Screen Recording (FP step 3).

## 6. First-week risk list

1. **Memory.** Gate is 250 MB (owner). Real Mac window 120 to 151 MB (V RR); 326 MB on Linux software GL (V BF) would exceed it, so the Linux gate applies to a GPU-driver machine only (U). The 8 h growth is unmeasured (U). Mitigation: 5b gates, soak run in card 54415.
2. **Extractor change on a signed-update path.** A bug here is a write-through-link or traversal hole. Mitigation: own card, strict rule (3b), hostile fixtures, second-agent security review, darwin-only flag (V FM section 1 on the attacks).
3. **codesign verify fails on an extracted spike copy.** Coordinator report 2026-12-10: an extracted copy of the lab spike app fails `codesign --verify --strict --deep` ("nested code is modified or invalid") even untouched; the MF pass (V MF) does not hold for it, cause U. Mitigation: card 54420 (inside-out re-sign in the build, verify gate on an extracted copy, negative test). Also nested signing and notarization are not yet tried: Developer ID, hardened runtime, timestamp and notarization of the frameworks are not run (U). Kill criterion K1 (V NS section 5): notarization or launch from the bundle fails and is not fixed in a day.
4. **GPU effects versus power.** A shader glow or blur running on an 8 h idle app can keep the GPU awake. Impeller on Metal is the measured path (V MF engine log), but we have no GPU-power measurement (U). Mitigation: effects budget gated and off when unfocused; a first measured number in card 54415.
5. **Pixel parity is not testable with one golden.** Metal differs from the CPU golden in 57 to 69 % of pixels (V RR); Linux GPU unknown. Mitigation: goldens per rasteriser, widget tests on CPU, visual review by the owner for the real window.
6. **Retina and VoiceOver untested.** Both are U (sections 5c). A failure at card 54419 does not stop the Mac build but changes the accessibility stance and may force `devicePixelRatio` fixes.
7. **Second toolchain in CI.** About 4 GB of SDK, Mac and Linux jobs, a cache that may exceed the Actions limit (U), a pin to maintain, reviewers who read Dart (V NS "Release-job risk": largest of the three). `mac` and `mac-sign` are off by default (V didle-release.yml:46 and SP), so a broken UI build can be gated off while the Go bundle ships and the helper falls back to the browser.
8. **Lab Mac disk is at 97 to 98 %** (V MF, RR) and the Flutter SDK is 4 GB. Free space first (card 54410).
9. **Material and package churn.** Flutter 3.50 moved Material to `package:material_ui` (V BF); the SDK pin and `--enforce-lockfile` guard against surprise upgrades; upgrades are cards.
10. **Hot reload is the productivity win, not a gate:** 544 ms reload against 15 s Slint rebuild (V BF; SP risk 10). Debug builds use JIT and are not representative of frame times (V BF); measure release only.
11. **Go-side card collisions** with 0.1.7 to 0.1.9 release work in `cmd/didlebundle`, `internal/watch`, `tools/macapp.sh` (V NS item 9; memory `d2-018-release-split-decisions`: the cuts are decided separately); the coordinator sequences cards 54412, 54418 and the server cards.
12. **Windows and Linux windows are unmeasured on real hardware** beyond one Xvfb run (V MF). Mac first, as decided; keep Windows out of week one.
13. **Pub packages and the web of trust.** Each added pub package is third-party code in a program that holds the API token. Mitigation: allow-list in `DEPENDENCIES.md`, `--enforce-lockfile`, no package without a licence read (section 4).

## 7. What I could not verify

- Flutter, Dart and Skia licence files: first lines fetched (V), full text and clause count not read; Impeller's separate-licence question and the full pub transitive set not checked; GPL compatibility is a legal reading (U).
- The GPU power or idle-GPU figure, hardened-runtime notarization of the Flutter app, Retina, VoiceOver, real Linux GPU, Windows: all U (MF "Not done", RR).
- Whether `tools/ci/check.sh`, ownscheck and leakcheck accept a Dart `ui/` tree unchanged (not run).
- `Window` occlusion behaviour (does Flutter macOS stop scheduling frames when the window is covered) is S/U and is what card 54415 must show.
