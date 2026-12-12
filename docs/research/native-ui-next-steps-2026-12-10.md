# Native UI: what starts the moment the owner picks (2026-12-10)

> status: research, docs only (card uinext, TASK-51200). Prepares the owner's pending toolkit choice among Slint, Flutter and Gio. Inputs (all read this run, V = read at the cited file:line): [bake-off-comparison](bake-off-comparison-2026-12-10.md), [native-ui-mac-bundle](native-ui-mac-bundle-2026-12-10.md) (called MB), [flutter-mac-bundle-options](flutter-mac-bundle-options-2026-12-10.md) (FM), [slint-licence-retina](slint-licence-retina-2026-12-10.md) (SL), [standalone-native-ui-plan](standalone-native-ui-plan-2026-12-10.md) (PL), the three bake-off entries (BS, BF, BG) and the owner decisions in memory `d2-ui-native-decisions`. Tags: V read in this tree, S secondary, U unverified or an estimate. All day counts are U: they are the MB section 5 agent-day estimates (MB:94-104) laid out on a calendar, not measurements. No game, no window, no Mac touched, no code changed. The ADR texts below are PROPOSED TEXT for the owner or a grill session; agents never write `docs/adr/*` (AGENTS.md).

Owner terms (V memory d2-ui-native-decisions): natively drawn UI, no Electron, CEF or webview for the app window; "identical" = same layout, fonts and colours within a tolerance, chrome excluded; any language as a separate client of the local API; Mac first; GUI checks never on the owner's desktop session.

## 0. Common to every pick (start these on day 1 whatever is chosen)

These come from MB section 5 M1 and the bake-off pack section 5; they do not depend on the toolkit.

| Item | What | Where | Tag |
|---|---|---|---|
| T1 | `didle ui` command: wait for token and dashboard as `cmdOpen` does, take `<support>/ui.lock` (flock like the helper), start `bin/didle-ui` with address and token in the ENVIRONMENT (not argv), return at once; browser fallback if the binary is missing or exits twice quickly | `cmd/didlebundle` (MB:49,75; background.go:107-117) | V design, U code |
| T2 | Tray model row `open_window` with `argv: ["ui"]`, shown only if `bin/didle-ui` exists and not headless; the Swift helper needs no change because `perform` runs any argv | internal tray model, `docs/tray-model.md` (MB:74-77) | V |
| T3 | BUILD stamp fix: hash the whole payload (files plus symlinks, `LC_ALL=C` sort), not only `didle` plus the bot lines of VERSION; today a UI-only change at equal VERSION never refreshes an installed working copy | `tools/macapp.sh:91-97`, `cmd/didleapp/install.go:141-146` (FM section 3; MB:44) | V |
| T4 | `didle-ui` in the orphan sweeps and stop chain, or a child that exits when its parent connection drops | `orphans*.go` (MB:45) | V |
| T5 | Server cards C1 and C2 (SSE events carrying data, the answer-listener credential for a native client); the SSE stream today carries only a sequence number | bake-off pack section 4, 8 (comparison:106,136-140) | V |
| T6 | Mac session rig: where a window can open at all. The lab Mac over ssh has no WindowServer (MB:87). Needs an owner decision on auto-login or a separate user plus a dummy display; until then window behaviour is U in every card result | MB:88-90 | V |

T3 is cheap and also fixes a latent bug for the existing bundle; the Flutter note recommends doing it now regardless (FM "Recommendation").

## 1. First-week milestones to a real Mac window

Target (owner-visible acceptance, same for all three): on the owner's M4 or Neo, install the notarized-or-ad-hoc app built by `tools/macapp.sh` (usage header `tools/macapp.sh:1-11`: `--adhoc-test` for a dev build, `--notarize --dmg` for the release form), choose "Open window" from the menu bar helper, and see a native window (not a browser) whose Live hero panel shows status from the local JSON/SSE API of the running bot (`GET /api/hero` and `/api/events` on the viewer listener, default `127.0.0.1:8891`, comparison:106). Closing the window quits only `didle-ui`; the hero keeps playing; "Quit" from the helper still works; no webview is linked. Check by the owner (about 5 minutes, U): (1) menu bar "Open window"; (2) window appears and the hero name, level, life and mana bars match the web page open next to it; (3) kill the bot's goal in the web UI and watch the native hero change within the SSE interval; (4) close the window, confirm the hero still runs and `ps` shows no `didle-ui`; (5) open twice, only one window. Fixed-size 1280x800 fixture pictures are not enough: the bake-off drew pictures, never a window (comparison:28, MB:87).

Day counts below are MB's M0..M5 agent-day estimates (U) spread over a five-day week with a Go lane (T1-T5) and a UI lane in parallel; the MB totals are about 13 (Slint), about 14 (Gio), about 17 (Flutter) agent-days (MB:104), so with two agents "a real window with live Live hero" is a week for Slint and Gio and about a week and a half for Flutter. The PL estimate for the first useful window incl. widget kit is 3 to 5 agent-weeks (PL:273, MB:94); this week delivers only the hero slice (M0..M4 without the full widget kit).

### 1a. Slint (Rust plus `.slint`, software renderer)

| Day | Lane A (UI) | Lane B (Go side) | Done when |
|---|---|---|---|
| 1 | M0: nested crate outside the Go module (`ui/` or similar), CI job on the Mac runner builds it; port bake-off Live view into it (BS has 1208 lines `.slint` + 383 Rust, BS:measurements) | T3 BUILD stamp, T4 | `cargo build --release` on the lab Mac gives `didle-ui` arm64; headless PNG equals the bake-off Live hash (V method: SL:50) |
| 2 | M3: std-only reader thread for `/api/hero` and `/api/events`, events to the UI thread with `upgrade_in_event_loop`, hero model (BS `api.rs` sketch, comparison:106) | T1 `didle ui` token via env, lock, fallback | against a fake d2bot (httptest) the hero renders and token rejection is handled |
| 3 | M4 start: window build (winit backend) instead of headless, resize, theme tokens | T2 tray row, Go tests | window opens on the Mac session rig (T6) |
| 4 | M4 finish: reconnect, empty and error states, 2x scale factor | M2 start: `macapp.sh` puts `bin/didle-ui` in the bundle, signed by `macsign.sh` (picked up automatically, MB:40) | `codesign --verify --deep --strict` passes on an ad-hoc app |
| 5 | Neo drill M5: dmg or ad-hoc install, open window, close, crash the UI on purpose, open twice | updater accepts an archive with `bin/didle-ui` (offline fixture test, MB:84) | owner acceptance check above passes; screenshots recorded |

Specific Slint checks: licence option recorded (section 4); window run honours `SCALE`/2x (SL:41-54: first frame 16.6 -> about 41 ms, RSS 29.5 -> 51 MB, V on a loaded Linux host; Mac 2x scroll cost U, run `BENCH_SCROLL=1 SCALE=2` on the lab Mac, SL:58).

### 1b. Flutter (Dart, Impeller)

| Day | Lane A (UI) | Lane B | Done when |
|---|---|---|---|
| 1-2 | M0 (MB gives 2 days for Flutter, MB:98): install the Flutter SDK (about 2.6 GB, comparison:Toolchain row) on the Mac runner and the lab Mac; `flutter create` a macos target; port the bake-off Live view (BF 2,663 lines Dart) | T3 (extend to hash symlinks, FM:section 3), T4 | `flutter build macos` produces an arm64 `.app` on the lab Mac (V arm64-only decision, FM section 4) |
| 2-3 | M3: Dart `HttpClient` plus a small SSE line reader, JSON classes (MB:101: no Go reuse) | T1, T2 | hero renders from the fake and the real API |
| 3-5 | M2 (4 days, MB:100): the symlink problem. Decision in FM: teach `internal/didleupdate/extract.go` safe in-bundle relative symlinks behind an `AllowLinks` flag, about 1 day plus a second-agent security review (FM section 2) | the extractor change, tests `TestExtractSafeFrameworkLinks` and friends (FM:section 2) | an archive with `FlutterMacOS.framework` extracts and `codesign --verify --strict` passes on the lab Mac (the only live proof, U until run) |
| 4-6 | M4: Live view wired, resize, theme tokens | nested `d.idle-ui.app` or `Resources/bundle/ui/` signed inside-out (MB:52) | window opens on the Mac session rig |
| 6-7 | M5 Neo drill | | acceptance check passes |

Flutter is about 1.5 working days later than the other two with two agents because M2 is 4 days of updater and signing work (MB:100); do it in parallel with M3. The extractor edit is on a signed-update security path and needs its own reviewer (FM:section 2).

### 1c. Gio (Go, cgo, Metal)

| Day | Lane A (UI) | Lane B | Done when |
|---|---|---|---|
| 1 | M0: nested Go module `ui/` with its own `go.mod`, Mac runner builds it (cgo, Xcode CLT; `CGO_ENABLED=0 GOOS=darwin` fails, BG:toolchain, MB:65); port the Live view (BG 2,591 lines Go) | T3, T4 | arm64 Mach-O of 7.9 MB (V BG, MB:65) |
| 2-3 | M3: `net/http` client, may reuse the core's client types; Live hero from fake and real API | T1, T2 | same |
| 4 | M4: real window (`-window` compiles but was never opened, BG:limits, U), resize, tokens | M2 | window opens on the Mac session rig |
| 5 | M5 Neo drill | | acceptance check passes |

Specific Gio checks: no desktop screen reader (V BG accessibility, comparison:item 6 "rules out Gio" if VoiceOver is a gate); window never opened over ssh (MB:87).

## 2. ADR draft text for the second toolchain (PROPOSED, not written to docs/adr/)

The AGENTS.md rule being amended: "Go 1.27.3. Module `d2lod-bot`, standard library ONLY" (AGENTS.md "Where you work"). Also touches ADR 0032 D1 ("no cgo") and D5 for the Go option (PL:246, V). Number and date to be assigned by the coordinator; owner adopts.

### 2a. Slint (Rust)

> **Title:** The native app window is a separate Rust program (Slint).
> **Status:** proposed. **Context:** the owner wants one natively drawn window on every OS, no Electron, CEF or webview (decision 2026-12-10); the bake-off picked Slint (docs/research/bake-off-comparison-2026-12-10.md). **Decision:** a nested crate `ui/` (own `Cargo.toml` and `Cargo.lock`, outside the root Go module and outside the roots of the ship digest) builds `didle-ui`. It is a client of the bot's loopback API only; it imports no Go package; the Go core stays standard-library only. Rust stable is pinned by `rust-toolchain.toml`. Dependencies are an allowlist in this ADR, pinned by the lock file, built with `--locked`. The renderer is Slint's software renderer; switching to a GPU renderer is a new ADR because it gives up cross-OS identity (SL, comparison risk 1). Licence: Slint under its `GPL-3.0-only` option for the UI binary, with d.idle's own files remaining `GPL-3.0-or-later` (SL:35-36); a licence reading confirmed by the owner's legal-note process before the first release. **Consequences:** CI gains a Rust toolchain on the Mac runner; AGENTS.md "Where you work" gains an exception for `ui/`; `THIRD_PARTY.md` and `licenses/` gain Slint and font (OFL) notices; `tools/ci/check.sh`, ownscheck and leakcheck learn the nested crate; reviewers need Rust. The Go-side bundle changes (T1 to T4) are toolkit-independent. **Revert:** delete `ui/`; the helper falls back to the browser.

### 2b. Flutter (Dart)

> **Title:** The native app window is a separate Flutter program.
> **Decision:** a nested Flutter project `ui/` (own `pubspec.yaml` and `pubspec.lock`, outside the Go module and the ship-digest roots) builds `didle-ui.app`. Pinned Flutter SDK version in a `.fvmrc`-style file. A client of the loopback API only. **Update path:** the Mac update archive may carry relative symlinks inside framework bundles; `internal/didleupdate/extract.go` gains an `AllowLinks` flag set only by the darwin stage path, with the rule in FM section 1 (relative target, resolved against the link's own directory, stays inside the wrapper, first segment in `programItems`, no write through a link, hard links and devices still refused), and a second-agent security review (FM section 2). **Consequences:** Dart and the Flutter SDK (about 2.6 GB, comparison:Toolchain) in CI on the Mac runner (no cross-build, BF:60); notarized nested app with every framework signed inside-out (MB:52); fonts (OFL) notices. Licence: BSD-3 engine and framework, fits GPL (comparison table). **Revert:** delete `ui/`, drop `AllowLinks` if unused.

### 2c. Gio (Go)

The brief assumes none, but this is not true: Gio is third-party and needs cgo, which the rules forbid in the root module (V AGENTS.md; PL:246). Smallest text, from PL section 5 rules 1 to 6 (V PL:228-246):

> **Title:** A nested Go module `ui/` may use cgo and an allowlisted set of third-party modules. **Decision:** `ui/go.mod` is separate from the root `go.mod`; the root stays standard-library only and cgo-free. The allowlist is `gioui.org`, `gioui.org/shader`, `go-text/typesetting`, `golang.org/x/{image,sys,text,exp/shiny}`, `godbus/dbus` (V from the spike's `go.mod`), changed only by a card carrying a coordinator-set key like `allow-adr`. `-mod=readonly`. The UI talks only through the API. Mac binary built on the Mac runner (cgo, Xcode CLT); Linux needs X11, Wayland, xkbcommon and EGL headers in CI (V PL:244). **Consequences:** ownscheck, check.sh and leakcheck learn `ui/`; gofmt and vet run per module. No desktop screen reader (owner must accept, section 4).

## 3. CI and build impact

Existing facts (V): the release workflow has a `mac` job on `runs-on: macos-15` (`.github/workflows/didle-release.yml:45-47`), off unless `DIDLE_MAC_ENABLED` or the `mac` input (lines 7-9, 25-26, 46), a `mac-sign` job (docs/releases/0.1.6.md:91), `didlepack --os darwin --tar` builds the archive (didle-release.yml:146-152), and `machocheck` validates the bundle (line 157). `tools/macapp.sh` signs every Mach-O it finds under `Resources/bundle` (MB:40). The signed manifest lists whole archives, not files (`internal/didleupdate/manifest.go:62-69`, MB:42), so a new binary is covered by the archive hash with no manifest change; only `unpacked_size` grows.

| | Slint | Flutter | Gio |
|---|---|---|---|
| Builds where | the Mac runner (cross-build from Linux not shown, U MB:59). the worker host for Linux goldens (Rust, about 1 min cold crate build, comparison:Toolchain) | the Mac runner only, no cross-compile (V BF:60); the worker host for Linux tests | the Mac runner (cgo); Windows cross-builds from Linux without C (V BG) |
| New CI step | `cargo build --release --locked` in the `mac` job, copy to the bundle `bin/` before `didlepack` (a flag for it must be added, `didlepack` takes named programs today, didle-release.yml:146-148) | `flutter build macos --release`, then the framework tree into the archive | `go build` in `ui/` with cgo in the `mac` job |
| Size added (V bake-off) | 26.4 MB with window, FemtoVG and AccessKit; 15.3 MB headless (BS:measurements). The Slint entry used software plus window; the final feature set decides | 23 MB Linux bundle (BF); Mac similar order, U | 7.9 MB macOS arm64 stripped (V BG, MB:65) |
| Signing and notarization | no change: one plain Mach-O, picked up by `macsign.sh`; entitlements none expected (S MB:40) | nested app with symlinked frameworks signed inside-out; `ditto -c -k --keepParent` keeps symlinks (V FM:section 1 finding 4); entitlements none expected for release, U | no change: one Mach-O; none expected (S) |
| Update extractor | no change | change required, `AllowLinks` (section 2b); the install copy already allows safe relative links (V FM finding 2, `install.go:213-237`) | no change |
| Release-job risk | new toolchain pin | largest: extractor, nested signing, SDK in CI | new cgo step on the Mac runner |
| Ship digest | nested crate is outside the three digest roots (V PL:333, `docs/process/ship-digest.md`); token handoff in `cmd/didlebundle` and server cards C1/C2 do move it, land them in a re-soaking release (PL section 9.3) | same | same |

Separately, `tools/ci/check.sh`, ownscheck and leakcheck must be taught a nested module (PL:243, U how much). The CI release jobs run on GitHub-hosted runners; the lab Mac is for dev and agent drills, not release builds (U: the worker host builds Linux, the lab Mac builds Mac).

## 4. Decisions the owner must make besides the toolkit

From comparison section 6 (V comparison:130-140) plus items found here.

1. **Slint licence route (only if Slint).** GPL-3.0-only for the UI binary with d.idle files staying GPL-3.0-or-later (recommended, SL:35), or the royalty-free licence with an `AboutSlint` dialog or download-page badge (V SL:14). SL's combination reading is U and "not legal advice"; send it to `docs/research/legal-note.md` before the first release. Acknowledge: the UI binary as shipped is GPLv3-only as a combined work (SL:25).
2. **Retina scaling default.** Draw at the OS scale factor (2x on a Retina Mac). Slint's identity guarantee needs the software renderer; at 2x it paints four times the pixels: first frame about 2.5x slower, RSS +22 MB (V SL:41-49); scroll at 2x U. Decide: software renderer as policy (identical, tolerance-free) or GPU renderer allowed (faster, identity lost, FemtoVG differs from software in 65% of pixels, V BS). Flutter and Gio use their GPU paths; "identical" then needs a tolerance, e.g. no pixel over 16 levels and at most 1% over 2 (comparison:100).
3. **Meaning of "identical" for tests.** Exact (only Slint software) or a stated numeric tolerance (comparison:100). Goldens are per OS, compared on the same OS (MB:82).
4. **Accessibility stance.** Whether VoiceOver must work at the first milestone (recommended yes, gate G6, comparison item 6). Gio: no desktop screen reader (V BG, MB:67), which rules it out under that gate. Slint: AccessKit to NSAccessibility, untested (S). Flutter: semantics to VoiceOver, best tested (S). The web UI stays as the accessible fallback (PL:179).
5. **Mac session for agents (T6):** auto-login plus Screen Sharing on the lab Mac or a separate user, so a window can open off the owner's desktop. A security decision (MB:88).
6. **In-app or optional download** of the native UI (MB:110): assumed in-app here.
7. **Look to carry forward** (one of the three designs or a mix, comparison item 5) and whether the web CSS tokens are shared.
8. **Start C1 and C2 now in 0.1.8** (comparison item 8).
9. **Sequencing against 0.1.7 and 0.1.8:** the decision memory says build after the 0.1.7 cut; the UI lane is two agents (PL section 9.3).

## 5. One-day side-by-side "real Mac window" test (if the owner picks both)

Source: comparison section 5 "Second opinion, one day" and kill criteria (comparison:121-126); no new numbers invented below. Where: the lab Mac with a GUI session (T6), never the owner's desktop session. Same inputs for both: the Live and Vault fixtures from the bake-off, one real `d.idle.app` made by `tools/macapp.sh --adhoc-test` containing the toolkit binary, started the way the helper would start it (T1 handoff, or a manual stand-in), at 1x and 2x. Because the entries never opened a Mac window, every row is U until run.

| # | Test | Measures | Passes if |
|---|---|---|---|
| 1 | Window starts from the signed bundle | process start to first frame; app launches under hardened runtime without entitlements | opens, no crash, no entitlement key needed (add one at a time per `release/macos/entitlements.plist`, MB:24) |
| 2 | Retina 2x | RSS and CPU at idle after a few minutes; first-frame time at 1x vs 2x (compare SL:41-49 for Slint on Linux) | idle CPU near zero; RSS not growing; numbers recorded, no invented ceiling (the pack's G3 RSS under 80 MB and G4 p95 frame under 16 ms at 2x are the pack's own gates, comparison section 5, owner may keep them) |
| 3 | Scroll the 2000-item Vault | per-frame time and dropped frames, instrumented by each toolkit's own timing; Slint `BENCH_SCROLL=1 SCALE=2` (SL:58) | smooth at 60 Hz on the M4; Slint does not have to switch to the GPU renderer |
| 4 | VoiceOver reads the Live hero | with VoiceOver on (or Accessibility Inspector), tab to hero, meters, Start; are names and values spoken | hero name, level and meters are exposed; otherwise K3 (Slint) |
| 5 | Headless vs real window | same picture from the window as from the headless render | Slint: 0 differing pixels (V BS at 1x, Linux); Flutter: anti-aliasing only (V BF 0.65%); record the 2x Mac result |
| 6 | Live data and quit | the real `/api/hero` via the bot or a fake; close window; hero keeps playing; open twice shows one window | as in section 1 |
| 7 | Bundle and update | adds the binary to the app; for Flutter, the framework tree through the extractor with the `AllowLinks` change; `codesign --verify --strict` after extract | Flutter: extract plus verify passes (FM section 2); Slint: nothing to do |
| 8 | Agent cost | agent-minutes to each result and number of fix rounds | recorded for the owner (comparison section 3 measured the same on pictures) |

Kill criteria carried over (comparison section 5): K1 notarization or launch from the bundle fails and is not fixed in a day; K2 a frame budget needs the GPU renderer for Slint (then reopen with Flutter); K3 VoiceOver gets nothing usable from Slint; K4 the second screen (Vault with search text input) breaks the toolkit. Output: one table with both columns, screenshots from each window, and a recommendation; the owner decides.

## 6. Open questions and dead ends

- Legal reading of the GPLv3-only combination is not verified here (SL:23 itself says U).
- No Mac window has ever been opened by any of the three entries (comparison:28, MB:87); the first-week plan therefore starts with T6, and day estimates carry that risk.
- MB's "Contents/MacOS" versus "Resources/bundle/bin" placement for the binary: MB:38 says `bin/` under the working-copy tree; the bake-off pack says `Contents/MacOS` (comparison:architecture row). This doc follows MB because it read the install code.
- Brief said Gio needs no ADR; I found it does (section 2c).
